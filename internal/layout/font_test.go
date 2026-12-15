package layout

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"
)

func TestFontChoice(t *testing.T) {
	fs, err := NewFontSet([]Font{{Family: "Code", Data: gomono.TTF}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		families []string
		weight   int
		italic   bool
		want     string
		wantW    int
	}{
		{[]string{"Inter", "sans-serif"}, 400, false, DefaultFamily, 400},
		{[]string{"code"}, 700, false, "Code", 400},
		{[]string{"Menlo", "monospace"}, 700, true, MonoFamily, 700},
		{[]string{"Go"}, 600, false, DefaultFamily, 700},
		{[]string{"Go"}, 500, false, DefaultFamily, 500},
		{[]string{"Go"}, 300, true, DefaultFamily, 400},
	} {
		f := fs.Pick(c.families, c.weight, c.italic)
		if f.Family != c.want || f.Weight != c.wantW {
			t.Errorf("%v %d: got %s %d", c.families, c.weight, f.Family, f.Weight)
		}
	}
	if _, err := NewFontSet([]Font{{Family: "Bad", Data: []byte("not a font")}}); err == nil {
		t.Error("a bad font was accepted")
	}
}

func TestFallbackGlyphs(t *testing.T) {
	fs, err := NewFontSet([]Font{{Family: "Code", Data: gomono.TTF}})
	if err != nil {
		t.Fatal(err)
	}
	code := fs.Pick([]string{"Code"}, 400, false)
	runs := fs.Shape(code, "a€😀")
	// Go Mono has these; the emoji is in no font and shows .notdef.
	if len(runs) != 1 || runs[0].Gids[2] != 0 {
		t.Errorf("runs: %+v", runs)
	}
}

func testPNG(w, h int, alpha bool) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		for y := range h {
			a := uint8(255)
			if alpha && x < w/2 {
				a = 100
			}
			img.Set(x, y, color.NRGBA{uint8(x), uint8(y), 200, a})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func testJPEG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, nil)
	return b.Bytes()
}

func TestDecodeImage(t *testing.T) {
	img, err := decodeImage(testPNG(4, 2, true))
	if err != nil || img.ColorSpace != "DeviceRGB" || len(img.Samples) != 4*2*3 || len(img.Alpha) != 8 {
		t.Fatalf("png: %+v %v", img, err)
	}
	if img, err := decodeImage(testPNG(4, 2, false)); err != nil || img.Alpha != nil {
		t.Errorf("an opaque png has a mask: %v", err)
	}
	if img, err := decodeImage(testJPEG()); err != nil || img.Dct == nil || img.W != 16 {
		t.Errorf("jpeg: %+v %v", img, err)
	}
	if _, err := decodeImage([]byte("GIF89a garbage")); err == nil {
		t.Error("garbage decoded")
	}
	if _, err := decodeImage([]byte(strings.Repeat("x", 100))); err == nil {
		t.Error("garbage decoded")
	}
}
