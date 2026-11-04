package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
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
	refreshInterval = 10 * time.Second
	queryStep       = time.Minute
)

type metricSeries struct {
	title  string
	values []float64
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

func runDashboard(url, query string, metricLabel model.LabelName, hours int) error {
	if url == "" || query == "" {
		return errors.New("Prometheus URL and query must be provided")
	}
	if hours <= 0 {
		return errors.New("hours must be greater than zero")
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

	plot := widgets.NewPlot()
	plot.Marker = widgets.MarkerBraille
	plot.LineColors = []ui.Color{ui.ColorCyan}
	plot.AxesColor = ui.ColorWhite
	seriesByKey := make(map[string]metricSeries)
	status := "Connecting..."
	selectedIndex := 0
	termWidth, termHeight := ui.TerminalDimensions()
	grid.SetRect(0, 0, termWidth, termHeight)

	render := func() {
		keys := make([]string, 0, len(seriesByKey))
		for key := range seriesByKey {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		if selectedIndex >= len(keys) {
			selectedIndex = max(0, len(keys)-1)
		}

		header.Text = fmt.Sprintf(" Prometheus / Thanos  |  last %dh  |  %d series", hours, len(keys))
		emptyState.Text = " No time series returned for this query."
		footer.Text = status + "  |  ←/→: series  q: quit"

		rows := []interface{}{ui.NewRow(0.1, header)}
		if len(keys) == 0 {
			rows = append(rows, ui.NewRow(0.8, emptyState))
		} else {
			series := seriesByKey[keys[selectedIndex]]
			plot.Title = fmt.Sprintf("%s  |  latest: %.4g  |  %d/%d",
				series.title, series.values[len(series.values)-1], selectedIndex+1, len(keys))
			plot.Data = [][]float64{sampleValues(series.values, termWidth-12)}
			rows = append(rows, ui.NewRow(0.8, plot))
		}
		rows = append(rows, ui.NewRow(0.1, footer))
		grid.Set(rows...)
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

	ticker := time.NewTicker(refreshInterval)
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
				if len(seriesByKey) > 1 {
					switch event.ID {
					case "<Right>", "n":
						selectedIndex = (selectedIndex + 1) % len(seriesByKey)
						render()
					case "<Left>", "p":
						selectedIndex = (selectedIndex - 1 + len(seriesByKey)) % len(seriesByKey)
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

	rootCmd := &cobra.Command{
		Use:   "prometui",
		Short: "Terminal dashboard for Prometheus and Thanos metrics",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDashboard(
				viper.GetString("url"),
				viper.GetString("query"),
				model.LabelName(viper.GetString("label")),
				viper.GetInt("hours"),
			)
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cfgFile != "" {
				viper.SetConfigFile(cfgFile)
			} else if home, err := os.UserHomeDir(); err == nil {
				viper.AddConfigPath(home)
				viper.SetConfigName(".promdash")
			}
			viper.SetConfigType("yaml")
			viper.SetEnvPrefix("PROMETUI")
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
	flags.StringVar(&cfgFile, "config", "", "config file (default is $HOME/.promdash.yaml)")
	flags.String("url", "", "Prometheus or Thanos URL")
	flags.String("query", "", "PromQL range query")
	flags.String("label", "name", "series label to use as the graph title")
	flags.Int("hours", 2, "time range to display in hours")

	for _, name := range []string{"url", "query", "label", "hours"} {
		if err := viper.BindPFlag(name, flags.Lookup(name)); err != nil {
			log.Fatal(err)
		}
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
