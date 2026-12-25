package app

import (
	"strings"
	"testing"

	gc "github.com/gogpu/gpucontext"
)

func TestShortcutLabelsMatchTheirKeys(t *testing.T) {
	type press struct {
		key   gc.Key
		shift bool
	}
	seen := map[press]string{}
	for _, s := range shortcuts {
		want := "Ctrl+Mayús+"
		if s.plain {
			want = "Ctrl+"
		}
		if s.key == gc.KeyComma {
			want += ","
		} else {
			want += string(rune('A' + s.key - gc.KeyA))
		}
		if s.label != want {
			t.Errorf("the key of %q is %q", s.label, want)
		}
		presses := []press{{s.key, !s.plain}}
		if s.short != 0 {
			presses = append(presses, press{s.short, false})
		}
		for _, p := range presses {
			if other := seen[p]; other != "" {
				t.Errorf("%s and %s share a key", other, s.label)
			}
			seen[p] = s.label
		}
	}
}

func TestMenusOnlyShowShortcutsFromTheTable(t *testing.T) {
	d := testDesktop(t)
	tab := idleTerminal()
	d.addTerminal(tab.Terminal)
	known := map[string]bool{"": true}
	for _, s := range shortcuts {
		known[s.label] = true
	}
	items := append(d.newItems(), d.tabItems(0)...)
	items = append(items, d.terminalItems(tab.Terminal)...)
	for i := range chromeMenus {
		items = append(items, d.chromeMenuItems(i)...)
	}
	for _, item := range items {
		if strings.HasPrefix(item.Shortcut, "Ctrl") && !known[item.Shortcut] {
			t.Errorf("%s shows %s, which is not in the table", item.Title, item.Shortcut)
		}
	}
}
