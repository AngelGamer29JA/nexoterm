package main

import (
	"fmt"
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

type terminalSettings struct {
	FontSize int  `json:"fontSize"`
	X11      bool `json:"x11"`
}

type commandMacro struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

// loadConfig reads the saved settings, macros and profiles. Problems go in a
// dialog, because opening the first tab clears the status bar.
func (d *desktop) loadConfig() {
	var problems []string
	settings, err := readConfig[terminalSettings]("terminal.json")
	if err != nil {
		problems = append(problems, "Ajustes (terminal.json): "+err.Error())
	}
	settings.FontSize = fontSizeOrDefault(settings.FontSize)
	d.settings = settings
	if settings.FontSize != 14 {
		d.applyFontSize(settings.FontSize)
	}
	d.macros, err = readConfig[[]commandMacro]("macros.json")
	if err != nil {
		problems = append(problems, "Macros (macros.json): "+err.Error())
	}
	d.profiles, err = loadProfiles()
	if err != nil {
		problems = append(problems, "Perfiles (sessions.json): "+err.Error())
	}
	if len(problems) > 0 {
		d.showTool(&utilityDialog{
			title:  "Configuración ilegible",
			detail: "Si guardas cambios, el archivo original se conservará como copia.",
			lines:  problems, submit: "Entendido",
			primary: func() { d.tool = nil },
		})
	}
}

func fontSizeOrDefault(size int) int {
	if size < 11 || size > 24 {
		return 14
	}
	return size
}

func (d *desktop) lineHeight() float64 { return float64(fontSizeOrDefault(d.settings.FontSize) + 6) }

func (d *desktop) applyFontSize(size int) bool {
	mono, err := ui.GeistFace(float64(size), true, false)
	if err != nil {
		d.status = err.Error()
		return false
	}
	bold, err := ui.GeistFace(float64(size), true, true)
	if err != nil {
		d.status = err.Error()
		return false
	}
	d.fonts.mono, d.fonts.monoBold = mono, bold
	d.inputMeasure.SetFont(mono)
	d.fonts.cellWidth, _ = d.inputMeasure.MeasureString("M")
	d.inputMeasure.SetFont(d.fonts.body)
	d.settings.FontSize = size
	for _, t := range d.tabs {
		t.selStart, t.selEnd = -1, -1
	}
	return true
}

func (d *desktop) saveTerminalSettings() {
	if err := writeConfig("terminal.json", d.settings); err != nil {
		d.status = err.Error()
	}
}

func (d *desktop) adjustTerminalFont(delta int) {
	size := max(11, min(24, d.settings.FontSize+delta))
	if size != d.settings.FontSize && d.applyFontSize(size) {
		d.saveTerminalSettings()
	}
}

type toolField struct {
	id, label, placeholder string
	input                  ui.TextInput
	limit                  int
}

func newToolField(id, label, placeholder, value string, limit int) *toolField {
	return &toolField{id: id, label: label, placeholder: placeholder, input: ui.NewTextInput(value), limit: limit}
}

type utilityDialog struct {
	title, detail, error, submit string
	fields                       []*toolField
	lines                        []string
	focus                        ui.FocusOrder
	primary                      func()
	body                         func(*gg.Context, rect)
	height                       float64
}

func (d *desktop) showTool(tool *utilityDialog) {
	d.searching, d.quickFocus = false, false
	d.menu = nil
	d.tool = tool
	if len(tool.fields) > 0 {
		tool.focus.Set(tool.fields[0].id)
	} else {
		tool.focus.Set("close")
	}
}

func (d *desktop) toolButton(g *gg.Context, r rect, id, title, icon string, variant ui.Variant, pressed bool, fn func()) {
	tool := d.tool
	d.style.DrawButton(g, r, ui.Button{Text: title, Icon: icon, Variant: variant, State: ui.ControlState{
		Focused: tool.focus.Current() == id, Hovered: r.Contains(d.hoverX, d.hoverY), Pressed: pressed, Disabled: fn == nil,
	}})
	if fn != nil {
		tool.focus.Add(id, fn)
		d.hits = append(d.hits, hit{r, func() { tool.focus.Set(id); fn() }})
	}
}

func (d *desktop) drawTool(g *gg.Context) {
	tool := d.tool
	d.hits = d.hits[:0]
	d.contextTargets = d.contextTargets[:0]
	d.textTargets = d.textTargets[:0]
	tool.focus.Begin()
	height := tool.height
	if height == 0 {
		height = 159 + float64(len(tool.fields))*61 + float64(len(tool.lines))*22
	}
	box := d.style.Dialog(g, ui.Bounds(0, 0, d.width, d.height), 544, height)
	x, y := box.X+24, box.Y
	ui.Label(g, d.fonts.heading, tool.title, x, y+39, d.style.Foreground)
	if tool.detail != "" {
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, tool.detail, box.W-80), x, y+64, d.style.MutedForeground)
	}
	d.toolButton(g, ui.Bounds(box.X+box.W-57, y+15, 33, 32), "close", "", "close", ui.Ghost, false, func() { d.tool = nil })
	bodyY := y + 81
	if tool.body != nil {
		tool.body(g, ui.Bounds(x, bodyY, box.W-48, height-144))
	} else {
		d.drawToolFields(g, tool.fields, x, bodyY, box.W-48)
		for i, line := range tool.lines {
			ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, line, box.W-48), x, bodyY+14+float64(i)*22, d.style.Foreground)
		}
	}
	if tool.error != "" {
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, tool.error, box.W-48), x, y+height-61, d.style.Destructive)
	}
	if tool.primary != nil {
		d.toolButton(g, ui.Bounds(box.X+box.W-173, y+height-47, 149, 32), "submit", tool.submit, "", ui.Default, false, tool.primary)
	}
}

func (d *desktop) drawToolFields(g *gg.Context, fields []*toolField, x, y, width float64) {
	for _, field := range fields {
		ui.Label(g, d.fonts.label, field.label, x, y+12, d.style.MutedForeground)
		r := ui.Bounds(x, y+19, width, 32)
		d.tool.focus.Add(field.id, nil)
		focused := d.tool.focus.Current() == field.id
		d.style.Field(g, r, ui.ControlState{Focused: focused}, false)
		d.drawText(g, &field.input, r, r.Inset(6), field.placeholder, focused, func() { d.tool.focus.Set(field.id) })
		y += 61
	}
}

func (d *desktop) openSettings() {
	tool := &utilityDialog{title: "Ajustes", detail: "Apariencia y nuevas sesiones SSH", height: 300}
	tool.body = func(g *gg.Context, r rect) {
		ui.Label(g, d.fonts.bold, "Tamaño de fuente de terminal", r.X, r.Y+19, d.style.Foreground)
		ui.Label(g, d.fonts.label, fmt.Sprintf("%d px", d.settings.FontSize), r.X+394, r.Y+19, d.style.MutedForeground)
		d.toolButton(g, ui.Bounds(r.X+345, r.Y, 36, 30), "smaller", "−", "", ui.Outline, false, func() { d.adjustTerminalFont(-1) })
		d.toolButton(g, ui.Bounds(r.X+453, r.Y, 36, 30), "larger", "", "plus", ui.Outline, false, func() { d.adjustTerminalFont(1) })
		d.style.Separator(g, r.X, r.Y+42, r.X+r.W, r.Y+42)
		theme := "Tema claro"
		if d.light {
			theme = "Tema oscuro"
		}
		d.toolButton(g, ui.Bounds(r.X, r.Y+55, 157, 32), "theme", theme, "sun", ui.Outline, false, func() { d.setTheme(!d.light) })
		x11 := "X11 desactivado"
		if d.settings.X11 {
			x11 = "X11 activado"
		}
		d.toolButton(g, ui.Bounds(r.X, r.Y+99, 157, 32), "x11", x11, "panel", ui.Ghost, d.settings.X11, func() {
			d.toggleX11()
		})
		ui.Label(g, d.fonts.label, "Reenvío OpenSSH (-X); requiere X11 en ambos extremos.", r.X, r.Y+153, d.style.MutedForeground)
	}
	tool.submit = "Listo"
	tool.primary = func() { d.tool = nil }
	d.showTool(tool)
}

func (d *desktop) visibleMacros() int { return max(1, int((d.height-246-sidebarShift)/53)) }

func (d *desktop) drawMacros(g *gg.Context) {
	d.control(g, ui.Bounds(12, 108+sidebarShift, 265, 34), "Nueva macro", "plus", ui.Outline, func() { d.editMacro(-1) })
	if len(d.macros) == 0 {
		ui.Label(g, d.fonts.body, "Sin macros guardadas", 16, 174+sidebarShift, d.style.MutedForeground)
		return
	}
	count := d.visibleMacros()
	d.macroOffset = min(d.macroOffset, max(0, len(d.macros)-count))
	for i := d.macroOffset; i < min(len(d.macros), d.macroOffset+count); i++ {
		m := d.macros[i]
		y := 151 + sidebarShift + float64(i-d.macroOffset)*53
		card := ui.Bounds(12, y, 265, 46)
		d.style.Panel(g, card, 6)
		ui.Label(g, d.fonts.bold, ui.Fit(g, d.fonts.bold, m.Name, 174), card.X+10, y+18, d.style.Foreground)
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, m.Command, 174), card.X+10, y+34, d.style.MutedForeground)
		options := func() []ui.MenuItem {
			return []ui.MenuItem{
				action("terminal", "Preparar comando", "", func() { d.composeCommand(m.Command, d.multiExec) }),
				action("edit", "Editar macro", "", func() { d.editMacro(i) }),
				action("copy", "Copiar comando", "", func() { d.copyText(m.Command) }),
				{Icon: "close", Title: "Eliminar macro", Destructive: true, Action: func() { d.confirmRemoveMacro(i) }},
			}
		}
		d.hits = append(d.hits, hit{card, func() { d.composeCommand(m.Command, d.multiExec) }})
		d.contextTargets = append(d.contextTargets, contextTarget{card, m.Name, options})
		more := ui.Bounds(245, y+8, 28, 28)
		d.control(g, more, "", "dots", ui.Ghost, func() {
			d.pendingContext = func(x, y float64) {
				if more.Contains(x, y) {
					d.openContextMenu(228, y+40, m.Name, options(), false)
				}
			}
		})
	}
	if count < len(d.macros) {
		y := d.height - footerHeight - 58
		d.control(g, ui.Bounds(13, y, 35, 23), "‹", "", ui.Ghost, func() { d.macroOffset = max(0, d.macroOffset-1) })
		d.control(g, ui.Bounds(240, y, 35, 23), "›", "", ui.Ghost, func() { d.macroOffset = min(len(d.macros)-count, d.macroOffset+1) })
	}
}

func (d *desktop) editMacro(index int) {
	var m commandMacro
	if index >= 0 {
		m = d.macros[index]
	}
	name := newToolField("name", "Nombre", "Uso de disco", m.Name, 128)
	command := newToolField("command", "Comando", "df -h", m.Command, 2048)
	tool := &utilityDialog{title: "Nueva macro", fields: []*toolField{name, command}, submit: "Guardar"}
	if index >= 0 {
		tool.title = "Editar macro"
	}
	tool.primary = func() {
		m := commandMacro{Name: strings.TrimSpace(name.input.Value()), Command: strings.TrimSpace(command.input.Value())}
		if m.Name == "" || m.Command == "" {
			tool.error = "Escribe un nombre y un comando."
			return
		}
		if index < 0 && len(d.macros) >= 100 {
			tool.error = "Límite de 100 macros."
			return
		}
		macros := append([]commandMacro(nil), d.macros...)
		if index < 0 {
			macros = append(macros, m)
		} else {
			macros[index] = m
		}
		if err := writeConfig("macros.json", macros); err != nil {
			tool.error = err.Error()
			return
		}
		d.macros = macros
		d.tool = nil
		d.status = "Macro guardada: " + m.Name
	}
	d.showTool(tool)
}

func (d *desktop) confirmRemoveMacro(index int) {
	tool := &utilityDialog{title: "Eliminar macro", detail: d.macros[index].Name, submit: "Eliminar"}
	tool.primary = func() {
		macros := append([]commandMacro(nil), d.macros[:index]...)
		macros = append(macros, d.macros[index+1:]...)
		if err := writeConfig("macros.json", macros); err != nil {
			tool.error = err.Error()
			return
		}
		d.macros = macros
		d.tool = nil
	}
	d.showTool(tool)
}

func acceptsCommand(t *terminal) bool {
	return t != nil && !t.finished.Load() && (t.mode == "Local" || t.mode == "SSH")
}

func (d *desktop) commandTargets(multiple bool) []*terminal {
	if !multiple {
		if t := d.current(); acceptsCommand(t) {
			return []*terminal{t}
		}
		return nil
	}
	var result []*terminal
	if d.home {
		return nil
	}
	for _, pane := range d.panes {
		if t := d.tabs[pane.index]; acceptsCommand(t) {
			result = append(result, t)
		}
	}
	return result
}

func (d *desktop) composeCommand(text string, multiple bool) {
	targets := d.commandTargets(multiple)
	if len(targets) == 0 {
		d.status = "Abre una terminal local o SSH primero."
		return
	}
	command := newToolField("command", "Comando", "Escribe el comando que se enviará", text, 2048)
	tool := &utilityDialog{title: "Enviar comando", fields: []*toolField{command}, submit: "Enviar"}
	if multiple {
		tool.title = "MultiExec"
	}
	var names []string
	for _, t := range targets {
		names = append(names, t.title)
	}
	tool.detail = fmt.Sprintf("%d destino(s): %s", len(names), strings.Join(names, " · "))
	tool.primary = func() {
		text := strings.TrimSpace(command.input.Value())
		if text == "" {
			tool.error = "Escribe un comando."
			return
		}
		sent := 0
		for _, target := range targets {
			if acceptsCommand(target) && target.send(terminalInput{text: text + "\r"}) {
				sent++
			}
		}
		d.tool = nil
		d.status = fmt.Sprintf("Comando enviado a %d de %d terminales", sent, len(targets))
	}
	d.showTool(tool)
}

func (d *desktop) drawMultiExec(g *gg.Context) {
	x, y := d.sidebarEdge()+9, float64(headerBottom+tabHeight+3)
	w := d.width - x - 9
	box := ui.Bounds(x, y, w, 37)
	d.style.Panel(g, box, 7)
	ui.Label(g, d.fonts.bold, "MultiExec", x+11, y+23, d.style.Warning)
	if w > 490 {
		ui.Label(g, d.fonts.label, "Solo se envían comandos confirmados.", x+95, y+23, d.style.MutedForeground)
	}
	d.control(g, ui.Bounds(x+w-160, y+4, 121, 29), "Enviar…", "command", ui.Outline, func() { d.composeCommand("", true) })
	d.control(g, ui.Bounds(x+w-34, y+4, 29, 29), "", "close", ui.Ghost, func() { d.multiExec = false })
}
