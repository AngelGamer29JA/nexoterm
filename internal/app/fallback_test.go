package app

import (
	"errors"
	"testing"
	"time"
)

func TestFallbackFontArrivesWithoutWaiting(t *testing.T) {
	found := make(chan struct{}, 4)
	release := make(chan struct{})
	searches := 0
	f := &fallbackFonts{found: func() { found <- struct{}{} }}
	f.find = func(r rune) (string, int, error) {
		searches++
		<-release
		if r == 'x' {
			return "", 0, errors.New("no font")
		}
		return "../../ui/fonts/Geist-Regular.ttf", 0, nil
	}
	wait := func() {
		t.Helper()
		select {
		case <-found:
		case <-time.After(5 * time.Second):
			t.Fatal("the search did not end")
		}
	}
	if face, searching := f.face('é', 14); face != nil || !searching {
		t.Fatalf("got %v, %v while searching", face, searching)
	}
	close(release)
	wait()
	if face, _ := f.face('é', 14); face == nil || !face.HasGlyph('é') {
		t.Fatal("the font found was not used")
	}
	if face, _ := f.face('ñ', 14); face == nil || searches != 1 {
		t.Errorf("a font already loaded was searched again: %d searches", searches)
	}
	for _, r := range "x你" { // no font, and a font without the character
		f.sources = nil
		f.face(r, 14)
		wait()
		before := searches
		if face, searching := f.face(r, 14); face != nil || searching || searches != before {
			t.Errorf("%c is still being searched", r)
		}
	}
}
