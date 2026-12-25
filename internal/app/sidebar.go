package app

import (
	"fmt"
	"path"
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/ui"
)

func (d *desktop) sidebarEdge() float64 {
	if d.sidebarHidden {
		return 0
	}
	return sidebarWidth
}

func (d *desktop) focusProfileSearch() {
	d.sidebarHidden, d.section, d.quickFocus = false, showSessions, false
	d.searching = true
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
		selected := d.section == sidebarSection(i)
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
		d.hits = append(d.hits, hit{r, func() { d.section = sidebarSection(i) }})
	}
	s.Separator(g, 0, headerBottom+48, sidebarWidth-1, headerBottom+48)
	if d.section == showMacros {
		d.drawMacros(g)
	} else if d.section == showFiles {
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
	ui.Label(g, d.fonts.bold, "Archivos remotos", 17, headerBottom+81, d.style.Foreground)
	d.control(g, ui.Bounds(12, headerBottom+96, 264, 34), "Nueva conexión SFTP", "folder", ui.Outline, func() { d.connect("Archivos") })
	if t := d.current(); t != nil && (t.Mode == "SSH" || t.Mode == "SFTP") {
		d.control(g, ui.Bounds(12, headerBottom+138, 264, 34), "Abrir archivos de la sesión", "server", ui.Ghost, func() { d.open("Archivos", t.Profile) })
	}
	if t := d.current(); t != nil && t.ShowingFiles() && !t.Finished.Load() {
		view := t.Browser.Snapshot()
		d.control(g, ui.Bounds(12, headerBottom+138, 264, 32), view.Dir, "folder", ui.Ghost, func() { d.sftpChangePath(t) })
		y := float64(headerBottom + 176)
		for _, entry := range view.Files {
			if !entry.IsDir() {
				continue
			}
			if y > d.height-footerHeight-105 {
				break
			}
			d.control(g, ui.Bounds(15, y, 262, 30), entry.Name(), "folder", ui.Ghost, func() { t.Browser.ChangeDir(path.Join(view.Dir, entry.Name())) })
			y += 31
		}
		return
	}
	y := float64(headerBottom + 200)
	for i, t := range d.tabs {
		if t.Mode != "Archivos" {
			continue
		}
		if y > d.height-footerHeight-65 {
			break
		}
		d.control(g, ui.Bounds(12, y, 264, 31), t.Title, "folder", ui.Ghost, func() { d.selectTab(i) })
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
			if t.Profile == p && !t.Finished.Load() {
				dot = s.Ring
				break
			}
		}
		ui.Fill(g, ui.Bounds(16, y+14, 7, 7), 4, dot)
		ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, p.Name, sidebarWidth-112), 32, y+22, s.Foreground)
		mode := p.DefaultMode()
		if mode == "Archivos" {
			mode = "SFTP"
		}
		g.SetFont(d.fonts.monoSmall)
		w, _ := g.MeasureString(mode)
		d.protocolBadge(g, mode, sidebarWidth-18-w-13, y+7)
		d.hits = append(d.hits, hit{r, func() { d.open(p.DefaultMode(), p) }})
		d.contextTargets = append(d.contextTargets, contextTarget{r, p.Name, func() []ui.MenuItem { return d.profileItems(i) }})
	}
	if count < len(rows) {
		y := d.height - footerHeight - 55
		d.toolbarButton(g, ui.Bounds(13, y, 35, 24), "‹", "", ui.Ghost, func() { d.firstProfile = max(0, d.firstProfile-1) })
		d.toolbarButton(g, ui.Bounds(sidebarWidth-49, y, 35, 24), "›", "", ui.Ghost, func() { d.firstProfile = min(len(rows)-count, d.firstProfile+1) })
		ui.Label(g, d.fonts.label, fmt.Sprintf("%d–%d / %d", d.firstProfile+1, d.firstProfile+count, len(rows)), 105, y+15, s.MutedForeground)
	}
}

func (d *desktop) matchingProfiles() []int {
	var matches []int
	filter := strings.ToLower(strings.TrimSpace(d.profileQuery.Value()))
	for i, p := range d.profiles {
		if strings.Contains(strings.ToLower(p.Name+" "+p.Host+" "+p.User+" "+p.Folder), filter) {
			matches = append(matches, i)
		}
	}
	return matches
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
