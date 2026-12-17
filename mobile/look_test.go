package mobile

import (
	"encoding/base64"
	"testing"

	"golang.org/x/image/font/gofont/gosmallcaps"
)

// viewOf returns the view of element id.
func viewOf(t *testing.T, a *App, id int) View {
	t.Helper()
	for _, v := range a.Views() {
		if v.Node == a.ids[a.nodes[id]] {
			return v
		}
	}
	t.Fatalf("no view of %d", id)
	return View{}
}

// TestLookViews: gradients, outlines, every box-shadow and transforms
// reach the views; a transform leaves layout alone.
func TestLookViews(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	card := tr.el("div", "style", "width: 100px; height: 50px; background: linear-gradient(to right, red, blue); "+
		"outline: 2px solid #0000ff; outline-offset: 3px; box-shadow: 0 1px 2px rgba(0,0,0,.1), 0 8px 16px rgba(0,0,0,.2)")
	tr.insert(body, card, 0)
	turned := tr.el("div", "style", "width: 40px; height: 20px; rotate: 90deg; transform: scale(2)")
	tr.insert(body, turned, 0)
	after := tr.el("div", "style", "height: 10px")
	tr.insert(body, after, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	newHost().apply(t, p)

	v := viewOf(t, a, card)
	if v.Gradient != "L 0 0.5 1 0.5 0 1 0 0 1 1 0 0 1 1" {
		t.Errorf("gradient %q", v.Gradient)
	}
	if v.Fill[3] != 0 {
		t.Errorf("a gradient over no color has no fill: %v", v.Fill)
	}
	if v.Outline != "2 3 0 0 1 1" {
		t.Errorf("outline %q", v.Outline)
	}
	if v.Shadow != "0 1 2 0 0 0 0 0.1;0 8 16 0 0 0 0 0.2" {
		t.Errorf("shadows %q", v.Shadow)
	}
	w := viewOf(t, a, turned)
	if w.Transform != "2 2 90 0 20 10" || w.X != 0 || w.Y != 50 || w.W != 40 || w.H != 20 {
		t.Errorf("turned %+v", w)
	}
	if y := viewOf(t, a, after).Y; y != 70 {
		t.Errorf("a transform moved what follows: y %v", y)
	}
}

// TestStickyViews: a sticky header's view says how it sticks, and stays
// while its section is in view though its own place scrolled away.
func TestStickyViews(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	list := tr.el("div", "style", "height: 300px; overflow-y: auto")
	tr.insert(body, list, 0)
	sec := tr.el("section", "style", "display: block")
	tr.insert(list, sec, 0)
	head := tr.el("div", "style", "position: sticky; top: 0; height: 20px")
	tr.insert(sec, head, 0)
	rows := tr.el("div", "style", "height: 5000px")
	tr.insert(sec, rows, 0)
	a, p := buildApp(t, tr, body, false, 100)
	h := newHost()
	h.apply(t, p)
	if v := viewOf(t, a, head); v.Stick != "0 5000" {
		t.Fatalf("sticky view %+v", v)
	}
	ps := a.Scroll(list, 0, 3000)
	h.apply(t, ps)
	if patchOf(ps, "del", elemKey(head)) != nil {
		t.Errorf("the header went as its place scrolled away: %v", ops(ps))
	}
}

// TestFontFaceViews: an @font-face font in the CSS is a Go font the host
// registers, and text in it names it.
func TestFontFaceViews(t *testing.T) {
	css := testCSS + "\n@font-face { font-family: Caps; src: url(data:font/ttf;base64," + base64.StdEncoding.EncodeToString(gosmallcaps.TTF) + ") }\n.caps { font-family: Caps, sans-serif }"
	a, err := build(Options{CSS: css, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	p := tr.el("p", "class", "caps")
	tr.insert(p, tr.text("Hello"), 0)
	tr.insert(body, p, 0)
	ps, err := a.mount(body, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range a.FontFiles() {
		found = found || f.Key == "Caps/400/normal" && len(f.Data) == len(gosmallcaps.TTF)
	}
	if !found {
		t.Fatalf("Caps isn't among the host's fonts")
	}
	for _, x := range ps {
		if x.View != nil && x.View.Text != "" {
			if x.View.Font != "Caps/400/normal" {
				t.Errorf("text %q in %q", x.View.Text, x.View.Font)
			}
			return
		}
	}
	t.Fatalf("no text view: %v", ops(ps))
}
