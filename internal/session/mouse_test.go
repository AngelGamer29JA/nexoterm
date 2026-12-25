package session

import (
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

func TestProgramsOnlyGetTheMouseEventsTheyAskFor(t *testing.T) {
	click := uv.MouseClickEvent{X: 1, Y: 1, Button: uv.MouseLeft}
	release := uv.MouseReleaseEvent{X: 1, Y: 1, Button: uv.MouseLeft}
	drag := uv.MouseMotionEvent{X: 2, Y: 1, Button: uv.MouseLeft}
	move := uv.MouseMotionEvent{X: 2, Y: 1}
	far := uv.MouseClickEvent{X: 200, Y: 1, Button: uv.MouseLeft}
	oldRelease := uv.MouseReleaseEvent{X: 1, Y: 1}
	events := []uv.MouseEvent{click, release, drag, move, far}
	for _, tc := range []struct {
		name, modes string
		want        []uv.MouseEvent
	}{
		{"none", "", nil},
		{"only the encoding", "\x1b[?1006h", nil},
		{"X10", "\x1b[?9h", []uv.MouseEvent{click}},
		{"clicks", "\x1b[?1000h", []uv.MouseEvent{click, oldRelease}},
		{"drags", "\x1b[?1002h\x1b[?1006h", []uv.MouseEvent{click, release, drag, far}},
		{"all", "\x1b[?1003;1006h", []uv.MouseEvent{click, release, drag, move, far}},
		{"turned off", "\x1b[?1003h\x1b[?1003l", nil},
		{"reset", "\x1b[?1003h\x1bc", nil},
	} {
		terminal, input := Detached("Local", "", tc.modes, nil)
		var got []uv.MouseEvent
		for _, event := range events {
			terminal.SendMouse(event)
			select {
			case in := <-input:
				got = append(got, in.Mouse)
			default:
			}
		}
		if len(got) != len(tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s: event %d is %#v, want %#v", tc.name, i, got[i], tc.want[i])
			}
		}
	}
}
