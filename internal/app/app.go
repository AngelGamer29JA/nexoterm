package app

import (
	"bytes"
	"image/png"
	"log"
	"os"
	"strings"
	"unicode"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

type rect = ui.Rect

// desktop is the whole window. Its parts are embedded, and each one owns the
// state of one area.
type desktop struct {
	workspace
	sidebar
	quickConnect
	overlays
	pointer

	app           window
	version       string
	customChrome  bool
	canvas        *ggcanvas.Canvas
	fonts         fonts
	fallback      *fallbackFonts
	style         ui.Style
	light         bool
	settings      config.Settings
	profiles      []config.Profile
	macros        []config.Macro
	status        string
	inputMeasure  *gg.Context
	suppressText  bool
	width, height float64
}

// Run opens the window and blocks until it closes. icon is a PNG.
func Run(version string, icon []byte) error {
	customChrome := os.Getenv("DISPLAY") != "" && os.Getenv("WAYLAND_DISPLAY") == ""
	options := gogpu.DefaultConfig().WithTitle("NexoTerm").
		WithAppName("nexoterm").WithSize(1230, 830).WithMinSize(720, 540).WithFrameless(customChrome)
	if picture, err := png.Decode(bytes.NewReader(icon)); err == nil {
		options = options.WithIcon(picture)
	}
	app := gogpu.NewApp(options)
	faces, err := loadFonts()
	if err != nil {
		return err
	}
	d := &desktop{app: app, version: version, fonts: faces, width: 1230, height: 830, home: true, customChrome: customChrome,
		fallback: &fallbackFonts{find: systemFont, found: app.RequestRedraw}}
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
	d.applyTheme(config.LightTheme())
	d.loadConfig()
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
	// These run before the simpler mouse callbacks for the same event.
	if pointer, ok := events.(gpucontext.PointerEventSource); ok {
		pointer.OnPointer(func(e gpucontext.PointerEvent) { d.mods = e.Modifiers })
	}
	if scroll, ok := events.(gpucontext.ScrollEventSource); ok {
		scroll.OnScrollEvent(func(e gpucontext.ScrollEvent) { d.mods = e.Modifiers })
	}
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
			t.Close()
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
			d.open("Local", config.Profile{})
		}
		if cw, ch := d.canvas.Size(); cw != w || ch != h {
			if err := d.canvas.Resize(w, h); err != nil {
				log.Print(err)
				return
			}
		}
		if err := d.canvas.Draw(func(gc *gg.Context) { d.draw(gc) }); err != nil {
			log.Print(err)
			return
		}
		// Present the composed 2D canvas through the GoGPU Vulkan surface.
		if err := d.canvas.Render(target.RenderTarget()); err != nil {
			log.Print(err)
		}
	})
	return app.Run()
}

func (d *desktop) open(mode string, p config.Profile) {
	if !d.canOpen() {
		return
	}
	panes := d.paneRects()
	cols, rows := d.gridSize(terminalGrid(panes[0]))
	t, err := session.Open(mode, p, d.settings.X11, cols, rows, d.app.RequestRedraw)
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

func (d *desktop) closeActiveTab() {
	if !d.home && len(d.tabs) != 0 {
		d.closeTab(d.active)
	}
}

func (d *desktop) addTerminal(t *session.Terminal) {
	d.tabs = append(d.tabs, t)
	d.selectTab(len(d.tabs) - 1)
	d.status = ""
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
		if t := d.current(); t != nil && !t.ShowingFiles() && clean != "" {
			d.send(t, session.Input{Text: clean})
		}
	}
	d.app.RequestRedraw()
}
