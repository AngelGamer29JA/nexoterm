package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strings"
	"unicode"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/ui"
)

const version = "0.1.0"

//go:embed packaging/nexoterm.png
var appIcon []byte

type rect = ui.Rect

type hit struct {
	rect
	action func()
}

type connection struct {
	editIndex     int
	confirmDelete bool
	mode          string
	fields        [5]ui.TextInput // host, user, port, name, folder
	focus         ui.FocusOrder
	error         string
	invalid       string
}

type desktop struct {
	app            *gogpu.App
	customChrome   bool
	titleMenu      int
	canvas         *ggcanvas.Canvas
	fonts          fonts
	style          ui.Style
	light          bool
	tabs           []*terminal
	active         int
	home           bool
	sidebarHidden  bool
	filesSidebar   bool
	macrosSidebar  bool
	macros         []commandMacro
	macroOffset    int
	tool           *utilityDialog
	settings       terminalSettings
	multiExec      bool
	quick          ui.TextInput
	quickFocus     bool
	quickError     string
	layout         paneLayout
	panes          []paneTarget
	profiles       []profile
	form           *connection
	hits           []hit
	contextTargets []contextTarget
	menu           *ui.Menu
	contextPopup   *x11Popup
	pendingContext func(float64, float64)
	hoverX, hoverY float64
	grid           rect
	last           terminalView
	status         string
	firstProfile   int
	closedFolders  map[string]bool
	profileQuery   ui.TextInput
	textTargets    []textTarget
	textDrag       *textTarget
	textCursor     bool
	inputMeasure   *gg.Context
	searching      bool
	suppressText   bool
	width, height  float64
}

func main() {
	printVersion := flag.Bool("version", false, "muestra la versión")
	flag.Parse()
	if *printVersion {
		fmt.Printf("NexoTerm %s (MIT)\n", version)
		return
	}
	customChrome := os.Getenv("DISPLAY") != "" && os.Getenv("WAYLAND_DISPLAY") == ""
	config := gogpu.DefaultConfig().WithTitle("NexoTerm").
		WithAppName("nexoterm").WithSize(1230, 830).WithMinSize(720, 540).WithFrameless(customChrome)
	if icon, err := png.Decode(bytes.NewReader(appIcon)); err == nil {
		config = config.WithIcon(icon)
	}
	app := gogpu.NewApp(config)
	faces, err := loadFonts()
	if err != nil {
		log.Fatal(err)
	}
	d := &desktop{app: app, fonts: faces, width: 1230, height: 830, home: true, customChrome: customChrome}
	if customChrome {
		app.SetHitTestCallback(func(x, y float64) gpucontext.HitTestResult {
			hit := d.titleHitTest(x, y)
			if hit != gpucontext.HitTestClient {
				// X11 implicitly grabs the pointer on button-down. Release
				// that grab before GoGPU asks the WM to take over the drag.
				app.SetCursorMode(gpucontext.CursorModeConfined)
				app.SetCursorMode(gpucontext.CursorModeNormal)
			}
			return hit
		})
	}
	d.inputMeasure = gg.NewContext(1, 1)
	d.inputMeasure.SetFont(faces.body)
	d.style = ui.Style{Theme: ui.Dark(), Body: faces.body, Strong: faces.bold, Small: faces.label}
	d.loadTheme()
	d.loadUtilities()
	d.profiles, err = loadProfiles()
	if err != nil {
		d.status = "No se pudieron cargar los perfiles: " + err.Error()
	}
	events := app.EventSource()
	events.OnKeyPress(d.key)
	events.OnTextInput(func(text string) {
		if !d.suppressText {
			d.textInput(text)
		}
	})
	events.OnKeyRelease(func(gpucontext.KeyEvent) { d.suppressText = false })
	events.OnFocus(func(focused bool) {
		d.suppressText = false
		if !focused {
			d.textDrag = nil
		}
	})
	events.OnMousePress(d.mouseDown)
	events.OnMouseRelease(d.mouseUp)
	events.OnMouseMove(d.mouseMove)
	events.OnScroll(d.scroll)
	app.OnUpdate(func(float64) { d.pollContextPopup() })
	app.OnClose(func() {
		if d.contextPopup != nil {
			d.contextPopup.close()
		}
		for _, t := range d.tabs {
			t.close()
		}
		if d.canvas != nil {
			_ = d.canvas.Close()
			d.canvas = nil
		}
	})
	app.OnDraw(func(target *gogpu.Context) {
		w, h := app.Size()
		if w <= 0 || h <= 0 {
			return
		}
		d.width, d.height = float64(w), float64(h)
		if d.canvas == nil {
			var err error
			d.canvas, err = ggcanvas.NewWithScale(app.GPUContextProvider(), w, h, app.ScaleFactor())
			if err != nil {
				log.Printf("No se pudo crear el lienzo: %v", err)
				app.Quit()
				return
			}
			d.open("Local", profile{})
		}
		if cw, ch := d.canvas.Size(); cw != w || ch != h {
			if err := d.canvas.Resize(w, h); err != nil {
				log.Print(err)
				return
			}
		}
		d.hits = d.hits[:0]
		d.contextTargets = d.contextTargets[:0]
		d.textTargets = d.textTargets[:0]
		d.panes = d.panes[:0]
		if err := d.canvas.Draw(func(gc *gg.Context) { d.draw(gc) }); err != nil {
			log.Print(err)
			return
		}
		// Present the composed 2D canvas through the GoGPU Vulkan surface.
		if err := d.canvas.Render(target.RenderTarget()); err != nil {
			log.Print(err)
		}
	})
	if err := app.Run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func (d *desktop) current() *terminal {
	if d.home || len(d.tabs) == 0 {
		return nil
	}
	return d.tabs[d.active]
}

func (d *desktop) open(mode string, p profile) {
	if !d.canOpen() {
		return
	}
	panes := d.paneRects()
	cols, rows := d.gridSize(terminalGrid(panes[0]))
	var t *terminal
	var err error
	if mode == "Archivos" {
		t, err = openFileBrowser(p, cols, rows, d.app.RequestRedraw)
	} else if mode == "RDP" || mode == "Serial" {
		t, err = d.openOptionalProtocol(mode, p, cols, rows)
	} else if mode == "SSH" {
		program, args := p.command(mode)
		if err = p.validate(); err == nil {
			option := "-x"
			if d.settings.X11 {
				option = "-X"
			}
			t, err = startProgram(mode, p, program, append([]string{option}, args...), cols, rows, d.app.RequestRedraw)
		}
	} else {
		t, err = startTerminal(mode, p, cols, rows, d.app.RequestRedraw)
	}
	if err != nil {
		d.status = err.Error()
		return
	}
	d.addTerminal(t)
}

func (d *desktop) canOpen() bool {
	if len(d.tabs) < 24 {
		return true
	}
	d.status = "Cierra una pestaña antes de abrir otra (máximo 24)."
	return false
}

func (d *desktop) addTerminal(t *terminal) {
	d.tabs = append(d.tabs, t)
	d.selectTab(len(d.tabs) - 1)
	d.status = ""
}

func (d *desktop) closeTab(index int) {
	d.panes = d.panes[:0]
	d.tabs[index].close()
	copy(d.tabs[index:], d.tabs[index+1:])
	d.tabs[len(d.tabs)-1] = nil
	d.tabs = d.tabs[:len(d.tabs)-1]
	if index < d.active {
		d.active--
	}
	d.active = max(0, min(d.active, len(d.tabs)-1))
	if len(d.tabs) == 0 {
		d.home = true
	}
}

func (d *desktop) connect(mode string) {
	d.searching = false
	d.quickFocus = false
	d.form = &connection{mode: mode, editIndex: -1}
	d.form.focus.Set(formInputs[0])
}

func (d *desktop) submit(save, open bool) {
	f := d.form
	p := profile{
		Host: strings.TrimSpace(f.fields[0].Value()), User: strings.TrimSpace(f.fields[1].Value()),
		Port: strings.TrimSpace(f.fields[2].Value()), Name: strings.TrimSpace(f.fields[3].Value()), Folder: strings.TrimSpace(f.fields[4].Value()), Mode: f.mode,
	}
	if field, err := p.invalidField(); err != nil {
		f.invalid = field
		f.focus.Set(field)
		f.error = err.Error()
		return
	}
	if !save {
		d.open(f.mode, p)
		if d.status != "" {
			f.error = d.status
			return
		}
		d.form = nil
		return
	}
	if p.Name == "" {
		p.Name = p.Host
	}
	profiles := append([]profile(nil), d.profiles...)
	index := f.editIndex
	if index < 0 {
		index = len(profiles)
	}
	for i, existing := range profiles {
		if i != index && strings.EqualFold(existing.Name, p.Name) {
			f.error = "Ya existe un perfil con ese nombre"
			f.invalid = "name"
			f.focus.Set("name")
			return
		}
	}
	if index == len(profiles) {
		profiles = append(profiles, p)
	} else {
		profiles[index] = p
	}
	if err := writeProfiles(profiles); err != nil {
		f.error = "No se pudo guardar el perfil: " + err.Error()
		return
	}
	d.profiles = profiles
	d.profileQuery = ui.TextInput{}
	d.firstProfile = 0
	delete(d.closedFolders, p.Folder)
	d.status = "Perfil guardado: " + p.Name
	d.form = nil
	if open {
		d.open(f.mode, p)
	}
}

func (d *desktop) removeProfile(index int) {
	profiles := append([]profile(nil), d.profiles[:index]...)
	profiles = append(profiles, d.profiles[index+1:]...)
	if err := writeProfiles(profiles); err != nil {
		d.status = err.Error()
		return
	}
	d.status = "Perfil eliminado: " + d.profiles[index].Name
	d.profiles = profiles
	d.firstProfile = min(d.firstProfile, max(0, len(profiles)-d.visibleProfiles()))
}

func (d *desktop) textInput(s string) {
	if field, limit := d.focusedText(); field != nil {
		if field.Insert(s, limit) {
			d.textChanged()
		}
	} else if d.menu == nil && d.tool == nil {
		clean := strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, s)
		if t := d.current(); t != nil && !t.showingFiles() && clean != "" {
			t.send(terminalInput{text: clean})
		}
	}
	d.app.RequestRedraw()
}

func (d *desktop) matchingProfiles() []int {
	var matches []int
	filter := strings.ToLower(strings.TrimSpace(d.profileQuery.Value()))
	for i, p := range d.profiles {
		if strings.Contains(strings.ToLower(p.Name+" "+p.Host+" "+p.User+" "+p.Folder), filter) {
			matches = append(matches, i)
		}
	}
	return matches
}

func (t *terminal) showingFiles() bool {
	return t.browser != nil && t.browser.snapshot().dir != ""
}
