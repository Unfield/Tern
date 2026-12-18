package mobile

import (
	"cmp"
	"encoding/base64"
	"slices"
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

// TestLetterSpacingViews: a text view carries its letter-spacing, which
// its width includes, so that a host that draws the text with it fills
// the width Go measured, neither clipped (negative spacing) nor short.
func TestLetterSpacingViews(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	for _, ls := range []string{"0", "-0.6px", "2px"} {
		h := tr.el("h2", "style", "font-size: 34px; font-weight: 800; letter-spacing: "+ls)
		tr.insert(body, h, 0)
		tr.insert(h, tr.text("Wo liegen deine"), 0)
	}
	a, p := buildApp(t, tr, body, false, 1e6)
	newHost().apply(t, p)
	var texts []View
	for _, v := range a.Views() {
		if v.Kind == "text" && v.Text == "Wo liegen deine" {
			texts = append(texts, v)
		}
	}
	if len(texts) != 3 {
		t.Fatalf("%d text views", len(texts))
	}
	slices.SortFunc(texts, func(x, y View) int { return cmp.Compare(x.W, y.W) })
	texts[0], texts[1] = texts[1], texts[0] // by width: -0.6px, 0, 2px
	n := float64(len("Wo liegen deine"))
	for i, want := range []float64{0, -0.6, 2} {
		v := texts[i]
		if v.Spacing != want {
			t.Errorf("letter-spacing %v: the view has %v", want, v.Spacing)
		}
		if d := v.W - texts[0].W - want*n; d > 0.02 || d < -0.02 {
			t.Errorf("letter-spacing %v: width %v, %v without it", want, v.W, texts[0].W)
		}
	}
}

// TestMonospaceHostFonts: ui-monospace, monospace and SF Mono are the
// host's monospaced system font, Menlo the host's Menlo when it has one
// (iOS) and else that font too (Android); a host without them, and other
// monospaced names, keep Go Mono.
func TestMonospaceHostFonts(t *testing.T) {
	face := func(family string, w int) FontFace {
		return FontFace{Family: family, Weight: w, Ascent: 0.9, Descent: 0.25}
	}
	mono := []FontFace{face("", 400), face("", 700), face("ui-monospace", 400), face("ui-monospace", 700)}
	for _, c := range []struct {
		faces  []FontFace
		family string
		want   string
	}{
		{mono, "ui-monospace", "ui-monospace/700/normal"},
		{mono, "monospace", "ui-monospace/700/normal"},
		{mono, "'SF Mono', monospace", "ui-monospace/700/normal"},
		{mono, "Menlo, monospace", "ui-monospace/700/normal"},
		{append(slices.Clip(mono), face("Menlo", 400), face("Menlo", 700)), "Menlo, monospace", "Menlo/700/normal"},
		{append(slices.Clip(mono), face("Menlo", 400)), "ui-monospace", "ui-monospace/700/normal"},
		{mono, "Consolas", "Go Mono/700/normal"},
		{mono, "system-ui", "system-ui/700/normal"},
		{mono[:2], "ui-monospace", "Go Mono/700/normal"},
	} {
		tr := newTree()
		body := tr.el("body")
		code := tr.el("code", "style", "font-weight: 700; font-family: "+c.family)
		tr.insert(body, code, 0)
		tr.insert(code, tr.text("x := 1"), 0)
		a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, Margin: 1e6,
			Fonts: hostFonts{c.faces, func(string, float64, string) float64 { return 10 }}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, v := range a.Views() {
			if v.Kind == "text" && v.Text == "x := 1" {
				got = v.Font
			}
		}
		if got != c.want {
			t.Errorf("%d faces, font-family: %s: %q, want %q", len(c.faces), c.family, got, c.want)
		}
	}
}
