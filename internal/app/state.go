package app

import (
	uv "github.com/charmbracelet/ultraviolet"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

// workspace holds the open tabs and how they are laid out.
type workspace struct {
	tabs      []*session.Terminal
	active    int
	home      bool
	layout    paneLayout
	multiExec bool

	// What the last frame drew.
	panes []paneTarget
	grid  rect
	last  session.View
}

func (w *workspace) current() *session.Terminal {
	if w.home || len(w.tabs) == 0 {
		return nil
	}
	return w.tabs[w.active]
}

func (w *workspace) closeTab(index int) {
	w.panes = w.panes[:0]
	w.tabs[index].Close()
	copy(w.tabs[index:], w.tabs[index+1:])
	w.tabs[len(w.tabs)-1] = nil
	w.tabs = w.tabs[:len(w.tabs)-1]
	if index < w.active {
		w.active--
	}
	w.active = max(0, min(w.active, len(w.tabs)-1))
	if len(w.tabs) == 0 {
		w.home = true
	}
}

func (w *workspace) runningSessions() int {
	running := 0
	for _, t := range w.tabs {
		if !t.Finished.Load() {
			running++
		}
	}
	return running
}

type sidebarSection int

const (
	showSessions sidebarSection = iota
	showFiles
	showMacros
)

type sidebar struct {
	sidebarHidden bool
	section       sidebarSection
	profileQuery  ui.TextInput
	searching     bool
	firstProfile  int
	closedFolders map[string]bool
	macroOffset   int
}

// quickConnect is the address bar of the home view.
type quickConnect struct {
	quick      ui.TextInput
	quickFocus bool
	quickError string
}

// overlays are drawn over the workspace and take its input.
type overlays struct {
	form           *connection
	tool           *utilityDialog
	menu           *ui.Menu
	titleMenu      int // 1 + the open title bar menu, or 0
	contextPopup   *x11Popup
	pendingContext func(float64, float64)
}

type hit struct {
	rect
	action func()
}

// pointer holds the mouse position and the areas that react to it. Every
// frame registers the areas again.
type pointer struct {
	hoverX, hoverY float64
	hits           []hit
	contextTargets []contextTarget
	textTargets    []textTarget
	textDrag       *textTarget
	textCursor     bool
	mods           gc.Modifiers

	// The program that receives the mouse while a button is held, and the last
	// position it was told about.
	mouseOwner *session.Terminal
	mouseSent  uv.Mouse
}

// clearTargets also lets a dialog cover the areas drawn below it.
func (p *pointer) clearTargets() {
	p.hits = p.hits[:0]
	p.contextTargets = p.contextTargets[:0]
	p.textTargets = p.textTargets[:0]
}
