package app

import (
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

func (d *desktop) gridSize(r rect) (int, int) {
	return max(1, min(512, int(r.W/d.fonts.cellWidth))), max(1, min(256, int(r.H/d.lineHeight())))
}

func (d *desktop) drawTerminal(g *gg.Context, border rect, index int) {
	t := d.tabs[index]
	d.style.Panel(g, border, 8)
	if index == d.active && d.layout != singlePane {
		ui.Fill(g, border, 8, d.style.Ring)
		ui.Fill(g, border.Inset(1), 7, d.style.Card)
	}
	if t.Browser != nil {
		view := t.Browser.Snapshot()
		if view.Dir != "" {
			d.panes = append(d.panes, paneTarget{index: index, card: border})
			if border.W >= 408 && border.H >= 285 {
				d.drawFiles(g, border, t, view)
			} else {
				ui.Label(g, d.fonts.bold, "Archivos remotos", border.X+13, border.Y+29, d.style.Foreground)
				d.control(g, ui.Bounds(border.X+13, border.Y+45, 135, 32), "Maximizar", "panel", ui.Outline, func() { d.layout = singlePane; d.selectTab(index) })
			}
			return
		}
	}
	bg, ink := terminalBG, terminalText
	if d.light {
		bg, ink = ui.RGB(0xffffff), ui.RGB(0x18181b)
	}
	s := d.chromeStyle()
	ui.Fill(g, border, 0, bg)
	ui.Fill(g, ui.Bounds(border.X, border.Y, border.W, 28), 0, s.Card)
	s.Separator(g, border.X, border.Y+27.5, border.X+border.W, border.Y+27.5)
	if index == d.active && d.layout != singlePane {
		ui.Line(g, border.X, border.Y, border.X+border.W, border.Y, s.Ring)
	}
	d.contextTargets = append(d.contextTargets, contextTarget{border, "Terminal", func() []ui.MenuItem { return d.terminalItems(t) }})
	dot := s.Ring
	if t.Finished.Load() {
		dot = s.MutedForeground
	}
	ui.Fill(g, ui.Bounds(border.X+12, border.Y+11, 6, 6), 3, dot)
	g.SetFont(d.fonts.chrome)
	title := ui.Fit(g, d.fonts.chrome, t.Title, max(70, border.W*.42))
	width, _ := g.MeasureString(title)
	ui.Label(g, d.fonts.chrome, title, border.X+25, border.Y+18, s.Foreground)
	if t.Profile.Host != "" {
		hostX := border.X + 34 + width
		ui.Label(g, d.fonts.monoSmall, ui.Fit(g, d.fonts.monoSmall, "("+t.Profile.Host+")", border.X+border.W-hostX-95), hostX, border.Y+18, s.MutedForeground)
	}
	mode := t.Mode
	if mode == "Local" {
		mode = "PTY"
	}
	if t.Finished.Load() {
		mode = "Finalizada"
	}
	g.SetFont(d.fonts.monoSmall)
	w, _ := g.MeasureString(mode)
	ui.Label(g, d.fonts.monoSmall, mode, border.X+border.W-w-12, border.Y+18, s.MutedForeground)

	grid := terminalGrid(border)
	cols, rows := d.gridSize(grid)
	lineHeight := d.lineHeight()
	t.Resize(cols, rows)
	view := t.Snapshot()
	d.panes = append(d.panes, paneTarget{index: index, card: border, grid: grid, view: view})
	if index == d.active {
		d.grid, d.last = grid, view
	}

	start, end := min(t.SelStart, t.SelEnd), max(t.SelStart, t.SelEnd)
	for i, cell := range view.Cells {
		bg := cell.Style.Bg
		if cell.Style.Attrs&uv.AttrReverse != 0 {
			bg = cell.Style.Fg
			if bg == nil {
				bg = ink
			}
		}
		if i >= start && i <= end {
			bg = terminalSelection
		}
		if bg != nil {
			x := grid.X + float64(i%view.Cols)*d.fonts.cellWidth
			y := grid.Y + float64(i/view.Cols)*lineHeight
			ui.Fill(g, ui.Bounds(x, y, d.fonts.cellWidth, lineHeight), 0, bg)
		}
	}
	for i, cell := range view.Cells {
		if cell.Content == "" || cell.Content == " " || cell.Style.Attrs&uv.AttrConceal != 0 {
			continue
		}
		x := grid.X + float64(i%view.Cols)*d.fonts.cellWidth
		y := grid.Y + float64(i/view.Cols)*lineHeight
		fg := cell.Style.Fg
		if cell.Style.Attrs&uv.AttrReverse != 0 {
			fg = cell.Style.Bg
			if fg == nil {
				fg = bg
			}
		}
		if fg == nil {
			fg = ink
		}
		face := d.fonts.mono
		if cell.Style.Attrs&uv.AttrBold != 0 {
			face = d.fonts.monoBold
		}
		ui.Label(g, face, cell.Content, x, y+lineHeight-5, fg)
		if cell.Style.Underline != uv.UnderlineNone {
			ui.Line(g, x, y+lineHeight-3, x+float64(cell.Width)*d.fonts.cellWidth, y+lineHeight-3, fg)
		}
	}
	if index == d.active && view.ShowCursor && d.form == nil && d.tool == nil {
		x := grid.X + float64(view.Cursor.X)*d.fonts.cellWidth
		y := grid.Y + float64(view.Cursor.Y)*lineHeight
		ui.Fill(g, ui.Bounds(x, y+lineHeight-3, d.fonts.cellWidth, 2), 0, terminalAccent)
	}
}
