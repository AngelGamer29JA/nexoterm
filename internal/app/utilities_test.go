package app

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/internal/session"
)

func TestMacroPersistenceAndProfileFolders(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	items := []config.Macro{{Name: "Uso de disco", Command: "df -h"}}
	if err := config.Save("macros.json", items); err != nil {
		t.Fatal(err)
	}
	got, err := config.Load[[]config.Macro]("macros.json")
	if err != nil || !reflect.DeepEqual(got, items) {
		t.Fatalf("%+v %v", got, err)
	}
	d := desktop{profiles: []config.Profile{{Host: "test", Folder: "Trabajo"}, {Host: "lab"}}, closedFolders: map[string]bool{"Trabajo": true}}
	if rows := d.profileRows(d.matchingProfiles()); len(rows) != 3 {
		t.Fatalf("folder did not collapse: %+v", rows)
	}
	d.profileQuery.Insert("trabajo", 120)
	if rows := d.profileRows(d.matchingProfiles()); len(rows) != 2 || rows[1].index != 0 {
		t.Fatalf("search did not expose the matching profile: %+v", rows)
	}
}

func TestMultiExecUsesVisibleTerminalsOnly(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	d := &desktop{}
	for range 3 {
		tab, err := session.Open("Local", config.Profile{}, false, 80, 16, func() {})
		if err != nil {
			t.Fatal(err)
		}
		defer tab.Close()
		d.tabs = append(d.tabs, tab)
	}
	d.panes = []paneTarget{{index: 0}, {index: 1}}
	d.composeCommand("printf 'MULTI_%s\\n' OK", true)
	d.tool.primary()
	deadline := time.Now().Add(2 * time.Second)
	for !(screenContains(d.tabs[0], "MULTI_OK") && screenContains(d.tabs[1], "MULTI_OK")) {
		if time.Now().After(deadline) {
			t.Fatal("visible terminals did not both receive the command")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if screenContains(d.tabs[2], "MULTI_OK") {
		t.Fatal("the hidden terminal received a broadcast")
	}
}

func screenContains(t *session.Terminal, value string) bool {
	var screen strings.Builder
	for _, cell := range t.Snapshot().Cells {
		screen.WriteString(cell.Content)
	}
	return strings.Contains(screen.String(), value)
}
