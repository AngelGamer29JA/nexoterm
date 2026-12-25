package app

import (
	"strings"

	"github.com/gogpu/gg"

	"nexoterm.local/nexoterm/internal/config"
	"nexoterm.local/nexoterm/ui"
)

type connection struct {
	editIndex     int
	confirmDelete bool
	mode          string
	fields        [5]ui.TextInput // host, user, port, name, folder
	focus         ui.FocusOrder
	error         string
	invalid       string
}

var formInputs = [5]string{"host", "user", "port", "name", "folder"}

func (d *desktop) connect(mode string) {
	d.searching = false
	d.quickFocus = false
	d.form = &connection{mode: mode, editIndex: -1}
	d.form.focus.Set(formInputs[0])
}

func (d *desktop) submit(save, open bool) {
	f := d.form
	p := config.Profile{
		Host: strings.TrimSpace(f.fields[0].Value()), User: strings.TrimSpace(f.fields[1].Value()),
		Port: strings.TrimSpace(f.fields[2].Value()), Name: strings.TrimSpace(f.fields[3].Value()), Folder: strings.TrimSpace(f.fields[4].Value()), Mode: f.mode,
	}
	if field, err := p.InvalidField(); err != nil {
		f.invalid = field
		f.focus.Set(field)
		f.error = err.Error()
		return
	}
	if !save {
		d.open(f.mode, p)
		if d.status != "" {
			f.error = d.status
			return
		}
		d.form = nil
		return
	}
	if p.Name == "" {
		p.Name = p.Host
	}
	profiles := append([]config.Profile(nil), d.profiles...)
	index := f.editIndex
	if index < 0 {
		index = len(profiles)
	}
	for i, existing := range profiles {
		if i != index && strings.EqualFold(existing.Name, p.Name) {
			f.error = "Ya existe un perfil con ese nombre"
			f.invalid = "name"
			f.focus.Set("name")
			return
		}
	}
	if index == len(profiles) {
		profiles = append(profiles, p)
	} else {
		profiles[index] = p
	}
	if err := config.SaveProfiles(profiles); err != nil {
		f.error = "No se pudo guardar el perfil: " + err.Error()
		return
	}
	d.profiles = profiles
	d.profileQuery = ui.TextInput{}
	d.firstProfile = 0
	delete(d.closedFolders, p.Folder)
	d.status = "Perfil guardado: " + p.Name
	d.form = nil
	if open {
		d.open(f.mode, p)
	}
}

func (d *desktop) removeProfile(index int) {
	profiles := append([]config.Profile(nil), d.profiles[:index]...)
	profiles = append(profiles, d.profiles[index+1:]...)
	if err := config.SaveProfiles(profiles); err != nil {
		d.status = err.Error()
		return
	}
	d.status = "Perfil eliminado: " + d.profiles[index].Name
	d.profiles = profiles
	d.firstProfile = min(d.firstProfile, max(0, len(profiles)-d.visibleProfiles()))
}

func (d *desktop) editProfile(i int) {
	p := d.profiles[i]
	d.form = &connection{mode: p.DefaultMode(), editIndex: i, fields: [5]ui.TextInput{ui.NewTextInput(p.Host), ui.NewTextInput(p.User), ui.NewTextInput(p.Port), ui.NewTextInput(p.Name), ui.NewTextInput(p.Folder)}}
	d.form.focus.Set(formInputs[0])
}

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
	d.clearTargets()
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
