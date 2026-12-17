package mobile

import (
	"testing"
)

// TestKeyboard: with the keyboard up, a layout as tall as the viewport
// ends above it, and the field that has focus scrolls into view above
// it; when it closes, the layout gets its height back.
func TestKeyboard(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	app := tr.el("div", "class", "app")
	list := tr.el("div", "class", "list")
	for i := range 3 {
		row(tr, list, i, 0)
	}
	field := tr.el("input", "type", "text")
	tr.insert(app, list, 0)
	tr.insert(app, field, 0)
	tr.insert(body, app, 0)
	a, _ := buildApp(t, tr, body, false, 0)
	if r := clientRect(t, a, field); r[3] < 590 || r[3] > 600 {
		t.Fatalf("the field ends at %v, not at the bottom of 600", r[3])
	}
	a.focus = field
	p := a.Keyboard(300)
	if r := clientRect(t, a, field); r[3] < 290 || r[3] > 300 {
		t.Fatalf("with the keyboard, the field ends at %v, not above it at 300", r[3])
	}
	if len(patchesOf(p, "offset")) != 0 {
		t.Errorf("the page scrolled, though the field shows: %v", patchesOf(p, "offset"))
	}
	a.Keyboard(0)
	if r := clientRect(t, a, field); r[3] < 590 {
		t.Fatalf("the keyboard closed, and the field ends at %v", r[3])
	}

	// A long form: the field near its end scrolls up above the keyboard.
	tr = newTree()
	body = tr.el("body")
	for i := range 30 {
		row(tr, body, i, 0)
	}
	field = tr.el("input", "type", "text")
	tr.insert(body, field, 0)
	a, _ = buildApp(t, tr, body, false, 0)
	r0 := clientRect(t, a, field)
	a.focus = field
	p = a.Keyboard(300)
	offs := patchesOf(p, "offset")
	if len(offs) != 1 || offs[0].Key != "" || offs[0].Type != "smooth" {
		t.Fatalf("offsets %+v", offs)
	}
	// As far as the page scrolls: to its end, the field at its bottom.
	_, maxY := a.maxScroll(a.top(), nil)
	if want := min(r0[3]+keyboardPad-300, maxY); offs[0].DY < want-0.01 || offs[0].DY > want+0.01 {
		t.Errorf("the page scrolled to %v, want %v", offs[0].DY, want)
	}
	if r := clientRect(t, a, field); r[3] > 300 {
		t.Errorf("the field ends at %v, under the keyboard", r[3])
	}
}

// clientRect is where element id is on screen.
func clientRect(t *testing.T, a *App, id int) rect {
	t.Helper()
	r, ok := a.clientRect(a.nodes[id])
	if !ok {
		t.Fatalf("element %d isn't laid out", id)
	}
	return r
}
