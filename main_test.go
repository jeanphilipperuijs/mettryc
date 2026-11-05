package main

import (
	"reflect"
	"testing"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func TestSetGridRowsReplacesPreviousPage(t *testing.T) {
	grid := ui.NewGrid()
	firstPage := widgets.NewParagraph()
	secondPage := widgets.NewParagraph()
	currentPage := widgets.NewParagraph()

	setGridRows(grid, []interface{}{
		ui.NewRow(0.5, firstPage),
		ui.NewRow(0.5, secondPage),
	})
	if len(grid.Items) != 2 {
		t.Fatalf("first page has %d grid items, want 2", len(grid.Items))
	}

	setGridRows(grid, []interface{}{ui.NewRow(1, currentPage)})
	if len(grid.Items) != 1 {
		t.Fatalf("after page change grid has %d items, want only current page's 1 item", len(grid.Items))
	}
	if grid.Items[0].Entry != currentPage {
		t.Fatal("grid still contains a widget from the previous page")
	}
}

func TestCalculateDashboardLayout(t *testing.T) {
	tests := []struct {
		name        string
		width       int
		height      int
		pagination  int
		merge       bool
		wantColumns int
		wantPerPage int
		wantRows    int
	}{
		{name: "mobile merged", width: 50, height: 16, pagination: 8, merge: true, wantColumns: 1, wantPerPage: 6, wantRows: 6},
		{name: "wide merged", width: 80, height: 24, pagination: 8, merge: true, wantColumns: 2, wantPerPage: 8, wantRows: 4},
		{name: "short merged", width: 80, height: 12, pagination: 8, merge: true, wantColumns: 2, wantPerPage: 4, wantRows: 2},
		{name: "user pagination limit", width: 300, height: 60, pagination: 2, merge: true, wantColumns: 2, wantPerPage: 2, wantRows: 1},
		{name: "32 series merged", width: 120, height: 80, pagination: 32, merge: true, wantColumns: 2, wantPerPage: 32, wantRows: 16},
		{name: "unmerged grid", width: 100, height: 30, pagination: 8, merge: false, wantColumns: 2, wantPerPage: 6, wantRows: 3},
		{name: "unmerged columns respect pagination", width: 1000, height: 40, pagination: 3, merge: false, wantColumns: 3, wantPerPage: 3, wantRows: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateDashboardLayout(tt.width, tt.height, tt.pagination, tt.merge)
			if got.columns != tt.wantColumns || got.seriesPerPage != tt.wantPerPage ||
				(tt.merge && got.legendRows != tt.wantRows) || (!tt.merge && got.rows != tt.wantRows) {
				t.Fatalf("calculateDashboardLayout(%d, %d, %d, %t) = %+v, want columns=%d series/page=%d rows=%d",
					tt.width, tt.height, tt.pagination, tt.merge,
					got, tt.wantColumns, tt.wantPerPage, tt.wantRows)
			}
			if got.seriesPerPage > maxSeriesPerPage {
				t.Fatalf("series per page = %d, exceeds max %d", got.seriesPerPage, maxSeriesPerPage)
			}
		})
	}
}

func TestCalculateDashboardLayoutAdaptsToTerminalResize(t *testing.T) {
	small := calculateDashboardLayout(50, 16, 8, true)
	zoomedOut := calculateDashboardLayout(100, 30, 8, true)

	if small.seriesPerPage >= zoomedOut.seriesPerPage {
		t.Fatalf("page capacity did not increase with terminal size: small=%+v zoomedOut=%+v", small, zoomedOut)
	}
}

func TestColorForSeriesIsStableAcrossPages(t *testing.T) {
	colors := []ui.Color{ui.ColorCyan, ui.ColorYellow, ui.ColorGreen}
	firstPage := []ui.Color{
		colorForSeries(0, colors),
		colorForSeries(1, colors),
		colorForSeries(2, colors),
	}
	secondPage := []ui.Color{
		colorForSeries(3, colors),
		colorForSeries(4, colors),
		colorForSeries(5, colors),
	}
	wantFirst := []ui.Color{ui.ColorCyan, ui.ColorYellow, ui.ColorGreen}
	wantSecond := []ui.Color{ui.ColorCyan, ui.ColorYellow, ui.ColorGreen}
	if !reflect.DeepEqual(firstPage, wantFirst) || !reflect.DeepEqual(secondPage, wantSecond) {
		t.Fatalf("page colors = %v / %v, want %v / %v", firstPage, secondPage, wantFirst, wantSecond)
	}
}

func TestParseColors(t *testing.T) {
	got, err := parseColors(" cyan, 208,red ")
	if err != nil {
		t.Fatal(err)
	}
	want := []ui.Color{ui.ColorCyan, ui.Color(208), ui.ColorRed}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseColors() = %v, want %v", got, want)
	}
}

func TestDefaultColorsSupport32Series(t *testing.T) {
	colors, err := parseColors(defaultColors)
	if err != nil {
		t.Fatal(err)
	}
	if len(colors) != maxSeriesPerPage {
		t.Fatalf("default color count = %d, want %d", len(colors), maxSeriesPerPage)
	}
	seen := make(map[ui.Color]bool, len(colors))
	for _, color := range colors {
		if seen[color] {
			t.Errorf("default palette contains duplicate color %d", color)
		}
		seen[color] = true
	}
}

func TestParseColorsRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"", "cyan,,red", "orange", "256", "-1"} {
		if _, err := parseColors(value); err == nil {
			t.Errorf("parseColors(%q) succeeded, want error", value)
		}
	}
}

func TestTruncateLabel(t *testing.T) {
	got := truncateLabel("meteo_arthus Temperature", 12)
	if got != "meteo_art..." {
		t.Fatalf("truncateLabel() = %q, want %q", got, "meteo_art...")
	}
}

func TestRunDashboardValidatesOptions(t *testing.T) {
	options := dashboardOptions{
		pagination: 1,
		merge:      true,
		colors:     []ui.Color{ui.ColorCyan},
		refresh:    time.Second,
	}
	tests := []struct {
		name    string
		options dashboardOptions
	}{
		{name: "pagination too small", options: dashboardOptions{pagination: 0, colors: options.colors, refresh: options.refresh}},
		{name: "pagination too large", options: dashboardOptions{pagination: maxSeriesPerPage + 1, colors: options.colors, refresh: options.refresh}},
		{name: "no colors", options: dashboardOptions{pagination: 1, refresh: options.refresh}},
		{name: "invalid refresh", options: dashboardOptions{pagination: 1, colors: options.colors}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runDashboard("http://localhost", "up", "job", 1, tt.options)
			if err == nil {
				t.Fatal("runDashboard() succeeded, want validation error")
			}
		})
	}
}

func TestSampleValuesPreservesFullRange(t *testing.T) {
	values := []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	got := sampleValues(values, 4)
	want := []float64{0, 3, 6, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sampleValues() = %v, want %v", got, want)
	}
}

func TestSampleValuesLeavesShortSeriesUnchanged(t *testing.T) {
	values := []float64{1, 2}

	got := sampleValues(values, 4)
	if !reflect.DeepEqual(got, values) {
		t.Fatalf("sampleValues() = %v, want %v", got, values)
	}
}

func TestSampleValuesKeepsAtLeastTwoEndpoints(t *testing.T) {
	values := []float64{1, 2, 3, 4}

	got := sampleValues(values, 1)
	want := []float64{1, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sampleValues() = %v, want %v", got, want)
	}
}
