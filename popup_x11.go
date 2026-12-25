package main

import (
	"errors"
	"fmt"
	"image"
	"math"
	"sync"

	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	"nexoterm.local/nexoterm/ui"
)

type popupResult struct {
	action func()
	err    error
}

// x11Popup owns an override-redirect X11 window, not a region of the
// GoGPU surface. A short-lived connection owns the grabs and resources.
type x11Popup struct {
	conn          *xgb.Conn
	window        xproto.Window
	gc            xproto.Gcontext
	depth         byte
	width, height int
	scale         float64
	canvas        *gg.Context
	style         ui.Style
	menu          *ui.Menu
	keymap        *xproto.GetKeyboardMappingReply
	firstKey      xproto.Keycode
	hits          []ui.MenuHit
	hover         int
	result        chan popupResult
	closeOnce     sync.Once
}

func (p *x11Popup) close() {
	p.closeOnce.Do(p.conn.Close)
}

func openX11Popup(theme ui.Theme, menu *ui.Menu, scale float64, keyboard bool, wake func()) (_ *x11Popup, err error) {
	// The popup paints on its own goroutine; don't share mutable font faces.
	style, err := ui.DefaultStyle(theme)
	if err != nil {
		return nil, err
	}
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			conn.Close()
		}
	}()

	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)
	if setup.ImageByteOrder != xproto.ImageOrderLSBFirst || !standardPopupVisual(screen, setup.PixmapFormats) {
		return nil, errors.New("formato gráfico X11 no compatible con el menú")
	}
	pointer, err := xproto.QueryPointer(conn, screen.Root).Reply()
	if err != nil {
		return nil, err
	}
	if !pointer.SameScreen {
		return nil, errors.New("el puntero está en otra pantalla X11")
	}
	point := image.Pt(int(pointer.RootX), int(pointer.RootY))
	if keyboard {
		if focus, err := xproto.GetInputFocus(conn).Reply(); err == nil && focus.Focus > 1 {
			x, y := int16(math.Round(menu.AnchorX*scale)), int16(math.Round(menu.AnchorY*scale))
			if coords, err := xproto.TranslateCoordinates(conn, focus.Focus, screen.Root, x, y).Reply(); err == nil && coords.SameScreen {
				point = image.Pt(int(coords.DstX), int(coords.DstY))
			}
		}
	}
	monitor := popupMonitor(conn, screen, point)
	width, height := menu.PopupSize()
	pixelWidth := min(monitor.Dx(), int(math.Ceil(width*scale)))
	pixelHeight := min(monitor.Dy(), int(math.Ceil(height*scale)))
	if pixelWidth <= 0 || pixelHeight <= 0 {
		return nil, errors.New("tamaño inválido del menú X11")
	}
	origin := placePopup(point, image.Pt(pixelWidth, pixelHeight), monitor)
	id, err := xproto.NewWindowId(conn)
	if err != nil {
		return nil, err
	}
	p := &x11Popup{
		conn: conn, window: id, depth: screen.RootDepth, width: pixelWidth, height: pixelHeight,
		scale: scale, canvas: gg.NewContext(pixelWidth, pixelHeight), style: style,
		menu: menu, hover: -1, result: make(chan popupResult, 1),
	}
	attr := uint32(xproto.CwBackPixel | xproto.CwOverrideRedirect | xproto.CwSaveUnder | xproto.CwEventMask)
	pointerEvents := uint16(xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease | xproto.EventMaskPointerMotion)
	events := uint32(pointerEvents) | xproto.EventMaskExposure | xproto.EventMaskKeyPress | xproto.EventMaskStructureNotify
	background := style.Card
	pixel := uint32(background.R)<<16 | uint32(background.G)<<8 | uint32(background.B)
	if err = xproto.CreateWindowChecked(conn, p.depth, id, screen.Root, int16(origin.X), int16(origin.Y),
		uint16(pixelWidth), uint16(pixelHeight), 0, xproto.WindowClassInputOutput, screen.RootVisual, attr,
		[]uint32{pixel, 1, 1, events}).Check(); err != nil {
		return nil, err
	}
	if err = xproto.ChangePropertyChecked(conn, xproto.PropModeReplace, id, xproto.AtomWmName, xproto.AtomString,
		8, uint32(len("NexoTerm Context Menu")), []byte("NexoTerm Context Menu")).Check(); err != nil {
		return nil, err
	}

	p.gc, err = xproto.NewGcontextId(conn)
	if err != nil {
		return nil, err
	}
	if err = xproto.CreateGCChecked(conn, p.gc, xproto.Drawable(id), 0, nil).Check(); err != nil {
		return nil, err
	}
	p.firstKey = setup.MinKeycode
	p.keymap, err = xproto.GetKeyboardMapping(conn, p.firstKey, byte(int(setup.MaxKeycode)-int(p.firstKey)+1)).Reply()
	if err != nil {
		return nil, err
	}
	if err = xproto.MapWindowChecked(conn, id).Check(); err != nil {
		return nil, err
	}
	mouse, err := xproto.GrabPointer(conn, false, id, pointerEvents, xproto.GrabModeAsync, xproto.GrabModeAsync, 0, 0, xproto.TimeCurrentTime).Reply()
	if err != nil {
		return nil, err
	}
	if mouse.Status != xproto.GrabStatusSuccess {
		return nil, fmt.Errorf("no se pudo abrir el menú X11: captura del puntero (%d)", mouse.Status)
	}
	keys, err := xproto.GrabKeyboard(conn, false, id, xproto.TimeCurrentTime, xproto.GrabModeAsync, xproto.GrabModeAsync).Reply()
	if err != nil {
		return nil, err
	}
	if keys.Status != xproto.GrabStatusSuccess {
		return nil, fmt.Errorf("no se pudo abrir el menú X11: captura del teclado (%d)", keys.Status)
	}
	if err = p.draw(-1, -1); err != nil {
		return nil, err
	}
	go func() {
		result := p.run()
		p.close()
		p.result <- result
		wake()
	}()
	return p, nil
}

func popupMonitor(conn *xgb.Conn, screen *xproto.ScreenInfo, p image.Point) image.Rectangle {
	if randr.Init(conn) == nil {
		if monitors, err := randr.GetMonitors(conn, screen.Root, true).Reply(); err == nil {
			for _, monitor := range monitors.Monitors {
				x, y := int(monitor.X), int(monitor.Y)
				box := image.Rect(x, y, x+int(monitor.Width), y+int(monitor.Height))
				if p.In(box) {
					return box
				}
			}
		}
	}
	return image.Rect(0, 0, int(screen.WidthInPixels), int(screen.HeightInPixels))
}

func placePopup(pointer, size image.Point, monitor image.Rectangle) image.Point {
	x, y := pointer.X, pointer.Y
	if x+size.X > monitor.Max.X {
		x -= size.X
	}
	if y+size.Y > monitor.Max.Y {
		y -= size.Y
	}
	return image.Pt(max(monitor.Min.X, x), max(monitor.Min.Y, y))
}

func standardPopupVisual(screen *xproto.ScreenInfo, formats []xproto.Format) bool {
	for _, format := range formats {
		if format.Depth != screen.RootDepth || format.BitsPerPixel != 32 {
			continue
		}
		for _, depth := range screen.AllowedDepths {
			for _, visual := range depth.Visuals {
				if visual.VisualId == screen.RootVisual {
					return visual.RedMask == 0xff0000 && visual.GreenMask == 0xff00 && visual.BlueMask == 0xff
				}
			}
		}
	}
	return false
}

func (p *x11Popup) draw(x, y float64) error {
	g := p.canvas
	g.Clear()
	g.Push()
	g.Scale(p.scale, p.scale)
	size := ui.Bounds(0, 0, float64(p.width)/p.scale, float64(p.height)/p.scale)
	p.hits = p.style.DrawPopupMenu(g, size, p.menu, x, y).Rows
	g.Pop()
	img := g.Image().(*image.RGBA)
	// Standard little-endian X11 truecolor stores each pixel as BGRX.
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
	}
	maxRows := max(1, (int(xproto.Setup(p.conn).MaximumRequestLength)*4-24)/img.Stride)
	for first := 0; first < p.height; first += maxRows {
		last := min(p.height, first+maxRows)
		if err := xproto.PutImageChecked(p.conn, xproto.ImageFormatZPixmap, xproto.Drawable(p.window), p.gc,
			uint16(p.width), uint16(last-first), 0, int16(first), 0, p.depth, img.Pix[first*img.Stride:last*img.Stride]).Check(); err != nil {
			return err
		}
	}
	return nil
}

func (p *x11Popup) run() popupResult {
	x, y := -1.0, -1.0
	var pressed xproto.Button
	for {
		event, err := p.conn.WaitForEvent()
		if err != nil {
			return popupResult{err: err}
		}
		switch e := event.(type) {
		case nil, xproto.DestroyNotifyEvent, xproto.UnmapNotifyEvent:
			return popupResult{}
		case xproto.MotionNotifyEvent:
			x, y = float64(e.EventX)/p.scale, float64(e.EventY)/p.scale
			row := p.rowAt(x, y)
			if row == p.hover {
				continue
			}
			p.hover = row
			p.menu.PointerMoved()
		case xproto.ButtonPressEvent:
			if e.Detail != 4 && e.Detail != 5 {
				pressed = e.Detail
				continue
			}
			if e.EventX < 0 || e.EventY < 0 || int(e.EventX) >= p.width || int(e.EventY) >= p.height {
				continue
			}
			x, y = float64(e.EventX)/p.scale, float64(e.EventY)/p.scale
			if e.Detail == 4 {
				p.menu.Scroll(-1)
			} else {
				p.menu.Scroll(1)
			}
		case xproto.ButtonReleaseEvent:
			if pressed != e.Detail {
				continue
			}
			pressed = 0
			if e.Detail != 1 || e.EventX < 0 || e.EventY < 0 || int(e.EventX) >= p.width || int(e.EventY) >= p.height {
				return popupResult{}
			}
			if row := p.rowAt(float64(e.EventX)/p.scale, float64(e.EventY)/p.scale); row >= 0 {
				return popupResult{action: p.hits[row].Action}
			}
			continue
		case xproto.KeyPressEvent:
			key := p.key(e.Detail)
			if key == gc.KeyUnknown {
				continue
			}
			var mods gc.Modifiers
			if e.State&xproto.KeyButMaskShift != 0 {
				mods |= gc.ModShift
			}
			result := p.menu.HandleKey(gc.KeyEvent{Key: key, Mods: mods})
			if result.Dismiss {
				return popupResult{action: result.Action}
			}
			p.hover = -2
		case xproto.ExposeEvent:
			if e.Count != 0 {
				continue
			}
		default:
			continue
		}
		if err := p.draw(x, y); err != nil {
			return popupResult{err: err}
		}
	}
}

func (p *x11Popup) rowAt(x, y float64) int {
	for i, row := range p.hits {
		if row.Bounds.Contains(x, y) {
			return i
		}
	}
	return -1
}

func (p *x11Popup) key(detail xproto.Keycode) gc.Key {
	index := (int(detail) - int(p.firstKey)) * int(p.keymap.KeysymsPerKeycode)
	if index < 0 || index >= len(p.keymap.Keysyms) {
		return gc.KeyUnknown
	}
	switch p.keymap.Keysyms[index] {
	case 0xff1b:
		return gc.KeyEscape
	case 0xff0d, 0xff8d:
		return gc.KeyEnter
	case 0xff09, 0xfe20:
		return gc.KeyTab
	case 0xff50:
		return gc.KeyHome
	case 0xff57:
		return gc.KeyEnd
	case 0xff52:
		return gc.KeyUp
	case 0xff54:
		return gc.KeyDown
	case 0x20:
		return gc.KeySpace
	default:
		return gc.KeyUnknown
	}
}
