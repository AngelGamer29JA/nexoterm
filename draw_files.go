package main

import (
	"fmt"
	"path"
	"strings"

	"github.com/gogpu/gg"
	"github.com/gogpu/gogpu"

	"nexoterm.local/nexoterm/ui"
)

func (d *desktop) drawFiles(g *gg.Context, card rect, t *terminal, view fileView) {
	b := t.browser
	left := card.X + 16
	right := card.X + card.W - 16
	y := card.Y + 15
	rowWidth := right - left
	ui.Label(g, d.fonts.bold, "Archivos remotos", left, y+16, d.style.Foreground)
	if t.finished.Load() {
		ui.Label(g, d.fonts.label, "Conexión cerrada", right-104, y+15, d.style.Warning)
	} else if !view.busy {
		d.control(g, ui.Bounds(right-209, y-3, 120, 28), "Actualizar", "refresh", ui.Ghost, func() { b.changeDir(view.dir) })
		d.control(g, ui.Bounds(right-83, y-3, 83, 28), "Subir", "plus", ui.Default, func() {
			files, err := d.app.ShowOpenFileDialog(gogpu.FileDialogOptions{Title: "Elige el archivo que quieres subir"})
			if err != nil {
				d.status = err.Error()
			} else if len(files) != 0 {
				b.upload(files[0], view.dir)
			}
		})
	} else {
		ui.Label(g, d.fonts.label, "Procesando…", right-86, y+15, d.style.MutedForeground)
	}

	y += 36
	d.control(g, ui.Bounds(left, y, 34, 28), "‹", "", ui.Ghost, func() {
		if !t.finished.Load() && !view.busy {
			b.changeDir(path.Dir(view.dir))
		}
	})
	ui.Fill(g, ui.Bounds(left+42, y, rowWidth-42, 28), 6, d.style.Card)
	ui.Label(g, d.fonts.mono, ui.Fit(g, d.fonts.mono, view.dir, rowWidth-108), left+51, y+19, d.style.MutedForeground)
	if !view.busy && !t.finished.Load() {
		d.control(g, ui.Bounds(right-31, y, 30, 28), "", "edit", ui.Ghost, func() { d.sftpChangePath(t) })
	}
	y += 45
	ui.Label(g, d.fonts.label, "NOMBRE", left+14, y+14, d.style.MutedForeground)
	sizeX := right - 171
	permissions := rowWidth >= 560
	if permissions {
		sizeX = right - 211
		ui.Label(g, d.fonts.label, "PERMISOS", right-128, y+14, d.style.MutedForeground)
	}
	ui.Label(g, d.fonts.label, "TAMAÑO", sizeX, y+14, d.style.MutedForeground)
	ui.Line(g, left, y+24, right, y+24, d.style.Border)
	y += 25
	rows := max(1, int((card.Y+card.H-64-y)/33))
	b.offset = min(b.offset, max(0, len(view.files)-rows))
	end := min(b.offset+rows, len(view.files))
	for _, f := range view.files[b.offset:end] {
		current := f
		r := ui.Bounds(left, y, rowWidth, 32)
		name := current.Name()
		canOpen := current.IsDir() && !t.finished.Load() && !view.busy
		canGet := current.Mode().IsRegular() && !t.finished.Load() && !view.busy
		if name == b.selection || r.Contains(d.hoverX, d.hoverY) {
			ui.Fill(g, r, 6, d.style.Card)
		}
		foreground := d.style.Foreground
		if current.IsDir() {
			name += "/"
			foreground = d.style.Ring
		}
		glyph := "file"
		if current.IsDir() {
			glyph = "folder"
		}
		ui.Icon(g, glyph, left+13, y+8, foreground)
		ui.Label(g, d.fonts.body, ui.Fit(g, d.fonts.body, name, sizeX-left-54), left+36, y+21, foreground)
		if current.Mode().IsRegular() {
			ui.Label(g, d.fonts.label, fileSize(current.Size()), sizeX, y+21, d.style.MutedForeground)
		}
		if permissions {
			ui.Label(g, d.fonts.mono, current.Mode().Perm().String()[1:], right-128, y+21, d.style.MutedForeground)
		}
		if canOpen || canGet {
			d.hits = append(d.hits, hit{r, func() {
				b.selection = current.Name()
				if canOpen {
					b.changeDir(path.Join(view.dir, current.Name()))
				}
			}})
		}
		remote := path.Join(view.dir, current.Name())
		d.contextTargets = append(d.contextTargets, contextTarget{r, current.Name(), func() []ui.MenuItem {
			items := []ui.MenuItem{action("copy", "Copiar ruta", "", func() { d.copyText(remote) })}
			if canOpen {
				items = append(items, action("folder", "Abrir carpeta", "", func() { b.changeDir(remote) }))
			}
			if canGet {
				items = append(items, action("down", "Descargar", "", func() { d.pickDownload(b, remote) }))
			}
			return items
		}})
		y += 33
	}
	if len(view.files) == 0 {
		ui.Label(g, d.fonts.body, "Carpeta vacía", left+14, y+33, d.style.MutedForeground)
	}

	statusY := card.Y + card.H - 42
	ui.Line(g, left, statusY-8, right, statusY-8, d.style.Border)
	status := view.status
	if status == "" {
		status = fmt.Sprintf("%d elementos", len(view.files))
		if len(view.files) > rows {
			status = fmt.Sprintf("%d–%d de %d", b.offset+1, end, len(view.files))
		}
	}
	ui.Label(g, d.fonts.label, ui.Fit(g, d.fonts.label, status, rowWidth-203), left, statusY+18, d.style.MutedForeground)
	if len(view.files) > rows {
		d.control(g, ui.Bounds(right-190, statusY, 30, 30), "‹", "", ui.Ghost, func() { b.offset = max(0, b.offset-rows) })
		d.control(g, ui.Bounds(right-154, statusY, 30, 30), "›", "", ui.Ghost, func() { b.offset = min(len(view.files)-rows, b.offset+rows) })
	}
	for _, f := range view.files {
		if f.Name() != b.selection || !f.Mode().IsRegular() || view.busy || t.finished.Load() {
			continue
		}
		name := f.Name()
		d.control(g, ui.Bounds(right-122, statusY, 122, 30), "Descargar", "down", ui.Default, func() {
			d.pickDownload(b, path.Join(view.dir, name))
		})
		break
	}
}

func (d *desktop) pickDownload(b *fileBrowser, remote string) {
	file, err := d.app.ShowSaveFileDialog(gogpu.FileDialogOptions{Title: "Guardar archivo como", DefaultFilename: path.Base(remote)})
	if err != nil {
		d.status = err.Error()
	} else if file != "" {
		b.download(remote, file)
	}
}

func fileSize(size int64) string {
	const kib = 1024
	switch {
	case size >= kib*kib*kib:
		return fmt.Sprintf("%.1f GiB", float64(size)/(kib*kib*kib))
	case size >= kib*kib:
		return fmt.Sprintf("%.1f MiB", float64(size)/(kib*kib))
	case size >= kib:
		return fmt.Sprintf("%.1f KiB", float64(size)/kib)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

func (d *desktop) sftpChangePath(t *terminal) {
	current := t.browser.snapshot().dir
	field := newToolField("path", "Ruta remota", "/home/usuario", current, 1024)
	tool := &utilityDialog{title: "Ir a carpeta", fields: []*toolField{field}, submit: "Abrir"}
	tool.primary = func() {
		dest := strings.TrimSpace(field.input.Value())
		if dest == "" {
			tool.error = "Indica la ruta de la carpeta."
			return
		}
		if t.finished.Load() {
			tool.error = "La conexión se cerró."
			return
		}
		if !path.IsAbs(dest) {
			dest = path.Join(current, dest)
		} else {
			dest = path.Clean(dest)
		}
		t.browser.changeDir(dest)
		d.tool = nil
	}
	d.showTool(tool)
}
