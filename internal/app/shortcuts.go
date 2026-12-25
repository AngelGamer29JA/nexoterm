package app

import (
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/config"
)

// command identifies an action that has a keyboard shortcut.
type command int

const (
	cmdPalette command = iota
	cmdNewSession
	cmdSidebar
	cmdSettings
	cmdNewTerminal
	cmdCloseTab
	cmdFindProfile
	cmdCopy
	cmdPaste
)

type shortcut struct {
	label string // as menus and the help dialog show it
	key   gc.Key
	// plain shortcuts only need Ctrl, the others Ctrl+Shift.
	plain bool
	// short is a second key, with Ctrl alone, that only works when no terminal
	// has the keyboard.
	short gc.Key
	// overText shortcuts take precedence over text fields and menus.
	overText bool
	run      func(*desktop)
}

// shortcuts is the only place where application shortcuts are defined. It is
// filled in init because some actions show the table itself.
var shortcuts map[command]shortcut

func init() {
	newSession := func(d *desktop) { d.menu = nil; d.connect("SSH") }
	shortcuts = map[command]shortcut{
		cmdPalette:     {label: "Ctrl+Mayús+P", key: gc.KeyP, short: gc.KeyK, run: (*desktop).commandPalette},
		cmdNewSession:  {label: "Ctrl+Mayús+N", key: gc.KeyN, short: gc.KeyN, run: newSession},
		cmdSidebar:     {label: "Ctrl+Mayús+B", key: gc.KeyB, short: gc.KeyB, overText: true, run: (*desktop).toggleSidebar},
		cmdSettings:    {label: "Ctrl+,", key: gc.KeyComma, plain: true, overText: true, run: (*desktop).openSettings},
		cmdNewTerminal: {label: "Ctrl+Mayús+T", key: gc.KeyT, run: func(d *desktop) { d.open("Local", config.Profile{}) }},
		cmdCloseTab:    {label: "Ctrl+Mayús+W", key: gc.KeyW, run: (*desktop).closeActiveTab},
		cmdFindProfile: {label: "Ctrl+Mayús+F", key: gc.KeyF, run: (*desktop).focusProfileSearch},
		cmdCopy:        {label: "Ctrl+Mayús+C", key: gc.KeyC, run: (*desktop).copySelection},
		cmdPaste:       {label: "Ctrl+Mayús+V", key: gc.KeyV, run: (*desktop).pasteTerminal},
	}
}

func (c command) keys() string { return shortcuts[c].label }

// runShortcut handles a key press if it is a shortcut. overText selects the
// ones that go before text fields and menus, and the rest otherwise.
func (d *desktop) runShortcut(e gc.KeyEvent, overText bool) bool {
	if !e.Mods.HasControl() || overText && e.Mods.HasAlt() || d.form != nil || d.tool != nil {
		return false
	}
	shift := e.Mods.HasShift()
	for _, s := range shortcuts {
		full := e.Key == s.key && (shift || s.plain)
		short := overText && s.short != 0 && e.Key == s.short && !shift && !d.terminalHasKeyboard()
		if short || full && s.overText == overText {
			s.run(d)
			return true
		}
	}
	return false
}
