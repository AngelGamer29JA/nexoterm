package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

type tunnelKind string

const (
	forwardLocal   tunnelKind = "-L"
	forwardRemote  tunnelKind = "-R"
	forwardDynamic tunnelKind = "-D"
)

type tunnelSpec struct {
	Kind              tunnelKind
	Name              string
	Bastion           profile
	Port, Destination string
}

func validPort(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535 && strconv.Itoa(n) == port
}

func (t tunnelSpec) arguments() ([]string, error) {
	if err := t.Bastion.validate(); err != nil {
		return nil, err
	}
	if !validPort(t.Port) {
		return nil, errors.New("El puerto de escucha debe estar entre 1 y 65535")
	}
	forward := "127.0.0.1:" + t.Port
	switch t.Kind {
	case forwardLocal, forwardRemote:
		host, port, err := net.SplitHostPort(t.Destination)
		if err != nil || (!hostPattern.MatchString(host) && net.ParseIP(host) == nil) || !validPort(port) {
			return nil, errors.New("El destino debe tener formato host:puerto")
		}
		forward += ":" + net.JoinHostPort(host, port)
	case forwardDynamic:
	default:
		return nil, errors.New("Tipo de túnel no válido")
	}
	_, base := t.Bastion.command("SSH")
	options := []string{"-N", "-T", "-x", "-o", "ExitOnForwardFailure=yes", "-o", "ControlMaster=no", "-o", "ControlPath=none", string(t.Kind), forward}
	return append(options, base[1:]...), nil
}

func (d *desktop) startTunnel(spec tunnelSpec) {
	tool := d.tool
	args, err := spec.arguments()
	if err != nil {
		tool.error = err.Error()
		return
	}
	if !d.canOpen() {
		tool.error = d.status
		return
	}
	cols, rows := d.gridSize(terminalGrid(d.paneRects()[0]))
	p := spec.Bastion
	p.Name = spec.Name
	if p.Name == "" {
		p.Name = "Túnel :" + spec.Port
	}
	t, err := startProgram("Túnel", p, "ssh", args, cols, rows, d.app.RequestRedraw)
	if err != nil {
		tool.error = err.Error()
		return
	}
	t.tunnel = &spec
	d.tool = nil
	d.addTerminal(t)
}

func (d *desktop) openTunnelForm(initial string) {
	bastion := newToolField("bastion", "Servidor SSH", "usuario@bastion:22", initial, 320)
	port := newToolField("listen", "Puerto de escucha (loopback)", "5433", "", 5)
	target := newToolField("target", "Destino", "host:puerto", "", 320)
	name := newToolField("name", "Nombre (opcional)", "Base de datos", "", 128)
	fields := []*toolField{bastion, port, target, name}
	kind := forwardLocal
	tool := &utilityDialog{title: "Nuevo túnel SSH", detail: "El proceso se abre en una pestaña para autenticar y ver los errores.", height: 440, fields: fields, submit: "Iniciar túnel"}
	tool.body = func(g *gg.Context, r rect) {
		for i, option := range []struct {
			kind  tunnelKind
			label string
		}{{forwardLocal, "Local (-L)"}, {forwardRemote, "Remoto (-R)"}, {forwardDynamic, "SOCKS5 (-D)"}} {
			d.toolButton(g, ui.Bounds(r.X+float64(i)*163, r.Y, 153, 30), "kind"+string(option.kind), option.label, "", ui.Ghost, kind == option.kind, func() {
				kind = option.kind
				tool.fields = fields
				if kind == forwardDynamic {
					tool.fields = []*toolField{bastion, port, name}
				}
			})
		}
		d.drawToolFields(g, tool.fields, r.X, r.Y+41, r.W)
	}
	tool.primary = func() {
		p, err := parseQuickTarget(bastion.input.Value())
		if err != nil {
			tool.error = err.Error()
			return
		}
		d.startTunnel(tunnelSpec{Kind: kind, Bastion: p, Port: strings.TrimSpace(port.input.Value()), Destination: strings.TrimSpace(target.input.Value()), Name: strings.TrimSpace(name.input.Value())})
	}
	d.showTool(tool)
}

func (d *desktop) openTunnels() {
	var active []int
	for i, t := range d.tabs {
		if t.tunnel != nil {
			active = append(active, i)
		}
	}
	tool := &utilityDialog{title: "Túneles SSH", detail: "El estado refleja el proceso de OpenSSH; abre su pestaña para ver la autenticación.", submit: "Nuevo túnel", height: 161 + float64(max(1, min(6, len(active))))*43}
	tool.primary = func() {
		initial := ""
		if t := d.current(); t != nil && t.mode == "SSH" {
			initial = profileAddress(t.profile)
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
			ui.Label(g, d.fonts.bold, ui.Fit(g, d.fonts.bold, t.title, 244), r.X, y+13, d.style.Foreground)
			state := "Proceso abierto"
			if t.finished.Load() {
				state = "Finalizado"
			}
			detail := fmt.Sprintf("%s · puerto %s · %s", t.tunnel.Kind, t.tunnel.Port, state)
			ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, detail, 256), r.X, y+31, d.style.MutedForeground)
			d.toolButton(g, ui.Bounds(r.X+263, y+2, 101, 29), fmt.Sprintf("open%d", i), "Ver pestaña", "", ui.Outline, false, func() { d.tool = nil; d.selectTab(i) })
			d.toolButton(g, ui.Bounds(r.X+372, y+2, 123, 29), fmt.Sprintf("close%d", i), "Cerrar túnel", "", ui.Destructive, false, func() { d.closeTab(i); d.openTunnels() })
		}
	}
	d.showTool(tool)
}
