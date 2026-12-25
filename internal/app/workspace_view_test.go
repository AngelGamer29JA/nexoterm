package app

import "testing"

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
