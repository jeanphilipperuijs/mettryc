package main

import (
	"context"
	"fmt"
	"log"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
	promapi "github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const maxPoints = 60 // last 60 points (~1 per minute)

type SensorHistory struct {
	Values []float64
}

// fetchHistoryByFriendlyName queries last `hours` of data
func fetchHistoryByFriendlyName(url, query string, metric_label model.LabelName, hours int) (map[string][]float64, error) {
	client, err := promapi.NewClient(promapi.Config{Address: url})
	if err != nil {
		return nil, err
	}

	api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	r := v1.Range{
		Start: time.Now().Add(time.Duration(-hours) * time.Hour),
		End:   time.Now(),
		Step:  time.Minute,
	}

	result, warnings, err := api.QueryRange(ctx, query, r)
	if err != nil {
		return nil, err
	}
	if len(warnings) > 0 {
		fmt.Println("Warnings:", warnings)
	}

	matrix, ok := result.(model.Matrix)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", result)
	}

	out := make(map[string][]float64)
	for _, series := range matrix {
		label := string(series.Metric[metric_label])
		//label := string(series.Metric["instance"])
		for _, sample := range series.Values {
			out[label] = append(out[label], float64(sample.Value))
		}
	}

	return out, nil
}

// runDashboard initializes and runs terminal dashboard
func runDashboard(url, query string, metric_label model.LabelName, hours int) {
	if url == "" || query == "" {
		log.Fatal("Metric URL and query must be provided")
	}

	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	widgetsByLabel := make(map[string]*widgets.Plot)
	histories := make(map[string]*SensorHistory)

	grid := ui.NewGrid()
	termWidth, termHeight := ui.TerminalDimensions()
	grid.SetRect(0, 0, termWidth, termHeight)
	ui.Render(grid)

	// Load initial history for last hour
	initialData, err := fetchHistoryByFriendlyName(url, query, metric_label, hours)
	if err != nil {
		log.Println("Error fetching initial history:", err)
	} else {
		for label, data := range initialData {
			histories[label] = &SensorHistory{Values: data}
			w := widgets.NewPlot()
			w.Title = label
			w.Marker = widgets.MarkerBraille
			w.LineColors = []ui.Color{ui.ColorCyan}
			w.AxesColor = ui.ColorWhite
			if len(data) < 2 {
				data = append(data, data...)
			}
			w.Data = [][]float64{data}
			widgetsByLabel[label] = w
		}
	}

	ticker := time.NewTicker(10 * time.Second)
	uiEvents := ui.PollEvents()

	for {
		select {
		case <-ticker.C:
			latest, err := fetchHistoryByFriendlyName(url, query, metric_label, hours)
			if err != nil {
				log.Println("Error fetching metrics:", err)
				continue
			}

			for label, data := range latest {
				hist, exists := histories[label]
				if !exists {
					hist = &SensorHistory{}
					histories[label] = hist
				}

				// Append new values, keep maxPoints
				hist.Values = append(hist.Values, data...)
				if len(hist.Values) > maxPoints {
					hist.Values = hist.Values[len(hist.Values)-maxPoints:]
				}

				w, exists := widgetsByLabel[label]
				if !exists {
					w = widgets.NewPlot()
					w.Title = label
					w.Marker = widgets.MarkerBraille
					w.LineColors = []ui.Color{ui.ColorCyan}
					w.AxesColor = ui.ColorWhite
					widgetsByLabel[label] = w
				}

				plotData := hist.Values
				if len(plotData) < 2 {
					plotData = append(plotData, plotData...)
				}
				w.Data = [][]float64{plotData}
			}

			// Build grid: 2 columns per row
			rows := []interface{}{}
			cols := []interface{}{}
			i := 0
			rowHeight := 1.0 / float64((len(widgetsByLabel)+1)/2)
			for _, w := range widgetsByLabel {
				cols = append(cols, ui.NewCol(0.5, w))
				i++
				if i%2 == 0 {
					rows = append(rows, ui.NewRow(rowHeight, cols...))
					cols = []interface{}{}
				}
			}
			if len(cols) > 0 {
				rows = append(rows, ui.NewRow(rowHeight, cols...))
			}

			grid.Set(rows...)
			ui.Clear()
			for _, w := range widgetsByLabel {
				w.SetRect(0, 0, termWidth/2, 10)
			}
			ui.Render(grid)

		case e := <-uiEvents:
			switch e.Type {
			case ui.KeyboardEvent:
				if e.ID == "q" || e.ID == "<C-c>" {
					return
				}
			case ui.ResizeEvent:
				payload := e.Payload.(ui.Resize)
				termWidth, termHeight = payload.Width, payload.Height
				grid.SetRect(0, 0, termWidth, termHeight)
				for _, w := range widgetsByLabel {
					w.SetRect(0, 0, termWidth/2, 10)
				}
				ui.Clear()
				ui.Render(grid)
			}
		}
	}
}

func main() {
	var cfgFile string

	rootCmd := &cobra.Command{
		Use:   "textfana",
		Short: "Terminal dashboard for Prometheus metrics",
		Run: func(cmd *cobra.Command, args []string) {
			url := viper.GetString("url")
			query := viper.GetString("query")
			metric_label := model.LabelName(viper.GetString("label")) //"friendly_name"
			hours := viper.GetInt("hours")                            //1
			runDashboard(url, query, metric_label, hours)
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.promdash.yaml)")
	rootCmd.PersistentFlags().String("url", "", "Metric URL")
	rootCmd.PersistentFlags().String("query", "", "query")
	rootCmd.PersistentFlags().String("label", "name", "label")
	rootCmd.PersistentFlags().Int("hours", 2, "hours")

	viper.BindPFlag("url", rootCmd.PersistentFlags().Lookup("url"))
	viper.BindPFlag("query", rootCmd.PersistentFlags().Lookup("query"))
	viper.BindPFlag("label", rootCmd.PersistentFlags().Lookup("label"))

	cobra.OnInitialize(func() {
		if cfgFile != "" {
			viper.SetConfigFile(cfgFile)
		} else {
			viper.AddConfigPath("$HOME")
			viper.SetConfigName(".promdash")
		}
		viper.AutomaticEnv()
		if err := viper.ReadInConfig(); err == nil {
			fmt.Println("Using config file:", viper.ConfigFileUsed())
		}
	})

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
