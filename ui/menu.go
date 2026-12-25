package ui

import (
	"fmt"
	"strings"

	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"
)

// MenuItem with an empty Title is a separator. A nil Action disables a row.
type MenuItem struct {
	Icon, Title, Shortcut string
	Action                func()
	Destructive           bool
}

// Menu is the state shared by dropdowns, context menus, and command palettes.
type Menu struct {
	Title, EmptyText           string
	Items                      []MenuItem
	AnchorX, AnchorY           float64
	Filterable                 bool
	Query                      TextInput
	active, offset, maxOffset  int
	usingPointer, revealActive bool
	Compact                    bool
}

func NewMenu(title string, x, y float64, items []MenuItem) *Menu {
	return &Menu{Title: title, AnchorX: x, AnchorY: y, Items: items, active: -1}
}

func NewCommand(placeholder, empty string, items []MenuItem) *Menu {
	m := &Menu{Title: placeholder, EmptyText: empty, Items: items, Filterable: true}
	m.FilterChanged()
	return m
}

func (m *Menu) entries() []MenuItem {
	if !m.Filterable {
		return m.Items
	}
	query := strings.ToLower(strings.TrimSpace(m.Query.Value()))
	var out []MenuItem
	for _, item := range m.Items {
		if item.Title != "" && strings.Contains(strings.ToLower(item.Title), query) {
			out = append(out, item)
		}
	}
	return out
}

// FilterChanged resets navigation after the host edits Query.
func (m *Menu) FilterChanged() {
	m.offset, m.active = 0, -1
	m.usingPointer = false
	m.move(m.entries(), 1)
}

func (m *Menu) move(items []MenuItem, delta int) {
	pos := m.active
	if pos < 0 && delta < 0 {
		pos = 0
	}
	for range items {
		pos = (pos + delta + len(items)) % len(items)
		if items[pos].Title != "" && items[pos].Action != nil {
			m.active = pos
			m.revealActive = true
			return
		}
	}
}

func (m *Menu) PointerMoved() { m.usingPointer = true }

func (m *Menu) Scroll(rows int) {
	m.offset = max(0, min(m.maxOffset, m.offset+rows))
	m.usingPointer = true
}

// MenuResult lets the host dismiss the menu before executing an action.
type MenuResult struct {
	Dismiss bool
	Action  func()
}

// HandleKey handles list navigation and activation. Route editing keys to
// Query.HandleKey first when Filterable is true.
func (m *Menu) HandleKey(e gc.KeyEvent) MenuResult {
	m.usingPointer = false
	items := m.entries()
	switch e.Key {
	case gc.KeyEscape:
		return MenuResult{Dismiss: true}
	case gc.KeyDown, gc.KeyUp, gc.KeyTab:
		delta := 1
		if e.Key == gc.KeyUp || e.Key == gc.KeyTab && e.Mods.HasShift() {
			delta = -1
		}
		m.move(items, delta)
	case gc.KeyHome:
		m.active = -1
		m.move(items, 1)
	case gc.KeyEnd:
		m.active = 0
		m.move(items, -1)
	case gc.KeyEnter, gc.KeySpace:
		if e.Key == gc.KeySpace && m.Filterable {
			return MenuResult{}
		}
		if m.active >= 0 && m.active < len(items) && items[m.active].Action != nil {
			return MenuResult{Dismiss: true, Action: items[m.active].Action}
		}
	}
	return MenuResult{}
}

type MenuHit struct {
	Bounds Rect
	Action func()
}

// MenuLayout reports the hit areas for enabled rows and the optional filter.
type MenuLayout struct {
	Rows         []MenuHit
	Search, Text Rect
}

// DrawMenu places an anchored menu or draws the command palette. The host
// registers the returned hit boxes and handles outside-click dismissal.
func (s Style) DrawMenu(g *gg.Context, viewport Rect, m *Menu, mouseX, mouseY float64) MenuLayout {
	return s.drawMenu(g, viewport, m, mouseX, mouseY, false)
}

// PopupSize returns the preferred size of a standalone menu in logical points.
func (m *Menu) PopupSize() (width, height float64) {
	width, header, row := m.metrics()
	return width, menuHeight(m.entries(), header, row, m.Filterable)
}

// DrawPopupMenu paints the same rows on an independent window's canvas.
func (s Style) DrawPopupMenu(g *gg.Context, viewport Rect, m *Menu, mouseX, mouseY float64) MenuLayout {
	return s.drawMenu(g, viewport, m, mouseX, mouseY, true)
}

func (m *Menu) metrics() (width, header, row float64) {
	switch {
	case m.Filterable:
		return 494, 50, 32
	case m.Compact:
		return 224, 5, 26
	default:
		return 272, 32, 32
	}
}

func menuRowHeight(item MenuItem, height float64) float64 {
	if item.Title == "" {
		return 9
	}
	return height
}

func menuHeight(items []MenuItem, header, row float64, filterable bool) float64 {
	height := header + 7
	for _, item := range items {
		height += menuRowHeight(item, row)
	}
	if len(items) == 0 && filterable {
		height += 42
	}
	return height
}

func (s Style) drawMenu(g *gg.Context, viewport Rect, m *Menu, mouseX, mouseY float64, popup bool) MenuLayout {
	items := m.entries()
	width, header, itemHeight := m.metrics()
	if m.Compact {
		s.Body = s.Small
	}
	if m.Filterable {
		Fill(g, viewport, 0, s.Overlay)
	}
	margin := 8.0
	if popup {
		margin = 0
	}
	width = max(1, min(width, viewport.W-margin*2))
	available := max(header+39, viewport.H-margin*2)
	numRows := len(items)
	scrolling := menuHeight(items, header, itemHeight, m.Filterable) > available
	if scrolling {
		numRows = min(len(items), max(1, int((available-header-30)/itemHeight)))
	}
	m.maxOffset = max(0, len(items)-numRows)
	if m.revealActive && m.active >= 0 {
		m.offset = min(m.offset, m.active)
		m.offset = max(m.offset, m.active-numRows+1)
		m.revealActive = false
	}
	m.offset = max(0, min(m.maxOffset, m.offset))
	visible := items[m.offset : m.offset+numRows]
	height := menuHeight(visible, header, itemHeight, m.Filterable)
	if scrolling {
		height += 23
	}
	x, y := m.AnchorX, m.AnchorY
	if m.Filterable {
		x = viewport.X + (viewport.W-width)/2
		y = viewport.Y + 86
	}
	x = max(viewport.X+margin, min(x, viewport.X+viewport.W-width-margin))
	y = max(viewport.Y+margin, min(y, viewport.Y+viewport.H-height-margin))
	if popup {
		x, y = viewport.X, viewport.Y
		Fill(g, viewport, 0, s.Card)
	} else {
		Fill(g, Rect{x + 2, y + 5, width, height}, s.Radius+2, s.Shadow)
	}
	s.Panel(g, Rect{x, y, width, height}, s.Radius+2)
	layout := MenuLayout{}

	if m.Filterable {
		Icon(g, "search", x+15, y+17, s.MutedForeground)
		layout.Search = Rect{x + 11, y + 7, max(0, width-68), 35}
		layout.Text = Rect{x + 42, y + 7, max(0, width-110), 35}
		if layout.Text.W > 0 {
			s.DrawInput(g, &m.Query, layout.Text, m.Title, true)
		}
		s.Kbd(g, "Esc", x+width-52, y+12)
		Line(g, x+1, y+47, x+width-1, y+47, s.Border)
	} else if m.Title != "" {
		Label(g, s.Small, Fit(g, s.Small, m.Title, width-25), x+13, y+21, s.MutedForeground)
		Line(g, x+5, y+29, x+width-5, y+29, s.Border)
	}
	y += header
	if len(visible) == 0 && m.Filterable {
		Label(g, s.Body, Fit(g, s.Body, m.EmptyText, width-30), x+15, y+27, s.MutedForeground)
	}
	for i, item := range visible {
		if item.Title == "" {
			Line(g, x+6, y+4, x+width-6, y+4, s.Border)
			y += menuRowHeight(item, itemHeight)
			continue
		}
		r := Rect{x + 5, y + 1, width - 10, itemHeight - 2}
		fg := s.Foreground
		if item.Destructive {
			fg = s.Destructive
		}
		if item.Action == nil {
			fg = s.MutedForeground
		} else {
			if (!m.usingPointer && m.active == i+m.offset) || (m.usingPointer && r.Contains(mouseX, mouseY)) {
				Fill(g, r, max(0, s.Radius-2), s.Hover)
			}
			layout.Rows = append(layout.Rows, MenuHit{r, item.Action})
		}
		Icon(g, item.Icon, x+13, y+8, fg)
		textX := x + 39
		if item.Icon == "" {
			textX = x + 13
		}
		right := x + width - 13
		if item.Shortcut != "" {
			shortcut := Fit(g, s.Small, item.Shortcut, width*0.37)
			sw, _ := g.MeasureString(shortcut)
			Label(g, s.Small, shortcut, right-sw, y+itemHeight/2+4, s.MutedForeground)
			right -= sw + 10
		}
		Label(g, s.Body, Fit(g, s.Body, item.Title, right-textX), textX, y+itemHeight/2+4, fg)
		y += menuRowHeight(item, itemHeight)
	}
	if scrolling {
		Line(g, x+5, y+3, x+width-5, y+3, s.Border)
		Label(g, s.Small, fmt.Sprintf("%d–%d / %d", m.offset+1, m.offset+numRows, len(items)), x+13, y+itemHeight/2+4, s.MutedForeground)
	}
	return layout
}
