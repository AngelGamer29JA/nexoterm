// ui-catalog is a small GoGPU host for the reusable UI package. It has no
// dependency on NexoTerm's sessions, profiles, or SSH client.
package main

import (
	"log"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/ui"
)

type target struct {
	ui.Rect
	id     string
	action func()
}

type catalog struct {
	app                             *gogpu.App
	style                           ui.Style
	focus                           ui.FocusOrder
	input                           ui.TextInput
	inputBox                        ui.Rect
	measure                         *gg.Context
	menu                            *ui.Menu
	hits                            []target
	x, y                            float64
	light, checked, enabled, dialog bool
	option, tab                     int
	progress                        float64
	status                          string
	ignoreText                      bool
}

func main() {
	config := gogpu.DefaultConfig().WithTitle("Nexo UI · Catálogo").WithSize(920, 660).WithMinSize(760, 610)
	app := gogpu.NewApp(config)
	style, err := ui.DefaultStyle(ui.Dark())
	if err != nil {
		log.Fatal(err)
	}
	c := &catalog{app: app, style: style, measure: gg.NewContext(1, 1), progress: 0.4, status: "Tab para navegar · Clic derecho para abrir el menú contextual"}
	events := app.EventSource()
	events.OnKeyPress(c.key)
	events.OnTextInput(func(value string) {
		if !c.ignoreText {
			if field := c.field(); field != nil {
				field.Insert(value, 256)
				if c.menu != nil {
					c.menu.FilterChanged()
				}
			}
		}
		app.RequestRedraw()
	})
	events.OnKeyRelease(func(gc.KeyEvent) { c.ignoreText = false })
	events.OnMouseMove(func(x, y float64) {
		c.x, c.y = x, y
		if c.menu != nil {
			c.menu.PointerMoved()
		}
		app.RequestRedraw()
	})
	events.OnMousePress(c.click)
	events.OnScroll(func(_, dy float64) {
		if c.menu != nil {
			if dy < 0 {
				c.menu.Scroll(3)
			} else if dy > 0 {
				c.menu.Scroll(-3)
			}
			app.RequestRedraw()
		}
	})
	var canvas *ggcanvas.Canvas
	app.OnDraw(func(frame *gogpu.Context) {
		w, h := frame.Size()
		if w <= 0 || h <= 0 {
			return
		}
		if canvas == nil {
			canvas, err = ggcanvas.NewWithScale(app.GPUContextProvider(), w, h, app.ScaleFactor())
			if err != nil {
				log.Print(err)
				app.Quit()
				return
			}
		}
		if err := canvas.Draw(func(g *gg.Context) { c.draw(g, float64(w), float64(h)) }); err != nil {
			log.Print(err)
			return
		}
		if err := canvas.Render(frame.RenderTarget()); err != nil {
			log.Print(err)
		}
	})
	app.OnClose(func() {
		if canvas != nil {
			_ = canvas.Close()
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (c *catalog) field() *ui.TextInput {
	if c.menu != nil {
		if c.menu.Filterable {
			return &c.menu.Query
		}
		return nil
	}
	if !c.dialog && c.focus.Current() == "input" {
		return &c.input
	}
	return nil
}

func (c *catalog) key(e gc.KeyEvent) {
	defer c.app.RequestRedraw()
	c.ignoreText = (e.Mods.HasControl() && !e.Mods.HasAlt()) || e.Mods.HasSuper()
	if field := c.field(); field != nil {
		result := field.HandleKey(e, c.app, 256)
		if result.Err != nil {
			c.status = result.Err.Error()
		}
		if result.Changed && c.menu != nil {
			c.menu.FilterChanged()
		}
		if result.Handled {
			return
		}
	}
	if c.menu != nil {
		result := c.menu.HandleKey(e)
		if result.Dismiss {
			c.menu = nil
		}
		if result.Action != nil {
			result.Action()
		}
		return
	}
	switch e.Key {
	case gc.KeyTab:
		c.focus.Move(e.Mods.HasShift())
	case gc.KeyEscape:
		c.dialog = false
	case gc.KeySpace, gc.KeyEnter:
		if c.field() == nil {
			c.ignoreText = c.focus.Activate()
		}
	case gc.KeyP:
		if !c.dialog && e.Mods.HasControl() && e.Mods.HasShift() {
			c.palette()
		}
	}
}

func (c *catalog) click(button gc.MouseButton, x, y float64) {
	defer c.app.RequestRedraw()
	if button == gc.MouseButtonRight && !c.dialog {
		c.menu = ui.NewMenu("Acciones", x, y, c.items())
		return
	}
	if button != gc.MouseButtonLeft {
		return
	}
	for i := len(c.hits) - 1; i >= 0; i-- {
		hit := c.hits[i]
		if hit.Contains(x, y) {
			if hit.id != "" {
				c.focus.Set(hit.id)
			}
			hit.action()
			if field := c.field(); field != nil && c.inputBox.Contains(x, y) {
				field.MoveCaret(c.style.InputOffset(c.measure, field, c.inputBox, x), false)
			}
			return
		}
	}
	c.menu = nil
}

func (c *catalog) items() []ui.MenuItem {
	return []ui.MenuItem{
		{Icon: "sun", Title: "Cambiar tema", Action: c.toggleTheme},
		{Icon: "command", Title: "Mostrar diálogo", Action: c.openDialog},
		{},
		{Icon: "refresh", Title: "Restablecer progreso", Action: func() { c.progress = 0 }},
		{Icon: "copy", Title: "Sin acción asignada"},
	}
}

func (c *catalog) toggleTheme() {
	c.light = !c.light
	c.style.Theme = ui.Dark()
	if c.light {
		c.style.Theme = ui.Light()
	}
}

func (c *catalog) palette() {
	c.menu = ui.NewCommand("Buscar componente o acción", "No hay coincidencias", c.items())
}

func (c *catalog) openDialog() { c.dialog = true; c.focus.Set("dismiss") }

func (c *catalog) add(r ui.Rect, id string, fn func()) {
	c.focus.Add(id, fn)
	if fn != nil {
		c.hits = append(c.hits, target{r, id, fn})
	}
}

func (c *catalog) button(g *gg.Context, r ui.Rect, id, label, icon string, variant ui.Variant, fn func()) {
	c.style.DrawButton(g, r, ui.Button{Text: label, Icon: icon, Variant: variant, State: ui.ControlState{
		Hovered: r.Contains(c.x, c.y), Focused: c.focus.Current() == id, Disabled: fn == nil,
	}})
	if fn != nil {
		c.add(r, id, fn)
	}
}

func (c *catalog) draw(g *gg.Context, w, h float64) {
	c.hits = c.hits[:0]
	c.focus.Begin()
	v, s := ui.Bounds(0, 0, w, h), c.style
	ui.Fill(g, v, 0, s.Background)
	ui.Fill(g, ui.Bounds(0, 0, w, 72), 0, s.Card)
	s.Separator(g, 0, 71, w, 71)
	ui.Icon(g, "terminal", 30, 27, s.Ring)
	ui.Label(g, s.Strong, "Nexo UI", 57, 33, s.Foreground)
	ui.Label(g, s.Small, "Catálogo de componentes GoGPU", 57, 51, s.MutedForeground)
	c.button(g, ui.Bounds(w-181, 19, 150, 34), "theme", "Cambiar tema", "sun", ui.Outline, c.toggleTheme)
	for i, name := range []string{"Controles", "Capas y navegación"} {
		r := ui.Bounds(30+float64(i)*172, 94, 166, 34)
		s.Tab(g, r, name, ui.ControlState{Pressed: c.tab == i, Hovered: r.Contains(c.x, c.y), Focused: c.focus.Current() == name}, false)
		c.add(r, name, func() { c.tab = i })
	}
	left := ui.Bounds(30, 151, (w-78)/2, 356)
	right := ui.Bounds(48+left.W, 151, left.W, 356)
	s.Panel(g, left, 12)
	s.Panel(g, right, 12)
	x, y := left.X+19, left.Y+34
	q := right.X + 19
	if c.tab == 0 {
		ui.Label(g, s.Strong, "Botones y campos", x, y, s.Foreground)
		c.button(g, ui.Bounds(x, y+23, 120, 34), "primary", "Primario", "plus", ui.Default, func() { c.status = "Acción primaria ejecutada" })
		c.button(g, ui.Bounds(x+129, y+23, 128, 34), "secondary", "Secundario", "", ui.Secondary, func() { c.status = "Acción secundaria ejecutada" })
		c.button(g, ui.Bounds(x, y+68, 120, 34), "outline", "Contorno", "", ui.Outline, func() { c.status = "Botón con contorno" })
		c.button(g, ui.Bounds(x+129, y+68, 128, 34), "disabled", "Deshabilitado", "", ui.Default, nil)
		ui.Label(g, s.Small, "Nombre", x, y+130, s.MutedForeground)
		box := ui.Bounds(x, y+141, left.W-38, 35)
		focused := c.focus.Current() == "input"
		s.Field(g, box, ui.ControlState{Focused: focused}, false)
		c.inputBox = box.Inset(6)
		s.DrawInput(g, &c.input, c.inputBox, "Escribe y edita con el teclado", focused)
		c.add(box, "input", nil)
		c.hits = append(c.hits, target{box, "input", func() {}})
		s.Badge(g, "Disponible", x, y+200, true)

		ui.Label(g, s.Strong, "Selección y progreso", q, y, s.Foreground)
		chk := s.Checkbox(g, q, y+30, "Guardar preferencias", ui.ControlState{Pressed: c.checked, Focused: c.focus.Current() == "check"})
		c.add(chk, "check", func() { c.checked = !c.checked })
		toggle := s.Switch(g, q, y+68, "Notificaciones", ui.ControlState{Pressed: c.enabled, Focused: c.focus.Current() == "switch"})
		c.add(toggle, "switch", func() { c.enabled = !c.enabled })
		for i, label := range []string{"Normal", "Compacto"} {
			r := s.Radio(g, q, y+106+float64(i)*33, label, ui.ControlState{Pressed: c.option == i, Focused: c.focus.Current() == label})
			c.add(r, label, func() { c.option = i })
		}
		s.Progress(g, ui.Bounds(q, y+190, right.W-38, 8), c.progress)
		c.button(g, ui.Bounds(q, y+213, 124, 34), "increase", "Avanzar", "plus", ui.Outline, func() { c.progress = min(1, c.progress+0.2) })
	} else {
		ui.Label(g, s.Strong, "Menús y paleta", x, y, s.Foreground)
		menu := ui.Bounds(x, y+28, 170, 34)
		c.button(g, menu, "dropdown", "Abrir menú", "chevron", ui.Default, func() { c.menu = ui.NewMenu("Acciones", menu.X, menu.Y+42, c.items()) })
		c.button(g, ui.Bounds(x, y+77, 186, 34), "palette", "Buscar comando", "search", ui.Outline, c.palette)
		s.Kbd(g, "Ctrl+Mayús+P", x, y+125)
		ui.Label(g, s.Strong, "Diálogo", q, y, s.Foreground)
		c.button(g, ui.Bounds(q, y+28, 170, 34), "dialog", "Mostrar diálogo", "command", ui.Outline, c.openDialog)
	}
	ui.Label(g, s.Small, ui.Fit(g, s.Small, c.status, w-60), 30, h-28, s.MutedForeground)

	if c.dialog {
		c.hits = c.hits[:0]
		c.focus.Begin()
		box := s.Dialog(g, v, 384, 166)
		ui.Label(g, s.Strong, "Diálogo de muestra", box.X+21, box.Y+35, s.Foreground)
		ui.Label(g, s.Body, "El foco permanece dentro de la ventana.", box.X+21, box.Y+65, s.MutedForeground)
		c.button(g, ui.Bounds(box.X+242, box.Y+106, 120, 34), "dismiss", "Cerrar", "", ui.Default, func() { c.dialog = false })
	}
	if m := c.menu; m != nil {
		c.hits = c.hits[:0]
		layout := s.DrawMenu(g, v, m, c.x, c.y)
		c.inputBox = layout.Text
		if m.Filterable {
			c.hits = append(c.hits, target{layout.Search, "", func() {}})
		}
		for _, row := range layout.Rows {
			c.hits = append(c.hits, target{row.Bounds, "", func() { c.menu = nil; row.Action() }})
		}
	}
}
