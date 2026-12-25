package session

import (
	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// The mouse events that programs can ask for.
const (
	mousePress uint32 = 1 << iota
	mouseClicks
	mouseDrags
	mouseMoves
	mouseSGR
)

var mouseModes = map[ansi.Mode]uint32{
	ansi.ModeMouseX10:         mousePress,
	ansi.ModeMouseNormal:      mouseClicks,
	ansi.ModeMouseHighlight:   mouseClicks,
	ansi.ModeMouseButtonEvent: mouseDrags,
	ansi.ModeMouseAnyEvent:    mouseMoves,
	ansi.ModeMouseExtSgr:      mouseSGR,
}

// maxOldMouseCell is the last cell that the encoding without SGR can name in
// one byte.
const maxOldMouseCell = 94

// watchMouse keeps the mouse modes where the UI thread can read them without
// waiting for the emulator.
func (t *Terminal) watchMouse() {
	t.emulator.SetCallbacks(cvt.Callbacks{
		EnableMode:  func(mode ansi.Mode) { t.mouse.Or(mouseModes[mode]) },
		DisableMode: func(mode ansi.Mode) { t.mouse.And(^mouseModes[mode]) },
	})
}

// WantsMouse reports whether the program handles the mouse itself.
func (t *Terminal) WantsMouse() bool {
	return !t.Finished.Load() && t.mouse.Load()&^mouseSGR != 0
}

// SendMouse passes on an event if the program asked for that kind. Unlike
// Send, it keeps the selection.
func (t *Terminal) SendMouse(event uv.MouseEvent) {
	if !t.WantsMouse() {
		return
	}
	modes, mouse := t.mouse.Load(), event.Mouse()
	switch event.(type) {
	case uv.MouseMotionEvent:
		if modes&mouseMoves == 0 && (modes&mouseDrags == 0 || mouse.Button == uv.MouseNone) {
			return
		}
	case uv.MouseReleaseEvent:
		if modes&(mouseClicks|mouseDrags|mouseMoves) == 0 {
			return
		}
		if modes&mouseSGR == 0 {
			// The old encoding does not say which button was released.
			mouse.Button = uv.MouseNone
			event = uv.MouseReleaseEvent(mouse)
		}
	}
	if modes&mouseSGR == 0 && max(mouse.X, mouse.Y) > maxOldMouseCell {
		return
	}
	select {
	case t.input <- Input{Mouse: event}:
	default:
	}
}
