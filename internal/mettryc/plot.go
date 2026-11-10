package mettryc

import (
	"image"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

const plotYAxisLabelWidth = 4

type timestampPlot struct {
	*widgets.Plot
	timestamps []time.Time
}

type timeAxisTick struct {
	index int
	label string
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
	for x := inner.Min.X + plotYAxisLabelWidth; x < inner.Max.X; x++ {
		buf.SetCell(ui.NewCell(' ', ui.NewStyle(ui.ColorWhite)), image.Pt(x, axisY))
	}

	for _, tick := range timeAxisTicks(plot.timestamps, graphWidth) {
		labelStart := graphStart + tick.index - labelWidth/2
		labelStart = max(graphStart, min(labelStart, inner.Max.X-labelWidth))
		if labelStart+labelWidth <= inner.Max.X {
			buf.SetString(tick.label, ui.NewStyle(ui.ColorWhite), image.Pt(labelStart, axisY))
		}
	}
}

func timeAxisTicks(timestamps []time.Time, width int) []timeAxisTick {
	pointCount := min(len(timestamps), width)
	if pointCount <= 0 {
		return nil
	}

	const labelWidth = len("15:04")
	maxTicks := 1 + (pointCount-1)/(labelWidth+3)
	tickCount := min(6, maxTicks)
	ticks := make([]timeAxisTick, tickCount)
	if tickCount == 1 {
		index := (pointCount - 1) / 2
		return []timeAxisTick{{index: index, label: timestamps[index].Local().Format("15:04")}}
	}
	for i := range ticks {
		index := i * (pointCount - 1) / (tickCount - 1)
		ticks[i] = timeAxisTick{
			index: index,
			label: timestamps[index].Local().Format("15:04"),
		}
	}
	return ticks
}
