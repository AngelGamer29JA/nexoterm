package app

import (
	"image/color"
	"math"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

func contrast(a, b color.Color) float64 {
	luminance := func(c color.Color) float64 {
		r, g, b, _ := c.RGBA()
		linear := func(v uint32) float64 {
			s := float64(v) / 0xffff
			if s <= .04045 {
				return s / 12.92
			}
			return math.Pow((s+.055)/1.055, 2.4)
		}
		return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func TestPaletteIsLegible(t *testing.T) {
	for name, theme := range map[string]*terminalTheme{"dark": &darkTerminal, "light": &lightTerminal} {
		for i := range 16 {
			for _, c := range []color.Color{ansi.BasicColor(i), ansi.IndexedColor(i)} {
				text, _ := theme.cellColors(uv.Style{Fg: c})
				if ratio := contrast(text, theme.background); ratio < 4.5 {
					t.Errorf("%s: color %d has contrast %.2f", name, i, ratio)
				}
			}
		}
		if ratio := contrast(theme.text, theme.selection); ratio < 4.5 {
			t.Errorf("%s: selected text has contrast %.2f", name, ratio)
		}
		if ratio := contrast(theme.cursor, theme.background); ratio < 3 {
			t.Errorf("%s: the cursor has contrast %.2f", name, ratio)
		}
	}
}

func TestOnlyTheFirstSixteenColorsFollowTheTheme(t *testing.T) {
	orange := color.RGBA{R: 255, G: 128, A: 255}
	for _, c := range []color.Color{orange, ansi.IndexedColor(200)} {
		if text, _ := darkTerminal.cellColors(uv.Style{Fg: c}); text != c {
			t.Errorf("%v was drawn as %v", c, text)
		}
	}
	// White on blue stays white in the light theme.
	text, bg := lightTerminal.cellColors(uv.Style{Fg: ansi.BrightWhite, Bg: ansi.Blue})
	if text != lightTerminal.palette[15] || bg != lightTerminal.palette[4] {
		t.Errorf("white on blue was drawn as %v on %v", text, bg)
	}
	text, bg = darkTerminal.cellColors(uv.Style{Attrs: uv.AttrReverse})
	if text != darkTerminal.background || bg != darkTerminal.text {
		t.Errorf("reversed text was drawn as %v on %v", text, bg)
	}
}
