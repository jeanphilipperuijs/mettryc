package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
	promapi "github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	defaultRefreshInterval = 10 * time.Second
	queryStep              = time.Minute
	minLegendColWidth      = 32
	minPlotWidth           = 50
	minPlotHeight          = 8
	maxSeriesPerPage       = 32
	dashboardChrome        = 2
	defaultColors          = "cyan,yellow,green,magenta,red,blue,208,201," +
		"46,51,45,50,82,118,154,190," +
		"226,220,214,202,196,160,124,129," +
		"165,177,213,207,198,197,203,111"
)

var Version = "dev"

var namedColors = map[string]ui.Color{
	"black":   ui.ColorBlack,
	"blue":    ui.ColorBlue,
	"cyan":    ui.ColorCyan,
	"green":   ui.ColorGreen,
	"magenta": ui.ColorMagenta,
	"red":     ui.ColorRed,
	"white":   ui.ColorWhite,
	"yellow":  ui.ColorYellow,
}

type metricSeries struct {
	title  string
	values []float64
}

type dashboardLayout struct {
	columns       int
	rows          int
	seriesPerPage int
	legendRows    int
}

type dashboardOptions struct {
	pagination int
	merge      bool
	colors     []ui.Color
	refresh    time.Duration
}

func parseColors(value string) ([]ui.Color, error) {
	parts := strings.Split(value, ",")
	colors := make([]ui.Color, 0, len(parts))
	for _, part := range parts {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			return nil, errors.New("colors must be a comma-separated list of color names or numbers")
		}
		if color, ok := namedColors[name]; ok {
			colors = append(colors, color)
			continue
		}
		value, err := strconv.Atoi(name)
		if err != nil || value < 0 || value > 255 {
			return nil, fmt.Errorf("invalid color %q: use a supported color name or a number from 0 to 255", part)
		}
		colors = append(colors, ui.Color(value))
	}
	return colors, nil
}

func calculateDashboardLayout(width, height, pagination int, merge bool) dashboardLayout {
	if merge {
		columns := 1
		if width/2 >= minLegendColWidth {
			columns = 2
		}
		availableLegendRows := max(1, height-dashboardChrome-minPlotHeight)
		maxRows := min(availableLegendRows, (maxSeriesPerPage+columns-1)/columns)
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

func sampleValues(values []float64, maxPoints int) []float64 {
	if len(values) <= maxPoints {
		return values
	}
	if maxPoints < 2 {
		maxPoints = 2
	}

	sampled := make([]float64, maxPoints)
	for i := range sampled {
		index := i * (len(values) - 1) / (maxPoints - 1)
		sampled[i] = values[index]
	}
	return sampled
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

func fetchHistoryByFriendlyName(url, query string, metricLabel model.LabelName, hours int) (map[string]metricSeries, []string, error) {
	client, err := promapi.NewClient(promapi.Config{Address: url})
	if err != nil {
		return nil, nil, err
	}

	api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	end := time.Now()
	r := v1.Range{
		Start: end.Add(-time.Duration(hours) * time.Hour),
		End:   end,
		Step:  queryStep,
	}

	result, warnings, err := api.QueryRange(ctx, query, r)
	if err != nil {
		return nil, nil, err
	}
	matrix, ok := result.(model.Matrix)
	if !ok {
		return nil, nil, fmt.Errorf("unexpected result type: %T", result)
	}

	seriesByKey := make(map[string]metricSeries, len(matrix))
	for _, series := range matrix {
		key := series.Metric.String()
		title := string(series.Metric[metricLabel])
		if title == "" {
			title = key
		}

		values := make([]float64, 0, len(series.Values))
		for _, sample := range series.Values {
			value := float64(sample.Value)
			if !math.IsNaN(value) && !math.IsInf(value, 0) {
				values = append(values, value)
			}
		}
		if len(values) == 0 {
			continue
		}
		if len(values) == 1 {
			values = append(values, values[0])
		}
		seriesByKey[key] = metricSeries{title: title, values: values}
	}

	warningMessages := make([]string, len(warnings))
	for i, warning := range warnings {
		warningMessages[i] = string(warning)
	}
	return seriesByKey, warningMessages, nil
}

func runDashboard(url, query string, metricLabel model.LabelName, hours int, options dashboardOptions) error {
	if url == "" || query == "" {
		return errors.New("Prometheus URL and query must be provided")
	}
	if hours <= 0 {
		return errors.New("hours must be greater than zero")
	}
	if options.pagination <= 0 || options.pagination > maxSeriesPerPage {
		return fmt.Errorf("pagination must be between 1 and %d", maxSeriesPerPage)
	}
	if len(options.colors) == 0 {
		return errors.New("at least one plot color must be provided")
	}
	if options.refresh <= 0 {
		return errors.New("refresh must be greater than zero")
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
	termWidth, termHeight := ui.TerminalDimensions()
	grid.SetRect(0, 0, termWidth, termHeight)

	render := func() {
		keys := make([]string, 0, len(seriesByKey))
		for key := range seriesByKey {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		layout := calculateDashboardLayout(termWidth, termHeight, options.pagination, options.merge)
		perPage := layout.seriesPerPage
		pageCount := max(1, (len(keys)+perPage-1)/perPage)
		if page >= pageCount {
			page = pageCount - 1
		}

		header.Text = fmt.Sprintf(" Prometheus / Thanos  |  last %dh  |  %d series", hours, len(keys))
		emptyState.Text = " No time series returned for this query."
		footer.Text = fmt.Sprintf("%s  |  ←/→: page (%d/%d)  q: quit", status, page+1, pageCount)

		rows := []interface{}{ui.NewRow(1/float64(termHeight), header)}
		if len(keys) == 0 {
			emptyHeight := max(1, termHeight-dashboardChrome)
			rows = append(rows, ui.NewRow(float64(emptyHeight)/float64(termHeight), emptyState))
		} else {
			first := page * perPage
			last := min(first+perPage, len(keys))
			pageKeys := keys[first:last]
			if options.merge {
				plot := widgets.NewPlot()
				plot.Marker = widgets.MarkerBraille
				plot.LineColors = make([]ui.Color, len(pageKeys))
				plot.AxesColor = ui.ColorWhite
				plot.Title = fmt.Sprintf("Series %d-%d of %d", first+1, last, len(keys))
				plot.Data = make([][]float64, 0, len(pageKeys))
				for i, key := range pageKeys {
					series := seriesByKey[key]
					plot.LineColors[i] = colorForSeries(first+i, options.colors)
					plot.Data = append(plot.Data, sampleValues(series.values, termWidth-12))
				}
				chartHeight := max(1, termHeight-dashboardChrome-layout.legendRows)
				rows = append(rows, ui.NewRow(float64(chartHeight)/float64(termHeight), plot))
				for i := 0; i < len(pageKeys); i += layout.columns {
					legendColumns := make([]interface{}, 0, layout.columns)
					for j := i; j < min(i+layout.columns, len(pageKeys)); j++ {
						series := seriesByKey[pageKeys[j]]
						legend := widgets.NewParagraph()
						legend.Border = false
						legend.TextStyle = ui.NewStyle(colorForSeries(first+j, options.colors))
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
						plot := widgets.NewPlot()
						plot.Marker = widgets.MarkerBraille
						plot.LineColors = []ui.Color{colorForSeries(first+j, options.colors)}
						plot.AxesColor = ui.ColorWhite
						plot.Title = fmt.Sprintf("%s | %.4g", series.title, series.values[len(series.values)-1])
						plot.Data = [][]float64{sampleValues(series.values, termWidth/layout.columns-12)}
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

		status = "Updated " + time.Now().Format("15:04:05")
		if len(warnings) > 0 {
			status += " | warning: " + strings.Join(warnings, "; ")
		}
	}

	render()
	refresh()
	render()

	ticker := time.NewTicker(options.refresh)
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
				layout := calculateDashboardLayout(termWidth, termHeight, options.pagination, options.merge)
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

func main() {
	var cfgFile string
	var colorFlag string

	rootCmd := &cobra.Command{
		Use:     "mettryc",
		Short:   "Terminal dashboard for Prometheus and Thanos metrics",
		Version: Version,
		RunE: func(cmd *cobra.Command, args []string) error {
			colors, err := parseColors(viper.GetString("colors"))
			if err != nil {
				return err
			}
			return runDashboard(
				viper.GetString("url"),
				viper.GetString("query"),
				model.LabelName(viper.GetString("label")),
				viper.GetInt("hours"),
				dashboardOptions{
					pagination: viper.GetInt("pagination"),
					merge:      viper.GetBool("merge"),
					colors:     colors,
					refresh:    viper.GetDuration("refresh"),
				},
			)
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cfgFile != "" {
				viper.SetConfigFile(cfgFile)
			} else if home, err := os.UserHomeDir(); err == nil {
				viper.AddConfigPath(home)
				viper.SetConfigName(".mettryc")
			}
			viper.SetConfigType("yaml")
			viper.SetEnvPrefix("METTRYC")
			viper.AutomaticEnv()

			if err := viper.ReadInConfig(); err != nil {
				var notFound viper.ConfigFileNotFoundError
				if !errors.As(err, &notFound) {
					return fmt.Errorf("read config: %w", err)
				}
			}
			return nil
		},
	}

	flags := rootCmd.PersistentFlags()
	flags.StringVar(&cfgFile, "config", "", "config file (default is $HOME/.mettryc.yaml)")
	flags.String("url", "", "Prometheus or Thanos URL")
	flags.String("query", "", "PromQL range query")
	flags.String("label", "name", "series label to use as the graph title")
	flags.Int("hours", 2, "time range to display in hours")
	flags.Int("pagination", maxSeriesPerPage, "maximum series per page (1-32; limited by terminal size)")
	flags.Bool("merge", true, "overlay series in one chart; false shows separate charts")
	flags.StringVar(&colorFlag, "colors", defaultColors, "comma-separated chart colors (names or 0-255 values)")
	flags.Duration("refresh", defaultRefreshInterval, "dashboard refresh interval (for example 10s or 1m)")

	for _, name := range []string{"url", "query", "label", "hours", "pagination", "merge", "colors", "refresh"} {
		if err := viper.BindPFlag(name, flags.Lookup(name)); err != nil {
			log.Fatal(err)
		}
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
