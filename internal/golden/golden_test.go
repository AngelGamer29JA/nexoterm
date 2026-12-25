package golden

import (
	"image"
	"image/color"
	"testing"
)

func square(size int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i := range size * size {
		img.SetNRGBA(i%size, i/size, c)
	}
	return img
}

func TestCompare(t *testing.T) {
	gray := color.NRGBA{R: 100, G: 100, B: 100, A: 255}
	base := square(4, gray)
	onePixel := square(4, gray)
	onePixel.SetNRGBA(2, 1, color.NRGBA{R: 100, G: 100, B: 120, A: 255})
	for _, tc := range []struct {
		name string
		got  image.Image
		want int
	}{
		{"same", square(4, gray), 0},
		{"rounding", square(4, color.NRGBA{R: 101, G: 99, B: 100, A: 255}), 0},
		{"one pixel", onePixel, 1},
		{"larger", square(5, gray), 9},
	} {
		if _, changed := compare(base, tc.got); changed != tc.want {
			t.Errorf("%s: %d changed pixels, want %d", tc.name, changed, tc.want)
		}
	}
}
