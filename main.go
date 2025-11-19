package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
	promapi "github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

var (
	URL              string = os.Getenv("PROM_URL")
	QUERY            string = os.Getenv("PROM_QUERY")
	toggle_histogram        = false
)

func fetchMetricTimed() ([]float64, []string, error) {
	client, err := promapi.NewClient(promapi.Config{Address: URL})
	if err != nil {
		return nil, nil, err
	}
	v1api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, warnings, err := v1api.Query(ctx, QUERY, time.Now())
	if err != nil {
		return nil, nil, err
	}
	if len(warnings) > 0 {
		fmt.Println("Warnings:", warnings)
	}
	vec, ok := result.(model.Vector)
	if !ok {
		return nil, nil, fmt.Errorf("unexpected result type: %T", result)
	}
	values := make([]float64, len(vec))
	times := make([]string, len(vec))
	for i, sample := range vec {
		values[i] = float64(sample.Value)
		times[i] = time.Unix(int64(sample.Timestamp)/1000, 0).Format("15:04:05")
	}
	return values, times, nil
}

func fetchMetric() ([]float64, error) {
	client, err := promapi.NewClient(promapi.Config{Address: URL})
	if err != nil {
		return nil, err
	}
	v1api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, warnings, err := v1api.Query(ctx, QUERY, time.Now())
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

	data := make([]float64, len(vec))
	for i, sample := range vec {
		data[i] = float64(sample.Value)
	}
	return data, nil
}
func fetchMetricsByFriendlyName() (map[string][]float64, error) {
	client, err := promapi.NewClient(promapi.Config{Address: URL})
	if err != nil {
		return nil, err
	}
	v1api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, warnings, err := v1api.Query(ctx, QUERY, time.Now())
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

	grouped := make(map[string][]float64)
	for _, sample := range vec {
		name := string(sample.Metric["friendly_name"])
		grouped[name] = append(grouped[name], float64(sample.Value))
	}

	return grouped, nil
}

// func main() {
// 	if err := ui.Init(); err != nil {
// 		log.Fatalf("failed to initialize termui: %v", err)
// 	}
// 	defer ui.Close()

// 	widgetsByLabel := make(map[string]*widgets.Plot)

// 	for label, data := range grouped {
// 		p := widgets.NewPlot()
// 		p.Title = label
// 		p.Data = [][]float64{data}
// 		p.Marker = widgets.MarkerBraille
// 		p.LineColors[0] = ui.ColorCyan
// 		p.SetRect(0, 0, 40, 10) // you can calculate layout dynamically
// 		widgetsByLabel[label] = p

// 	// Line chart widget
// 	line := widgets.NewPlot()
// 	line.Title = QUERY + " over Time"
// 	line.Data = [][]float64{{0, 0}} // must be non-empty
// 	line.Marker = widgets.MarkerBraille
// 	line.LineColors[0] = ui.ColorCyan
// 	line.SetRect(0, 0, 80, 20)
// 	//line.SetRect(0, 21, 80, 40)
// 	line.AxesColor = ui.ColorWhite
// 	// DO NOT set PlotType or DataLabels — they do not exist in v3

// 	// Histogram widget
// 	hist := widgets.NewBarChart()
// 	if toggle_histogram {
// 		hist.Title = QUERY + " Histogram"
// 		hist.Labels = []string{"0-10", "10-20", "20-30", "30-40", "40-50", "50-60", "60-70", "70-80", "80-90", "90-100"}
// 		hist.BarWidth = 6
// 		hist.BarGap = 1
// 		hist.NumStyles = []ui.Style{ui.NewStyle(ui.ColorYellow)}
// 		line.SetRect(0, 21, 80, 40)
// 		//hist.SetRect(0, 0, 80, 20)
// 	}

// 	if toggle_histogram {
// 		ui.Render(hist, line)
// 	} else {
// 		ui.Render(line)
// 	}

// 	ticker := time.NewTicker(2 * time.Second)
// 	uiEvents := ui.PollEvents()

// 	for {
// 		select {
// 		case <-ticker.C:
// 			data, err := fetchMetric()
// 			if err != nil {
// 				log.Println("Error fetching metric:", err)
// 				continue
// 			}

// 			// Histogram bins
// 			if toggle_histogram {
// 				bins := make([]float64, 10)
// 				for _, v := range data {
// 					idx := int(v / 10)
// 					if idx > 9 {
// 						idx = 9
// 					}
// 					bins[idx]++
// 				}
// 				hist.Data = bins
// 			}
// 			// Update line chart — keep at least 1 point
// 			if len(data) == 0 {
// 				data = []float64{0}
// 			}
// 			line.Data[0] = data

// 			if toggle_histogram {
// 				ui.Render(hist, line)
// 			} else {
// 				ui.Render(line) //hist
// 			}

// 		case e := <-uiEvents:
// 			if e.Type == ui.KeyboardEvent {
// 				switch e.ID {
// 				case "q", "<C-c>":
// 					return
// 				case "h", "<h>":
// 					toggle_histogram = !toggle_histogram
// 				}
// 			}
// 		}
// 	}
// }

func main() {
	if URL == "" || QUERY == "" {
		log.Fatal("Set PROM_URL and PROM_QUERY environment variables")
	}

	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	// Map to store one plot per sensor
	widgetsByLabel := make(map[string]*widgets.Plot)

	grid := ui.NewGrid()
	termWidth, termHeight := ui.TerminalDimensions()
	grid.SetRect(0, 0, termWidth, termHeight)

	ui.Render(grid)

	ticker := time.NewTicker(2 * time.Second)
	uiEvents := ui.PollEvents()

	for {
		select {
		case <-ticker.C:
			grouped, err := fetchMetricsByFriendlyName()
			if err != nil {
				log.Println("Error fetching metrics:", err)
				continue
			}

			// Create widgets for new sensors if needed
			for label, data := range grouped {
				if len(data) < 2 {
					data = append(data, data...) // ensure at least 2 points
				}
				w, exists := widgetsByLabel[label]
				if !exists {
					w = widgets.NewPlot()
					w.Title = label
					w.Marker = widgets.MarkerBraille
					w.LineColors = []ui.Color{ui.ColorCyan}
					w.SetRect(0, 0, 40, 10) // size will be overridden by grid
					w.AxesColor = ui.ColorWhite
					widgetsByLabel[label] = w
				}
				w.Data = [][]float64{data}
			}

			// Build grid layout dynamically
			rows := []interface{}{}
			cols := []interface{}{}
			i := 0
			for _, w := range widgetsByLabel {
				cols = append(cols, ui.NewCol(1.0/2, w)) // 2 columns
				i++
				if i%2 == 0 {
					rows = append(rows, ui.NewRow(1.0/float64(len(widgetsByLabel)/2+len(widgetsByLabel)%2), cols...))
					cols = []interface{}{}
				}
			}
			if len(cols) > 0 {
				rows = append(rows, ui.NewRow(1.0/float64(len(widgetsByLabel)/2+len(widgetsByLabel)%2), cols...))
			}
			grid.Set(rows...)

			ui.Render(grid)

		case e := <-uiEvents:
			if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
				return
			}
		}
	}
}
