package app

import (
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
)

var terminalKeys = map[gc.Key]rune{
	gc.KeyEnter: uv.KeyEnter, gc.KeyBackspace: uv.KeyBackspace,
	gc.KeyEscape: uv.KeyEscape, gc.KeyTab: uv.KeyTab,
	gc.KeyUp: uv.KeyUp, gc.KeyDown: uv.KeyDown, gc.KeyLeft: uv.KeyLeft, gc.KeyRight: uv.KeyRight,
	gc.KeyHome: uv.KeyHome, gc.KeyEnd: uv.KeyEnd, gc.KeyDelete: uv.KeyDelete, gc.KeyInsert: uv.KeyInsert,
	gc.KeyPageUp: uv.KeyPgUp, gc.KeyPageDown: uv.KeyPgDown,
	gc.KeyF1: uv.KeyF1, gc.KeyF2: uv.KeyF2, gc.KeyF3: uv.KeyF3, gc.KeyF4: uv.KeyF4,
	gc.KeyF5: uv.KeyF5, gc.KeyF6: uv.KeyF6, gc.KeyF7: uv.KeyF7, gc.KeyF8: uv.KeyF8,
	gc.KeyF9: uv.KeyF9, gc.KeyF10: uv.KeyF10, gc.KeyF11: uv.KeyF11, gc.KeyF12: uv.KeyF12,
}

func (d *desktop) key(e gc.KeyEvent) {
	defer d.app.RequestRedraw()
	control := e.Mods.HasControl()
	shift := e.Mods.HasShift()
	d.suppressText = (control && !e.Mods.HasAlt()) || e.Mods.HasSuper()
	if d.form == nil && d.tool == nil && control && !e.Mods.HasAlt() {
		short := !shift && !d.terminalHasKeyboard()
		switch {
		case e.Key == gc.KeyK && short:
			d.commandPalette()
			return
		case e.Key == gc.KeyN && short:
			d.menu = nil
			d.connect("SSH")
			return
		case e.Key == gc.KeyB && (short || shift):
			d.toggleSidebar()
			return
		case e.Key == gc.KeyComma: // terminals have no code for Ctrl+comma
			d.openSettings()
			return
		}
	}
	if d.editTextKey(e) {
		return
	}
	if d.menu != nil {
		d.menuKey(e)
		return
	}
	if tool := d.tool; tool != nil {
		switch e.Key {
		case gc.KeyEscape:
			d.tool = nil
		case gc.KeyEnter:
			if !tool.focus.Activate() && tool.primary != nil {
				tool.primary()
			}
		case gc.KeySpace:
			if tool.focus.Activate() {
				d.suppressText = true
			}
		case gc.KeyTab:
			tool.focus.Move(shift)
		}
		return
	}
	if f := d.form; f != nil {
		switch {
		case e.Key == gc.KeyEscape:
			d.form = nil
		case e.Key == gc.KeyEnter:
			if !f.focus.Activate() {
				d.submit(false, true)
			}
		case e.Key == gc.KeySpace:
			if f.focus.Activate() {
				d.suppressText = true
			}
		case e.Key == gc.KeyTab:
			f.focus.Move(shift)
		}
		return
	}
	switch {
	case control && shift && e.Key == gc.KeyP:
		d.commandPalette()
		return
	case e.Key == gc.KeyF10 && shift:
		if t := d.current(); t != nil {
			if t.ShowingFiles() {
				d.openContextMenu(d.width-300, 156, "Pestaña", d.tabItems(d.active), true)
			} else {
				d.openContextMenu(d.grid.X, d.grid.Y, "Terminal", d.terminalItems(t), true)
			}
		}
		return
	case control && shift && e.Key == gc.KeyF:
		d.sidebarHidden = false
		d.filesSidebar = false
		d.macrosSidebar = false
		d.quickFocus = false
		d.searching = true
		return
	case d.searching && (e.Key == gc.KeyEscape || e.Key == gc.KeyEnter):
		d.searching = false
		return
	case control && shift && e.Key == gc.KeyT:
		d.open("Local", config.Profile{})
		return
	case control && shift && e.Key == gc.KeyW && !d.home && len(d.tabs) != 0:
		d.closeTab(d.active)
		return
	case control && shift && e.Key == gc.KeyN:
		d.connect("SSH")
		return
	case control && e.Key == gc.KeyTab && len(d.tabs) != 0:
		delta := 1
		if shift {
			delta = -1
		}
		if d.home {
			d.selectTab(0)
		} else {
			d.selectTab((d.active + delta + len(d.tabs)) % len(d.tabs))
		}
		return
	case control && shift && e.Key == gc.KeyC:
		d.copySelection()
		return
	case control && shift && e.Key == gc.KeyV:
		d.pasteTerminal()
		return
	case d.home && d.quickFocus && e.Key == gc.KeyEnter:
		d.submitQuick()
		return
	case d.quickFocus && e.Key == gc.KeyEscape:
		d.quickFocus = false
		return
	case shift && e.Key == gc.KeyPageUp:
		d.scrollTerminal(d.last.Rows - 1)
		return
	case shift && e.Key == gc.KeyPageDown:
		d.scrollTerminal(1 - d.last.Rows)
		return
	}

	t := d.current()
	if t == nil || t.ShowingFiles() || d.searching {
		return
	}
	code, ok := terminalKeys[e.Key]
	if e.Key == gc.KeySpace && control {
		code, ok = uv.KeySpace, true
	}
	if !ok && e.Mods.HasAlt() && control && e.LayoutText != "" {
		// Ctrl+Alt can be the keyboard's AltGr; use its committed text.
		return
	}
	if !ok && (control || e.Mods.HasAlt()) && e.Key >= gc.KeyA && e.Key <= gc.KeyZ {
		d.suppressText = true
		code = 'a' + rune(e.Key-gc.KeyA)
		ok = true
	}
	if !ok {
		return
	}
	var mod uv.KeyMod
	if control {
		mod |= uv.ModCtrl
	}
	if shift {
		mod |= uv.ModShift
	}
	if e.Mods.HasAlt() {
		mod |= uv.ModAlt
	}
	d.send(t, session.Input{Key: uv.Key{Code: code, Mod: mod}})
}

// send reports input that a running terminal had no room for.
func (d *desktop) send(t *session.Terminal, input session.Input) {
	if !t.Send(input) && !t.Finished.Load() {
		d.status = "La terminal está saturada: se descartó lo último que escribiste o pegaste."
	}
}

// terminalHasKeyboard reports whether plain Ctrl shortcuts belong to the
// program in the active terminal rather than to NexoTerm.
func (d *desktop) terminalHasKeyboard() bool {
	t := d.current()
	return t != nil && !t.Finished.Load() && !t.ShowingFiles() && d.menu == nil && !d.searching
}

func (d *desktop) mouseDown(button gc.MouseButton, x, y float64) {
	if button != gc.MouseButtonLeft {
		return
	}
	d.pendingContext = nil
	defer d.app.RequestRedraw()
	if d.menu != nil && d.titleMenu > 0 {
		if d.chromeSearch().Contains(x, y) {
			d.commandPalette()
			return
		}
		for i := range chromeMenus {
			if chromeMenuRect(i).Contains(x, y) {
				d.toggleTitleMenu(i)
				return
			}
		}
	}
	d.searching = false
	d.quickFocus = false
	if d.menu == nil && d.form == nil && d.tool == nil {
		d.focusPaneAt(x, y)
	}
	for _, target := range d.textTargets {
		if target.Contains(x, y) {
			target.focus()
			target.field.MoveCaret(d.textOffset(target, x), false)
			d.textDrag = &target
			return
		}
	}
	for i := len(d.hits) - 1; i >= 0; i-- {
		if d.hits[i].Contains(x, y) {
			d.hits[i].action()
			return
		}
	}
	if d.menu != nil {
		d.menu = nil
		return
	}
	if t := d.current(); t != nil && d.form == nil && d.tool == nil && !t.ShowingFiles() && d.grid.Contains(x, y) {
		t.SelStart = d.cellIndex(x, y)
		t.SelEnd = t.SelStart
		t.Selecting = true
	}
}

func (d *desktop) mouseMove(x, y float64) {
	d.hoverX, d.hoverY = x, y
	textCursor := d.textDrag != nil
	for _, target := range d.textTargets {
		textCursor = textCursor || target.Contains(x, y)
	}
	if d.textCursor != textCursor {
		d.textCursor = textCursor
		if textCursor {
			d.app.SetCursor(gc.CursorText)
		} else {
			d.app.SetCursor(gc.CursorDefault)
		}
	}
	if target := d.textDrag; target != nil {
		target.field.MoveCaret(d.textOffset(*target, x), true)
	}
	if d.menu != nil && d.titleMenu > 0 {
		for i := range chromeMenus {
			if d.titleMenu != i+1 && chromeMenuRect(i).Contains(x, y) {
				d.openTitleMenu(i)
				break
			}
		}
	}
	if d.menu != nil {
		d.menu.PointerMoved()
	}
	if t := d.current(); t != nil && t.Selecting {
		t.SelEnd = d.cellIndex(x, y)
	}
	d.app.RequestRedraw()
}

func (d *desktop) mouseUp(button gc.MouseButton, x, y float64) {
	// X11 holds an implicit pointer grab until the opening button is released.
	if button == gc.MouseButtonRight {
		if d.form != nil || d.tool != nil {
			return
		}
		d.menu = nil
		d.titleMenu = 0
		for i := len(d.contextTargets) - 1; i >= 0; i-- {
			target := d.contextTargets[i]
			if target.Contains(x, y) {
				d.focusPaneAt(x, y)
				d.openContextMenu(x, y, target.title, target.items(), false)
				break
			}
		}
		d.app.RequestRedraw()
		return
	}
	if button == gc.MouseButtonLeft && d.pendingContext != nil {
		open := d.pendingContext
		d.pendingContext = nil
		open(x, y)
		d.app.RequestRedraw()
		return
	}
	if target := d.textDrag; target != nil && button == gc.MouseButtonLeft {
		target.field.MoveCaret(d.textOffset(*target, x), true)
		d.textDrag = nil
		d.app.RequestRedraw()
		return
	}
	if t := d.current(); t != nil && t.Selecting && button == gc.MouseButtonLeft {
		t.SelEnd = d.cellIndex(x, y)
		t.Selecting = false
		if t.SelStart == t.SelEnd {
			t.SelStart, t.SelEnd = -1, -1
		}
		d.app.RequestRedraw()
	}
}

func (d *desktop) cellIndex(x, y float64) int {
	col := max(0, min(int((x-d.grid.X)/d.fonts.cellWidth), d.last.Cols-1))
	row := max(0, min(int((y-d.grid.Y)/d.lineHeight()), d.last.Rows-1))
	return row*d.last.Cols + col
}

func (d *desktop) copySelection() {
	t := d.current()
	if t == nil || t.ShowingFiles() || t.SelStart < 0 || d.last.Cols == 0 {
		return
	}
	view := t.Snapshot()
	first, last := min(t.SelStart, t.SelEnd), min(max(t.SelStart, t.SelEnd), len(view.Cells)-1)
	var lines []string
	var line strings.Builder
	for i := first; i <= last; i++ {
		cell := view.Cells[i]
		switch {
		case cell.Content != "":
			line.WriteString(cell.Content)
		case cell.Width != 0 || i%view.Cols == 0 || view.Cells[i-1].Width <= 1:
			line.WriteByte(' ')
		}
		if (i+1)%view.Cols == 0 || i == last {
			lines = append(lines, strings.TrimRight(line.String(), " "))
			line.Reset()
		}
	}
	if err := d.app.ClipboardWrite(strings.Join(lines, "\n")); err != nil {
		d.status = err.Error()
	}
}

func (d *desktop) scroll(_, y float64) {
	if d.form != nil || d.tool != nil || y == 0 {
		return
	}
	lines := 3
	if y < 0 {
		lines = -lines
	}
	if d.menu != nil {
		d.menu.Scroll(-lines)
	} else if d.hoverX < d.sidebarEdge() && d.macrosSidebar {
		d.macroOffset = max(0, min(d.macroOffset-lines, len(d.macros)-d.visibleMacros()))
	} else if d.hoverX < d.sidebarEdge() && !d.filesSidebar {
		d.firstProfile = max(0, min(d.firstProfile-lines, len(d.profileRows(d.matchingProfiles()))-d.visibleProfiles()))
	} else {
		for _, pane := range d.panes {
			if !pane.card.Contains(d.hoverX, d.hoverY) {
				continue
			}
			t := d.tabs[pane.index]
			if t.ShowingFiles() {
				t.Browser.Offset = max(0, t.Browser.Offset-lines)
			} else {
				t.Offset = max(0, min(pane.view.Offset+lines, pane.view.Scrollback))
				t.SelStart, t.SelEnd = -1, -1
			}
			break
		}
	}
	d.app.RequestRedraw()
}

func (d *desktop) scrollTerminal(lines int) {
	if t := d.current(); t != nil {
		t.Offset = max(0, min(d.last.Offset+lines, d.last.Scrollback))
		t.SelStart, t.SelEnd = -1, -1
	}
}
