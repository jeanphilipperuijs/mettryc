package mettryc

import (
	"fmt"
	"image"
	"math"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

const plotYAxisLabelWidth = 4

type timestampPlot struct {
	*widgets.Plot
	timestamps []time.Time
	location   *time.Location
	yMin       float64
	yMax       float64
}

type timeAxisTick struct {
	index int
	label string
}

func formatAxisValue(value float64) string {
	absValue := math.Abs(value)
	if absValue >= 100 {
		return formatAxisNumber(value, "%.0f")
	}
	if absValue >= 10 {
		return formatAxisNumber(value, "%.1f")
	}
	return formatAxisNumber(value, "%.2f")
}

func formatAxisNumber(value float64, format string) string {
	label := fmt.Sprintf(format, value)
	if len(label) > plotYAxisLabelWidth {
		label = label[:plotYAxisLabelWidth]
	}
	return label
}

func calculatePlotYAxis(data [][]float64) (float64, float64) {
	minVal := math.Inf(1)
	maxVal := math.Inf(-1)
	for _, line := range data {
		for _, value := range line {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				continue
			}
			minVal = min(minVal, value)
			maxVal = max(maxVal, value)
		}
	}
	if math.IsInf(minVal, 1) || math.IsInf(maxVal, -1) {
		return 0, 1
	}
	if minVal > 0 {
		if minVal == maxVal {
			padding := math.Abs(minVal) * 0.05
			if padding == 0 {
				padding = 0.5
			}
			return minVal - padding, maxVal + padding
		}
		return minVal, maxVal
	}
	if maxVal <= 0 {
		return minVal, 0
	}
	return minVal, maxVal
}

func normalizePlotData(data [][]float64, yMin, yMax float64) [][]float64 {
	scale := yMax - yMin
	if scale == 0 {
		scale = 1
	}
	normalized := make([][]float64, len(data))
	for i, line := range data {
		normalized[i] = make([]float64, len(line))
		for j, value := range line {
			normalized[i][j] = (value - yMin) / scale
		}
	}
	return normalized
}

func (plot *timestampPlot) setPlotData(data [][]float64) {
	plot.yMin, plot.yMax = calculatePlotYAxis(data)
	plot.Data = normalizePlotData(data, plot.yMin, plot.yMax)
	plot.MaxVal = 1
}

func (plot *timestampPlot) Draw(buf *ui.Buffer) {
	plot.Plot.Draw(buf)
	if !plot.ShowAxes || len(plot.timestamps) == 0 {
		return
	}

	const labelWidth = len("15:04")
	inner := plot.Inner
	graphStart := inner.Min.X + plotYAxisLabelWidth + 1
	axisY := inner.Max.Y - 1
	graphWidth := inner.Max.X - graphStart

	const yAxisLabelGap = 1
	yAxisHeight := inner.Dy() - 2
	verticalScale := (plot.yMax - plot.yMin) / float64(yAxisHeight)
	for i := 0; i*(yAxisLabelGap+1) < inner.Dy()-1; i++ {
		y := inner.Max.Y - (i * (yAxisLabelGap + 1)) - 2
		value := plot.yMin + float64(i)*verticalScale*float64(yAxisLabelGap+1)
		for x := inner.Min.X; x < inner.Min.X+plotYAxisLabelWidth; x++ {
			buf.SetCell(ui.NewCell(' ', ui.NewStyle(ui.ColorWhite)), image.Pt(x, y))
		}
		buf.SetString(formatAxisValue(value), ui.NewStyle(ui.ColorWhite), image.Pt(inner.Min.X, y))
	}
	for x := inner.Min.X + plotYAxisLabelWidth; x < inner.Max.X; x++ {
		buf.SetCell(ui.NewCell(' ', ui.NewStyle(ui.ColorWhite)), image.Pt(x, axisY))
	}

	for _, tick := range timeAxisTicks(plot.timestamps, graphWidth, plot.location) {
		labelStart := graphStart + tick.index - labelWidth/2
		labelStart = max(graphStart, min(labelStart, inner.Max.X-labelWidth))
		if labelStart+labelWidth <= inner.Max.X {
			buf.SetString(tick.label, ui.NewStyle(ui.ColorWhite), image.Pt(labelStart, axisY))
		}
	}
}

func timeAxisTicks(timestamps []time.Time, width int, locations ...*time.Location) []timeAxisTick {
	pointCount := min(len(timestamps), width)
	if pointCount <= 0 {
		return nil
	}
	location := time.Local
	if len(locations) > 0 && locations[0] != nil {
		location = locations[0]
	}

	const labelWidth = len("15:04")
	maxTicks := 1 + (pointCount-1)/(labelWidth+3)
	tickCount := min(6, maxTicks)
	ticks := make([]timeAxisTick, tickCount)
	if tickCount == 1 {
		index := (pointCount - 1) / 2
		return []timeAxisTick{{index: index, label: timestamps[index].In(location).Format("15:04")}}
	}
	for i := range ticks {
		index := i * (pointCount - 1) / (tickCount - 1)
		ticks[i] = timeAxisTick{
			index: index,
			label: timestamps[index].In(location).Format("15:04"),
		}
	}
	return ticks
}
