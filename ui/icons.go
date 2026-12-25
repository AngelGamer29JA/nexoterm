package ui

import (
	"github.com/gogpu/gg"
	"image/color"
)

func Icon(g *gg.Context, name string, x, y float64, c color.Color) {
	g.SetColor(c)
	g.SetLineWidth(1.45)
	stroke := func(points ...float64) {
		g.MoveTo(x+points[0], y+points[1])
		for i := 2; i < len(points); i += 2 {
			g.LineTo(x+points[i], y+points[i+1])
		}
		g.Stroke()
	}
	box := func(left, top, w, h, r float64) { g.DrawRoundedRectangle(x+left, y+top, w, h, r); g.Stroke() }
	dot := func(dx, dy float64) { g.DrawCircle(x+dx, y+dy, 1); g.Fill() }
	switch name {
	case "panel":
		box(1, 2, 14, 12, 2)
		stroke(6, 2, 6, 14)
	case "server":
		box(1, 2, 14, 5, 1.5)
		box(1, 9, 14, 5, 1.5)
		dot(4, 4.5)
		dot(4, 11.5)
	case "terminal":
		stroke(2, 4, 6, 8, 2, 12)
		stroke(8, 12, 14, 12)
	case "folder":
		stroke(1, 13, 1, 4, 2, 3, 6, 3, 8, 5, 14, 5, 15, 6, 15, 13, 14, 14, 2, 14, 1, 13)
	case "link":
		stroke(6, 5, 8, 3, 11, 3, 13, 5, 13, 8, 11, 10)
		stroke(10, 11, 8, 13, 5, 13, 3, 11, 3, 8, 5, 6)
		stroke(6, 10, 10, 6)
	case "file":
		stroke(3, 14, 3, 2, 9, 2, 13, 6, 13, 14, 3, 14)
		stroke(9, 2, 9, 6, 13, 6)
	case "search":
		g.DrawCircle(x+7, y+7, 4)
		g.Stroke()
		stroke(10, 10, 14, 14)
	case "right":
		stroke(6, 4, 10, 8, 6, 12)
	case "chevron":
		stroke(4, 6, 8, 10, 12, 6)
	case "check":
		stroke(3, 8, 6, 11, 13, 4)
	case "minus":
		stroke(4, 8, 12, 8)
	case "square":
		box(4, 4, 8, 8, .8)
	case "restore":
		box(4, 6, 7, 7, 1)
		stroke(6, 4, 6, 3, 13, 3, 13, 10, 12, 10)
	case "network":
		box(6, 1, 4, 4, .8)
		box(1, 11, 4, 4, .8)
		box(11, 11, 4, 4, .8)
		stroke(8, 5, 8, 8)
		stroke(3, 11, 3, 8, 13, 8, 13, 11)
	case "zap":
		stroke(9, 1, 2, 9, 7, 9, 6, 15, 14, 7, 9, 7, 9, 1)
	case "close":
		stroke(4, 4, 12, 12)
		stroke(12, 4, 4, 12)
	case "dots":
		dot(3, 8)
		dot(8, 8)
		dot(13, 8)
	case "copy":
		box(6, 6, 8, 8, 1.5)
		stroke(4, 11, 2, 11, 2, 2, 11, 2, 11, 4)
	case "paste":
		box(3, 4, 10, 10, 1.5)
		stroke(6, 3, 6, 2, 10, 2, 10, 3)
	case "edit":
		stroke(3, 10, 10, 3, 13, 6, 6, 13, 3, 13, 3, 10)
		stroke(9, 4, 12, 7)
	case "refresh":
		stroke(13, 6, 13, 3, 10, 3)
		g.DrawArc(x+8, y+8, 5, 0, 5.4)
		g.Stroke()
	case "down":
		stroke(8, 2, 8, 13)
		stroke(4, 9, 8, 13, 12, 9)
	case "plus":
		stroke(8, 3, 8, 13)
		stroke(3, 8, 13, 8)
	case "settings":
		stroke(6, 1, 10, 1, 10, 3, 12, 4, 14, 3, 15, 6, 13, 7, 13, 9, 15, 10, 14, 13, 12, 12, 10, 13, 10, 15, 6, 15, 6, 13, 4, 12, 2, 13, 1, 10, 3, 9, 3, 7, 1, 6, 2, 3, 4, 4, 6, 3, 6, 1)
		g.DrawCircle(x+8, y+8, 2.5)
		g.Stroke()
	case "sun":
		g.DrawCircle(x+8, y+8, 3)
		g.Stroke()
		stroke(8, 1, 8, 3)
		stroke(8, 13, 8, 15)
		stroke(1, 8, 3, 8)
		stroke(13, 8, 15, 8)
	case "moon":
		stroke(13, 10, 10, 13, 6, 13, 3, 10, 3, 6, 6, 3, 7, 3, 6, 8, 9, 11, 13, 10)
	case "command":
		box(3, 3, 10, 10, 2)
		stroke(6, 6, 10, 6)
		stroke(6, 9, 10, 9)
	}
}
