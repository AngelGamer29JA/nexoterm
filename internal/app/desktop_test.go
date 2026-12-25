package app

import (
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/gogpu/gg"
	"github.com/gogpu/gogpu"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

// fakeWindow stands in for the native window and records what the desktop asks.
type fakeWindow struct {
	clipboard         string
	maximized, closed bool
	saveTo            string
}

func (w *fakeWindow) RequestRedraw()                                               {}
func (w *fakeWindow) SetCursor(gc.CursorShape)                                     {}
func (w *fakeWindow) ClipboardRead() (string, error)                               { return w.clipboard, nil }
func (w *fakeWindow) ClipboardWrite(text string) error                             { w.clipboard = text; return nil }
func (w *fakeWindow) ScaleFactor() float64                                         { return 1 }
func (w *fakeWindow) IsMaximized() bool                                            { return w.maximized }
func (w *fakeWindow) Minimize()                                                    {}
func (w *fakeWindow) Maximize()                                                    { w.maximized = !w.maximized }
func (w *fakeWindow) Close()                                                       { w.closed = true }
func (w *fakeWindow) ShowOpenFileDialog(gogpu.FileDialogOptions) ([]string, error) { return nil, nil }
func (w *fakeWindow) ShowSaveFileDialog(gogpu.FileDialogOptions) (string, error) {
	return w.saveTo, nil
}

// testDesktop returns a desktop with a fake window and default settings.
func testDesktop(t *testing.T) *desktop {
	t.Helper()
	faces, err := loadFonts()
	if err != nil {
		t.Fatal(err)
	}
	d := &desktop{app: &fakeWindow{}, fonts: faces, width: 1230, height: 830, home: true, settings: config.Settings{FontSize: 14}}
	d.inputMeasure = gg.NewContext(1, 1)
	d.inputMeasure.SetFont(faces.body)
	d.style = ui.Style{Theme: ui.Dark(), Body: faces.body, Strong: faces.bold, Small: faces.label}
	return d
}

// idleTab is a terminal without a program, and the input it was sent.
type idleTab struct {
	*session.Terminal
	input <-chan session.Input
}

func idleTerminal() idleTab { return terminalShowing("") }

func terminalShowing(text string) idleTab {
	tab, input := session.Detached("Local", "Terminal local", text, nil)
	return idleTab{tab, input}
}

func press(d *desktop, key gc.Key, mods gc.Modifiers) {
	d.key(gc.KeyEvent{Key: key, Mods: mods})
}

func TestControlKeysReachTheActiveTerminal(t *testing.T) {
	for key, code := range map[gc.Key]rune{gc.KeyK: 'k', gc.KeyN: 'n', gc.KeyB: 'b'} {
		d := testDesktop(t)
		tab := idleTerminal()
		d.addTerminal(tab.Terminal)
		press(d, key, gc.ModControl)
		select {
		case got := <-tab.input:
			if got.Key.Code != code || got.Key.Mod != uv.ModCtrl {
				t.Errorf("Ctrl+%c sent %+v", code, got.Key)
			}
		default:
			t.Errorf("Ctrl+%c did not reach the terminal", code)
		}
		if d.menu != nil || d.form != nil || d.sidebarHidden {
			t.Errorf("Ctrl+%c also triggered an application action", code)
		}
	}
}

func TestShiftedShortcutsWorkOverATerminal(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  gc.Key
		done func(*desktop) bool
	}{
		{"palette", gc.KeyP, func(d *desktop) bool { return d.menu != nil }},
		{"new session", gc.KeyN, func(d *desktop) bool { return d.form != nil }},
		{"sidebar", gc.KeyB, func(d *desktop) bool { return d.sidebarHidden }},
		{"settings", gc.KeyComma, func(d *desktop) bool { return d.tool != nil }},
	} {
		d := testDesktop(t)
		tab := idleTerminal()
		d.addTerminal(tab.Terminal)
		press(d, tc.key, gc.ModControl|gc.ModShift)
		if !tc.done(d) {
			t.Errorf("%s shortcut did nothing", tc.name)
		}
		if len(tab.input) != 0 {
			t.Errorf("%s shortcut also reached the terminal", tc.name)
		}
	}
}

func TestShortShortcutsWorkOutsideATerminal(t *testing.T) {
	d := testDesktop(t)
	press(d, gc.KeyB, gc.ModControl)
	if !d.sidebarHidden {
		t.Error("Ctrl+B did not hide the sidebar on the home view")
	}
	press(d, gc.KeyK, gc.ModControl)
	if d.menu == nil {
		t.Error("Ctrl+K did not open the palette on the home view")
	}
}

func TestDiscardedInputIsReported(t *testing.T) {
	for name, send := range map[string]func(*desktop){
		"text": func(d *desktop) { d.textInput("b") },
		"key":  func(d *desktop) { press(d, gc.KeyEnter, 0) },
	} {
		d := testDesktop(t)
		d.addTerminal(idleTerminal().Terminal) // room for one item
		d.textInput("a")
		if d.status != "" {
			t.Fatalf("%s: accepted input reported %q", name, d.status)
		}
		send(d)
		if d.status == "" {
			t.Errorf("%s: input was dropped silently", name)
		}
	}
}
