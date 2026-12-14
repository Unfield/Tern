package emailcheck

import (
	"os"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	doc := `<html><head><link rel="stylesheet" href="https://example.com/a.css"><style>.a{display:flex}.b{color:var(--x)}</style></head><body>
<div style="display: grid; position:absolute">x</div><div style="display:inline-block">ok</div>
<svg></svg><img src="a.png"><img src="b.png" alt="" width="10"><p style="background:#fff url(bg.png)">y</p><script>1</script></body></html>`
	got := Check(doc)
	want := []string{
		"<link rel=\"stylesheet\">",
		"display: flex and grid", // twice: in the <style> and inline
		"CSS custom properties",
		"position:",
		"<svg>",
		"Images without alt text",
		"Images without a width attribute",
		"background images",
		"<script>",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d warnings, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("warning %d is %q, want it to start with %q", i, got[i], w)
		}
	}
	if !strings.HasSuffix(got[1], "(2 times)") {
		t.Errorf("the flex warning doesn't count: %q", got[1])
	}
}

func TestCheckSize(t *testing.T) {
	got := Check("<p>" + strings.Repeat("x", GmailClip) + "</p>")
	if len(got) != 1 || !strings.HasPrefix(got[0], "The HTML is 103 KB") {
		t.Errorf("got %q", got)
	}
}

// The email components write nothing that warns.
func TestCheckComponents(t *testing.T) {
	doc, err := os.ReadFile("../htmltext/testdata/components.html")
	if err != nil {
		t.Fatal(err)
	}
	if got := Check(string(doc)); len(got) > 0 {
		t.Errorf("warnings:\n%s", strings.Join(got, "\n"))
	}
}
