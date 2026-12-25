package app

import (
	"testing"
	"time"

	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

func typeText(d *desktop, text string) {
	d.textInput(text)
	frame(d)
}

func tap(d *desktop, key gc.Key, mods gc.Modifiers) {
	press(d, key, mods)
	d.suppressText = false
	frame(d)
}

func click(d *desktop, button gc.MouseButton, x, y float64) {
	d.mouseMove(x, y)
	d.mouseDown(button, x, y)
	d.mouseUp(button, x, y)
	frame(d)
}

// tabTo moves the focus with the Tab key until it reaches a control.
func tabTo(t *testing.T, d *desktop, focus *ui.FocusOrder, id string) {
	t.Helper()
	for range 30 {
		if focus.Current() == id {
			return
		}
		tap(d, gc.KeyTab, 0)
	}
	t.Fatalf("Tab never reaches %q", id)
}

func chooseItem(t *testing.T, d *desktop, items []ui.MenuItem, title string) {
	t.Helper()
	if d.menu == nil {
		t.Fatal("no menu is open")
	}
	// Nothing starts selected, and Down skips separators.
	for _, item := range items {
		if item.Action == nil {
			continue
		}
		tap(d, gc.KeyDown, 0)
		if item.Title == title {
			tap(d, gc.KeyEnter, 0)
			return
		}
	}
	t.Fatalf("no menu item %q", title)
}

func TestProfileLifecycle(t *testing.T) {
	configDir(t)
	d := testDesktop(t)
	frame(d)

	tap(d, gc.KeyN, gc.ModControl)
	typeText(d, "web.example")
	tabTo(t, d, &d.form.focus, "port")
	typeText(d, "2222")
	tabTo(t, d, &d.form.focus, "name")
	typeText(d, "web")
	tabTo(t, d, &d.form.focus, "save")
	tap(d, gc.KeyEnter, 0)
	want := config.Profile{Name: "web", Host: "web.example", Port: "2222", Mode: "SSH"}
	assertSaved(t, want)
	if d.form != nil {
		t.Fatal("the form stayed open after saving")
	}

	// A second profile cannot take the same name.
	tap(d, gc.KeyN, gc.ModControl)
	typeText(d, "otro.example")
	tabTo(t, d, &d.form.focus, "name")
	typeText(d, "WEB")
	tabTo(t, d, &d.form.focus, "save")
	tap(d, gc.KeyEnter, 0)
	if d.form == nil || d.form.invalid != "name" {
		t.Fatal("a duplicate name was accepted")
	}
	tap(d, gc.KeyEscape, 0)
	assertSaved(t, want)

	edit := func() {
		click(d, gc.MouseButtonRight, 80, float64(headerBottom+105+35+17)) // first profile below its folder
		chooseItem(t, d, d.profileItems(0), "Editar perfil")
		if d.form == nil || d.form.editIndex != 0 {
			t.Fatal("the profile did not open for editing")
		}
	}
	edit()
	tabTo(t, d, &d.form.focus, "user")
	typeText(d, "deploy")
	tabTo(t, d, &d.form.focus, "save")
	tap(d, gc.KeyEnter, 0)
	want.User = "deploy"
	assertSaved(t, want)

	edit()
	tabTo(t, d, &d.form.focus, "delete")
	tap(d, gc.KeyEnter, 0)
	assertSaved(t, want) // the first press only asks for confirmation
	tap(d, gc.KeyEnter, 0)
	assertSaved(t)
}

func assertSaved(t *testing.T, want ...config.Profile) {
	t.Helper()
	got, err := config.LoadProfiles()
	if err != nil || len(got) != len(want) {
		t.Fatalf("saved profiles = %+v, err = %v; want %+v", got, err, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("saved profile = %+v, want %+v", got[i], want[i])
		}
	}
}

func startCat(t *testing.T, title string) *session.Terminal {
	t.Helper()
	tab, err := session.StartProgram("Local", config.Profile{}, "/bin/cat", nil, 80, 24, func() {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tab.Close)
	tab.Title = title
	return tab
}

func TestClosingATabKeepsTheActiveOne(t *testing.T) {
	d := testDesktop(t)
	first, second := startCat(t, "uno"), startCat(t, "dos")
	d.addTerminal(first)
	d.addTerminal(second)
	frame(d)
	// The close button is 24 px from the right edge of the 139 px wide tab.
	click(d, gc.MouseButtonLeft, sidebarWidth+70+139-14, headerBottom+20)
	if len(d.tabs) != 1 || d.current() != second {
		t.Fatalf("%d tabs left, active %q", len(d.tabs), d.current().Title)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !first.Finished.Load() {
		if time.Now().After(deadline) {
			t.Fatal("the closed tab's program is still running")
		}
		time.Sleep(10 * time.Millisecond)
	}
	tap(d, gc.KeyW, gc.ModControl|gc.ModShift)
	if len(d.tabs) != 0 || !d.home {
		t.Fatal("closing the last tab does not return to the home view")
	}
}

func TestClickingAPaneMovesTheKeyboard(t *testing.T) {
	d := testDesktop(t)
	left, right := idleTerminal(), idleTerminal()
	d.addTerminal(left.Terminal)
	d.addTerminal(right.Terminal)
	d.layout = twoColumns
	d.selectTab(0)
	frame(d)
	pane := d.paneRects()[1]
	click(d, gc.MouseButtonLeft, pane.X+pane.W/2, pane.Y+pane.H/2)
	typeText(d, "x")
	if len(left.input) != 0 || len(right.input) != 1 {
		t.Fatalf("left got %d inputs, right got %d", len(left.input), len(right.input))
	}
}

func TestSelectingCopyingAndPasting(t *testing.T) {
	d := testDesktop(t)
	tab := terminalShowing("hola mundo")
	d.addTerminal(tab.Terminal)
	frame(d)
	cell := func(col int) (float64, float64) {
		return d.grid.X + (float64(col)+.5)*d.fonts.cellWidth, d.grid.Y + d.lineHeight()/2
	}
	x, y := cell(0)
	d.mouseDown(gc.MouseButtonLeft, x, y)
	x, y = cell(3)
	d.mouseMove(x, y)
	d.mouseUp(gc.MouseButtonLeft, x, y)
	tap(d, gc.KeyC, gc.ModControl|gc.ModShift)
	if got := d.app.(*fakeWindow).clipboard; got != "hola" {
		t.Fatalf("copied %q", got)
	}
	tap(d, gc.KeyV, gc.ModControl|gc.ModShift)
	if got := <-tab.input; got.Text != "hola" || !got.Paste {
		t.Fatalf("pasted %+v", got)
	}
}

func TestClosingTheWindowAsksWhileSessionsRun(t *testing.T) {
	d := testDesktop(t)
	window := d.app.(*fakeWindow)
	d.addTerminal(idleTerminal().Terminal)
	d.requestWindowClose()
	frame(d)
	if window.closed || d.tool == nil {
		t.Fatal("the window closed without asking")
	}
	tap(d, gc.KeyEscape, 0)
	if window.closed {
		t.Fatal("Escape closed the window")
	}
	d.requestWindowClose()
	frame(d)
	tabTo(t, d, &d.tool.focus, "submit")
	tap(d, gc.KeyEnter, 0)
	if !window.closed {
		t.Fatal("confirming did not close the window")
	}
}

func TestFontSizeButtonIsSaved(t *testing.T) {
	configDir(t)
	d := testDesktop(t)
	before := d.fonts.cellWidth
	d.openSettings()
	frame(d)
	tabTo(t, d, &d.tool.focus, "larger")
	tap(d, gc.KeyEnter, 0)
	saved, err := config.Load[config.Settings]("terminal.json")
	if err != nil || saved.FontSize != 15 || d.fonts.cellWidth <= before {
		t.Fatalf("saved %d px, err = %v, cell %v → %v", saved.FontSize, err, before, d.fonts.cellWidth)
	}
}

func TestMacroReachesTheTerminalAfterConfirming(t *testing.T) {
	configDir(t)
	d := testDesktop(t)
	tab := idleTerminal()
	d.addTerminal(tab.Terminal)
	d.editMacro(-1)
	frame(d)
	typeText(d, "disco")
	tabTo(t, d, &d.tool.focus, "command")
	typeText(d, "df -h")
	tap(d, gc.KeyEnter, 0)
	if saved, err := config.Load[[]config.Macro]("macros.json"); err != nil || len(saved) != 1 || saved[0] != (config.Macro{Name: "disco", Command: "df -h"}) {
		t.Fatalf("saved macros = %+v, err = %v", saved, err)
	}
	d.macrosSidebar = true
	frame(d)
	click(d, gc.MouseButtonLeft, 60, 151+sidebarShift+20)
	if d.tool == nil || len(tab.input) != 0 {
		t.Fatal("the macro was not offered for confirmation")
	}
	tap(d, gc.KeyEnter, 0)
	if got := <-tab.input; got.Text != "df -h\r" {
		t.Fatalf("sent %+v", got)
	}
}
