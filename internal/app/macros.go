package app

import (
	"fmt"
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

func (d *desktop) visibleMacros() int { return max(1, int((d.height-headerBottom-194)/53)) }

func (d *desktop) drawMacros(g *gg.Context) {
	d.control(g, ui.Bounds(12, headerBottom+56, 265, 34), "Nueva macro", "plus", ui.Outline, func() { d.editMacro(-1) })
	if len(d.macros) == 0 {
		ui.Label(g, d.fonts.body, "Sin macros guardadas", 16, headerBottom+122, d.style.MutedForeground)
		return
	}
	count := d.visibleMacros()
	d.macroOffset = min(d.macroOffset, max(0, len(d.macros)-count))
	for i := d.macroOffset; i < min(len(d.macros), d.macroOffset+count); i++ {
		m := d.macros[i]
		y := headerBottom + 99 + float64(i-d.macroOffset)*53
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
	var m config.Macro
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
		m := config.Macro{Name: strings.TrimSpace(name.input.Value()), Command: strings.TrimSpace(command.input.Value())}
		if m.Name == "" || m.Command == "" {
			tool.error = "Escribe un nombre y un comando."
			return
		}
		if index < 0 && len(d.macros) >= 100 {
			tool.error = "Límite de 100 macros."
			return
		}
		macros := append([]config.Macro(nil), d.macros...)
		if index < 0 {
			macros = append(macros, m)
		} else {
			macros[index] = m
		}
		if err := config.Save("macros.json", macros); err != nil {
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
		macros := append([]config.Macro(nil), d.macros[:index]...)
		macros = append(macros, d.macros[index+1:]...)
		if err := config.Save("macros.json", macros); err != nil {
			tool.error = err.Error()
			return
		}
		d.macros = macros
		d.tool = nil
	}
	d.showTool(tool)
}

func acceptsCommand(t *session.Terminal) bool {
	return t != nil && !t.Finished.Load() && (t.Mode == "Local" || t.Mode == "SSH")
}

func (d *desktop) commandTargets(multiple bool) []*session.Terminal {
	if !multiple {
		if t := d.current(); acceptsCommand(t) {
			return []*session.Terminal{t}
		}
		return nil
	}
	var result []*session.Terminal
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
		names = append(names, t.Title)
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
			if acceptsCommand(target) && target.Send(session.Input{Text: text + "\r"}) {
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
