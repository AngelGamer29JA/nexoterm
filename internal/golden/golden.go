// Package golden compares drawings with the reference images in
// testdata/golden. Run the tests with -update to accept new drawings.
package golden

import (
	"bytes"
	"flag"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "guarda los dibujos actuales como imágenes de referencia")

// tolerance absorbs rounding differences between processors. A color or
// position change goes well beyond it.
const tolerance = 8

// Check fails the test if img differs from testdata/golden/name.png. On
// failure it writes the expected, actual and difference images to
// testdata/diferencias.
func Check(t testing.TB, name string, img image.Image) {
	t.Helper()
	reference := filepath.Join("testdata", "golden", name+".png")
	if *update {
		if err := save(reference, img); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := load(reference)
	if err != nil {
		t.Fatalf("falta la imagen de referencia; créala con -update: %v", err)
	}
	diff, changed := compare(want, img)
	if changed == 0 {
		return
	}
	out := filepath.Join("testdata", "diferencias", name)
	for suffix, picture := range map[string]image.Image{"esperada": want, "obtenida": img, "diferencia": diff} {
		if err := save(out+"-"+suffix+".png", picture); err != nil {
			t.Error(err)
		}
	}
	t.Errorf("%s: cambiaron %d píxeles; mira %s-*.png o acepta el cambio con -update", name, changed, out)
}

// compare returns a picture with the changed pixels in red over a faded copy
// of want, and how many changed.
func compare(want, got image.Image) (image.Image, int) {
	area := want.Bounds().Union(got.Bounds())
	a, b := flatten(want, area), flatten(got, area)
	if bytes.Equal(a.Pix, b.Pix) && want.Bounds() == got.Bounds() {
		return nil, 0
	}
	diff := image.NewNRGBA(area)
	changed := 0
	for i := 0; i < len(a.Pix); i += 4 {
		p := image.Pt(area.Min.X+i%a.Stride/4, area.Min.Y+i/a.Stride)
		x, y, out := a.Pix[i:i+4], b.Pix[i:i+4], diff.Pix[i:i+4]
		if !p.In(want.Bounds()) || !p.In(got.Bounds()) ||
			far(x[0], y[0]) || far(x[1], y[1]) || far(x[2], y[2]) || far(x[3], y[3]) {
			changed++
			copy(out, []uint8{255, 0, 0, 255})
		} else {
			copy(out, []uint8{x[0] / 3, x[1] / 3, x[2] / 3, 255})
		}
	}
	return diff, changed
}

// flatten copies img into one pixel layout, so images can be compared by bytes.
func flatten(img image.Image, area image.Rectangle) *image.NRGBA {
	out := image.NewNRGBA(area)
	draw.Draw(out, img.Bounds(), img, img.Bounds().Min, draw.Src)
	return out
}

func far(a, b uint8) bool { return max(a, b)-min(a, b) > tolerance }

func load(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return png.Decode(file)
}

func save(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(file, img); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
