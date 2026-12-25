package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Settings are the terminal options that apply to every session.
type Settings struct {
	FontSize int  `json:"fontSize"`
	X11      bool `json:"x11"`
}

// Macro is a one-line command saved under a name.
type Macro struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

// FontSizeOrDefault replaces sizes outside the supported range.
func FontSizeOrDefault(size int) int {
	if size < 11 || size > 24 {
		return 14
	}
	return size
}

func configPath(name string) (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "nexoterm", name), err
}

func LoadProfiles() ([]Profile, error) {
	return Load[[]Profile]("sessions.json")
}

func SaveProfiles(profiles []Profile) error {
	return Save("sessions.json", profiles)
}

// Load reads a configuration file. A missing file is an empty value.
func Load[T any](name string) (T, error) {
	var data T
	path, err := configPath(name)
	if err != nil {
		return data, err
	}
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(content, &data)
	return data, err
}

// Save replaces a configuration file. A file that cannot be read as a T
// is set aside first, since the value being saved does not include its data.
func Save[T any](name string, value T) error {
	path, err := configPath(name)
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
	if _, err := Load[T](name); err != nil {
		aside := path + ".ilegible-" + time.Now().Format("20060102-150405.000")
		if err := os.Rename(path, aside); err != nil {
			return err
		}
	}
	return os.Rename(file.Name(), path)
}

func LightTheme() bool {
	path, err := configPath("theme")
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && strings.TrimSpace(string(data)) == "light"
}

func SaveLightTheme(light bool) error {
	path, err := configPath("theme")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	mode := "dark"
	if light {
		mode = "light"
	}
	return os.WriteFile(path, []byte(mode+"\n"), 0600)
}
