package ui

import (
	"fmt"
	"testing"

	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"
)

func TestMenuNavigationSkipsDisabledAndSeparators(t *testing.T) {
	called := ""
	m := NewMenu("Acciones", 0, 0, []MenuItem{
		{Title: "Deshabilitado"}, {}, {Title: "Abrir", Action: func() { called = "open" }},
		{Title: "Cerrar", Action: func() { called = "close" }},
	})
	m.HandleKey(gc.KeyEvent{Key: gc.KeyDown})
	result := m.HandleKey(gc.KeyEvent{Key: gc.KeyEnter})
	if !result.Dismiss || result.Action == nil {
		t.Fatal("keyboard did not reach the enabled item")
	}
	result.Action()
	if called != "open" {
		t.Fatalf("opened action: %q", called)
	}
	m.HandleKey(gc.KeyEvent{Key: gc.KeyEnd})
	m.HandleKey(gc.KeyEvent{Key: gc.KeyEnter}).Action()
	if called != "close" {
		t.Fatalf("last action: %q", called)
	}
}

func TestCommandFiltersAndNavigatesOverflow(t *testing.T) {
	style, err := DefaultStyle(Dark())
	if err != nil {
		t.Fatal(err)
	}
	g := gg.NewContext(300, 160)
	var items []MenuItem
	for i := range 25 {
		items = append(items, MenuItem{Title: fmt.Sprintf("Item %02d", i+1), Action: func() {}})
	}
	m := NewCommand("Buscar", "Vacío", items)
	m.HandleKey(gc.KeyEvent{Key: gc.KeyEnd})
	layout := style.DrawMenu(g, Bounds(0, 0, 300, 160), m, -1, -1)
	if len(layout.Rows) >= len(items) || m.offset == 0 {
		t.Fatal("menu did not scroll to the keyboard selection")
	}
	m.Query.Insert("06", 120)
	m.FilterChanged()
	layout = style.DrawMenu(g, Bounds(0, 0, 300, 160), m, -1, -1)
	if len(layout.Rows) != 1 || m.offset != 0 {
		t.Fatal("filter did not reset scrolling")
	}
	m.Query.Insert("sin resultados", 120)
	m.FilterChanged()
	layout = style.DrawMenu(g, Bounds(0, 0, 300, 75), m, -1, -1)
	if len(layout.Rows) != 0 {
		t.Fatal("empty command should not produce hits")
	}
}

func TestFocusOrderWrapsAndActivatesOnlyActions(t *testing.T) {
	var focus FocusOrder
	called := false
	focus.Set("input")
	focus.Begin()
	focus.Add("close", func() { called = true })
	focus.Add("input", nil)
	focus.Add("save", func() { called = true })
	if focus.Activate() {
		t.Fatal("text field should not activate as a button")
	}
	focus.Move(false)
	if focus.Current() != "save" {
		t.Fatalf("unexpected focus: %q", focus.Current())
	}
	focus.Move(false)
	if focus.Current() != "close" || !focus.Activate() || !called {
		t.Fatal("focus did not wrap")
	}
	focus.Move(true)
	if focus.Current() != "save" {
		t.Fatal("reverse focus did not wrap")
	}
}
