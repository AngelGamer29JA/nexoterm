package app

import (
	"io/fs"
	"os"
	"testing"
	"time"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/golden"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

// frame draws the desktop once, which also refreshes the clickable areas.
func frame(d *desktop) *gg.Context {
	g := gg.NewContext(int(d.width), int(d.height))
	d.draw(g)
	return g
}

type fakeFile struct {
	name string
	size int64
	mode fs.FileMode
}

func (f fakeFile) Name() string       { return f.name }
func (f fakeFile) Size() int64        { return f.size }
func (f fakeFile) Mode() fs.FileMode  { return f.mode }
func (f fakeFile) ModTime() time.Time { return time.Time{} }
func (f fakeFile) IsDir() bool        { return f.mode.IsDir() }
func (f fakeFile) Sys() any           { return nil }

func remoteFiles() *session.Terminal {
	tab, _ := session.Detached("Archivos", "nas", "", &session.FileView{Dir: "/home/angel", Files: []os.FileInfo{
		fakeFile{"documentos", 0, fs.ModeDir | 0755},
		fakeFile{"informe.pdf", 2_400_000, 0644},
		fakeFile{"notas.txt", 512, 0600},
	}})
	tab.Profile = config.Profile{Name: "nas", Host: "nas.example", User: "angel"}
	tab.Browser.Selection = "notas.txt"
	return tab
}

const colorSample = "\x1b[1m$ colores\x1b[0m\r\n" +
	"\x1b[30mnegro \x1b[31mrojo \x1b[32mverde \x1b[33mamarillo \x1b[34mazul \x1b[35mmagenta \x1b[36mcian \x1b[37mblanco\x1b[0m\r\n" +
	"\x1b[90mnegro \x1b[91mrojo \x1b[92mverde \x1b[93mamarillo \x1b[94mazul \x1b[95mmagenta \x1b[96mcian \x1b[97mblanco\x1b[0m\r\n" +
	"\x1b[44mfondo azul\x1b[0m \x1b[7minvertido\x1b[0m \x1b[38;2;255;128;0mcolor directo\x1b[0m\r\n" +
	"\x1b[1mnegrita\x1b[0m \x1b[3mcursiva\x1b[0m \x1b[4msubrayado\x1b[0m \x1b[9mtachado\x1b[0m\r\n" +
	"ñ á € 你好 ┌──┬──┐ █▓▒░\r\n$ "

func TestScreensLookTheSame(t *testing.T) {
	scenes := []struct {
		name  string
		setUp func(*desktop)
	}{
		{"inicio", func(*desktop) {}},
		{"inicio-vacio", func(d *desktop) { d.profiles = nil }},
		{"conexion", func(d *desktop) { d.connect("SSH") }},
		{"conexion-error", func(d *desktop) {
			d.connect("RDP")
			d.form.fields[0] = ui.NewTextInput("-host")
			d.submit(false, true)
		}},
		{"editar-perfil", func(d *desktop) { d.editProfile(0) }},
		{"paleta", func(d *desktop) { d.commandPalette() }},
		{"menu-ver", func(d *desktop) { d.openTitleMenu(1) }},
		{"menu-perfil", func(d *desktop) { d.openContextMenu(120, 240, "web", d.profileItems(0), false) }},
		{"ajustes", func(d *desktop) { d.openSettings() }},
		{"atajos", func(d *desktop) { d.showShortcuts() }},
		{"macros", func(d *desktop) {
			d.macrosSidebar = true
			d.macros = []config.Macro{{Name: "Uso de disco", Command: "df -h"}, {Name: "Registros", Command: "journalctl -f"}}
		}},
		{"editar-macro", func(d *desktop) { d.editMacro(-1) }},
		{"tuneles", func(d *desktop) {
			tab := idleTerminal()
			tab.Mode, tab.Title = "Túnel", "Base de datos"
			tab.Tunnel = &session.Tunnel{Kind: session.ForwardLocal, Port: "5433"}
			d.addTerminal(tab.Terminal)
			d.openTunnels()
		}},
		{"tunel-nuevo", func(d *desktop) { d.openTunnelForm("") }},
		{"archivos", func(d *desktop) { d.addTerminal(remoteFiles()); d.filesSidebar = true }},
		{"terminal", func(d *desktop) { d.addTerminal(terminalShowing(colorSample).Terminal) }},
		{"dos-columnas", func(d *desktop) {
			d.addTerminal(terminalShowing("$ uno").Terminal)
			d.addTerminal(terminalShowing("$ dos").Terminal)
			d.layout = twoColumns
		}},
		{"cuatro-paneles", func(d *desktop) {
			d.addTerminal(terminalShowing("$ uno").Terminal)
			d.addTerminal(terminalShowing("$ dos").Terminal)
			d.layout, d.multiExec = fourPanes, true
		}},
		{"config-ilegible", func(d *desktop) {
			dir := configDir(t)
			if err := os.WriteFile(dir+"/macros.json", []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
			d.loadConfig()
		}},
	}
	for _, scene := range scenes {
		check := func(suffix string, light bool, w, h float64) {
			name := scene.name + suffix
			t.Run(name, func(t *testing.T) {
				d := testDesktop(t)
				d.customChrome = true
				d.width, d.height, d.light = w, h, light
				if light {
					d.style.Theme = ui.Light()
				}
				d.profiles = []config.Profile{
					{Name: "web", Host: "web.example", User: "deploy", Port: "2222", Folder: "Producción"},
					{Name: "nas", Host: "nas.example", Mode: "Archivos"},
				}
				// The native popup needs a real X server; use the built-in menu.
				d.customChrome = false
				scene.setUp(d)
				d.customChrome = true
				golden.Check(t, name, frame(d).Image())
			})
		}
		check("", false, 1230, 830)
		check("-claro", true, 1230, 830)
		switch scene.name {
		case "inicio", "conexion", "archivos", "terminal", "cuatro-paneles":
			check("-minima", false, 720, 540)
		}
	}
}
