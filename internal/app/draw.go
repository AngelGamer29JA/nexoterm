package app

import (
	"github.com/gogpu/gg"
	gt "github.com/gogpu/gg/text"

	"nexoterm.local/nexoterm/ui"
)

const (
	sidebarWidth = 288
)

type fonts struct {
	label, body, bold, chrome, heading, mono, monoBold, monoSmall gt.Face
	cellWidth                                                     float64
}

func loadFonts() (fonts, error) {
	var f fonts
	for _, face := range []struct {
		dst          *gt.Face
		size         float64
		mono, strong bool
	}{
		{&f.label, 12, false, false}, {&f.body, 14, false, false}, {&f.bold, 14, false, true},
		{&f.chrome, 12, false, true}, {&f.heading, 27, false, true},
		{&f.mono, 14, true, false}, {&f.monoBold, 14, true, true}, {&f.monoSmall, 10, true, false},
	} {
		var err error
		*face.dst, err = ui.GeistFace(face.size, face.mono, face.strong)
		if err != nil {
			return fonts{}, err
		}
	}
	scratch := gg.NewContext(1, 1)
	scratch.SetFont(f.mono)
	f.cellWidth, _ = scratch.MeasureString("M")
	return f, nil
}

func (d *desktop) control(g *gg.Context, r rect, text, icon string, variant ui.Variant, action func()) {
	d.style.DrawButton(g, r, ui.Button{Text: text, Icon: icon, Variant: variant,
		State: ui.ControlState{Hovered: r.Contains(d.hoverX, d.hoverY), Disabled: action == nil}})
	if action != nil {
		d.hits = append(d.hits, hit{r, action})
	}
}

func (d *desktop) draw(g *gg.Context) {
	d.clearTargets()
	d.panes = d.panes[:0]
	ui.Fill(g, ui.Bounds(0, 0, d.width, d.height), 0, d.style.Background)
	d.drawTitlebar(g)
	d.drawToolbar(g)
	if !d.sidebarHidden {
		d.drawSidebar(g)
	}
	d.drawTabs(g)
	if d.multiExec && !d.home {
		d.drawMultiExec(g)
	}
	d.drawPanes(g)
	d.drawFooter(g)

	if d.form != nil {
		d.drawForm(g)
	}
	if d.tool != nil {
		d.drawTool(g)
	}
	d.drawMenu(g)
}

func (d *desktop) drawTabs(g *gg.Context) {
	left := d.sidebarEdge()
	y := float64(headerBottom + 4)
	s := d.chromeStyle()
	ui.Fill(g, ui.Bounds(left, headerBottom, d.width-left, tabHeight), 0, d.style.Background)
	s.Separator(g, left, headerBottom+tabHeight-.5, d.width, headerBottom+tabHeight-.5)
	r := ui.Bounds(left+8, y, 58, tabHeight-4)
	d.workspaceTab(g, r, "Inicio", d.home, false, false)
	d.hits = append(d.hits, hit{r, d.openHome})
	x := left + 70
	space := d.width - x - 40
	overflow := len(d.tabs) > int(space/111)
	if overflow {
		space -= 58
		d.toolbarButton(g, ui.Bounds(d.width-97, y, 28, 29), "‹", "", ui.Ghost, func() {
			if len(d.tabs) > 0 {
				d.selectTab((d.active + len(d.tabs) - 1) % len(d.tabs))
			}
		})
		d.toolbarButton(g, ui.Bounds(d.width-68, y, 28, 29), "›", "", ui.Ghost, func() {
			if len(d.tabs) > 0 {
				d.selectTab((d.active + 1) % len(d.tabs))
			}
		})
	}
	count := max(1, int(space/111))
	if len(d.tabs) > 0 {
		tabWidth := min(143.0, space/float64(min(count, len(d.tabs))))
		start := max(0, min(d.active-count+1, len(d.tabs)-count))
		for i := start; i < min(start+count, len(d.tabs)); i++ {
			t := d.tabs[i]
			r := ui.Bounds(x, y, tabWidth-4, tabHeight-4)
			close := d.workspaceTab(g, r, t.Title, !d.home && i == d.active, true, !t.Finished.Load())
			d.hits = append(d.hits, hit{r, func() { d.selectTab(i) }})
			d.toolbarButton(g, close, "", "close", ui.Ghost, func() { d.closeTab(i) })
			d.contextTargets = append(d.contextTargets, contextTarget{r, t.Title, func() []ui.MenuItem { return d.tabItems(i) }})
			x += tabWidth
		}
	}
	plusX := min(x+2, d.width-39)
	if overflow {
		plusX = d.width - 38
	}
	d.toolbarButton(g, ui.Bounds(plusX, y, 29, 29), "", "plus", ui.Ghost, func() { d.connect("SSH") })
}
