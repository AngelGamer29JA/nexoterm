package app

import (
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	gc "github.com/gogpu/gpucontext"
)

const htopMouse = "\x1b[?1002h\x1b[?1006h"

// overCell returns the middle of a cell of the active terminal.
func overCell(d *desktop, col, row int) (x, y float64) {
	return d.grid.X + (float64(col)+.5)*d.fonts.cellWidth, d.grid.Y + (float64(row)+.5)*d.lineHeight()
}

func mouseDesktop(t *testing.T, text string) (*desktop, idleTab) {
	d := testDesktop(t)
	tab := terminalShowing(text)
	d.addTerminal(tab.Terminal)
	frame(d)
	return d, tab
}

func expectMouse(t *testing.T, tab idleTab, want uv.MouseEvent) {
	t.Helper()
	select {
	case got := <-tab.input:
		if got.Mouse != want {
			t.Errorf("the program got %#v, want %#v", got.Mouse, want)
		}
	default:
		t.Errorf("the program did not get %#v", want)
	}
}

func TestProgramsReceiveTheMouse(t *testing.T) {
	d, tab := mouseDesktop(t, htopMouse)
	x, y := overCell(d, 4, 2)
	d.mouseDown(gc.MouseButtonLeft, x, y)
	expectMouse(t, tab, uv.MouseClickEvent{X: 4, Y: 2, Button: uv.MouseLeft})
	d.mouseMove(x+1, y) // still the same cell
	x, y = overCell(d, 6, 3)
	d.mouseMove(x, y)
	expectMouse(t, tab, uv.MouseMotionEvent{X: 6, Y: 3, Button: uv.MouseLeft})
	d.mouseUp(gc.MouseButtonLeft, x, y)
	expectMouse(t, tab, uv.MouseReleaseEvent{X: 6, Y: 3, Button: uv.MouseLeft})
	d.scroll(0, 1) // GoGPU counts downwards
	expectMouse(t, tab, uv.MouseWheelEvent{X: 6, Y: 3, Button: uv.MouseWheelDown})
	d.mouseDown(gc.MouseButtonRight, x, y)
	expectMouse(t, tab, uv.MouseClickEvent{X: 6, Y: 3, Button: uv.MouseRight})
	d.mouseUp(gc.MouseButtonRight, x, y)
	expectMouse(t, tab, uv.MouseReleaseEvent{X: 6, Y: 3, Button: uv.MouseRight})
	if d.menu != nil || tab.SelStart != -1 {
		t.Error("NexoTerm also used the mouse")
	}
}

func TestShiftKeepsTheMouseForNexoTerm(t *testing.T) {
	d, tab := mouseDesktop(t, "\x1b[?1003h\x1b[?1006hhola")
	d.mods = gc.ModShift
	x, y := overCell(d, 0, 0)
	d.mouseDown(gc.MouseButtonLeft, x, y)
	x, y = overCell(d, 3, 0)
	d.mouseMove(x, y)
	d.mouseUp(gc.MouseButtonLeft, x, y)
	d.copySelection()
	if got := d.app.(*fakeWindow).clipboard; got != "hola" {
		t.Errorf("copied %q", got)
	}
	d.mouseDown(gc.MouseButtonRight, x, y)
	d.mouseUp(gc.MouseButtonRight, x, y)
	if d.menu == nil {
		t.Error("Shift and the right button did not open the menu")
	}
	if len(tab.input) != 0 {
		t.Error("the program received the mouse")
	}
}

func TestMouseSelectsWhenTheProgramDoesNotWantIt(t *testing.T) {
	d, tab := mouseDesktop(t, htopMouse+"\x1b[?1002l")
	x, y := overCell(d, 1, 0)
	d.mouseDown(gc.MouseButtonLeft, x, y)
	if !tab.Selecting || len(tab.input) != 0 {
		t.Error("a click did not start a selection")
	}
}

func TestWheelUpShowsTheHistory(t *testing.T) {
	d, tab := mouseDesktop(t, strings.Repeat("línea\r\n", 200))
	d.hoverX, d.hoverY = overCell(d, 1, 1)
	d.scroll(0, -1)
	if tab.Offset != 3 {
		t.Errorf("wheel up left the offset at %d", tab.Offset)
	}
	frame(d)
	d.scroll(0, 1)
	if tab.Offset != 0 {
		t.Errorf("wheel down left the offset at %d", tab.Offset)
	}
}
