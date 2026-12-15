package layout

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// A percentage max-width doesn't shrink an intrinsic width to zero: a
// button with max-width: 100% in a flex row is as wide as its label.
func TestIntrinsicPercentMaxWidth(t *testing.T) {
	src := `<html><body><div class="actions"><form><button class="b">Mark as read</button></form><form><button class="b">Delete</button></form></div></body></html>`
	doc, _ := html.Parse(strings.NewReader(src))
	css := `.actions{display:flex;gap:8px} .b{box-sizing:border-box;display:inline-flex;max-width:100%;padding:4px 12px}`
	f := NewLive(css, "button{display:inline-block}", mustFonts(t)).Lay(doc.FirstChild, 393, 700)
	row := f.Kids[0].Frame.Kids[0].Frame
	a, b := row.Kids[0].Frame, row.Kids[1].Frame
	if a.W < 80 || b.X < a.X+a.W {
		t.Fatalf("forms at %.1f (%.1f wide) and %.1f", a.X, a.W, b.X)
	}
}

// A single-line flex container fills its min-height: align-items:
// center centers a button's label in it.
func TestFlexMinHeightCenters(t *testing.T) {
	doc, _ := html.Parse(strings.NewReader(`<html><body><button class="b">Save</button></body></html>`))
	css := `.b{box-sizing:border-box;display:inline-flex;align-items:center;min-height:40px;padding:4px 12px;line-height:1.2;font-size:14px}`
	f := NewLive(css, "button{display:inline-block}", mustFonts(t)).Lay(doc.FirstChild, 393, 700)
	btn := f.Kids[0].Frame.Kids[0].Frame
	text := *btn.Kids[0].Draw
	if mid := text.Y + text.H/2; mid < 18 || mid > 22 {
		t.Fatalf("label's middle at %.1f in a %.1f high button", mid, btn.H)
	}
}
