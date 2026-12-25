package app

import (
	"fmt"

	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/ui"
)

const (
	titleHeight       = 36
	windowButtonWidth = 44
	menuBarEnd        = 337
)

var chromeMenus = []string{"Archivo", "Ver", "Herramientas", "Ayuda"}
var chromeMenuWidths = []float64{55, 36, 86, 48}

func chromeMenuRect(i int) rect {
	x := 111.0
	for _, width := range chromeMenuWidths[:i] {
		x += width
	}
	return ui.Bounds(x, 5, chromeMenuWidths[i], 26)
}

func (d *desktop) chromeSearch() rect {
	end := d.width
	if d.customChrome {
		end -= 3 * windowButtonWidth
	}
	width := min(320, end-menuBarEnd-26)
	if width < 140 {
		return rect{}
	}
	x := max(menuBarEnd+12, (d.width-width)/2+76)
	return ui.Bounds(min(x, end-width-9), 6, width, 24)
}

func (d *desktop) titleHitTest(x, y float64) gc.HitTestResult {
	const rim = 5
	right, bottom := x >= d.width-rim, y >= d.height-rim
	left, top := x < rim, y < rim
	if !d.app.IsMaximized() {
		switch {
		case top && left:
			return gc.HitTestResizeNW
		case top && right:
			return gc.HitTestResizeNE
		case bottom && left:
			return gc.HitTestResizeSW
		case bottom && right:
			return gc.HitTestResizeSE
		case top:
			return gc.HitTestResizeN
		case bottom:
			return gc.HitTestResizeS
		case left:
			return gc.HitTestResizeW
		case right:
			return gc.HitTestResizeE
		}
	}
	if y >= titleHeight {
		return gc.HitTestClient
	}
	for i := range chromeMenus {
		if chromeMenuRect(i).Contains(x, y) {
			return gc.HitTestClient
		}
	}
	if d.chromeSearch().Contains(x, y) || x >= d.width-3*windowButtonWidth {
		return gc.HitTestClient
	}
	return gc.HitTestCaption
}

func (d *desktop) chromeStyle() ui.Style {
	style := d.style
	style.Radius = 6
	style.Body, style.Strong = d.fonts.label, d.fonts.chrome
	if d.light {
		style.Background = ui.RGB(0xfafafa)
		style.Card = ui.RGB(0xffffff)
		style.Accent = ui.RGB(0xe4e4e7)
	} else {
		style.Background = ui.RGB(0x18181b)
		style.Card = ui.RGB(0x18181b)
		style.Accent = ui.RGB(0x27272a)
		style.Border = ui.RGB(0x27272a)
	}
	return style
}

func (d *desktop) drawTitlebar(g *gg.Context) {
	s := d.chromeStyle()
	fill := d.style.Background
	if d.light {
		fill = ui.RGB(0xf4f4f5)
	}
	ui.Fill(g, ui.Bounds(0, 0, d.width, titleHeight), 0, fill)
	s.Separator(g, 0, titleHeight-.5, d.width, titleHeight-.5)
	ui.Fill(g, ui.Bounds(10, 8, 20, 20), 5, s.Primary)
	ui.Icon(g, "terminal", 12, 10, s.PrimaryForeground)
	ui.Label(g, d.fonts.chrome, "NexoTerm", 38, 22, s.Foreground)
	for i, label := range chromeMenus {
		r := chromeMenuRect(i)
		active := d.menu != nil && d.titleMenu == i+1
		if active || r.Contains(d.hoverX, d.hoverY) {
			ui.Fill(g, r, 4, s.Hover)
		}
		fg := s.MutedForeground
		if active || r.Contains(d.hoverX, d.hoverY) {
			fg = s.Foreground
		}
		ui.Label(g, d.fonts.label, label, r.X+8, r.Y+17, fg)
		d.hits = append(d.hits, hit{r, func() { d.toggleTitleMenu(i) }})
	}

	if r := d.chromeSearch(); r.W > 0 {
		s.Panel(g, r, 6)
		ui.Icon(g, "search", r.X+8, r.Y+4, s.MutedForeground)
		title := "Espacio de trabajo NexoTerm"
		if t := d.current(); t != nil {
			title = t.Title
			if t.Profile.Host != "" {
				title += " — " + t.Profile.Host
			}
		}
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, title, r.W-134), r.X+28, r.Y+16, s.Foreground)
		hint := ui.Bounds(r.X+r.W-91, r.Y+3, 84, 18)
		ui.Fill(g, hint, 4, s.Hover)
		ui.Label(g, d.fonts.monoSmall, "Ctrl+Mayús+P", hint.X+5, hint.Y+12, s.MutedForeground)
		d.hits = append(d.hits, hit{r, d.commandPalette})
	}

	if !d.customChrome {
		return
	}
	d.drawWindowButton(g, 0, "minus", d.app.Minimize)
	glyph := "square"
	if d.app.IsMaximized() {
		glyph = "restore"
	}
	d.drawWindowButton(g, 1, glyph, d.app.Maximize)
	d.drawWindowButton(g, 2, "close", d.requestWindowClose)
}

func (d *desktop) drawWindowButton(g *gg.Context, index int, glyph string, fn func()) {
	r := ui.Bounds(d.width-float64(3-index)*windowButtonWidth, 0, windowButtonWidth, titleHeight)
	fg := d.style.MutedForeground
	if r.Contains(d.hoverX, d.hoverY) {
		bg := d.style.Hover
		fg = d.style.Foreground
		if index == 2 {
			bg = ui.RGB(0xc42b35)
			fg = ui.RGB(0xffffff)
		}
		ui.Fill(g, r, 0, bg)
	}
	ui.Icon(g, glyph, r.X+(r.W-16)/2, r.Y+10, fg)
	d.hits = append(d.hits, hit{r, fn})
}

func (d *desktop) toggleTitleMenu(i int) {
	if d.menu != nil && d.titleMenu == i+1 {
		d.menu = nil
		d.titleMenu = 0
		return
	}
	d.openTitleMenu(i)
}

func (d *desktop) openTitleMenu(i int) {
	r := chromeMenuRect(i)
	d.displayMenu(r.X, r.Y+r.H+3, "", d.chromeMenuItems(i))
	d.titleMenu = i + 1
	d.menu.Compact = true
}

func (d *desktop) chromeMenuItems(i int) []ui.MenuItem {
	switch i {
	case 0:
		return []ui.MenuItem{
			action("", "Nueva sesión…", "Ctrl+Mayús+N", func() { d.connect("SSH") }),
			action("", "Inicio rápido", "", d.openHome),
			{},
			action("", "Ajustes", "Ctrl+,", d.openSettings),
			action("", "Cerrar ventana", "Alt+F4", d.requestWindowClose),
		}
	case 1:
		sidebar := "Ocultar barra lateral"
		if d.sidebarHidden {
			sidebar = "Mostrar barra lateral"
		}
		theme := "Tema claro"
		if d.light {
			theme = "Tema oscuro"
		}
		return []ui.MenuItem{
			action("", sidebar, "Ctrl+Mayús+B", d.toggleSidebar),
			action("", theme, "", func() { d.setTheme(!d.light) }),
			{},
			action("", "1 panel", "", func() { d.layout = singlePane }),
			action("", "2 columnas", "", func() { d.layout = twoColumns }),
			action("", "2 filas", "", func() { d.layout = twoRows }),
			action("", "Cuadrícula de 4", "", func() { d.layout = fourPanes }),
		}
	case 2:
		multi := "Activar MultiExec"
		if d.multiExec {
			multi = "Desactivar MultiExec"
		}
		x11 := "Activar reenvío X11"
		if d.settings.X11 {
			x11 = "Desactivar reenvío X11"
		}
		return []ui.MenuItem{
			action("", "Túneles SSH", "", d.openTunnels),
			action("", multi, "", d.toggleMultiExec),
			action("", x11, "", d.toggleX11),
			{},
			action("", "Paleta de comandos", "Ctrl+Mayús+P", d.commandPalette),
		}
	default:
		return []ui.MenuItem{
			action("", "Atajos de teclado", "", d.showShortcuts),
			action("", "Acerca de NexoTerm", "", d.showAbout),
		}
	}
}

func (d *desktop) toggleSidebar() {
	d.sidebarHidden = !d.sidebarHidden
	d.searching = false
}

func (d *desktop) toggleMultiExec() {
	d.multiExec = !d.multiExec
	if d.multiExec && d.home {
		d.status = "MultiExec activado. Abre terminales y elige los paneles."
	}
}

func (d *desktop) toggleX11() {
	d.settings.X11 = !d.settings.X11
	d.saveTerminalSettings()
}

func (d *desktop) openHome() {
	d.home = true
	d.layout = singlePane
	d.quickFocus = false
}

func (d *desktop) requestWindowClose() {
	running := d.runningSessions()
	if running == 0 {
		d.app.Close()
		return
	}
	tool := &utilityDialog{title: "Cerrar NexoTerm", detail: fmt.Sprintf("Se cerrarán %d sesiones de esta ventana.", running), submit: "Cerrar ventana"}
	tool.primary = d.app.Close
	d.showTool(tool)
}

func (d *desktop) showAbout() {
	d.showTool(&utilityDialog{title: "NexoTerm", detail: "Terminal GoGPU · " + d.version + " · licencia MIT", submit: "Cerrar", primary: func() { d.tool = nil }})
}

func (d *desktop) showShortcuts() {
	tool := &utilityDialog{title: "Atajos de teclado", height: 284, submit: "Cerrar", primary: func() { d.tool = nil }}
	tool.body = func(g *gg.Context, r rect) {
		for i, pair := range [][2]string{{"Nueva sesión", "Ctrl+Mayús+N"}, {"Paleta de comandos", "Ctrl+Mayús+P"}, {"Barra lateral", "Ctrl+Mayús+B"}, {"Ajustes", "Ctrl+,"}} {
			y := r.Y + float64(i)*31
			ui.Label(g, d.fonts.body, pair[0], r.X, y+16, d.style.Foreground)
			d.style.Kbd(g, pair[1], r.X+r.W-110, y)
		}
	}
	d.showTool(tool)
}

func (d *desktop) runningSessions() int {
	running := 0
	for _, t := range d.tabs {
		if !t.Finished.Load() {
			running++
		}
	}
	return running
}
