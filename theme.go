package main

import (
	"os"
	"path/filepath"
	"strings"

	"nexoterm.local/nexoterm/ui"
)

var (
	terminalBG        = ui.RGB(0x0c0c0e)
	terminalText      = ui.RGB(0xf4f4f5)
	terminalMuted     = ui.RGB(0xa1a1aa)
	terminalAccent    = ui.RGB(0x92f0d2)
	terminalLine      = ui.RGB(0x29292e)
	terminalSelection = ui.RGB(0x2c4b41)
)

func (d *desktop) loadTheme() {
	file, err := profilePath()
	if err != nil {
		return
	}
	if data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "theme")); err == nil && strings.TrimSpace(string(data)) == "light" {
		d.light = true
		d.style.Theme = ui.Light()
	}
}

func (d *desktop) setTheme(light bool) {
	d.light = light
	d.style.Theme = ui.Dark()
	mode := "dark"
	if light {
		mode = "light"
		d.style.Theme = ui.Light()
	}
	file, err := profilePath()
	if err == nil {
		dir := filepath.Dir(file)
		if err = os.MkdirAll(dir, 0700); err == nil {
			err = os.WriteFile(filepath.Join(dir, "theme"), []byte(mode+"\n"), 0600)
		}
	}
	if err != nil {
		d.status = "No se pudo guardar el tema: " + err.Error()
	}
}
