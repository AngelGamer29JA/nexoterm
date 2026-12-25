package app

import (
	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

// toolbarRow hands out areas 32 px high, one after another, 8 px apart.
type toolbarRow struct {
	x, y     float64
	leftward bool // from the right edge towards the left
}

func (r *toolbarRow) next(width float64) rect {
	if r.leftward {
		r.x -= width + 8
		return ui.Bounds(r.x+8, r.y, width, 32)
	}
	area := ui.Bounds(r.x, r.y, width, 32)
	r.x += width + 8
	return area
}

func (d *desktop) drawToolbar(g *gg.Context) {
	s := d.chromeStyle()
	y := float64(titleHeight + 6)
	ui.Fill(g, ui.Bounds(0, titleHeight, d.width, toolbarHeight), 0, d.style.Background)
	s.Separator(g, 0, headerBottom-.5, d.width, headerBottom-.5)
	left := toolbarRow{x: 12, y: y}
	d.toolbarButton(g, left.next(32), "", "panel", ui.Ghost, d.toggleSidebar)
	d.toolbarButton(g, left.next(120), "Nueva sesión", "plus", ui.Default, func() { d.connect("SSH") })
	d.toolbarButton(g, left.next(98), "Túneles", "network", ui.Outline, d.openTunnels)
	multi := "MultiExec OFF"
	fg, bg := s.Foreground, s.Card
	if d.multiExec {
		multi = "MultiExec ON"
		fg, bg = s.Warning, ui.RGB(0x33271a)
	}
	r := left.next(118)
	border := s.Border
	if r.Contains(d.hoverX, d.hoverY) {
		bg = s.Hover
	}
	if d.multiExec {
		border = s.Warning
	}
	ui.Fill(g, r, 6, border)
	ui.Fill(g, r.Inset(1), 5, bg)
	ui.Icon(g, "zap", r.X+9, r.Y+8, fg)
	ui.Label(g, d.fonts.label, multi, r.X+28, r.Y+20, fg)
	d.hits = append(d.hits, hit{r, d.toggleMultiExec})

	right := toolbarRow{x: d.width - 8, y: y, leftward: true}
	themeButton, settingsButton := right.next(32), right.next(32)
	x11 := right.next(100)
	x11.Y, x11.H = y+3, 26
	start, end := left.x, x11.X+2
	groupWidth := min(210.0, max(89, end-start-14))
	x := (start + end - groupWidth) / 2
	pill := ui.Bounds(x, y+1, groupWidth, 30)
	s.Panel(g, pill, 6)
	step := (groupWidth - 6) / 4
	long := []string{"1 panel", "2 col.", "2 filas", "4 paneles"}
	short := []string{"1", "2C", "2F", "4"}
	for i, label := range long {
		r := ui.Bounds(x+3+float64(i)*step, y+4, step-1, 24)
		mode := paneLayout(i)
		fg := s.MutedForeground
		if mode == d.layout {
			ui.Fill(g, r, 4, s.Accent)
			fg = s.Foreground
		} else if r.Contains(d.hoverX, d.hoverY) {
			ui.Fill(g, r, 4, s.Hover)
		}
		if groupWidth < 185 {
			label = short[i]
		}
		g.SetFont(d.fonts.label)
		w, _ := g.MeasureString(label)
		ui.Label(g, d.fonts.label, label, r.X+(r.W-w)/2, r.Y+16, fg)
		d.hits = append(d.hits, hit{r, func() { d.layout = mode }})
	}

	label, ink := "X11 OFF", s.MutedForeground
	if d.settings.X11 {
		label, ink = "X11 SSH", s.Ring
	}
	ui.Fill(g, x11, 13, s.Border)
	ui.Fill(g, x11.Inset(1), 12, s.Card)
	ui.Fill(g, ui.Bounds(x11.X+9, x11.Y+10, 6, 6), 3, ink)
	ui.Label(g, d.fonts.label, label, x11.X+22, x11.Y+17, ink)
	d.hits = append(d.hits, hit{x11, d.toggleX11})
	d.toolbarButton(g, settingsButton, "", "settings", ui.Outline, d.openSettings)
	glyph := "sun"
	if d.light {
		glyph = "moon"
	}
	d.toolbarButton(g, themeButton, "", glyph, ui.Outline, func() { d.setTheme(!d.light) })
}
