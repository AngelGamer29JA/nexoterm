package app

import (
	"image/color"
	"math"
	"unicode/utf8"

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
	theme := &darkTerminal
	if d.light {
		theme = &lightTerminal
	}
	s := d.chromeStyle()
	ui.Fill(g, border, 0, theme.background)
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
		_, bg := theme.cellColors(cell.Style)
		if i >= start && i <= end {
			bg = theme.selection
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
		fg, _ := theme.cellColors(cell.Style)
		baseline := y + lineHeight - 5
		cellWidth := float64(cell.Width) * d.fonts.cellWidth
		d.drawCell(g, &cell, x, baseline, fg)
		if cell.Style.Attrs&uv.AttrStrikethrough != 0 {
			middle := baseline - math.Round(d.fonts.mono.Size()*.3)
			ui.Line(g, x, middle, x+cellWidth, middle, fg)
		}
		if cell.Style.Underline != uv.UnderlineNone {
			ui.Line(g, x, y+lineHeight-3, x+cellWidth, y+lineHeight-3, fg)
		}
	}
	if index == d.active && view.ShowCursor && d.form == nil && d.tool == nil {
		x := grid.X + float64(view.Cursor.X)*d.fonts.cellWidth
		y := grid.Y + float64(view.Cursor.Y)*lineHeight
		ui.Fill(g, ui.Bounds(x, y+lineHeight-3, d.fonts.cellWidth, 2), 0, theme.cursor)
	}
}

// drawCell draws the text of a cell with the first font that has it, or an
// empty box if none does.
func (d *desktop) drawCell(g *gg.Context, cell *uv.Cell, x, baseline float64, fg color.Color) {
	face := d.fonts.mono
	if cell.Style.Attrs&uv.AttrBold != 0 {
		face = d.fonts.monoBold
	}
	r, _ := utf8.DecodeRuneInString(cell.Content)
	if r >= utf8.RuneSelf && !face.HasGlyph(r) {
		var searching bool
		face, searching = d.fallback.face(r, d.fonts.mono.Size())
		if searching {
			return
		}
		if face == nil {
			size := d.fonts.mono.Size()
			box := ui.Bounds(x+1.5, baseline-size*.7, float64(cell.Width)*d.fonts.cellWidth-3, size*.7)
			g.SetColor(fg)
			g.SetLineWidth(1)
			g.DrawRectangle(box.X, box.Y, box.W, box.H)
			_ = g.Stroke()
			return
		}
	}
	if cell.Style.Attrs&uv.AttrItalic != 0 {
		// Geist Mono has no italic, so the upright letters are slanted.
		g.Push()
		defer g.Pop()
		g.ShearAbout(-.2, 0, x, baseline)
	}
	ui.Label(g, face, cell.Content, x, baseline, fg)
}
