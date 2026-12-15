package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/font/sfnt"

	"github.com/Unfield/Tern/internal/layout"
)

func TestSubset(t *testing.T) {
	fs, err := layout.NewFontSet(nil)
	if err != nil {
		t.Fatal(err)
	}
	f := fs.Pick([]string{"Go"}, 400, false)
	used := map[uint16]bool{f.Glyph('A'): true, f.Glyph('ä'): true, f.Glyph('€'): true}
	sub := subset(f, used)
	if len(sub) >= len(f.Data)/4 {
		t.Errorf("the subset is %d bytes of %d", len(sub), len(f.Data))
	}
	parsed, err := sfnt.Parse(sub)
	if err != nil {
		t.Fatalf("the subset doesn't parse: %v", err)
	}
	var buf sfnt.Buffer
	for g := range used {
		if segs, err := parsed.LoadGlyph(&buf, sfnt.GlyphIndex(g), 1000, nil); err != nil || len(segs) == 0 {
			t.Errorf("glyph %d lost its outline: %v", g, err)
		}
	}
	// A glyph not used is empty.
	if segs, _ := parsed.LoadGlyph(&buf, sfnt.GlyphIndex(f.Glyph('B')), 1000, nil); len(segs) != 0 {
		t.Error("an unused glyph kept its outline")
	}
	if checksum(sub) != 0xB1B0AFBA {
		t.Errorf("file checksum %x", checksum(sub))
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
