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

const maxPoints = 30 // rolling history length

// SensorHistory holds rolling values for a sensor
type SensorHistory struct {
	Values []float64
}

// fetchMetricsByFriendlyName queries Prometheus and returns latest value per sensor
func fetchMetricsByFriendlyName(url, query string) (map[string]float64, error) {
	client, err := promapi.NewClient(promapi.Config{Address: url})
	if err != nil {
		return nil, err
	}
	v1api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, warnings, err := v1api.Query(ctx, query, time.Now())
	if err != nil {
		return nil, err
	}
	if len(warnings) > 0 {
		fmt.Println("Warnings:", warnings)
	}

	vec, ok := result.(model.Vector)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", result)
	}

	grouped := make(map[string]float64)
	for _, sample := range vec {
		name := string(sample.Metric["friendly_name"])
		grouped[name] = float64(sample.Value)
	}

	return grouped, nil
}

// runDashboard initializes and runs the terminal dashboard
func runDashboard(url, query string) {
	if url == "" || query == "" {
		log.Fatal("Prometheus URL and query must be provided")
	}

	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	// Maps per sensor
	widgetsByLabel := make(map[string]*widgets.Plot)
	histories := make(map[string]*SensorHistory)

	grid := ui.NewGrid()
	termWidth, termHeight := ui.TerminalDimensions()
	grid.SetRect(0, 0, termWidth, termHeight)
	ui.Render(grid)

	ticker := time.NewTicker(2 * time.Second)
	uiEvents := ui.PollEvents()

	for {
		select {
		case <-ticker.C:
			latest, err := fetchMetricsByFriendlyName(url, query)
			if err != nil {
				log.Println("Error fetching metrics:", err)
				continue
			}

			for label, value := range latest {
				// Initialize history if missing
				if _, exists := histories[label]; !exists {
					histories[label] = &SensorHistory{Values: []float64{}}
				}
				hist := histories[label]
				hist.Values = append(hist.Values, value)
				if len(hist.Values) > maxPoints {
					hist.Values = hist.Values[len(hist.Values)-maxPoints:]
				}

				// Initialize widget if missing
				w, exists := widgetsByLabel[label]
				if !exists {
					w = widgets.NewPlot()
					w.Title = label
					w.Marker = widgets.MarkerBraille
					w.LineColors = []ui.Color{ui.ColorCyan}
					w.AxesColor = ui.ColorWhite
					widgetsByLabel[label] = w
				}

				// Ensure at least 2 points for Plot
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
			for _, w := range widgetsByLabel {
				cols = append(cols, ui.NewCol(1.0/2, w))
				i++
				if i%2 == 0 {
					rows = append(rows, ui.NewRow(1.0/float64((len(widgetsByLabel)+1)/2), cols...))
					cols = []interface{}{}
				}
			}
			if len(cols) > 0 {
				rows = append(rows, ui.NewRow(1.0/float64((len(widgetsByLabel)+1)/2), cols...))
			}
			grid.Set(rows...)
			ui.Render(grid)

		case e := <-uiEvents:
			switch e.Type {
			case ui.KeyboardEvent:
				if e.ID == "q" || e.ID == "<C-c>" {
					return
				}
			case ui.ResizeEvent:
				payload := e.Payload.(ui.Resize)
				termWidth, termHeight := payload.Width, payload.Height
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
		Use:   "promdash",
		Short: "Terminal dashboard for Prometheus metrics",
		Run: func(cmd *cobra.Command, args []string) {
			url := viper.GetString("prom_url")
			query := viper.GetString("prom_query")
			runDashboard(url, query)
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.promdash.yaml)")
	rootCmd.PersistentFlags().String("prom-url", "", "Prometheus URL")
	rootCmd.PersistentFlags().String("prom-query", "", "Prometheus query")

	viper.BindPFlag("prom_url", rootCmd.PersistentFlags().Lookup("prom-url"))
	viper.BindPFlag("prom_query", rootCmd.PersistentFlags().Lookup("prom-query"))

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
