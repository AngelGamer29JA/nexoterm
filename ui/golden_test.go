package ui

import (
	"testing"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/internal/golden"
)

var states = []ControlState{{}, {Hovered: true}, {Focused: true}, {Pressed: true}, {Disabled: true}}

// Each sheet has one row per variant. Its columns are the states above.
func TestComponentsLookTheSame(t *testing.T) {
	sheets := []struct {
		name string
		w, h int
		draw func(*gg.Context, Style)
	}{
		{"botones", 700, 250, func(g *gg.Context, s Style) {
			for row, v := range []Variant{Default, Secondary, Outline, Ghost, Destructive} {
				for col, state := range states {
					s.DrawButton(g, Bounds(10+float64(col)*138, 10+float64(row)*48, 128, 34),
						Button{Text: "Guardar", Icon: "plus", Variant: v, State: state})
				}
			}
		}},
		{"campos", 900, 110, func(g *gg.Context, s Style) {
			for col, state := range states {
				for row, value := range []string{"", "servidor"} {
					r := Bounds(10+float64(col)*178, 10+float64(row)*48, 168, 34)
					s.Field(g, r, state, row == 1)
					input := NewTextInput(value)
					s.DrawInput(g, &input, r.Inset(6), "Escribe aquí", state.Focused)
				}
			}
		}},
		{"selectores", 900, 130, func(g *gg.Context, s Style) {
			for col, state := range states {
				x := 10 + float64(col)*178
				s.Checkbox(g, x, 10, "Casilla", state)
				s.Radio(g, x, 50, "Opción", state)
				s.Switch(g, x, 90, "Interruptor", state)
			}
		}},
		{"pestanas", 900, 54, func(g *gg.Context, s Style) {
			for col, state := range states {
				s.Tab(g, Bounds(10+float64(col)*178, 10, 168, 34), "Terminal local", state, col%2 == 0)
			}
		}},
		{"varios", 560, 80, func(g *gg.Context, s Style) {
			s.Kbd(g, "Ctrl+Mayús+P", 10, 10)
			s.Badge(g, "Disponible", 130, 10, true)
			s.Badge(g, "Cerrado", 230, 10, false)
			s.Panel(g, Bounds(330, 10, 90, 58), 8)
			for i, value := range []float64{0, 0.4, 1} {
				s.Progress(g, Bounds(10+float64(i)*100, 50, 90, 8), value)
			}
			s.Separator(g, 440, 10, 440, 68)
		}},
		{"menu", 420, 260, func(g *gg.Context, s Style) {
			m := NewMenu("Acciones", 20, 10, []MenuItem{
				{Icon: "copy", Title: "Copiar", Shortcut: "Ctrl+C", Action: func() {}},
				{Icon: "paste", Title: "Sin acción"}, {},
				{Icon: "close", Title: "Eliminar", Destructive: true, Action: func() {}},
			})
			s.DrawMenu(g, Bounds(0, 0, 420, 260), m, 0, 0)
		}},
		{"dialogo", 420, 220, func(g *gg.Context, s Style) { s.Dialog(g, Bounds(0, 0, 420, 220), 320, 140) }},
	}
	for theme, palette := range map[string]Theme{"oscuro": Dark(), "claro": Light()} {
		style, err := DefaultStyle(palette)
		if err != nil {
			t.Fatal(err)
		}
		for _, sheet := range sheets {
			t.Run(sheet.name+"-"+theme, func(t *testing.T) {
				g := gg.NewContext(sheet.w, sheet.h)
				Fill(g, Bounds(0, 0, float64(sheet.w), float64(sheet.h)), 0, palette.Background)
				sheet.draw(g, style)
				golden.Check(t, sheet.name+"-"+theme, g.Image())
			})
		}
	}
}
