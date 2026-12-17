package layout

import (
	"encoding/base64"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gosmallcaps"
)

// TestFontFaces: @font-face rules with data: URLs become fonts; others
// are skipped with a reason.
func TestFontFaces(t *testing.T) {
	data := base64.StdEncoding.EncodeToString(gosmallcaps.TTF)
	css := `p { color: red }
@font-face { font-family: "Caps"; font-weight: 600; font-style: italic;
  src: url(data:font/woff2;base64,AAAA) format("woff2"), url("data:font/ttf;base64,` + data + `") format("truetype"); }
@FONT-FACE { font-family: Remote; src: url(https://example.com/a.ttf) }
@font-face { font-family: Var; font-weight: 100 900; src: url(data:font/ttf;base64,` + data + `) }`
	fonts, skipped := FontFaces(css)
	if len(fonts) != 2 || len(skipped) != 1 {
		t.Fatalf("fonts %d, skipped %q", len(fonts), skipped)
	}
	if f := fonts[0]; f.Family != "Caps" || f.Weight != 600 || !f.Italic || len(f.Data) != len(gosmallcaps.TTF) {
		t.Errorf("first: %s %d %v %d bytes", f.Family, f.Weight, f.Italic, len(f.Data))
	}
	if f := fonts[1]; f.Family != "Var" || f.Weight != 100 {
		t.Errorf("range weight: %s %d", f.Family, f.Weight)
	}
	if !strings.Contains(skipped[0], "isn't bundled") {
		t.Errorf("skipped: %q", skipped[0])
	}
	// The set picks the face by family, and text in it is measured with
	// its own advances.
	fs, err := NewFontSet(fonts)
	if err != nil {
		t.Fatal(err)
	}
	f := fs.Pick([]string{"caps", "sans-serif"}, 600, true)
	if f == nil || f.Family != "Caps" || f.Key() != "Caps/600/italic" {
		t.Fatalf("picked %v", f)
	}
	if w, d := fs.measure(f, "Hello"), fs.measure(fs.Pick([]string{"Go"}, 400, false), "Hello"); w == d || w <= 0 {
		t.Errorf("widths %v and %v: the face isn't measured with its own advances", w, d)
	}
}
