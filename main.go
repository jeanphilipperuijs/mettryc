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
	URL   string = os.Getenv("PROM_URL")
	QUERY string = os.Getenv("PROM_QUERY")
)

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

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	hist := widgets.NewBarChart()
	hist.Title = "power_metric Histogram"
	hist.Labels = []string{"0-10", "10-20", "20-30", "30-40", "40-50", "50-60", "60-70", "70-80", "80-90", "90-100"}
	hist.BarWidth = 6
	hist.BarGap = 1
	hist.BorderStyle.Fg = ui.ColorWhite
	hist.NumStyles = []ui.Style{ui.NewStyle(ui.ColorYellow)}

	// IMPORTANT: Set widget size
	hist.SetRect(0, 0, 80, 20)

	ui.Render(hist)

	ticker := time.NewTicker(2 * time.Second)
	uiEvents := ui.PollEvents() // handle keyboard events

	for {
		select {
		case <-ticker.C:
			data, err := fetchMetric()
			if err != nil {
				log.Println("Error fetching metric:", err)
				continue
			}

			// Convert raw data to histogram counts
			bins := make([]float64, 10)
			for _, v := range data {
				idx := int(v / 10)
				if idx > 9 {
					idx = 9
				}
				bins[idx]++
			}

			hist.Data = bins
			ui.Render(hist)

		case e := <-uiEvents:
			if e.Type == ui.KeyboardEvent {
				switch e.ID {
				case "q", "<C-c>":
					return // quit on q or Ctrl+C
				}
			}
		}
	}
}
