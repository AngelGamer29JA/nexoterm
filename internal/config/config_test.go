package config

import (
	"os"
	"path/filepath"
	"reflect"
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
		{"sessions.json", func() error { return SaveProfiles([]Profile{{Name: "nuevo", Host: "nuevo.example"}}) }},
		{"macros.json", func() error { return Save("macros.json", []Macro{{Name: "a", Command: "b"}}) }},
		{"terminal.json", func() error { return Save("terminal.json", Settings{FontSize: 15}) }},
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
		if err := SaveProfiles([]Profile{{Name: "a", Host: "a.example"}}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %v, err = %v", entries, err)
	}
}

func TestProfileRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	want := []Profile{{Name: "Desarrollo", Host: "dev.example", User: "dev", Port: "2222"}}
	if err := SaveProfiles(want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProfiles()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("profiles = %+v, err = %v", got, err)
	}
}

func TestParseTarget(t *testing.T) {
	for _, tt := range []struct {
		input, host, user, port string
	}{
		{"dev.example", "dev.example", "", ""},
		{"ops@server.example:2222", "server.example", "ops", "2222"},
		{" ssh://ops@[2001:db8::1]:22 ", "2001:db8::1", "ops", "22"},
		{"2001:db8::1", "2001:db8::1", "", ""},
	} {
		got, err := ParseTarget(tt.input)
		if err != nil || got.Host != tt.host || got.User != tt.user || got.Port != tt.port {
			t.Fatalf("parseTarget(%q) = %+v, %v", tt.input, got, err)
		}
	}
	for _, input := range []string{"", "ops:secret@server", "server:0", "-F", "ssh://server/path", "http://server", "server:"} {
		if _, err := ParseTarget(input); err == nil {
			t.Fatalf("accepted invalid target %q", input)
		}
	}
}
