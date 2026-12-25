package app

import (
	"image/color"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/ui"
)

// terminalTheme colors what terminals show.
type terminalTheme struct {
	background, text, cursor, selection color.Color
	palette                             [16]color.Color
	// matching are the palette colors close to the background, and what replaces
	// them when they color text on it.
	matching map[int]color.Color
}

var darkTerminal = terminalTheme{
	background: ui.RGB(0x0c0c0e), text: ui.RGB(0xf4f4f5), cursor: ui.RGB(0x92f0d2), selection: ui.RGB(0x2c4b41),
	palette: palette(
		0x27272a, 0xef4444, 0x22c55e, 0xeab308, 0x3b82f6, 0xd946ef, 0x06b6d4, 0xd4d4d8,
		0x8b8b95, 0xf87171, 0x4ade80, 0xfacc15, 0x60a5fa, 0xe879f9, 0x22d3ee, 0xffffff),
	matching: map[int]color.Color{0: ui.RGB(0x8b8b95)},
}

var lightTerminal = terminalTheme{
	background: ui.RGB(0xffffff), text: ui.RGB(0x18181b), cursor: ui.RGB(0x0f766e), selection: ui.RGB(0xb8ecdc),
	palette: palette(
		0x18181b, 0xdc2626, 0x15803d, 0xa16207, 0x2563eb, 0xa21caf, 0x0e7490, 0xe4e4e7,
		0x71717a, 0xe11d48, 0x047857, 0xb45309, 0x4f46e5, 0xc026d3, 0x0369a1, 0xffffff),
	matching: map[int]color.Color{7: ui.RGB(0x71717a), 15: ui.RGB(0x18181b)},
}

func palette(values ...uint32) (colors [16]color.Color) {
	for i, value := range values {
		colors[i] = ui.RGB(value)
	}
	return colors
}

// cellColors returns the colors to draw a cell with. background is nil when
// it is the terminal's own.
func (t *terminalTheme) cellColors(style uv.Style) (text, background color.Color) {
	fg, bg := style.Fg, style.Bg
	if style.Attrs&uv.AttrReverse != 0 {
		fg, bg = bg, fg
		if fg == nil {
			fg = t.background
		}
		if bg == nil {
			bg = t.text
		}
	}
	if fg == nil {
		return t.text, t.resolve(bg)
	}
	if index, ok := paletteIndex(fg); ok && bg == nil && t.matching[index] != nil {
		return t.matching[index], nil
	}
	return t.resolve(fg), t.resolve(bg)
}

func (t *terminalTheme) resolve(c color.Color) color.Color {
	if index, ok := paletteIndex(c); ok {
		return t.palette[index]
	}
	return c
}

func paletteIndex(c color.Color) (int, bool) {
	switch c := c.(type) {
	case ansi.BasicColor:
		return int(c), c < 16
	case ansi.IndexedColor:
		return int(c), c < 16
	}
	return 0, false
}

func (d *desktop) setTheme(light bool) {
	d.applyTheme(light)
	if err := config.SaveLightTheme(light); err != nil {
		d.status = "No se pudo guardar el tema: " + err.Error()
	}
}

func (d *desktop) applyTheme(light bool) {
	d.light = light
	d.style.Theme = ui.Dark()
	if light {
		d.style.Theme = ui.Light()
	}
}
