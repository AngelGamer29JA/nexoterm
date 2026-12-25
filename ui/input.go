package ui

import (
	"sort"
	"strings"
	"unicode"

	"github.com/gogpu/gg"
	gc "github.com/gogpu/gpucontext"
	"github.com/rivo/uniseg"
)

// TextInput stores a single-line editable value. The zero value is ready to use.
// Offsets are byte indices at grapheme boundaries (for example, an accented
// letter or joined emoji is edited as one character).
type TextInput struct {
	value         string
	caret, anchor int
	scroll        float64
}

func NewTextInput(value string) TextInput {
	return TextInput{value: value, caret: len(value), anchor: len(value)}
}

func boundaries(value string) []int {
	stops := []int{0}
	for clusters := uniseg.NewGraphemes(value); clusters.Next(); {
		_, end := clusters.Positions()
		stops = append(stops, end)
	}
	return stops
}

// Value returns the current text.
func (f *TextInput) Value() string { return f.value }

// MoveCaret moves the caret to a byte offset, rounded to a grapheme boundary.
func (f *TextInput) MoveCaret(offset int, extend bool) {
	offset = max(0, min(offset, len(f.value)))
	stops := boundaries(f.value)
	f.move(stops[sort.SearchInts(stops, offset)], extend)
}

func (f *TextInput) move(offset int, extend bool) {
	f.caret = offset
	if offset == 0 {
		f.scroll = 0
	}
	if !extend {
		f.anchor = offset
	}
}

func (f *TextInput) selection() (int, int) {
	return min(f.caret, f.anchor), max(f.caret, f.anchor)
}

func (f *TextInput) step(direction int, extend bool) {
	a, z := f.selection()
	if !extend && a != z {
		if direction < 0 {
			f.move(a, false)
		} else {
			f.move(z, false)
		}
		return
	}
	stops := boundaries(f.value)
	i := sort.SearchInts(stops, f.caret)
	f.move(stops[max(0, min(len(stops)-1, i+direction))], extend)
}

// Insert replaces the selection and applies a byte limit without cutting a grapheme.
func (f *TextInput) Insert(value string, limit int) bool {
	// Pasted line endings become spaces rather than joining two lines.
	value = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(value)
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
	if value == "" {
		return false
	}
	start, end := f.selection()
	room := limit - (len(f.value) - (end - start))
	if len(value) > room {
		stops := boundaries(value)
		last := sort.Search(len(stops), func(i int) bool { return stops[i] > room })
		if last <= 1 {
			return false
		}
		value = value[:stops[last-1]]
	}
	f.replace(start, end, value)
	return true
}

func (f *TextInput) replace(start, end int, value string) {
	f.value = f.value[:start] + value + f.value[end:]
	// Inserting a combining mark or deleting between two clusters can
	// merge characters. Move to the next valid boundary after the edit.
	stops := boundaries(f.value)
	position := stops[sort.SearchInts(stops, start+len(value))]
	f.move(position, false)
}

func (f *TextInput) erase(direction int) bool {
	start, end := f.selection()
	if start == end {
		f.step(direction, true)
		start, end = f.selection()
	}
	if start == end {
		return false
	}
	f.replace(start, end, "")
	return true
}

// Clipboard is the subset of a GoGPU window needed for copy and paste.
type Clipboard interface {
	ClipboardRead() (string, error)
	ClipboardWrite(string) error
}

// EditResult reports whether the field consumed a key and whether its value changed.
type EditResult struct {
	Handled, Changed bool
	Err              error
}

// HandleKey handles editing commands. Use Insert for committed text events.
func (f *TextInput) HandleKey(e gc.KeyEvent, clipboard Clipboard, limit int) EditResult {
	result := EditResult{Handled: true}
	extend := e.Mods.HasShift()
	shortcut := (e.Mods.HasControl() && !e.Mods.HasAlt()) || e.Mods.HasSuper()
	switch {
	case e.Key == gc.KeyLeft:
		f.step(-1, extend)
	case e.Key == gc.KeyRight:
		f.step(1, extend)
	case e.Key == gc.KeyHome:
		f.move(0, extend)
	case e.Key == gc.KeyEnd:
		f.move(len(f.value), extend)
	case e.Key == gc.KeyBackspace:
		result.Changed = f.erase(-1)
	case e.Key == gc.KeyDelete:
		result.Changed = f.erase(1)
	case shortcut && e.Key == gc.KeyA:
		f.anchor = 0
		f.caret = len(f.value)
	case shortcut && clipboard != nil && (e.Key == gc.KeyC || e.Key == gc.KeyX):
		start, end := f.selection()
		if start != end {
			result.Err = clipboard.ClipboardWrite(f.value[start:end])
			if result.Err == nil && e.Key == gc.KeyX {
				f.replace(start, end, "")
				result.Changed = true
			}
		}
	case shortcut && clipboard != nil && e.Key == gc.KeyV:
		var text string
		text, result.Err = clipboard.ClipboardRead()
		if result.Err == nil {
			result.Changed = f.Insert(text, limit)
		}
	default:
		result.Handled = false
	}
	return result
}

// DrawInput draws text, selection, and caret inside the content box.
func (s Style) DrawInput(g *gg.Context, field *TextInput, content Rect, placeholder string, focused bool) {
	g.SetFont(s.Body)
	caretX, _ := g.MeasureString(field.value[:field.caret])
	total, _ := g.MeasureString(field.value)
	if focused {
		field.scroll = max(0, min(field.scroll, total-content.W+2))
		if caretX < field.scroll {
			field.scroll = caretX
		}
		if caretX > field.scroll+content.W-2 {
			field.scroll = caretX - content.W + 2
		}
	}
	if total < content.W {
		field.scroll = 0
	}
	origin := content.X - field.scroll
	baseline := content.Y + content.H/2 + 5
	if field.value == "" {
		Label(g, s.Body, Fit(g, s.Body, placeholder, content.W), content.X, baseline, s.MutedForeground)
	} else {
		a, z := field.selection()
		if focused && a != z {
			x1, _ := g.MeasureString(field.value[:a])
			x2, _ := g.MeasureString(field.value[:z])
			left := max(content.X, origin+x1)
			right := min(content.X+content.W, origin+x2)
			if right > left {
				Fill(g, Bounds(left, baseline-14, right-left, 18), 2, s.Accent)
			}
		}
		// Fit complete graphemes rather than relying on gg's bitmap text
		// clipping: a long value must never spill into adjacent controls.
		if total <= content.W {
			Label(g, s.Body, field.value, origin, baseline, s.Foreground)
		} else {
			stops := boundaries(field.value)
			first := sort.Search(len(stops), func(i int) bool {
				width, _ := g.MeasureString(field.value[:stops[i]])
				return width >= field.scroll
			})
			last := sort.Search(len(stops), func(i int) bool {
				width, _ := g.MeasureString(field.value[:stops[i]])
				return width > field.scroll+content.W-2
			}) - 1
			if first < last {
				left, _ := g.MeasureString(field.value[:stops[first]])
				Label(g, s.Body, field.value[stops[first]:stops[last]], origin+left, baseline, s.Foreground)
			}
		}
	}
	if focused {
		Fill(g, Bounds(origin+caretX, baseline-14, 1.5, 18), 0, s.Ring)
	}
}

// InputOffset returns the nearest caret boundary for a click at x.
func (s Style) InputOffset(g *gg.Context, field *TextInput, content Rect, x float64) int {
	g.SetFont(s.Body)
	stops := boundaries(field.value)
	point := x - content.X + field.scroll
	index := sort.Search(len(stops)-1, func(i int) bool {
		before, _ := g.MeasureString(field.value[:stops[i]])
		after, _ := g.MeasureString(field.value[:stops[i+1]])
		return point < (before+after)/2
	})
	return stops[index]
}
