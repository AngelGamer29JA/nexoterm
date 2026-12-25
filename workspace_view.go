package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

const (
	toolbarHeight = 44
	headerBottom  = titleHeight + toolbarHeight
	sidebarShift  = headerBottom - 52
	tabHeight     = 36
	footerHeight  = 29
)

type paneLayout uint8

const (
	singlePane paneLayout = iota
	twoColumns
	twoRows
	fourPanes
)

type paneTarget struct {
	index      int
	card, grid rect
	view       terminalView
}

func (d *desktop) sidebarEdge() float64 {
	if d.sidebarHidden {
		return 0
	}
	return sidebarWidth
}

func (d *desktop) focusProfileSearch() {
	d.sidebarHidden, d.filesSidebar, d.macrosSidebar, d.quickFocus = false, false, false, false
	d.searching = true
}

func (d *desktop) selectTab(index int) {
	if previous := d.current(); previous != nil && index != d.active {
		previous.selecting = false
	}
	d.home = false
	d.active = index
	d.quickFocus = false
	d.searching = false
}

func (d *desktop) focusPaneAt(x, y float64) {
	for _, pane := range d.panes {
		if pane.card.Contains(x, y) {
			d.selectTab(pane.index)
			d.grid, d.last = pane.grid, pane.view
			return
		}
	}
}

func (d *desktop) paneRects() []rect {
	columns, rows := 1, 1
	switch d.layout {
	case twoColumns:
		columns = 2
	case twoRows:
		rows = 2
	case fourPanes:
		columns, rows = 2, 2
	}
	const gap = 1
	left, top := d.sidebarEdge(), float64(headerBottom+tabHeight)
	if d.multiExec && !d.home {
		top += 42
	}
	width := max(1, (d.width-left-float64(columns-1)*gap)/float64(columns))
	height := max(1, (d.height-top-footerHeight-float64(rows-1)*gap)/float64(rows))
	var result []rect
	for row := range rows {
		for column := range columns {
			result = append(result, ui.Bounds(left+float64(column)*(width+gap), top+float64(row)*(height+gap), width, height))
		}
	}
	return result
}

func terminalGrid(card rect) rect {
	return ui.Bounds(card.X+14, card.Y+42, max(1, card.W-28), max(1, card.H-48))
}

func (d *desktop) drawPanes(g *gg.Context) {
	if d.home || len(d.tabs) == 0 {
		d.drawHome(g)
		return
	}
	panes := d.paneRects()
	start := max(0, min(d.active, len(d.tabs)-len(panes)))
	for i, card := range panes {
		if index := start + i; index < len(d.tabs) {
			d.drawTerminal(g, card, index)
		} else {
			d.style.Panel(g, card, 8)
			r := ui.Bounds(card.X+(card.W-160)/2, card.Y+(card.H-34)/2, 160, 34)
			d.control(g, r, "Terminal local", "plus", ui.Outline, func() { d.open("Local", profile{}) })
		}
	}
}

func (d *desktop) drawHome(g *gg.Context) {
	left := d.sidebarEdge()
	width := min(800.0, d.width-left-48)
	x := left + (d.width-left-width)/2
	y := float64(headerBottom + tabHeight + 36)
	ui.Label(g, d.fonts.heading, "Inicio rápido", x, y+27, d.style.Foreground)
	ui.Label(g, d.fonts.body, "Conéctate por SSH, gestiona archivos SFTP o ejecuta comandos en paralelo.", x, y+51, d.style.MutedForeground)
	d.control(g, ui.Bounds(x+width-151, y+13, 151, 35), "Nueva sesión", "plus", ui.Default, func() { d.connect("SSH") })
	bar := ui.Bounds(x, y+76, width, 63)
	d.style.Panel(g, bar, 10)
	d.protocolBadge(g, "SSH", x+13, bar.Y+20)
	field := ui.Bounds(x+65, bar.Y+13, width-191, 37)
	d.style.Field(g, field, ui.ControlState{Focused: d.quickFocus}, d.quickError != "")
	d.drawText(g, &d.quick, field, field.Inset(6), "usuario@host:puerto", d.quickFocus, func() { d.quickFocus = true })
	d.control(g, ui.Bounds(x+width-114, bar.Y+13, 101, 37), "Conectar", "", ui.Default, d.submitQuick)
	if d.quickError != "" {
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, d.quickError, width), x, bar.Y+83, d.style.Destructive)
	}
	y = bar.Y + 111
	ui.Label(g, d.fonts.label, "PERFILES GUARDADOS", x, y, d.style.MutedForeground)
	if len(d.profiles) == 0 {
		card := ui.Bounds(x, y+16, width, 78)
		d.style.Panel(g, card, 9)
		ui.Label(g, d.fonts.body, "Aún no hay perfiles guardados.", x+14, y+43, d.style.MutedForeground)
		d.control(g, ui.Bounds(x+11, y+50, 147, 30), "Crear perfil", "plus", ui.Ghost, func() { d.connect("SSH") })
		return
	}
	columns := 2
	if width >= 620 {
		columns = 3
	}
	cardWidth := (width - float64(columns-1)*10) / float64(columns)
	for i, p := range d.profiles[:min(len(d.profiles), 2*columns)] {
		card := ui.Bounds(x+float64(i%columns)*(cardWidth+10), y+16+float64(i/columns)*76, cardWidth, 66)
		if card.Y+card.H > d.height-footerHeight-9 {
			break
		}
		d.style.Panel(g, card, 8)
		if card.Contains(d.hoverX, d.hoverY) {
			ui.Fill(g, card.Inset(1), 7, d.style.Hover)
		}
		ui.Icon(g, "server", card.X+11, card.Y+13, d.style.MutedForeground)
		ui.Label(g, d.fonts.bold, ui.Fit(g, d.fonts.bold, p.Name, card.W-45), card.X+34, card.Y+25, d.style.Foreground)
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, profileAddress(p), card.W-27), card.X+12, card.Y+49, d.style.MutedForeground)
		d.hits = append(d.hits, hit{card, func() { d.open(p.defaultMode(), p) }})
		d.contextTargets = append(d.contextTargets, contextTarget{card, p.Name, func() []ui.MenuItem { return d.profileItems(i) }})
	}
}

func profileAddress(p profile) string {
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

func parseQuickTarget(text string) (profile, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return profile{}, errors.New("Ingresa un host para conectarte")
	}
	if net.ParseIP(text) != nil {
		return profile{Host: text}, nil
	}
	if !strings.Contains(text, "://") {
		text = "ssh://" + text
	}
	u, err := url.Parse(text)
	if err != nil || u.Scheme != "ssh" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || strings.HasSuffix(u.Host, ":") {
		return profile{}, errors.New("Usa el formato usuario@host:puerto")
	}
	p := profile{Host: u.Hostname(), Port: u.Port()}
	if u.User != nil {
		if _, set := u.User.Password(); set {
			return profile{}, errors.New("Introduce la contraseña solo cuando OpenSSH la solicite")
		}
		p.User = u.User.Username()
	}
	return p, p.validate()
}

func (d *desktop) submitQuick() {
	p, err := parseQuickTarget(d.quick.Value())
	if err != nil {
		d.quickFocus = true
		d.quickError = err.Error()
		return
	}
	d.open("SSH", p)
	if d.home {
		d.quickError = d.status
	}
}

func (d *desktop) drawFooter(g *gg.Context) {
	y := d.height - footerHeight
	ui.Fill(g, ui.Bounds(0, y, d.width, footerHeight), 0, d.style.Card)
	d.style.Separator(g, 0, y, d.width, y)
	left, accent := "Inicio", false
	if t := d.current(); t != nil {
		left = t.mode
		if t.mode == "Local" {
			left = "Terminal local"
		} else {
			left += " · " + profileAddress(t.profile)
		}
		if t.finished.Load() {
			left += " · Finalizada"
		}
		accent = !t.finished.Load()
	}
	ink := d.style.MutedForeground
	if accent {
		ink = d.style.Ring
	}
	ui.Fill(g, ui.Bounds(13, y+12, 6, 6), 3, ink)
	ui.Label(g, d.fonts.monoSmall, ui.Fit(g, d.fonts.monoSmall, left+" · UTF-8", d.width*.44), 27, y+18, d.style.Foreground)
	status := d.status
	if status == "" {
		x11 := "OFF"
		if d.settings.X11 {
			x11 = "ON"
		}
		layout := []string{"1", "2 col.", "2 filas", "4"}[d.layout]
		status = fmt.Sprintf("X11: %s   Fuente: %dpx   Paneles: %s", x11, d.settings.FontSize, layout)
	}
	g.SetFont(d.fonts.monoSmall)
	status = ui.Fit(g, d.fonts.monoSmall, status, d.width*.48)
	w, _ := g.MeasureString(status)
	ui.Label(g, d.fonts.monoSmall, status, d.width-13-w, y+18, d.style.MutedForeground)
}

type profileRow struct {
	folder string
	index  int // -1 is a folder header
}

func (d *desktop) profileRows(matches []int) []profileRow {
	groups := make(map[string][]int)
	var folders []string
	for _, i := range matches {
		folder := d.profiles[i].Folder
		if _, ok := groups[folder]; !ok {
			folders = append(folders, folder)
		}
		groups[folder] = append(groups[folder], i)
	}
	var rows []profileRow
	for _, folder := range folders {
		rows = append(rows, profileRow{folder: folder, index: -1})
		if !d.closedFolders[folder] || d.profileQuery.Value() != "" {
			for _, i := range groups[folder] {
				rows = append(rows, profileRow{index: i})
			}
		}
	}
	return rows
}
