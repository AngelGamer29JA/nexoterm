package app

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	gt "github.com/gogpu/gg/text"
)

// fallbackFonts finds system fonts for characters that Geist Mono lacks, such
// as Chinese or Japanese. A nil value finds none.
type fallbackFonts struct {
	// find names the font file for a character, and its index in the file.
	find  func(rune) (path string, index int, err error)
	found func() // called from another goroutine after a search

	mu        sync.Mutex
	sources   []*gt.FontSource // in the order found, so a character keeps its font
	missing   map[rune]bool
	searching bool
}

// face returns nil if no font has the character. It never waits for a search:
// while one runs, searching is true.
func (f *fallbackFonts) face(r rune, size float64) (face gt.Face, searching bool) {
	if f == nil {
		return nil, false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.missing[r] {
		return nil, false
	}
	for _, source := range f.sources {
		if face := source.Face(size); face.HasGlyph(r) {
			return face, false
		}
	}
	if !f.searching {
		f.searching = true
		go f.search(r)
	}
	return nil, true
}

func (f *fallbackFonts) search(r rune) {
	source := f.load(r)
	f.mu.Lock()
	f.searching = false
	if source != nil && source.Face(12).HasGlyph(r) {
		f.sources = append(f.sources, source)
	} else {
		if f.missing == nil {
			f.missing = map[rune]bool{}
		}
		f.missing[r] = true
	}
	f.mu.Unlock()
	f.found()
}

func (f *fallbackFonts) load(r rune) *gt.FontSource {
	path, index, err := f.find(r)
	if err != nil {
		return nil
	}
	source, err := gt.NewFontSourceFromFile(path, gt.WithCollectionIndex(index))
	if err != nil {
		return nil
	}
	return source
}

// systemFont asks fontconfig, which every Linux desktop has.
func systemFont(r rune) (string, int, error) {
	out, err := exec.Command("fc-match", "-f", "%{file}\n%{index}", fmt.Sprintf("monospace:charset=%x", r)).Output()
	if err != nil {
		return "", 0, err
	}
	path, number, _ := strings.Cut(string(out), "\n")
	index, err := strconv.Atoi(number)
	// The high bits name an instance of a variable font.
	return path, index & 0xffff, err
}
