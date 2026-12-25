package main

import (
	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

// workspaceTab draws the shallow, top-rounded tabs used above terminal panes.
func (d *desktop) workspaceTab(g *gg.Context, r rect, title string, current, closable, live bool) rect {
	s := d.chromeStyle()
	if current || r.Contains(d.hoverX, d.hoverY) {
		back := s.Card
		if r.Contains(d.hoverX, d.hoverY) && !current {
			back = s.Hover
		}
		if current {
			ui.Fill(g, r, 6, s.Border)
			inner := ui.Bounds(r.X+1, r.Y+1, r.W-2, r.H-1)
			ui.Fill(g, inner, 5, back)
			ui.Fill(g, ui.Bounds(inner.X, inner.Y+inner.H-7, inner.W, 7), 0, back)
		} else {
			ui.Fill(g, r, 6, back)
		}
	}
	textX := r.X + 12
	width := r.W - 24
	close := rect{}
	if closable {
		ink := s.MutedForeground
		if live {
			ink = s.Ring
		}
		ui.Fill(g, ui.Bounds(r.X+12, r.Y+14, 6, 6), 3, ink)
		textX += 13
		width -= 34
		close = ui.Bounds(r.X+r.W-24, r.Y+6, 20, 20)
	}
	fg := s.Foreground
	if !current {
		fg = s.MutedForeground
	}
	ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, title, width), textX, r.Y+20, fg)
	return close
}

func (d *desktop) protocolBadge(g *gg.Context, text string, x, y float64) float64 {
	s := d.chromeStyle()
	g.SetFont(d.fonts.monoSmall)
	w, _ := g.MeasureString(text)
	width := w + 13
	s.Panel(g, ui.Bounds(x, y, width, 20), 4)
	ui.Label(g, d.fonts.monoSmall, text, x+6, y+13, s.MutedForeground)
	return width
}

func (d *desktop) toolbarButton(g *gg.Context, r rect, text, icon string, variant ui.Variant, fn func()) {
	s := d.chromeStyle()
	s.DrawButton(g, r, ui.Button{Text: text, Icon: icon, Variant: variant, State: ui.ControlState{Hovered: r.Contains(d.hoverX, d.hoverY)}})
	d.hits = append(d.hits, hit{r, fn})
}
