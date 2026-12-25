package ui

import (
	"github.com/gogpu/gg"
	"image/color"
)

// Checkbox draws a binary option using the supplied control state.
func (s Style) Checkbox(g *gg.Context, x, y float64, label string, state ControlState) Rect {
	r := Rect{x, y, 18, 18}
	fg := s.Foreground
	s.Field(g, r, state, false)
	if state.Pressed {
		Fill(g, r.Inset(1), 4, s.Primary)
		Icon(g, "check", x+1, y+1, s.PrimaryForeground)
	}
	if state.Disabled {
		fg = s.MutedForeground
	}
	return s.choiceLabel(g, r, label, fg)
}

// Radio draws an option in a group; the host stores which item is selected.
func (s Style) Radio(g *gg.Context, x, y float64, label string, state ControlState) Rect {
	r := Rect{x, y, 18, 18}
	fg := s.Foreground
	border := s.Border
	if state.Focused {
		border = s.Ring
	}
	Fill(g, r, 9, border)
	Fill(g, r.Inset(1), 8, s.Background)
	if state.Disabled {
		fg = s.MutedForeground
	}
	if state.Pressed {
		Fill(g, r.Inset(5), 4, fg)
	}
	return s.choiceLabel(g, r, label, fg)
}

// Switch draws an on/off setting. The returned bounds include the label.
func (s Style) Switch(g *gg.Context, x, y float64, label string, state ControlState) Rect {
	r := Rect{x, y, 32, 18}
	fg, bg, knob := s.Foreground, s.Border, s.Foreground
	knobX := x + 2
	if state.Pressed {
		bg, knob = s.Primary, s.PrimaryForeground
		knobX = x + 16
	}
	if state.Disabled {
		fg, knob = s.MutedForeground, s.MutedForeground
	}
	if state.Focused {
		Fill(g, r.Inset(-2), 11, s.Ring)
	}
	Fill(g, r, 9, bg)
	Fill(g, Rect{knobX, y + 2, 14, 14}, 7, knob)
	return s.choiceLabel(g, r, label, fg)
}

func (s Style) choiceLabel(g *gg.Context, r Rect, label string, col color.Color) Rect {
	g.SetFont(s.Body)
	w, _ := g.MeasureString(label)
	Label(g, s.Body, label, r.X+r.W+9, r.Y+14, col)
	r.W += w + 9
	return r
}

// Progress draws a determinate progress indicator with a value from 0 to 1.
func (s Style) Progress(g *gg.Context, r Rect, value float64) {
	Fill(g, r, r.H/2, s.Border)
	r.W *= max(0, min(1, value))
	if r.W > 0 {
		Fill(g, r, min(r.H/2, r.W/2), s.Primary)
	}
}

// Separator draws a themed hairline between sections.
func (s Style) Separator(g *gg.Context, x1, y1, x2, y2 float64) {
	Line(g, x1, y1, x2, y2, s.Border)
}
