package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	dir := filepath.Join(root, "nexoterm")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSavingKeepsUnreadableConfig(t *testing.T) {
	for _, tc := range []struct {
		name string
		save func() error
	}{
		{"sessions.json", func() error { return writeProfiles([]profile{{Name: "nuevo", Host: "nuevo.example"}}) }},
		{"macros.json", func() error { return writeConfig("macros.json", []commandMacro{{Name: "a", Command: "b"}}) }},
		{"terminal.json", func() error { return writeConfig("terminal.json", terminalSettings{FontSize: 15}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := configDir(t)
			damaged := `[{"name":"prod","host":"prod.example"},{"na`
			if err := os.WriteFile(filepath.Join(dir, tc.name), []byte(damaged), 0600); err != nil {
				t.Fatal(err)
			}
			// The second save finds a readable file and must not add a copy.
			for range 2 {
				if err := tc.save(); err != nil {
					t.Fatal(err)
				}
			}
			copies, err := filepath.Glob(filepath.Join(dir, tc.name+".*"))
			if err != nil || len(copies) != 1 {
				t.Fatalf("copies = %q, err = %v; want exactly one", copies, err)
			}
			if data, err := os.ReadFile(copies[0]); err != nil || string(data) != damaged {
				t.Fatalf("copy = %q, err = %v", data, err)
			}
		})
	}
}

func TestSavingReadableConfigLeavesNoCopies(t *testing.T) {
	dir := configDir(t)
	for range 2 {
		if err := writeProfiles([]profile{{Name: "a", Host: "a.example"}}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %v, err = %v", entries, err)
	}
}

func TestConfigWarningStaysUntilDismissed(t *testing.T) {
	dir := configDir(t)
	for _, name := range []string{"sessions.json", "macros.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := testDesktop(t)
	d.loadConfig()
	d.addTerminal(idleTerminal())
	if d.tool == nil {
		t.Fatal("the warning disappeared when the first tab opened")
	}
	for _, name := range []string{"sessions.json", "macros.json"} {
		if !strings.Contains(strings.Join(d.tool.lines, "\n"), name) {
			t.Errorf("the warning does not mention %s", name)
		}
	}
	d.tool.primary()
	if d.tool != nil {
		t.Fatal("the warning cannot be dismissed")
	}
}

func TestNoConfigWarningOnFirstRun(t *testing.T) {
	configDir(t)
	d := testDesktop(t)
	d.loadConfig()
	if d.tool != nil {
		t.Fatalf("unexpected warning: %+v", d.tool)
	}
}
