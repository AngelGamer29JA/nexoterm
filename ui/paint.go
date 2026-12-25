package ui

import (
	"image/color"

	"github.com/gogpu/gg"
	gt "github.com/gogpu/gg/text"
)

// Rect is a box in logical GoGPU coordinates.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Inset shrinks the box from all sides.
func (r Rect) Inset(n float64) Rect {
	return Rect{r.X + n, r.Y + n, max(0, r.W-2*n), max(0, r.H-2*n)}
}

func Bounds(x, y, w, h float64) Rect { return Rect{x, y, w, h} }

func Fill(g *gg.Context, r Rect, radius float64, col color.Color) {
	g.SetColor(col)
	if radius == 0 {
		g.DrawRectangle(r.X, r.Y, r.W, r.H)
	} else {
		g.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, radius)
	}
	g.Fill()
}

func Line(g *gg.Context, x1, y1, x2, y2 float64, col color.Color) {
	g.SetColor(col)
	g.SetLineWidth(1)
	g.DrawLine(x1, y1, x2, y2)
	g.Stroke()
}

func Label(g *gg.Context, face gt.Face, s string, x, y float64, col color.Color) {
	g.SetFont(face)
	g.SetColor(col)
	g.DrawString(s, x, y)
}

func Fit(g *gg.Context, face gt.Face, s string, width float64) string {
	g.SetFont(face)
	w, _ := g.MeasureString(s)
	if w <= width {
		return s
	}
	stops := boundaries(s)
	lo, hi := 0, len(stops)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if w, _ := g.MeasureString(s[:stops[mid]] + "…"); w <= width {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == 0 {
		return ""
	}
	return s[:stops[lo-1]] + "…"
}
