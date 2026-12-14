package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/sfnt"
)

func TestSubset(t *testing.T) {
	faces, err := builtins()
	if err != nil {
		t.Fatal(err)
	}
	f := faces[0]
	used := map[uint16]bool{f.glyph('A'): true, f.glyph('ä'): true, f.glyph('€'): true}
	sub := f.subset(used)
	if len(sub) >= len(f.data)/4 {
		t.Errorf("the subset is %d bytes of %d", len(sub), len(f.data))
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
	if segs, _ := parsed.LoadGlyph(&buf, sfnt.GlyphIndex(f.glyph('B')), 1000, nil); len(segs) != 0 {
		t.Error("an unused glyph kept its outline")
	}
	if checksum(sub) != 0xB1B0AFBA {
		t.Errorf("file checksum %x", checksum(sub))
	}
}

func TestFontChoice(t *testing.T) {
	fs, err := newFontSet([]Font{{Family: "Code", Data: gomono.TTF}})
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
		f := fs.pick(c.families, c.weight, c.italic)
		if f.family != c.want || f.weight != c.wantW {
			t.Errorf("%v %d: got %s %d", c.families, c.weight, f.family, f.weight)
		}
	}
	if _, err := newFontSet([]Font{{Family: "Bad", Data: []byte("not a font")}}); err == nil {
		t.Error("a bad font was accepted")
	}
}

func TestFallbackGlyphs(t *testing.T) {
	fs, err := newFontSet([]Font{{Family: "Code", Data: gomono.TTF}})
	if err != nil {
		t.Fatal(err)
	}
	code := fs.pick([]string{"Code"}, 400, false)
	runs := fs.shape(code, "a€😀")
	// Go Mono has these; the emoji is in no font and shows .notdef.
	if len(runs) != 1 || runs[0].gids[2] != 0 {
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
	if err != nil || img.colorSpace != "DeviceRGB" || len(img.samples) != 4*2*3 || len(img.alpha) != 8 {
		t.Fatalf("png: %+v %v", img, err)
	}
	if img, err := decodeImage(testPNG(4, 2, false)); err != nil || img.alpha != nil {
		t.Errorf("an opaque png has a mask: %v", err)
	}
	if img, err := decodeImage(testJPEG()); err != nil || img.dct == nil || img.w != 16 {
		t.Errorf("jpeg: %+v %v", img, err)
	}
	if _, err := decodeImage([]byte("GIF89a garbage")); err == nil {
		t.Error("garbage decoded")
	}
	if _, err := decodeImage([]byte(strings.Repeat("x", 100))); err == nil {
		t.Error("garbage decoded")
	}
}
