package session

import (
	"errors"
	"net"

	"nexoterm.local/nexoterm/internal/config"
)

type TunnelKind string

const (
	ForwardLocal   TunnelKind = "-L"
	ForwardRemote  TunnelKind = "-R"
	ForwardDynamic TunnelKind = "-D"
)

type Tunnel struct {
	Kind              TunnelKind
	Name              string
	Bastion           config.Profile
	Port, Destination string
}

// Start opens the tunnel in a terminal, where OpenSSH asks for credentials.
func (t Tunnel) Start(cols, rows int, redraw func()) (*Terminal, error) {
	args, err := t.arguments()
	if err != nil {
		return nil, err
	}
	p := t.Bastion
	p.Name = t.Name
	if p.Name == "" {
		p.Name = "Túnel :" + t.Port
	}
	tab, err := StartProgram("Túnel", p, "ssh", args, cols, rows, redraw)
	if err != nil {
		return nil, err
	}
	tab.Tunnel = &t
	return tab, nil
}

func (t Tunnel) arguments() ([]string, error) {
	if err := t.Bastion.Validate(); err != nil {
		return nil, err
	}
	if !config.ValidPort(t.Port) {
		return nil, errors.New("El puerto de escucha debe estar entre 1 y 65535")
	}
	forward := "127.0.0.1:" + t.Port
	switch t.Kind {
	case ForwardLocal, ForwardRemote:
		host, port, err := net.SplitHostPort(t.Destination)
		if err != nil || !config.ValidHost(host) || !config.ValidPort(port) {
			return nil, errors.New("El destino debe tener formato host:puerto")
		}
		forward += ":" + net.JoinHostPort(host, port)
	case ForwardDynamic:
	default:
		return nil, errors.New("Tipo de túnel no válido")
	}
	_, base := command(t.Bastion, "SSH")
	options := []string{"-N", "-T", "-x", "-o", "ExitOnForwardFailure=yes", "-o", "ControlMaster=no", "-o", "ControlPath=none", string(t.Kind), forward}
	return append(options, base[1:]...), nil
}
