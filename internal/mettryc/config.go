package mettryc

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	ui "github.com/gizak/termui/v3"
)

const (
	DefaultRefreshInterval = 10 * time.Second
	MaxSeriesPerPage       = 32
	DefaultColors          = "cyan,yellow,green,magenta,red,blue,208,201," +
		"46,51,45,50,82,118,154,190," +
		"226,220,214,202,196,160,124,129," +
		"165,177,213,207,198,197,203,111"
)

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

func ParseColors(value string) ([]ui.Color, error) {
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
