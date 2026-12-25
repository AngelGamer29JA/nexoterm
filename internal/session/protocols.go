package session

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"nexoterm.local/nexoterm/internal/config"
)

func rdpArguments(p config.Profile) []string {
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

func serialArguments(p config.Profile) []string {
	baud := p.Port
	if baud == "" {
		baud = "115200"
	}
	return []string{"--baud", baud, "--", p.Host}
}

// command returns the program that opens a profile in a terminal.
func command(p config.Profile, mode string) (string, []string) {
	if mode == "Local" {
		shell := os.Getenv("SHELL")
		if !filepath.IsAbs(shell) {
			shell = "/bin/sh"
		}
		return shell, []string{"-i"}
	}
	destination := p.Host
	portFlag := "-p"
	program := "ssh"
	args := []string{"-tt"}
	if mode == "SFTP" {
		program, portFlag, args = "sftp", "-P", nil
		if strings.Contains(destination, ":") {
			destination = "[" + destination + "]"
		}
	}
	if p.User != "" {
		destination = p.User + "@" + destination
	}
	if p.Port != "" {
		args = append(args, portFlag, p.Port)
	}
	return program, append(args, "--", destination)
}

func startExternal(mode string, p config.Profile, cols, rows int, redraw func()) (*Terminal, error) {
	p.Mode = mode
	if err := p.Validate(); err != nil {
		return nil, err
	}
	switch mode {
	case "RDP":
		for _, name := range []string{"xfreerdp3", "xfreerdp"} {
			if program, err := exec.LookPath(name); err == nil {
				return StartProgram(mode, p, program, rdpArguments(p), cols, rows, redraw)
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
		return StartProgram(mode, p, program, serialArguments(p), cols, rows, redraw)
	}
	return nil, errors.New("Protocolo no disponible")
}
