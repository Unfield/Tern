package nativeapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gosmallcaps"

	"github.com/Unfield/Tern/internal/layout"
)

// TestInlineFonts: a @font-face URL of a TrueType file in static/ is
// bundled as a data: URL; other URLs are left, with a warning.
func TestInlineFonts(t *testing.T) {
	static := t.TempDir()
	if err := os.MkdirAll(filepath.Join(static, "fonts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(static, "fonts", "Caps.ttf"), gosmallcaps.TTF, 0o644); err != nil {
		t.Fatal(err)
	}
	css := `.a { background: url(/fonts/Caps.ttf) }
@font-face { font-family: Caps; src: url("/fonts/Caps.ttf") format("truetype") }
@font-face { font-family: Gone; src: url(/fonts/Gone.ttf) }
.b { color: red }`
	out, skipped := inlineFonts(css, static)
	if !strings.HasPrefix(out, ".a { background: url(/fonts/Caps.ttf) }") || !strings.HasSuffix(out, ".b { color: red }") {
		t.Errorf("CSS outside @font-face changed:\n%.200s", out)
	}
	fonts, _ := layout.FontFaces(out)
	if len(fonts) != 1 || fonts[0].Family != "Caps" || len(fonts[0].Data) != len(gosmallcaps.TTF) {
		t.Fatalf("fonts: %d", len(fonts))
	}
	if len(skipped) != 1 || !strings.Contains(skipped[0], `"Gone"`) {
		t.Errorf("skipped: %q", skipped)
	}
	if w := fontWarnings(skipped); !strings.Contains(w, "warning:") {
		t.Errorf("warning: %q", w)
	}
}
