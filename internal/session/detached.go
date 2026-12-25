package session

import "charm.land/cvt"

// Detached returns a terminal that shows text and runs no program, with room
// for one unread input, and the channel where that input arrives. A non-nil
// files makes it a file browser. Tests use it to draw and drive the interface
// with fixed contents. It cannot be closed.
func Detached(mode, title, text string, files *FileView) (*Terminal, <-chan Input) {
	input := make(chan Input, 1)
	t := &Terminal{Mode: mode, Title: title, emulator: cvt.NewSafeEmulator(80, 24),
		input: input, done: make(chan struct{}), SelStart: -1, SelEnd: -1}
	t.watchMouse()
	_, _ = t.emulator.Write([]byte(text))
	if files != nil {
		t.Browser = &FileBrowser{redraw: func() {}, state: *files}
	}
	return t, input
}
