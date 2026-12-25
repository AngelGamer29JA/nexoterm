package main

import "testing"

func TestParseQuickTarget(t *testing.T) {
	for _, tt := range []struct {
		input, host, user, port string
	}{
		{"dev.example", "dev.example", "", ""},
		{"ops@server.example:2222", "server.example", "ops", "2222"},
		{" ssh://ops@[2001:db8::1]:22 ", "2001:db8::1", "ops", "22"},
		{"2001:db8::1", "2001:db8::1", "", ""},
	} {
		got, err := parseQuickTarget(tt.input)
		if err != nil || got.Host != tt.host || got.User != tt.user || got.Port != tt.port {
			t.Fatalf("parseQuickTarget(%q) = %+v, %v", tt.input, got, err)
		}
	}
	for _, input := range []string{"", "ops:secret@server", "server:0", "-F", "ssh://server/path", "http://server", "server:"} {
		if _, err := parseQuickTarget(input); err == nil {
			t.Fatalf("accepted invalid target %q", input)
		}
	}
}

func TestSplitPaneBounds(t *testing.T) {
	d := &desktop{width: 720, height: 540}
	for _, tt := range []struct {
		layout paneLayout
		count  int
	}{
		{singlePane, 1}, {twoColumns, 2}, {twoRows, 2}, {fourPanes, 4},
	} {
		d.layout = tt.layout
		panes := d.paneRects()
		if len(panes) != tt.count {
			t.Fatalf("layout %d: got %d panes", tt.layout, len(panes))
		}
		for i, r := range panes {
			if r.X < d.sidebarEdge() || r.Y < toolbarHeight+tabHeight || r.X+r.W > d.width || r.Y+r.H > d.height-footerHeight {
				t.Fatalf("pane outside workspace: %+v", r)
			}
			for _, other := range panes[:i] {
				if other.Contains(r.X, r.Y) || r.Contains(other.X, other.Y) {
					t.Fatalf("panels overlap: %+v and %+v", r, other)
				}
			}
		}
	}
	d.sidebarHidden = true
	if r := d.paneRects()[0]; r.X >= sidebarWidth {
		t.Fatal("hidden sidebar did not free panel space")
	}
}
