package main

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type profile struct {
	Folder string `json:"folder,omitempty"`
	Mode   string `json:"mode,omitempty"`
	Name   string `json:"name"`
	Host   string `json:"host"`
	User   string `json:"user,omitempty"`
	Port   string `json:"port,omitempty"`
}

var hostPattern = regexp.MustCompile(`^[[:alnum:]][[:alnum:]._-]*$`)
var userPattern = regexp.MustCompile(`^[[:alnum:]_][[:alnum:]_.-]*$`)

func (p profile) validate() error {
	_, err := p.invalidField()
	return err
}

func (p profile) invalidField() (string, error) {
	if p.Mode == "Serial" {
		return serialFields(p.Host, p.Port)
	}
	if !hostPattern.MatchString(p.Host) && net.ParseIP(p.Host) == nil {
		return "host", errors.New("Ingresa un nombre de host o una IP válida")
	}
	userOK := userPattern.MatchString(p.User)
	if p.Mode == "RDP" {
		userOK = rdpUser.MatchString(p.User)
	}
	if p.User != "" && !userOK {
		return "user", errors.New("El nombre de usuario no es válido")
	}
	if p.Port != "" && !validPort(p.Port) {
		return "port", errors.New("El puerto debe ser un número entre 1 y 65535")
	}
	return "", nil
}

func (p profile) defaultMode() string {
	switch p.Mode {
	case "SFTP", "Archivos", "RDP", "Serial":
		return p.Mode
	default:
		return "SSH"
	}
}

func (p profile) command(mode string) (string, []string) {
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

func profilePath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "nexoterm", "sessions.json"), err
}

func loadProfiles() ([]profile, error) {
	return readConfig[[]profile]("sessions.json")
}

func writeProfiles(profiles []profile) error {
	return writeConfig("sessions.json", profiles)
}

func readConfig[T any](name string) (T, error) {
	var data T
	path, err := profilePath()
	if err != nil {
		return data, err
	}
	content, err := os.ReadFile(filepath.Join(filepath.Dir(path), name))
	if errors.Is(err, os.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(content, &data)
	return data, err
}

func writeConfig(name string, value any) error {
	path, err := profilePath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".nexoterm-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, name))
}
