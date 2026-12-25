package main

import (
	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"

	"nexoterm.local/nexoterm/ui"
)

func (d *desktop) focusedText() (*ui.TextInput, int) {
	switch {
	case d.menu != nil:
		if d.menu.Filterable {
			return &d.menu.Query, 120
		}
	case d.tool != nil:
		for _, field := range d.tool.fields {
			if d.tool.focus.Current() == field.id {
				return &field.input, field.limit
			}
		}
	case d.form != nil:
		for index, id := range formInputs {
			if d.form.focus.Current() == id && !(d.form.mode == "Serial" && id == "user") {
				return &d.form.fields[index], 512
			}
		}
	case d.searching:
		return &d.profileQuery, 120
	case d.home && d.quickFocus:
		return &d.quick, 512
	}
	return nil, 0
}

func (d *desktop) textChanged() {
	switch {
	case d.menu != nil && d.menu.Filterable:
		d.menu.FilterChanged()
	case d.tool != nil:
		d.tool.error = ""
	case d.form != nil:
		d.form.error = ""
		d.form.invalid = ""
	case d.searching:
		d.firstProfile = 0
	case d.quickFocus:
		d.quickError = ""
	}
}

func (d *desktop) editTextKey(e gc.KeyEvent) bool {
	field, limit := d.focusedText()
	if field == nil {
		return false
	}
	edit := field.HandleKey(e, d.app, limit)
	if edit.Changed {
		d.textChanged()
	}
	if edit.Err != nil {
		d.status = edit.Err.Error()
	}
	return edit.Handled
}

type textTarget struct {
	rect
	content rect
	field   *ui.TextInput
	focus   func()
}

func (d *desktop) drawText(g *gg.Context, field *ui.TextInput, target, content rect, placeholder string, focused bool, focus func()) {
	d.style.DrawInput(g, field, content, placeholder, focused)
	d.textTargets = append(d.textTargets, textTarget{target, content, field, focus})
}

func (d *desktop) textOffset(target textTarget, x float64) int {
	return d.style.InputOffset(d.inputMeasure, target.field, target.content, x)
}
