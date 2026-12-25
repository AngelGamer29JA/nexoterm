package ui

import (
	"embed"
	"fmt"

	gt "github.com/gogpu/gg/text"
)

//go:embed fonts/*.ttf
var geist embed.FS

// GeistFace loads a bundled Geist or Geist Mono face from the original TTF.
// Mono faces disable ligatures so terminal text retains its cell alignment.
func GeistFace(size float64, monospace, strong bool) (gt.Face, error) {
	filename := "Geist-Regular.ttf"
	var options []gt.FaceOption
	switch {
	case monospace && strong:
		filename = "GeistMono-Bold.ttf"
	case monospace:
		filename = "GeistMono-Regular.ttf"
	case strong:
		filename = "Geist-SemiBold.ttf"
	}
	if monospace {
		options = append(options, gt.WithFeatures(gt.NoLigatures, gt.NewFontFeature("calt", 0)))
	}
	data, err := geist.ReadFile("fonts/" + filename)
	if err != nil {
		return nil, err
	}
	source, err := gt.NewFontSource(data)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", filename, err)
	}
	return source.Face(size, options...), nil
}

// DefaultStyle creates a style with bundled Geist typography. Hosts with
// their own fonts can instead construct Style with their own gg faces.
func DefaultStyle(theme Theme) (Style, error) {
	s := Style{Theme: theme}
	for _, face := range []struct {
		dst    *gt.Face
		size   float64
		strong bool
	}{
		{&s.Body, 14, false}, {&s.Strong, 14, true}, {&s.Small, 12, false},
	} {
		var err error
		*face.dst, err = GeistFace(face.size, false, face.strong)
		if err != nil {
			return Style{}, err
		}
	}
	return s, nil
}
