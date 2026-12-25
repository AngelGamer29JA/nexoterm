// Package config holds the profiles, macros and settings that NexoTerm saves.
package config

import (
	"errors"
	"net"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Profile is a saved destination. For serial devices, Host is the path and Port
// the speed.
type Profile struct {
	Folder string `json:"folder,omitempty"`
	Mode   string `json:"mode,omitempty"`
	Name   string `json:"name"`
	Host   string `json:"host"`
	User   string `json:"user,omitempty"`
	Port   string `json:"port,omitempty"`
}

var hostPattern = regexp.MustCompile(`^[[:alnum:]][[:alnum:]._-]*$`)
var userPattern = regexp.MustCompile(`^[[:alnum:]_][[:alnum:]_.-]*$`)

// ValidHost accepts a host name or an IP address, and nothing that a program
// could read as an option.
func ValidHost(host string) bool {
	return hostPattern.MatchString(host) || net.ParseIP(host) != nil
}

// ValidPort accepts a decimal port without signs or leading zeros.
func ValidPort(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535 && strconv.Itoa(n) == port
}

func (p Profile) Validate() error {
	_, err := p.InvalidField()
	return err
}

// InvalidField names the first field that is not valid, and why.
func (p Profile) InvalidField() (string, error) {
	if p.Mode == "Serial" {
		return serialFields(p.Host, p.Port)
	}
	if !ValidHost(p.Host) {
		return "host", errors.New("Ingresa un nombre de host o una IP válida")
	}
	userOK := userPattern.MatchString(p.User)
	if p.Mode == "RDP" {
		userOK = rdpUser.MatchString(p.User)
	}
	if p.User != "" && !userOK {
		return "user", errors.New("El nombre de usuario no es válido")
	}
	if p.Port != "" && !ValidPort(p.Port) {
		return "port", errors.New("El puerto debe ser un número entre 1 y 65535")
	}
	return "", nil
}

func (p Profile) DefaultMode() string {
	switch p.Mode {
	case "SFTP", "Archivos", "RDP", "Serial":
		return p.Mode
	default:
		return "SSH"
	}
}

// Address is what the interface shows as the destination of a profile.
func (p Profile) Address() string {
	if p.Mode == "Serial" {
		return p.Host
	}
	address := p.Host
	if p.Port != "" {
		address = net.JoinHostPort(p.Host, p.Port)
	}
	if p.User != "" {
		address = p.User + "@" + address
	}
	return address
}

// ParseTarget reads a destination such as user@host:port.
func ParseTarget(text string) (Profile, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Profile{}, errors.New("Ingresa un host para conectarte")
	}
	if net.ParseIP(text) != nil {
		return Profile{Host: text}, nil
	}
	if !strings.Contains(text, "://") {
		text = "ssh://" + text
	}
	u, err := url.Parse(text)
	if err != nil || u.Scheme != "ssh" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || strings.HasSuffix(u.Host, ":") {
		return Profile{}, errors.New("Usa el formato usuario@host:puerto")
	}
	p := Profile{Host: u.Hostname(), Port: u.Port()}
	if u.User != nil {
		if _, set := u.User.Password(); set {
			return Profile{}, errors.New("Introduce la contraseña solo cuando OpenSSH la solicite")
		}
		p.User = u.User.Username()
	}
	return p, p.Validate()
}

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
