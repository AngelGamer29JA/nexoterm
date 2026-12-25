// Package ui draws reusable, shadcn-inspired controls on a gg canvas.
// It has no application, window, or theme globals. The host owns event routing
// and supplies the palette and typefaces for each window.
package ui

import (
	"image/color"

	gt "github.com/gogpu/gg/text"
)

// Theme defines semantic colors used by controls; override tokens per window.
type Theme struct {
	Background, Card, Border, Hover          color.NRGBA
	Foreground, MutedForeground              color.NRGBA
	Primary, PrimaryForeground, PrimaryHover color.NRGBA
	Ring, Accent, Warning, Destructive       color.NRGBA
	Overlay, Shadow                          color.NRGBA
	Radius                                   float64
}

func RGB(value uint32) color.NRGBA {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

func Dark() Theme {
	return Theme{
		Background: RGB(0x09090b), Card: RGB(0x141417), Border: RGB(0x29292e), Hover: RGB(0x27272a),
		Foreground: RGB(0xf4f4f5), MutedForeground: RGB(0xa1a1aa),
		Primary: RGB(0xf4f4f5), PrimaryForeground: RGB(0x0c0c0e), PrimaryHover: RGB(0xe4e4e7),
		Ring: RGB(0x92f0d2), Accent: RGB(0x21332c), Warning: RGB(0xfbbf7d), Destructive: RGB(0xfda4af),
		Overlay: color.NRGBA{A: 177}, Shadow: color.NRGBA{A: 58}, Radius: 7,
	}
}

func Light() Theme {
	return Theme{
		Background: RGB(0xfafafa), Card: RGB(0xffffff), Border: RGB(0xe4e4e7), Hover: RGB(0xf4f4f5),
		Foreground: RGB(0x18181b), MutedForeground: RGB(0x52525b),
		Primary: RGB(0x18181b), PrimaryForeground: RGB(0xfafafa), PrimaryHover: RGB(0x343439),
		Ring: RGB(0x16634d), Accent: RGB(0xe1f4eb), Warning: RGB(0x854d0e), Destructive: RGB(0xb91c3d),
		Overlay: color.NRGBA{A: 138}, Shadow: color.NRGBA{A: 38}, Radius: 7,
	}
}

// Style is a theme and the typefaces for standard components. Supply the
// faces once and keep the style independent of the current drawing context.
type Style struct {
	Theme
	Body, Strong, Small gt.Face
}
