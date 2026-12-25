package app

import (
	uv "github.com/charmbracelet/ultraviolet"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/session"
)

// Programs such as htop and vim can ask for the mouse. Holding Shift keeps it
// for NexoTerm, to select text or open the menu.

var programButtons = map[gc.MouseButton]uv.MouseButton{
	gc.MouseButtonLeft:   uv.MouseLeft,
	gc.MouseButtonMiddle: uv.MouseMiddle,
	gc.MouseButtonRight:  uv.MouseRight,
}

// programMouseDown reports whether the program under the pointer took a click.
func (d *desktop) programMouseDown(button gc.MouseButton, x, y float64) bool {
	if d.mouseOwner != nil {
		return true
	}
	b, known := programButtons[button]
	if !known || d.menu != nil || d.form != nil || d.tool != nil || d.mods.HasShift() {
		return false
	}
	if button != gc.MouseButtonLeft {
		d.focusPaneAt(x, y)
	}
	t := d.current()
	if t == nil || t.ShowingFiles() || !t.WantsMouse() || !d.grid.Contains(x, y) {
		return false
	}
	t.Offset, t.SelStart, t.SelEnd = 0, -1, -1
	d.mouseOwner = t
	d.mouseSent = d.programMouse(b, x, y)
	t.SendMouse(uv.MouseClickEvent(d.mouseSent))
	return true
}

func (d *desktop) programMouseMove(x, y float64) {
	t := d.mouseOwner
	button := d.mouseSent.Button
	if t == nil {
		t, button = d.current(), uv.MouseNone
		if t == nil || t.ShowingFiles() || d.menu != nil || d.form != nil || d.tool != nil ||
			d.mods.HasShift() || !d.grid.Contains(x, y) {
			return
		}
	}
	mouse := d.programMouse(button, x, y)
	if mouse != d.mouseSent {
		d.mouseSent = mouse
		t.SendMouse(uv.MouseMotionEvent(mouse))
	}
}

// programMouseUp ends a click that programMouseDown took.
func (d *desktop) programMouseUp(button gc.MouseButton, x, y float64) bool {
	if d.mouseOwner == nil {
		return false
	}
	if programButtons[button] == d.mouseSent.Button {
		d.mouseOwner.SendMouse(uv.MouseReleaseEvent(d.programMouse(d.mouseSent.Button, x, y)))
		d.mouseOwner = nil
	}
	return true
}

func (d *desktop) programScroll(t *session.Terminal, pane paneTarget, up bool) {
	button := uv.MouseWheelDown
	if up {
		button = uv.MouseWheelUp
	}
	col, row := d.cellAt(pane.grid, pane.view, d.hoverX, d.hoverY)
	t.SendMouse(uv.MouseWheelEvent{X: col, Y: row, Button: button, Mod: keyMods(d.mods)})
}

func (d *desktop) programMouse(button uv.MouseButton, x, y float64) uv.Mouse {
	col, row := d.cellAt(d.grid, d.last, x, y)
	return uv.Mouse{X: col, Y: row, Button: button, Mod: keyMods(d.mods)}
}

func keyMods(mods gc.Modifiers) (mod uv.KeyMod) {
	if mods.HasControl() {
		mod |= uv.ModCtrl
	}
	if mods.HasShift() {
		mod |= uv.ModShift
	}
	if mods.HasAlt() {
		mod |= uv.ModAlt
	}
	return mod
}
