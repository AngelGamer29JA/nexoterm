package main

import (
	"fmt"
	"path"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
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
	d.hits = d.hits[:0]
	d.contextTargets = d.contextTargets[:0]
	d.textTargets = d.textTargets[:0]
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

func (d *desktop) drawToolbar(g *gg.Context) {
	s := d.chromeStyle()
	y := float64(titleHeight + 6)
	ui.Fill(g, ui.Bounds(0, titleHeight, d.width, toolbarHeight), 0, d.style.Background)
	s.Separator(g, 0, headerBottom-.5, d.width, headerBottom-.5)
	d.toolbarButton(g, ui.Bounds(12, y, 32, 32), "", "panel", ui.Ghost, d.toggleSidebar)
	d.toolbarButton(g, ui.Bounds(52, y, 120, 32), "Nueva sesión", "plus", ui.Default, func() { d.connect("SSH") })
	d.toolbarButton(g, ui.Bounds(180, y, 98, 32), "Túneles", "network", ui.Outline, d.openTunnels)
	multi := "MultiExec OFF"
	fg, bg := s.Foreground, s.Card
	if d.multiExec {
		multi = "MultiExec ON"
		fg, bg = s.Warning, ui.RGB(0x33271a)
	}
	r := ui.Bounds(286, y, 118, 32)
	border := s.Border
	if r.Contains(d.hoverX, d.hoverY) {
		bg = s.Hover
	}
	if d.multiExec {
		border = s.Warning
	}
	ui.Fill(g, r, 6, border)
	ui.Fill(g, r.Inset(1), 5, bg)
	ui.Icon(g, "zap", r.X+9, r.Y+8, fg)
	ui.Label(g, d.fonts.label, multi, r.X+28, r.Y+20, fg)
	d.hits = append(d.hits, hit{r, d.toggleMultiExec})

	right := d.width - 186
	groupWidth := min(210.0, max(89, right-426))
	x := (412 + right - groupWidth) / 2
	pill := ui.Bounds(x, y+1, groupWidth, 30)
	s.Panel(g, pill, 6)
	step := (groupWidth - 6) / 4
	long := []string{"1 panel", "2 col.", "2 filas", "4 paneles"}
	short := []string{"1", "2C", "2F", "4"}
	for i, label := range long {
		r := ui.Bounds(x+3+float64(i)*step, y+4, step-1, 24)
		mode := paneLayout(i)
		fg := s.MutedForeground
		if mode == d.layout {
			ui.Fill(g, r, 4, s.Accent)
			fg = s.Foreground
		} else if r.Contains(d.hoverX, d.hoverY) {
			ui.Fill(g, r, 4, s.Hover)
		}
		if groupWidth < 185 {
			label = short[i]
		}
		g.SetFont(d.fonts.label)
		w, _ := g.MeasureString(label)
		ui.Label(g, d.fonts.label, label, r.X+(r.W-w)/2, r.Y+16, fg)
		d.hits = append(d.hits, hit{r, func() { d.layout = mode }})
	}

	x11 := ui.Bounds(d.width-188, y+3, 100, 26)
	label, ink := "X11 OFF", s.MutedForeground
	if d.settings.X11 {
		label, ink = "X11 SSH", s.Ring
	}
	ui.Fill(g, x11, 13, s.Border)
	ui.Fill(g, x11.Inset(1), 12, s.Card)
	ui.Fill(g, ui.Bounds(x11.X+9, x11.Y+10, 6, 6), 3, ink)
	ui.Label(g, d.fonts.label, label, x11.X+22, x11.Y+17, ink)
	d.hits = append(d.hits, hit{x11, d.toggleX11})
	d.toolbarButton(g, ui.Bounds(d.width-80, y, 32, 32), "", "settings", ui.Outline, d.openSettings)
	glyph := "sun"
	if d.light {
		glyph = "moon"
	}
	d.toolbarButton(g, ui.Bounds(d.width-40, y, 32, 32), "", glyph, ui.Outline, func() { d.setTheme(!d.light) })
}

func (d *desktop) visibleProfiles() int {
	return max(1, int((d.height-264)/35))
}

func (d *desktop) drawSidebar(g *gg.Context) {
	ui.Fill(g, ui.Bounds(0, headerBottom, sidebarWidth, d.height-headerBottom-footerHeight), 0, d.style.Background)
	d.style.Separator(g, sidebarWidth-.5, headerBottom, sidebarWidth-.5, d.height-footerHeight)
	s := d.chromeStyle()
	seg := ui.Bounds(8, headerBottom+8, sidebarWidth-16, 33)
	ui.Fill(g, seg, 6, s.Card)
	for i, label := range []string{"Sesiones", "SFTP", "Macros"} {
		r := ui.Bounds(12+90*float64(i), headerBottom+12, 85, 25)
		selected := (i == 0 && !d.filesSidebar && !d.macrosSidebar) || (i == 1 && d.filesSidebar) || (i == 2 && d.macrosSidebar)
		fg := d.style.MutedForeground
		if selected {
			ui.Fill(g, r, 4, s.Accent)
			fg = s.Foreground
		} else if r.Contains(d.hoverX, d.hoverY) {
			ui.Fill(g, r, 6, d.style.Hover)
			fg = d.style.Foreground
		}
		g.SetFont(d.fonts.label)
		w, _ := g.MeasureString(label)
		ui.Label(g, d.fonts.label, label, r.X+(r.W-w)/2, r.Y+17, fg)
		d.hits = append(d.hits, hit{r, func() { d.filesSidebar, d.macrosSidebar = i == 1, i == 2 }})
	}
	s.Separator(g, 0, headerBottom+48, sidebarWidth-1, headerBottom+48)
	if d.macrosSidebar {
		d.drawMacros(g)
	} else if d.filesSidebar {
		d.drawSFTPSidebar(g)
	} else {
		d.drawProfiles(g)
	}
	y := d.height - footerHeight - 29
	d.style.Separator(g, 0, y, sidebarWidth-1, y)
	ui.Label(g, d.fonts.label, fmt.Sprintf("%d perfiles", len(d.profiles)), 13, y+19, d.style.MutedForeground)
	ui.Label(g, d.fonts.label, fmt.Sprintf("%d activas", d.runningSessions()), sidebarWidth-67, y+19, d.style.Ring)
}

func (d *desktop) drawSFTPSidebar(g *gg.Context) {
	ui.Label(g, d.fonts.bold, "Archivos remotos", 17, 121+sidebarShift+12, d.style.Foreground)
	d.control(g, ui.Bounds(12, 136+sidebarShift+12, 264, 34), "Nueva conexión SFTP", "folder", ui.Outline, func() { d.connect("Archivos") })
	if t := d.current(); t != nil && (t.mode == "SSH" || t.mode == "SFTP") {
		d.control(g, ui.Bounds(12, 178+sidebarShift+12, 264, 34), "Abrir archivos de la sesión", "server", ui.Ghost, func() { d.open("Archivos", t.profile) })
	}
	if t := d.current(); t != nil && t.showingFiles() && !t.finished.Load() {
		view := t.browser.snapshot()
		d.control(g, ui.Bounds(12, 178+sidebarShift+12, 264, 32), view.dir, "folder", ui.Ghost, func() { d.sftpChangePath(t) })
		y := float64(216 + sidebarShift + 12)
		for _, entry := range view.files {
			if !entry.IsDir() {
				continue
			}
			if y > d.height-footerHeight-105 {
				break
			}
			d.control(g, ui.Bounds(15, y, 262, 30), entry.Name(), "folder", ui.Ghost, func() { t.browser.changeDir(path.Join(view.dir, entry.Name())) })
			y += 31
		}
		return
	}
	y := float64(240 + sidebarShift + 12)
	for i, t := range d.tabs {
		if t.mode != "Archivos" {
			continue
		}
		if y > d.height-footerHeight-65 {
			break
		}
		d.control(g, ui.Bounds(12, y, 264, 31), t.title, "folder", ui.Ghost, func() { d.selectTab(i) })
		y += 35
	}
}

func (d *desktop) drawProfiles(g *gg.Context) {
	s := d.chromeStyle()
	search := ui.Bounds(8, headerBottom+57, sidebarWidth-16, 32)
	s.Field(g, search, ui.ControlState{Focused: d.searching}, false)
	ui.Icon(g, "search", search.X+9, search.Y+8, s.MutedForeground)
	d.drawText(g, &d.profileQuery, ui.Bounds(search.X, search.Y, search.W-33, 32),
		ui.Bounds(search.X+31, search.Y+3, search.W-65, 26), "Filtrar sesiones...", d.searching, func() { d.searching = true })
	if d.profileQuery.Value() != "" {
		d.control(g, ui.Bounds(search.X+search.W-30, search.Y+2, 28, 28), "", "close", ui.Ghost, func() {
			d.profileQuery = ui.TextInput{}
			d.firstProfile = 0
			d.searching = true
		})
	}
	s.Separator(g, 0, headerBottom+97, sidebarWidth-1, headerBottom+97)
	rows := d.profileRows(d.matchingProfiles())
	if len(rows) == 0 {
		message := "Sin perfiles guardados"
		if d.profileQuery.Value() != "" {
			message = "No hay coincidencias"
		}
		ui.Label(g, d.fonts.label, message, 16, headerBottom+128, s.MutedForeground)
		if len(d.profiles) == 0 {
			d.toolbarButton(g, ui.Bounds(10, headerBottom+140, 156, 31), "Nueva sesión", "plus", ui.Ghost, func() { d.connect("SSH") })
		}
		return
	}
	count := d.visibleProfiles()
	d.firstProfile = min(d.firstProfile, max(0, len(rows)-count))
	for j := d.firstProfile; j < min(len(rows), d.firstProfile+count); j++ {
		row := rows[j]
		y := float64(headerBottom+105) + float64(j-d.firstProfile)*35
		r := ui.Bounds(8, y, sidebarWidth-16, 35)
		if row.index < 0 {
			glyph := "chevron"
			if d.closedFolders[row.folder] {
				glyph = "right"
			}
			name := row.folder
			if name == "" {
				name = "Sin carpeta"
			}
			ui.Icon(g, glyph, 12, y+8, s.MutedForeground)
			ui.Label(g, d.fonts.chrome, ui.Fit(g, d.fonts.chrome, strings.ToUpper(name), sidebarWidth-47), 31, y+18, s.MutedForeground)
			d.hits = append(d.hits, hit{r, func() {
				if d.profileQuery.Value() != "" {
					return
				}
				if d.closedFolders == nil {
					d.closedFolders = make(map[string]bool)
				}
				d.closedFolders[row.folder] = !d.closedFolders[row.folder]
			}})
			continue
		}
		i := row.index
		p := d.profiles[i]
		hover := r.Contains(d.hoverX, d.hoverY)
		if hover {
			ui.Fill(g, r, 5, s.Hover)
		}
		dot := s.MutedForeground
		for _, t := range d.tabs {
			if t.profile == p && !t.finished.Load() {
				dot = s.Ring
				break
			}
		}
		ui.Fill(g, ui.Bounds(16, y+14, 7, 7), 4, dot)
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, p.Name, sidebarWidth-112), 32, y+22, s.Foreground)
		mode := p.defaultMode()
		if mode == "Archivos" {
			mode = "SFTP"
		}
		g.SetFont(d.fonts.monoSmall)
		w, _ := g.MeasureString(mode)
		d.protocolBadge(g, mode, sidebarWidth-18-w-13, y+7)
		d.hits = append(d.hits, hit{r, func() { d.open(p.defaultMode(), p) }})
		d.contextTargets = append(d.contextTargets, contextTarget{r, p.Name, func() []ui.MenuItem { return d.profileItems(i) }})
	}
	if count < len(rows) {
		y := d.height - footerHeight - 55
		d.toolbarButton(g, ui.Bounds(13, y, 35, 24), "‹", "", ui.Ghost, func() { d.firstProfile = max(0, d.firstProfile-1) })
		d.toolbarButton(g, ui.Bounds(sidebarWidth-49, y, 35, 24), "›", "", ui.Ghost, func() { d.firstProfile = min(len(rows)-count, d.firstProfile+1) })
		ui.Label(g, d.fonts.label, fmt.Sprintf("%d–%d / %d", d.firstProfile+1, d.firstProfile+count, len(rows)), 105, y+15, s.MutedForeground)
	}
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
			close := d.workspaceTab(g, r, t.title, !d.home && i == d.active, true, !t.finished.Load())
			d.hits = append(d.hits, hit{r, func() { d.selectTab(i) }})
			d.toolbarButton(g, close, "", "close", ui.Ghost, func() { d.closeTab(i) })
			d.contextTargets = append(d.contextTargets, contextTarget{r, t.title, func() []ui.MenuItem { return d.tabItems(i) }})
			x += tabWidth
		}
	}
	plusX := min(x+2, d.width-39)
	if overflow {
		plusX = d.width - 38
	}
	d.toolbarButton(g, ui.Bounds(plusX, y, 29, 29), "", "plus", ui.Ghost, func() { d.connect("SSH") })
}

func (d *desktop) gridSize(r rect) (int, int) {
	return max(1, min(512, int(r.W/d.fonts.cellWidth))), max(1, min(256, int(r.H/d.lineHeight())))
}

func (d *desktop) drawTerminal(g *gg.Context, border rect, index int) {
	t := d.tabs[index]
	d.style.Panel(g, border, 8)
	if index == d.active && d.layout != singlePane {
		ui.Fill(g, border, 8, d.style.Ring)
		ui.Fill(g, border.Inset(1), 7, d.style.Card)
	}
	if t.browser != nil {
		view := t.browser.snapshot()
		if view.dir != "" {
			d.panes = append(d.panes, paneTarget{index: index, card: border})
			if border.W >= 408 && border.H >= 285 {
				d.drawFiles(g, border, t, view)
			} else {
				ui.Label(g, d.fonts.bold, "Archivos remotos", border.X+13, border.Y+29, d.style.Foreground)
				d.control(g, ui.Bounds(border.X+13, border.Y+45, 135, 32), "Maximizar", "panel", ui.Outline, func() { d.layout = singlePane; d.selectTab(index) })
			}
			return
		}
	}
	bg, ink := terminalBG, terminalText
	if d.light {
		bg, ink = ui.RGB(0xffffff), ui.RGB(0x18181b)
	}
	s := d.chromeStyle()
	ui.Fill(g, border, 0, bg)
	ui.Fill(g, ui.Bounds(border.X, border.Y, border.W, 28), 0, s.Card)
	s.Separator(g, border.X, border.Y+27.5, border.X+border.W, border.Y+27.5)
	if index == d.active && d.layout != singlePane {
		ui.Line(g, border.X, border.Y, border.X+border.W, border.Y, s.Ring)
	}
	d.contextTargets = append(d.contextTargets, contextTarget{border, "Terminal", func() []ui.MenuItem { return d.terminalItems(t) }})
	dot := s.Ring
	if t.finished.Load() {
		dot = s.MutedForeground
	}
	ui.Fill(g, ui.Bounds(border.X+12, border.Y+11, 6, 6), 3, dot)
	g.SetFont(d.fonts.chrome)
	title := ui.Fit(g, d.fonts.chrome, t.title, max(70, border.W*.42))
	width, _ := g.MeasureString(title)
	ui.Label(g, d.fonts.chrome, title, border.X+25, border.Y+18, s.Foreground)
	if t.profile.Host != "" {
		hostX := border.X + 34 + width
		ui.Label(g, d.fonts.monoSmall, ui.Fit(g, d.fonts.monoSmall, "("+t.profile.Host+")", border.X+border.W-hostX-95), hostX, border.Y+18, s.MutedForeground)
	}
	mode := t.mode
	if mode == "Local" {
		mode = "PTY"
	}
	if t.finished.Load() {
		mode = "Finalizada"
	}
	g.SetFont(d.fonts.monoSmall)
	w, _ := g.MeasureString(mode)
	ui.Label(g, d.fonts.monoSmall, mode, border.X+border.W-w-12, border.Y+18, s.MutedForeground)

	grid := terminalGrid(border)
	cols, rows := d.gridSize(grid)
	lineHeight := d.lineHeight()
	t.resize(cols, rows)
	view := t.snapshot()
	d.panes = append(d.panes, paneTarget{index: index, card: border, grid: grid, view: view})
	if index == d.active {
		d.grid, d.last = grid, view
	}

	start, end := min(t.selStart, t.selEnd), max(t.selStart, t.selEnd)
	for i, cell := range view.cells {
		bg := cell.Style.Bg
		if cell.Style.Attrs&uv.AttrReverse != 0 {
			bg = cell.Style.Fg
			if bg == nil {
				bg = ink
			}
		}
		if i >= start && i <= end {
			bg = terminalSelection
		}
		if bg != nil {
			x := grid.X + float64(i%view.cols)*d.fonts.cellWidth
			y := grid.Y + float64(i/view.cols)*lineHeight
			ui.Fill(g, ui.Bounds(x, y, d.fonts.cellWidth, lineHeight), 0, bg)
		}
	}
	for i, cell := range view.cells {
		if cell.Content == "" || cell.Content == " " || cell.Style.Attrs&uv.AttrConceal != 0 {
			continue
		}
		x := grid.X + float64(i%view.cols)*d.fonts.cellWidth
		y := grid.Y + float64(i/view.cols)*lineHeight
		fg := cell.Style.Fg
		if cell.Style.Attrs&uv.AttrReverse != 0 {
			fg = cell.Style.Bg
			if fg == nil {
				fg = bg
			}
		}
		if fg == nil {
			fg = ink
		}
		face := d.fonts.mono
		if cell.Style.Attrs&uv.AttrBold != 0 {
			face = d.fonts.monoBold
		}
		ui.Label(g, face, cell.Content, x, y+lineHeight-5, fg)
		if cell.Style.Underline != uv.UnderlineNone {
			ui.Line(g, x, y+lineHeight-3, x+float64(cell.Width)*d.fonts.cellWidth, y+lineHeight-3, fg)
		}
	}
	if index == d.active && view.showCursor && d.form == nil && d.tool == nil {
		x := grid.X + float64(view.cursor.X)*d.fonts.cellWidth
		y := grid.Y + float64(view.cursor.Y)*lineHeight
		ui.Fill(g, ui.Bounds(x, y+lineHeight-3, d.fonts.cellWidth, 2), 0, terminalAccent)
	}
}

var formInputs = [5]string{"host", "user", "port", "name", "folder"}

func (d *desktop) dialogButton(g *gg.Context, r rect, id, text, icon string, variant ui.Variant, pressed bool, action func()) {
	f := d.form
	f.focus.Add(id, action)
	d.style.DrawButton(g, r, ui.Button{Text: text, Icon: icon, Variant: variant, State: ui.ControlState{
		Focused: f.focus.Current() == id, Hovered: r.Contains(d.hoverX, d.hoverY), Pressed: pressed,
	}})
	d.hits = append(d.hits, hit{r, func() {
		f.focus.Set(id)
		action()
	}})
}

func (d *desktop) drawForm(g *gg.Context) {
	f := d.form
	f.focus.Begin()
	d.hits = d.hits[:0]
	d.contextTargets = d.contextTargets[:0]
	d.textTargets = d.textTargets[:0]
	dialog := d.style.Dialog(g, ui.Bounds(0, 0, d.width, d.height), 492, 510)
	x, y := dialog.X, dialog.Y
	title := "Nueva conexión"
	if f.editIndex >= 0 {
		title = "Editar perfil"
	}
	ui.Label(g, d.fonts.heading, title, x+24, y+43, d.style.Foreground)
	d.style.Separator(g, x+1, y+57, x+491, y+57)
	d.dialogButton(g, ui.Bounds(x+431, y+18, 35, 30), "close", "", "close", ui.Ghost, false, func() { d.form = nil })
	for i, mode := range []string{"SSH", "Archivos", "SFTP", "RDP", "Serial"} {
		name := mode
		if mode == "SFTP" {
			name = "SFTP CLI"
		}
		r := ui.Bounds(x+24+float64(i)*90, y+61, 84, 32)
		d.dialogButton(g, r, "mode-"+mode, name, "", ui.Ghost, f.mode == mode, func() { f.mode = mode; f.error, f.invalid = "", "" })
	}
	hints := []string{"servidor.ejemplo.com", "Usuario de tu sistema", "22 / configuración de OpenSSH", "Nombre para guardar", "Por ejemplo, Producción"}
	labels := []string{"Host", "Usuario (opcional)", "Puerto (opcional)", "Perfil (opcional)", "Carpeta (opcional)"}
	if f.mode == "RDP" {
		hints[1], hints[2] = "DOMINIO\\usuario", "3389"
	}
	if f.mode == "Serial" {
		labels[0], hints[0] = "Dispositivo serial", "/dev/ttyUSB0"
		labels[1], hints[1] = "Usuario", "No se utiliza en serial"
		labels[2], hints[2] = "Baudios (opcional)", "115200"
	}
	for i, title := range labels {
		fieldY := y + 117 + float64(i)*57
		ui.Label(g, d.fonts.label, title, x+24, fieldY, d.style.MutedForeground)
		r := ui.Bounds(x+24, fieldY+8, 444, 34)
		id := formInputs[i]
		focused := f.focus.Current() == id
		if f.mode == "Serial" && id == "user" {
			d.style.Field(g, r, ui.ControlState{Disabled: true}, false)
			ui.Label(g, d.fonts.body, hints[i], r.X+10, r.Y+22, d.style.MutedForeground)
			continue
		}
		d.style.Field(g, r, ui.ControlState{Focused: focused}, f.invalid == id)
		f.focus.Add(id, nil)
		d.drawText(g, &f.fields[i], r, ui.Bounds(r.X+10, r.Y+3, r.W-20, r.H-6), hints[i], focused, func() { f.focus.Set(id) })
	}
	if f.error != "" {
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, f.error, 444), x+24, y+433, d.style.Destructive)
	}
	d.dialogButton(g, ui.Bounds(x+24, y+454, 151, 35), "save", "Guardar perfil", "", ui.Outline, false, func() { d.submit(true, false) })
	if f.editIndex >= 0 {
		remove := "Eliminar"
		if f.confirmDelete {
			remove = "Confirmar"
		}
		d.dialogButton(g, ui.Bounds(x+184, y+454, 118, 35), "delete", remove, "", ui.Destructive, false, func() {
			if !f.confirmDelete {
				f.confirmDelete = true
				return
			}
			d.removeProfile(f.editIndex)
			d.form = nil
		})
	} else {
		d.dialogButton(g, ui.Bounds(x+181, y+454, 151, 35), "save-open", "Guardar y abrir", "", ui.Ghost, false, func() { d.submit(true, true) })
	}
	d.dialogButton(g, ui.Bounds(x+342, y+454, 126, 35), "connect", "Conectar", "", ui.Default, false, func() { d.submit(false, true) })
}
