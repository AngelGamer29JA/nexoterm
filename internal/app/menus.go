package app

import (
	"log"

	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

type contextTarget struct {
	rect
	title string
	items func() []ui.MenuItem
}

func action(icon, title, shortcut string, fn func()) ui.MenuItem {
	return ui.MenuItem{Icon: icon, Title: title, Shortcut: shortcut, Action: fn}
}

func (d *desktop) newItems() []ui.MenuItem {
	return []ui.MenuItem{
		action("terminal", "Terminal local", "Ctrl+Mayús+T", func() { d.open("Local", config.Profile{}) }),
		action("link", "Conexión SSH", "Ctrl+Mayús+N", func() { d.connect("SSH") }),
		action("folder", "Explorador SFTP", "", func() { d.connect("Archivos") }),
		action("terminal", "Consola SFTP", "", func() { d.connect("SFTP") }),
		action("link", "Túneles SSH", "", d.openTunnels),
		action("panel", "Escritorio remoto RDP", "", func() { d.connect("RDP") }),
		action("terminal", "Consola serial", "", func() { d.connect("Serial") }),
	}
}

func (d *desktop) displayMenu(x, y float64, title string, entries []ui.MenuItem) {
	d.titleMenu = 0
	d.menu = ui.NewMenu(title, x, y, entries)
	d.searching = false
	d.quickFocus = false
}

func (d *desktop) openContextMenu(x, y float64, title string, entries []ui.MenuItem, keyboard bool) {
	d.displayMenu(x, y, title, entries)
	if !d.customChrome {
		return
	}
	if d.contextPopup != nil {
		d.contextPopup.close()
		d.contextPopup = nil
	}
	popup, err := openX11Popup(d.style.Theme, d.menu, d.app.ScaleFactor(), keyboard, d.app.RequestRedraw)
	if err != nil {
		log.Printf("Menú contextual integrado: %v", err)
		return
	}
	d.menu = nil
	d.contextPopup = popup
}

func (d *desktop) pollContextPopup() {
	if d.contextPopup == nil {
		return
	}
	select {
	case result := <-d.contextPopup.result:
		d.contextPopup = nil
		if result.err != nil {
			log.Printf("Menú contextual: %v", result.err)
		}
		if result.action != nil {
			result.action()
		}
		d.app.RequestRedraw()
	default:
	}
}

func (d *desktop) commandPalette() {
	items := d.newItems()
	items = append(items, action("search", "Buscar perfiles", "Ctrl+Mayús+F", d.focusProfileSearch))
	if t := d.current(); t != nil {
		items = append(items, d.tabItems(d.active)...)
	}
	items = append(items,
		action("sun", "Cambiar tema", "", func() { d.setTheme(!d.light) }),
		action("panel", "Ajustes", "", d.openSettings),
		action("command", "Preparar MultiExec", "", func() { d.composeCommand("", true) }),
		action("terminal", "Nueva macro", "", func() { d.editMacro(-1) }),
	)
	d.titleMenu = 0
	d.menu = ui.NewCommand("Buscar un comando", "No hay comandos que coincidan", items)
	d.searching = false
	d.quickFocus = false
}

func (d *desktop) profileItems(i int) []ui.MenuItem {
	p := d.profiles[i]
	if p.Mode == "RDP" || p.Mode == "Serial" {
		return []ui.MenuItem{
			action("terminal", "Abrir sesión", "", func() { d.open(p.Mode, p) }),
			action("edit", "Editar perfil", "", func() { d.editProfile(i) }),
			action("copy", "Copiar destino", "", func() { d.copyText(p.Host) }),
		}
	}
	return []ui.MenuItem{
		action("link", "Abrir SSH", "", func() { d.open("SSH", p) }),
		action("folder", "Explorar archivos", "", func() { d.open("Archivos", p) }),
		action("terminal", "Abrir consola SFTP", "", func() { d.open("SFTP", p) }),
		{},
		action("edit", "Editar perfil", "", func() { d.editProfile(i) }),
		action("copy", "Copiar host", "", func() { d.copyText(p.Host) }),
	}
}

func (d *desktop) tabItems(i int) []ui.MenuItem {
	t := d.tabs[i]
	var items []ui.MenuItem
	if t.Tunnel != nil {
		items = append(items, action("link", "Administrar túneles", "", d.openTunnels))
	} else {
		items = append(items, action("refresh", "Abrir otra sesión", "", func() { d.open(t.Mode, t.Profile) }))
	}
	if t.Mode == "SSH" || t.Mode == "SFTP" {
		items = append(items, action("folder", "Explorar archivos", "", func() { d.open("Archivos", t.Profile) }))
	}
	items = append(items, ui.MenuItem{}, ui.MenuItem{Icon: "close", Title: "Cerrar pestaña", Shortcut: "Ctrl+Mayús+W", Destructive: true, Action: func() { d.closeTab(i) }})
	return items
}

func (d *desktop) terminalItems(t *session.Terminal) []ui.MenuItem {
	items := []ui.MenuItem{
		action("copy", "Copiar selección", "Ctrl+Mayús+C", nil),
		action("paste", "Pegar", "Ctrl+Mayús+V", nil),
		{},
		action("down", "Volver al final", "", nil),
	}
	if t.SelStart >= 0 {
		items[0].Action = d.copySelection
	}
	if !t.Finished.Load() {
		items[1].Action = d.pasteTerminal
	}
	if t.Mode == "SSH" || t.Mode == "SFTP" {
		items = append(items, action("folder", "Abrir archivos", "", func() { d.open("Archivos", t.Profile) }))
	}
	if t.Offset > 0 {
		items[3].Action = func() { d.scrollTerminal(-t.Offset) }
	}
	return items
}

func (d *desktop) editProfile(i int) {
	p := d.profiles[i]
	d.form = &connection{mode: p.DefaultMode(), editIndex: i, fields: [5]ui.TextInput{ui.NewTextInput(p.Host), ui.NewTextInput(p.User), ui.NewTextInput(p.Port), ui.NewTextInput(p.Name), ui.NewTextInput(p.Folder)}}
	d.form.focus.Set(formInputs[0])
}

func (d *desktop) copyText(text string) {
	if err := d.app.ClipboardWrite(text); err != nil {
		d.status = err.Error()
	} else {
		d.status = "Copiado al portapapeles"
	}
}

func (d *desktop) pasteTerminal() {
	if t := d.current(); t != nil && !t.ShowingFiles() {
		if text, err := d.app.ClipboardRead(); err == nil && text != "" {
			d.send(t, session.Input{Text: text, Paste: true})
		}
	}
}

func (d *desktop) menuKey(e gc.KeyEvent) {
	result := d.menu.HandleKey(e)
	if result.Dismiss {
		d.menu = nil
	}
	if result.Action != nil {
		result.Action()
	}
}

func (d *desktop) drawMenu(g *gg.Context) {
	p := d.menu
	if p == nil {
		return
	}
	d.hits = d.hits[:0]
	d.contextTargets = d.contextTargets[:0]
	d.textTargets = d.textTargets[:0]
	layout := d.style.DrawMenu(g, ui.Bounds(0, 0, d.width, d.height), p, d.hoverX, d.hoverY)
	for _, row := range layout.Rows {
		d.hits = append(d.hits, hit{row.Bounds, func() { d.menu = nil; row.Action() }})
	}
	if p.Filterable {
		d.textTargets = append(d.textTargets, textTarget{layout.Search, layout.Text, &p.Query, func() {}})
	}
}
