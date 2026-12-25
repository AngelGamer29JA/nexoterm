package app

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

func TestConfigWarningStaysUntilDismissed(t *testing.T) {
	dir := configDir(t)
	for _, name := range []string{"sessions.json", "macros.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := testDesktop(t)
	d.loadConfig()
	d.addTerminal(idleTerminal().Terminal)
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
