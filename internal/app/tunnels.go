package app

import (
	"fmt"
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
	"nexoterm.local/nexoterm/ui"
)

func (d *desktop) startTunnel(spec session.Tunnel) {
	tool := d.tool
	if !d.canOpen() {
		tool.error = d.status
		return
	}
	cols, rows := d.gridSize(terminalGrid(d.paneRects()[0]))
	t, err := spec.Start(cols, rows, d.app.RequestRedraw)
	if err != nil {
		tool.error = err.Error()
		return
	}
	d.tool = nil
	d.addTerminal(t)
}

func (d *desktop) openTunnelForm(initial string) {
	bastion := newToolField("bastion", "Servidor SSH", "usuario@bastion:22", initial, 320)
	port := newToolField("listen", "Puerto de escucha (loopback)", "5433", "", 5)
	target := newToolField("target", "Destino", "host:puerto", "", 320)
	name := newToolField("name", "Nombre (opcional)", "Base de datos", "", 128)
	fields := []*toolField{bastion, port, target, name}
	kind := session.ForwardLocal
	tool := &utilityDialog{title: "Nuevo túnel SSH", detail: "El proceso se abre en una pestaña para autenticar y ver los errores.", height: 440, fields: fields, submit: "Iniciar túnel"}
	tool.body = func(g *gg.Context, r rect) {
		for i, option := range []struct {
			kind  session.TunnelKind
			label string
		}{{session.ForwardLocal, "Local (-L)"}, {session.ForwardRemote, "Remoto (-R)"}, {session.ForwardDynamic, "SOCKS5 (-D)"}} {
			d.toolButton(g, ui.Bounds(r.X+float64(i)*163, r.Y, 153, 30), "kind"+string(option.kind), option.label, "", ui.Ghost, kind == option.kind, func() {
				kind = option.kind
				tool.fields = fields
				if kind == session.ForwardDynamic {
					tool.fields = []*toolField{bastion, port, name}
				}
			})
		}
		d.drawToolFields(g, tool.fields, r.X, r.Y+41, r.W)
	}
	tool.primary = func() {
		p, err := config.ParseTarget(bastion.input.Value())
		if err != nil {
			tool.error = err.Error()
			return
		}
		d.startTunnel(session.Tunnel{Kind: kind, Bastion: p, Port: strings.TrimSpace(port.input.Value()), Destination: strings.TrimSpace(target.input.Value()), Name: strings.TrimSpace(name.input.Value())})
	}
	d.showTool(tool)
}

func (d *desktop) openTunnels() {
	var active []int
	for i, t := range d.tabs {
		if t.Tunnel != nil {
			active = append(active, i)
		}
	}
	tool := &utilityDialog{title: "Túneles SSH", detail: "El estado refleja el proceso de OpenSSH; abre su pestaña para ver la autenticación.", submit: "Nuevo túnel", height: 161 + float64(max(1, min(6, len(active))))*43}
	tool.primary = func() {
		initial := ""
		if t := d.current(); t != nil && t.Mode == "SSH" {
			initial = t.Profile.Address()
		}
		d.openTunnelForm(initial)
	}
	tool.body = func(g *gg.Context, r rect) {
		if len(active) == 0 {
			ui.Label(g, d.fonts.body, "No hay túneles abiertos.", r.X, r.Y+22, d.style.MutedForeground)
			return
		}
		for j, i := range active[max(0, len(active)-6):] {
			t := d.tabs[i]
			y := r.Y + float64(j)*43
			ui.Label(g, d.fonts.bold, ui.Fit(g, d.fonts.bold, t.Title, 244), r.X, y+13, d.style.Foreground)
			state := "Proceso abierto"
			if t.Finished.Load() {
				state = "Finalizado"
			}
			detail := fmt.Sprintf("%s · puerto %s · %s", t.Tunnel.Kind, t.Tunnel.Port, state)
			ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, detail, 245), r.X, y+31, d.style.MutedForeground)
			d.toolButton(g, ui.Bounds(r.X+252, y+2, 112, 29), fmt.Sprintf("open%d", i), "Ver pestaña", "", ui.Outline, false, func() { d.tool = nil; d.selectTab(i) })
			d.toolButton(g, ui.Bounds(r.X+372, y+2, 123, 29), fmt.Sprintf("close%d", i), "Cerrar túnel", "", ui.Destructive, false, func() { d.closeTab(i); d.openTunnels() })
		}
	}
	d.showTool(tool)
}
