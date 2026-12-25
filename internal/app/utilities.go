package app

import (
	"fmt"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/ui"
)

// loadConfig reads the saved settings, macros and profiles. Problems go in a
// dialog, because opening the first tab clears the status bar.
func (d *desktop) loadConfig() {
	var problems []string
	settings, err := config.Load[config.Settings]("terminal.json")
	if err != nil {
		problems = append(problems, "Ajustes (terminal.json): "+err.Error())
	}
	settings.FontSize = config.FontSizeOrDefault(settings.FontSize)
	d.settings = settings
	if settings.FontSize != 14 {
		d.applyFontSize(settings.FontSize)
	}
	d.macros, err = config.Load[[]config.Macro]("macros.json")
	if err != nil {
		problems = append(problems, "Macros (macros.json): "+err.Error())
	}
	d.profiles, err = config.LoadProfiles()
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

func (d *desktop) lineHeight() float64 {
	return float64(config.FontSizeOrDefault(d.settings.FontSize) + 6)
}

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
		t.SelStart, t.SelEnd = -1, -1
	}
	return true
}

func (d *desktop) saveTerminalSettings() {
	if err := config.Save("terminal.json", d.settings); err != nil {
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
	d.clearTargets()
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
