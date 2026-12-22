package mobile

import (
	"strings"
	"testing"

	"github.com/Unfield/Tern/internal/layout"
)

// recEngine records the app's calls; events change nothing.
type recEngine struct{ calls []string }

func (e *recEngine) Call(name string, args ...any) (string, error) {
	var b strings.Builder
	b.WriteString(name)
	for _, a := range args {
		b.WriteString(" ")
		switch v := a.(type) {
		case string:
			b.WriteString(v)
		case int:
			b.WriteString(itoa(v))
		}
	}
	e.calls = append(e.calls, b.String())
	return "[]", nil
}

func (e *recEngine) Close() {}

// TestHover: :hover matches the element under the pointer and its
// ancestors, and only what changed restyles; JavaScript hears about it
// only when an element left or entered listens for the pointer.
func TestHover(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	list := tr.el("ul")
	tr.insert(body, list, 0)
	a1 := tr.el("li", "class", "row")
	tr.insert(a1, tr.text("One"), 0)
	tr.insert(list, a1, 0)
	b1 := tr.el("li", "class", "row")
	tr.insert(b1, tr.text("Two"), 0)
	tr.insert(list, b1, 0)
	tr.op(9, b1, "pointerenter")
	a, err := build(Options{CSS: `
body { margin: 0 }
.row { height: 20px; display: block }
.row:hover { height: 40px }
`, Width: 390, Height: 600, Desktop: true})
	if err != nil {
		t.Fatal(err)
	}
	eng := &recEngine{}
	a.js = eng
	if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	height := func(id int) float64 {
		t.Helper()
		a.update()
		m, ok := a.metrics(a.nodes[id])
		if !ok {
			t.Fatalf("no box for %d", id)
		}
		return m.H
	}
	if h := height(a1); h != 20 {
		t.Fatalf("row %v high", h)
	}
	if _, err := a.Event(a1, hoverEvent, `{"x":1,"y":2}`); err != nil {
		t.Fatal(err)
	}
	if h, h2 := height(a1), height(b1); h != 40 || h2 != 20 {
		t.Errorf("hovering the first row: %v and %v high", h, h2)
	}
	if !hasAttr(a.nodes[list], layout.HoverAttr) {
		t.Error("the list isn't :hover with a row in it")
	}
	if len(eng.calls) != 0 {
		t.Errorf("nothing listens, but JavaScript heard %v", eng.calls)
	}
	if _, err := a.Event(b1, hoverEvent, `{"x":1,"y":30}`); err != nil {
		t.Fatal(err)
	}
	if h, h2 := height(a1), height(b1); h != 20 || h2 != 40 {
		t.Errorf("hovering the second row: %v and %v high", h, h2)
	}
	if len(eng.calls) == 0 || !strings.HasPrefix(eng.calls[0], "event") || !strings.Contains(eng.calls[0], hoverEvent) || !strings.Contains(eng.calls[0], `"from":`) {
		t.Errorf("the second row listens: JavaScript heard %v", eng.calls)
	}
	eng.calls = nil
	// The pointer leaves the window (node 0).
	if _, err := a.Event(0, hoverEvent, ""); err != nil {
		t.Fatal(err)
	}
	if h := height(b1); h != 20 || hasAttr(a.nodes[list], layout.HoverAttr) {
		t.Errorf("after the pointer left: row %v high, list hovered %v", h, hasAttr(a.nodes[list], layout.HoverAttr))
	}
	if len(eng.calls) == 0 {
		t.Error("the row the pointer left listens, but JavaScript heard nothing")
	}
}

// TestDesktopMedia: a Mac's pointer hovers and is fine; a phone's
// doesn't, and is coarse.
func TestDesktopMedia(t *testing.T) {
	for _, desktop := range []bool{false, true} {
		a, err := build(Options{Width: 390, Height: 600, Desktop: desktop})
		if err != nil {
			t.Fatal(err)
		}
		if got := a.matchMedia("(hover: hover) and (pointer: fine)"); got != desktop {
			t.Errorf("desktop %v: hover and a fine pointer: %v", desktop, got)
		}
		if got := a.matchMedia("(hover: none)"); got == desktop {
			t.Errorf("desktop %v: hover: none: %v", desktop, got)
		}
		if env := a.rt.env.json(); strings.Contains(env, "MacIntel") != desktop {
			t.Errorf("desktop %v: env %s", desktop, env)
		}
	}
}

// TestPointerViews: cursor (inherited) and title reach the views, a link
// shows the pointing hand, and pointermove listeners ask the host for
// moves.
func TestPointerViews(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	card := tr.el("div", "style", "cursor: pointer; height: 40px", "title", " Open the card ")
	tr.insert(body, card, 0)
	inner := tr.el("div", "style", "height: 10px")
	tr.insert(card, inner, 0)
	link := tr.el("a", "href", "/x", "style", "display: block; height: 10px")
	tr.insert(link, tr.text("x"), 0)
	tr.insert(body, link, 0)
	pad := tr.el("div", "style", "height: 30px; cursor: url(hand.png), grab")
	tr.op(9, pad, "pointermove")
	tr.insert(body, pad, 0)
	plain := tr.el("div", "style", "height: 10px")
	tr.insert(body, plain, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	newHost().apply(t, p)
	if v := viewOf(t, a, card); v.Cursor != "pointer" || v.Tip != "Open the card" {
		t.Errorf("card: cursor %q, tip %q", v.Cursor, v.Tip)
	}
	if v := viewOf(t, a, inner); v.Cursor != "pointer" || v.Tip != "" {
		t.Errorf("inside the card: cursor %q, tip %q", v.Cursor, v.Tip)
	}
	if v := viewOf(t, a, link); v.Cursor != "pointer" {
		t.Errorf("link: cursor %q", v.Cursor)
	}
	if v := viewOf(t, a, pad); v.Cursor != "grab" || !v.Moves {
		t.Errorf("pad: cursor %q, moves %v", v.Cursor, v.Moves)
	}
	if v := viewOf(t, a, plain); v.Cursor != "" || v.Moves {
		t.Errorf("plain: cursor %q, moves %v", v.Cursor, v.Moves)
	}
}
