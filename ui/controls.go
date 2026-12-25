package ui

import (
	"image/color"

	"github.com/gogpu/gg"
)

// Variant describes a control's visual emphasis.
type Variant uint8

const (
	Default Variant = iota
	Secondary
	Outline
	Ghost
	Destructive
)

// ControlState is supplied by the host's pointer, focus, and selection model.
type ControlState struct {
	Hovered, Focused, Pressed, Disabled bool
}

type Button struct {
	Text, Icon string
	Variant    Variant
	State      ControlState
}

// DrawButton renders a filled, outlined, or ghost button. The app remains
// responsible for calling its action only when the button is enabled.
func (s Style) DrawButton(g *gg.Context, r Rect, b Button) {
	fg, bg := s.Foreground, color.NRGBA{}
	hover := s.Hover
	switch b.Variant {
	case Default:
		fg, bg, hover = s.PrimaryForeground, s.Primary, s.PrimaryHover
	case Secondary:
		bg = s.Hover
		hover = s.Border
	case Outline:
		bg = s.Background
	case Destructive:
		fg = s.Destructive
	}
	if b.State.Pressed && b.Variant == Ghost {
		fg, bg = s.Ring, s.Accent
	}
	if b.State.Disabled {
		fg = s.MutedForeground
		if b.Variant == Default {
			bg = s.Border
		}
	} else if b.State.Hovered {
		bg = hover
	}
	if b.State.Focused && bg.A == 0 {
		bg = s.Card
	}
	if b.Variant == Outline || b.State.Focused {
		ring := s.Border
		if b.State.Focused {
			ring = s.Ring
		}
		Fill(g, r, s.Radius, ring)
		Fill(g, r.Inset(1), max(0, s.Radius-1), bg)
	} else if bg.A != 0 {
		Fill(g, r, s.Radius, bg)
	}
	textX, iconX := r.X+12, r.X+11
	width := r.W - 24
	if b.Icon != "" {
		textX, width = r.X+34, r.W-40
	}
	text := Fit(g, s.Strong, b.Text, width)
	if b.Variant != Ghost {
		// Ghost buttons read as list rows and stay aligned to the left.
		w, _ := g.MeasureString(text)
		shift := max(0, (r.X+(r.W-w)/2)-textX)
		if b.Icon != "" {
			shift = max(0, r.X+(r.W-w-23)/2-iconX)
		}
		textX, iconX = textX+shift, iconX+shift
	}
	if b.Icon != "" {
		if b.Text == "" {
			iconX = r.X + (r.W-16)/2
		}
		Icon(g, b.Icon, iconX, r.Y+(r.H-16)/2, fg)
	}
	if b.Text != "" {
		Label(g, s.Strong, text, textX, r.Y+r.H/2+5, fg)
	}
}

// Panel paints a bordered card and returns its inner bounds.
func (s Style) Panel(g *gg.Context, r Rect, radius float64) Rect {
	Fill(g, r, radius, s.Border)
	inner := r.Inset(1)
	Fill(g, inner, max(0, radius-1), s.Card)
	return inner
}

// Dialog draws an overlay and a centered panel. Width and height are clipped
// to the viewport; the caller places content using the returned bounds.
func (s Style) Dialog(g *gg.Context, viewport Rect, width, height float64) Rect {
	Fill(g, viewport, 0, s.Overlay)
	width, height = min(width, viewport.W), min(height, viewport.H)
	dialog := Rect{viewport.X + (viewport.W-width)/2, viewport.Y + (viewport.H-height)/2, width, height}
	s.Panel(g, dialog, s.Radius+6)
	return dialog
}

// Field draws an input frame with focus or validation styling.
func (s Style) Field(g *gg.Context, r Rect, state ControlState, invalid bool) {
	border := s.Border
	switch {
	case invalid:
		border = s.Destructive
	case state.Focused:
		border = s.Ring
	}
	back := s.Background
	if state.Disabled {
		back = s.Card
	}
	Fill(g, r, s.Radius, border)
	Fill(g, r.Inset(1), max(0, s.Radius-1), back)
}

// Tab draws a tab and returns its close-button bounds. For a non-closable tab
// pass false and ignore the empty returned box.
func (s Style) Tab(g *gg.Context, r Rect, title string, state ControlState, closable bool) Rect {
	back, dot := s.Card, s.MutedForeground
	if state.Pressed || state.Hovered {
		back = s.Hover
	}
	if state.Pressed {
		dot = s.Ring
	}
	Fill(g, r, s.Radius, back)
	Fill(g, Rect{r.X + 10, r.Y + (r.H-6)/2, 6, 6}, 3, dot)
	width := r.W - 33
	close := Rect{}
	if closable {
		close = Rect{r.X + r.W - 30, r.Y + (r.H-28)/2, 28, 28}
		width -= 24
	}
	Label(g, s.Body, Fit(g, s.Body, title, width), r.X+23, r.Y+r.H/2+5, s.Foreground)
	if state.Focused {
		Line(g, r.X+8, r.Y+r.H-2, r.X+r.W-8, r.Y+r.H-2, s.Ring)
	}
	return close
}

func (s Style) Kbd(g *gg.Context, text string, x, y float64) {
	g.SetFont(s.Small)
	w, _ := g.MeasureString(text)
	r := Rect{x, y, w + 12, 20}
	Fill(g, r, 5, s.Border)
	Fill(g, r.Inset(1), 4, s.Background)
	Label(g, s.Small, text, x+6, y+14, s.MutedForeground)
}

// Badge displays a compact status without creating a clickable control.
func (s Style) Badge(g *gg.Context, text string, x, y float64, accent bool) Rect {
	g.SetFont(s.Small)
	w, _ := g.MeasureString(text)
	r := Rect{x, y, w + 16, 22}
	fg, bg := s.MutedForeground, s.Hover
	if accent {
		fg, bg = s.Ring, s.Accent
	}
	Fill(g, r, 6, bg)
	Label(g, s.Small, text, x+8, y+15, fg)
	return r
}
