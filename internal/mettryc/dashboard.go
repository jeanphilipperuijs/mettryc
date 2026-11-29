package mettryc

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
	"github.com/prometheus/common/model"
)

const (
	minLegendColWidth = 32
	minPlotWidth      = 50
	minPlotHeight     = 8
	dashboardChrome   = 2
)

type dashboardLayout struct {
	columns       int
	rows          int
	seriesPerPage int
	legendRows    int
}

type Options struct {
	Pagination  int
	Merge       bool
	Colors      []ui.Color
	Refresh     time.Duration
	HistoryPath string
	Timezone    string
}

func resolveLocation(timezone string) (*time.Location, error) {
	if timezone == "" || strings.EqualFold(timezone, "local") {
		return time.Local, nil
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone %q: %w", timezone, err)
	}
	return location, nil
}

func calculateDashboardLayout(width, height, pagination int, merge bool) dashboardLayout {
	if merge {
		columns := 1
		if width/2 >= minLegendColWidth {
			columns = 2
		}
		availableLegendRows := max(1, height-dashboardChrome-minPlotHeight)
		maxRows := min(availableLegendRows, (MaxSeriesPerPage+columns-1)/columns)
		seriesPerPage := min(pagination, columns*maxRows)
		return dashboardLayout{
			columns:       columns,
			seriesPerPage: max(1, seriesPerPage),
			legendRows:    (max(1, seriesPerPage) + columns - 1) / columns,
		}
	}

	columns := min(pagination, max(1, width/minPlotWidth))
	rows := max(1, (height-dashboardChrome)/minPlotHeight)
	seriesPerPage := min(pagination, columns*rows)
	return dashboardLayout{
		columns:       columns,
		rows:          rows,
		seriesPerPage: max(1, seriesPerPage),
	}
}

func colorForSeries(index int, colors []ui.Color) ui.Color {
	return colors[index%len(colors)]
}

func setGridRows(grid *ui.Grid, rows []interface{}) {
	grid.Items = grid.Items[:0]
	grid.Set(rows...)
}

func truncateLabel(label string, maxRunes int) string {
	runes := []rune(label)
	if len(runes) <= maxRunes {
		return label
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}

func Run(url, query string, metricLabel model.LabelName, hours int, options Options) error {
	if url == "" || query == "" {
		return errors.New("URL and query must be provided")
	}
	if hours <= 0 {
		return errors.New("hours must be greater than zero")
	}
	if options.Pagination <= 0 || options.Pagination > MaxSeriesPerPage {
		return fmt.Errorf("pagination must be between 1 and %d", MaxSeriesPerPage)
	}
	if len(options.Colors) == 0 {
		return errors.New("at least one plot color must be provided")
	}
	if options.Refresh <= 0 {
		return errors.New("refresh must be greater than zero")
	}
	location, err := resolveLocation(options.Timezone)
	if err != nil {
		return err
	}

	if err := ui.Init(); err != nil {
		return fmt.Errorf("failed to initialize termui: %w", err)
	}
	defer ui.Close()

	grid := ui.NewGrid()
	header := widgets.NewParagraph()
	header.Border = false
	emptyState := widgets.NewParagraph()
	emptyState.Border = false
	footer := widgets.NewParagraph()
	footer.Border = false

	seriesByKey := make(map[string]metricSeries)
	status := "Connecting..."
	page := 0
	xZoomLevel := 1
	historyMode := false
	history, historyErr := LoadQueryHistory(options.HistoryPath)
	if historyErr != nil {
		status = "History unavailable: " + historyErr.Error()
	}
	historyList := widgets.NewList()
	historyList.Title = "Query history"
	historyList.SelectedRowStyle = ui.NewStyle(ui.ColorBlack, ui.ColorCyan)
	historyList.Rows = history
	termWidth, termHeight := ui.TerminalDimensions()
	grid.SetRect(0, 0, termWidth, termHeight)

	render := func() {
		if historyMode {
			header.Text = " meTTrYc"
			footer.Text = " ↑/↓ or j/k: select  Enter: run  h/Esc: close"
			rows := []interface{}{
				ui.NewRow(1/float64(termHeight), header),
				ui.NewRow(float64(max(1, termHeight-dashboardChrome))/float64(termHeight), historyList),
				ui.NewRow(1/float64(termHeight), footer),
			}
			setGridRows(grid, rows)
			ui.Clear()
			ui.Render(grid)
			return
		}
		keys := make([]string, 0, len(seriesByKey))
		for key := range seriesByKey {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		layout := calculateDashboardLayout(termWidth, termHeight, options.Pagination, options.Merge)
		perPage := layout.seriesPerPage
		pageCount := max(1, (len(keys)+perPage-1)/perPage)
		if page >= pageCount {
			page = pageCount - 1
		}

		header.Text = fmt.Sprintf(" meTTrYc  |  last %dh  |  %d series", hours, len(keys))
		emptyState.Text = " No time series returned for this query."
		footer.Text = fmt.Sprintf("%s  |  ←/→: page (%d/%d)  +/-: x zoom  0: reset  h: history  q: quit",
			status, page+1, pageCount)

		rows := []interface{}{ui.NewRow(1/float64(termHeight), header)}
		if len(keys) == 0 {
			emptyHeight := max(1, termHeight-dashboardChrome)
			rows = append(rows, ui.NewRow(float64(emptyHeight)/float64(termHeight), emptyState))
		} else {
			first := page * perPage
			last := min(first+perPage, len(keys))
			pageKeys := keys[first:last]
			if options.Merge {
				plot := &timestampPlot{Plot: widgets.NewPlot(), location: location}
				plot.Marker = widgets.MarkerBraille
				plot.LineColors = make([]ui.Color, len(pageKeys))
				plot.AxesColor = ui.ColorWhite
				plot.Title = fmt.Sprintf("Series %d-%d of %d", first+1, last, len(keys))
				plot.Data = make([][]float64, 0, len(pageKeys))
				for i, key := range pageKeys {
					series := seriesByKey[key]
					series = zoomMetricSeries(series, xZoomLevel)
					sampled := sampleMetricSeries(series, termWidth-12)
					plot.LineColors[i] = colorForSeries(first+i, options.Colors)
					plot.Data = append(plot.Data, sampled.values)
					if i == 0 {
						plot.timestamps = sampled.timestamps
					}
				}
				plot.setPlotData(plot.Data)
				chartHeight := max(1, termHeight-dashboardChrome-layout.legendRows)
				rows = append(rows, ui.NewRow(float64(chartHeight)/float64(termHeight), plot))
				for i := 0; i < len(pageKeys); i += layout.columns {
					legendColumns := make([]interface{}, 0, layout.columns)
					for j := i; j < min(i+layout.columns, len(pageKeys)); j++ {
						series := seriesByKey[pageKeys[j]]
						legend := widgets.NewParagraph()
						legend.Border = false
						legend.TextStyle = ui.NewStyle(colorForSeries(first+j, options.Colors))
						legend.Text = fmt.Sprintf("* %s: %.4g",
							truncateLabel(series.title, max(1, termWidth/layout.columns-14)),
							series.values[len(series.values)-1])
						width := 1 / float64(layout.columns)
						if len(pageKeys)-i == 1 {
							width = 1
						}
						legendColumns = append(legendColumns, ui.NewCol(width, legend))
					}
					rows = append(rows, ui.NewRow(1/float64(termHeight), legendColumns...))
				}
			} else {
				rowCount := (len(pageKeys) + layout.columns - 1) / layout.columns
				for i := 0; i < len(pageKeys); i += layout.columns {
					plotColumns := make([]interface{}, 0, layout.columns)
					for j := i; j < min(i+layout.columns, len(pageKeys)); j++ {
						series := seriesByKey[pageKeys[j]]
						series = zoomMetricSeries(series, xZoomLevel)
						sampled := sampleMetricSeries(series, termWidth/layout.columns-12)
						plot := &timestampPlot{
							Plot:       widgets.NewPlot(),
							timestamps: sampled.timestamps,
							location:   location,
						}
						plot.Marker = widgets.MarkerBraille
						plot.LineColors = []ui.Color{colorForSeries(first+j, options.Colors)}
						plot.AxesColor = ui.ColorWhite
						plot.Title = fmt.Sprintf("%s | %.4g", series.title, series.values[len(series.values)-1])
						plot.setPlotData([][]float64{sampled.values})
						plotColumns = append(plotColumns, ui.NewCol(1/float64(layout.columns), plot))
					}
					rows = append(rows, ui.NewRow(0.8/float64(rowCount), plotColumns...))
				}
			}
		}
		rows = append(rows, ui.NewRow(1/float64(termHeight), footer))
		setGridRows(grid, rows)
		ui.Clear()
		ui.Render(grid)
	}

	refresh := func() {
		latest, warnings, err := fetchHistoryByFriendlyName(url, query, metricLabel, hours)
		if err != nil {
			status = "Query failed: " + err.Error()
			return
		}

		seriesByKey = latest

		status = "Updated " + time.Now().In(location).Format("15:04:05")
		if err := AppendQueryHistory(options.HistoryPath, query); err != nil {
			status += " | history unavailable: " + err.Error()
		}
		if len(warnings) > 0 {
			status += " | warning: " + strings.Join(warnings, "; ")
		}
	}

	render()
	refresh()
	render()

	ticker := time.NewTicker(options.Refresh)
	defer ticker.Stop()
	uiEvents := ui.PollEvents()

	for {
		select {
		case <-ticker.C:
			refresh()
			render()
		case event := <-uiEvents:
			switch event.Type {
			case ui.KeyboardEvent:
				if event.ID == "q" || event.ID == "<C-c>" {
					return nil
				}
				if historyMode {
					switch event.ID {
					case "h", "<Escape>", "<Esc>":
						historyMode = false
						render()
					case "<Up>", "k":
						historyList.ScrollUp()
						render()
					case "<Down>", "j":
						historyList.ScrollDown()
						render()
					case "<Enter>":
						if len(historyList.Rows) > 0 {
							query = historyList.Rows[historyList.SelectedRow]
							historyMode = false
							xZoomLevel = 1
							page = 0
							refresh()
							render()
						}
					}
					continue
				}
				switch event.ID {
				case "h":
					history, historyErr = LoadQueryHistory(options.HistoryPath)
					if historyErr != nil {
						status = "History unavailable: " + historyErr.Error()
					} else {
						historyList.Rows = history
						historyList.SelectedRow = max(0, len(history)-1)
					}
					historyMode = true
					render()
					continue
				case "+", "=":
					if xZoomLevel < 32 {
						xZoomLevel *= 2
						render()
					}
					continue
				case "-", "_":
					if xZoomLevel > 1 {
						xZoomLevel /= 2
						render()
					}
					continue
				case "0":
					if xZoomLevel != 1 {
						xZoomLevel = 1
						render()
					}
					continue
				}
				layout := calculateDashboardLayout(termWidth, termHeight, options.Pagination, options.Merge)
				perPage := layout.seriesPerPage
				pageCount := max(1, (len(seriesByKey)+perPage-1)/perPage)
				if pageCount > 1 {
					switch event.ID {
					case "<Right>", "n":
						page = (page + 1) % pageCount
						render()
					case "<Left>", "p":
						page = (page - 1 + pageCount) % pageCount
						render()
					}
				}
			case ui.ResizeEvent:
				resize := event.Payload.(ui.Resize)
				termWidth, termHeight = resize.Width, resize.Height
				grid.SetRect(0, 0, termWidth, termHeight)
				render()
			}
		}
	}
}
