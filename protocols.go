package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var serialPath = regexp.MustCompile(`^/dev/[a-zA-Z0-9_./:-]+$`)
var rdpUser = regexp.MustCompile(`^[[:alnum:]_.@\\-]+$`)

func serialFields(device, baud string) (string, error) {
	if !serialPath.MatchString(device) || filepath.Clean(device) != device {
		return "host", errors.New("Escribe una ruta de dispositivo, por ejemplo /dev/ttyUSB0")
	}
	if baud != "" {
		n, err := strconv.Atoi(baud)
		if err != nil || n < 50 || n > 4000000 || strconv.Itoa(n) != baud {
			return "port", errors.New("Escribe una velocidad entre 50 y 4000000 baudios")
		}
	}
	return "", nil
}

func rdpArguments(p profile) []string {
	port := p.Port
	if port == "" {
		port = "3389"
	}
	args := []string{"/v:" + net.JoinHostPort(p.Host, port), "/from-stdin"}
	if p.User != "" {
		args = append(args, "/u:"+p.User)
	}
	return args
}

func serialArguments(p profile) []string {
	baud := p.Port
	if baud == "" {
		baud = "115200"
	}
	return []string{"--baud", baud, "--", p.Host}
}

func (d *desktop) openOptionalProtocol(mode string, p profile, cols, rows int) (*terminal, error) {
	p.Mode = mode
	if err := p.validate(); err != nil {
		return nil, err
	}
	switch mode {
	case "RDP":
		for _, name := range []string{"xfreerdp3", "xfreerdp"} {
			if program, err := exec.LookPath(name); err == nil {
				return startProgram(mode, p, program, rdpArguments(p), cols, rows, d.app.RequestRedraw)
			}
		}
		return nil, errors.New("RDP requiere FreeRDP (xfreerdp3 o xfreerdp)")
	case "Serial":
		program, err := exec.LookPath("picocom")
		if err != nil {
			return nil, errors.New("La consola serial requiere picocom")
		}
		info, err := os.Stat(p.Host)
		if err != nil {
			return nil, fmt.Errorf("dispositivo serial: %w", err)
		}
		if info.Mode()&os.ModeCharDevice == 0 {
			return nil, errors.New("La ruta no es un dispositivo de caracteres")
		}
		// Serial device paths may be symlinks such as /dev/serial/by-id; the
		// resolved device must still be inside /dev.
		resolved, err := filepath.EvalSymlinks(p.Host)
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(resolved, "/dev/") {
			return nil, errors.New("El dispositivo debe estar dentro de /dev")
		}
		return startProgram(mode, p, program, serialArguments(p), cols, rows, d.app.RequestRedraw)
	}
	return nil, errors.New("Protocolo no disponible")
}
