package mettryc

import (
	"os"
	"path/filepath"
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
			if got.seriesPerPage > MaxSeriesPerPage {
				t.Fatalf("series per page = %d, exceeds max %d", got.seriesPerPage, MaxSeriesPerPage)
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
	got, err := ParseColors(" cyan, 208,red ")
	if err != nil {
		t.Fatal(err)
	}
	want := []ui.Color{ui.ColorCyan, ui.Color(208), ui.ColorRed}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseColors() = %v, want %v", got, want)
	}
}

func TestDefaultColorsSupport32Series(t *testing.T) {
	colors, err := ParseColors(DefaultColors)
	if err != nil {
		t.Fatal(err)
	}
	if len(colors) != MaxSeriesPerPage {
		t.Fatalf("default color count = %d, want %d", len(colors), MaxSeriesPerPage)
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
		if _, err := ParseColors(value); err == nil {
			t.Errorf("ParseColors(%q) succeeded, want error", value)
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
	options := Options{
		Pagination: 1,
		Merge:      true,
		Colors:     []ui.Color{ui.ColorCyan},
		Refresh:    time.Second,
	}
	tests := []struct {
		name    string
		options Options
	}{
		{name: "pagination too small", options: Options{Pagination: 0, Colors: options.Colors, Refresh: options.Refresh}},
		{name: "pagination too large", options: Options{Pagination: MaxSeriesPerPage + 1, Colors: options.Colors, Refresh: options.Refresh}},
		{name: "no colors", options: Options{Pagination: 1, Refresh: options.Refresh}},
		{name: "invalid refresh", options: Options{Pagination: 1, Colors: options.Colors}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run("http://localhost", "up", "job", 1, tt.options)
			if err == nil {
				t.Fatal("Run() succeeded, want validation error")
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

func TestSampleMetricSeriesKeepsTimestampsAligned(t *testing.T) {
	start := time.Date(2026, time.November, 5, 12, 0, 0, 0, time.UTC)
	series := metricSeries{
		title:      "temperature",
		values:     []float64{1, 2, 3, 4, 5},
		timestamps: []time.Time{start, start.Add(time.Minute), start.Add(2 * time.Minute), start.Add(3 * time.Minute), start.Add(4 * time.Minute)},
	}

	got := sampleMetricSeries(series, 3)
	if !reflect.DeepEqual(got.values, []float64{1, 3, 5}) {
		t.Fatalf("sampled values = %v, want [1 3 5]", got.values)
	}
	wantTimes := []time.Time{start, start.Add(2 * time.Minute), start.Add(4 * time.Minute)}
	if !reflect.DeepEqual(got.timestamps, wantTimes) {
		t.Fatalf("sampled timestamps = %v, want %v", got.timestamps, wantTimes)
	}
}

func TestTimeAxisTicksStaySparseAndUseShortTimes(t *testing.T) {
	start := time.Date(2026, time.November, 5, 12, 0, 0, 0, time.Local)
	timestamps := make([]time.Time, 10)
	for i := range timestamps {
		timestamps[i] = start.Add(time.Duration(i) * time.Minute)
	}

	got := timeAxisTicks(timestamps, 40)
	want := []timeAxisTick{
		{index: 0, label: "12:00"},
		{index: 9, label: "12:09"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("timeAxisTicks() = %v, want %v", got, want)
	}
}

func TestCalculatePlotYAxisZoomsPositiveData(t *testing.T) {
	yMin, yMax := calculatePlotYAxis([][]float64{{20, 21, 22}})
	if yMin != 20 || yMax != 22 {
		t.Fatalf("calculatePlotYAxis() = (%v, %v), want (20, 22)", yMin, yMax)
	}

	got := normalizePlotData([][]float64{{20, 21, 22}}, yMin, yMax)
	want := [][]float64{{0, 0.5, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizePlotData() = %v, want %v", got, want)
	}
}

func TestCalculatePlotYAxisDoesNotZoomMixedData(t *testing.T) {
	yMin, yMax := calculatePlotYAxis([][]float64{{-2, 0, 8}})
	if yMin != -2 || yMax != 8 {
		t.Fatalf("calculatePlotYAxis() = (%v, %v), want (-2, 8)", yMin, yMax)
	}
}

func TestCalculatePlotYAxisKeepsNegativeRange(t *testing.T) {
	yMin, yMax := calculatePlotYAxis([][]float64{{-8, -2}})
	if yMin != -8 || yMax != 0 {
		t.Fatalf("calculatePlotYAxis() = (%v, %v), want (-8, 0)", yMin, yMax)
	}
}

func TestZoomMetricSeriesKeepsLatestHalf(t *testing.T) {
	start := time.Date(2026, time.November, 5, 12, 0, 0, 0, time.UTC)
	series := metricSeries{
		title:      "power",
		values:     []float64{1, 2, 3, 4},
		timestamps: []time.Time{start, start.Add(time.Minute), start.Add(2 * time.Minute), start.Add(3 * time.Minute)},
	}
	got := zoomMetricSeries(series, 2)
	if !reflect.DeepEqual(got.values, []float64{3, 4}) {
		t.Fatalf("zoomed values = %v, want [3 4]", got.values)
	}
	if !reflect.DeepEqual(got.timestamps, series.timestamps[2:]) {
		t.Fatalf("zoomed timestamps = %v, want latest timestamps", got.timestamps)
	}
}

func TestQueryHistoryMovesNewestLastAndDeduplicates(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".mettryc_history")
	if err := AppendQueryHistory(path, "up"); err != nil {
		t.Fatal(err)
	}
	if err := AppendQueryHistory(path, "down"); err != nil {
		t.Fatal(err)
	}
	if err := AppendQueryHistory(path, "up"); err != nil {
		t.Fatal(err)
	}
	got, err := LoadQueryHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"down", "up"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("history = %v, want %v", got, want)
	}
	if info, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if info.Mode().Perm() != 0600 {
		t.Fatalf("history permissions = %o, want 600", info.Mode().Perm())
	}
}

func TestTimeAxisTicksHandleNarrowCharts(t *testing.T) {
	start := time.Date(2026, time.November, 5, 12, 0, 0, 0, time.Local)
	timestamps := make([]time.Time, 5)
	for i := range timestamps {
		timestamps[i] = start.Add(time.Duration(i) * time.Minute)
	}

	got := timeAxisTicks(timestamps, 5)
	want := []timeAxisTick{{index: 2, label: "12:02"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("timeAxisTicks() = %v, want %v", got, want)
	}
}

func TestTimeAxisTicksUseSelectedTimezone(t *testing.T) {
	location, err := time.LoadLocation("Europe/Brussels")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.November, 5, 12, 0, 0, 0, time.UTC)
	timestamps := []time.Time{start, start.Add(time.Minute)}

	got := timeAxisTicks(timestamps, 40, location)
	want := []timeAxisTick{{index: 0, label: "13:00"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("timeAxisTicks() = %v, want %v", got, want)
	}
}
