package app

import (
	"nexoterm.local/nexoterm/internal/config"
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

func (d *desktop) setTheme(light bool) {
	d.applyTheme(light)
	if err := config.SaveLightTheme(light); err != nil {
		d.status = "No se pudo guardar el tema: " + err.Error()
	}
}

func (d *desktop) applyTheme(light bool) {
	d.light = light
	d.style.Theme = ui.Dark()
	if light {
		d.style.Theme = ui.Light()
	}
}
