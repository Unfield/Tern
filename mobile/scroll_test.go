package mobile

import (
	"encoding/json"
	"testing"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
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

// TestScrollFromScript: scrollTo and scrollBy on a scroll view and the
// page, clamped to what scrolls; scrollIntoView through the list and the
// page; measuring sees the operations recorded before it and the scrolls
// asked for, and what it applied still reaches the host.
func TestScrollFromScript(t *testing.T) {
	tr, body, list := listTree(0, 3)
	a, _ := buildApp(t, tr, body, false, 0)
	step := func(ops ...[]any) []Patch {
		t.Helper()
		if err := a.apply(parsed(t, opsOf(ops...))); err != nil {
			t.Fatal(err)
		}
		return a.update()
	}
	off := func(ps []Patch) map[string]Patch {
		out := map[string]Patch{}
		for _, p := range patchesOf(ps, "offset") {
			out[p.Key] = p
		}
		return out
	}
	lk := elemKey(list)
	o := off(step([]any{22, list, `{"k":"to","y":100,"smooth":true}`}))
	if p, ok := o[lk]; !ok || p.DY != 100 || p.Type != "smooth" || len(o) != 1 {
		t.Fatalf("scrollTo: %+v", o)
	}
	o = off(step([]any{22, list, `{"k":"by","y":50}`}))
	if p := o[lk]; p.DY != 150 || p.Type != "" {
		t.Fatalf("scrollBy: %+v", o)
	}
	o = off(step([]any{22, list, `{"k":"to","y":1e9}`}))
	_, maxY := a.maxScroll(a.top(), mustPath(t, a, list))
	if p := o[lk]; p.DY != round(maxY) || maxY < 1000 {
		t.Fatalf("scrolled past the end: %+v, max %v", o, maxY)
	}
	// Scrolled already: nothing to send.
	if o = off(step([]any{22, list, `{"k":"to","y":1e9}`})); len(o) != 0 {
		t.Errorf("again: %+v", o)
	}

	// The 40th row into view, at the list's top.
	row40 := 0
	for c, n := range a.nodes {
		if n.Parent == a.nodes[list] && rowIndex(a, list, n) == 40 {
			row40 = c
		}
	}
	o = off(step([]any{22, row40, `{"k":"into","block":"start"}`}))
	if _, ok := o[lk]; !ok {
		t.Fatalf("scrollIntoView: %+v", o)
	}
	lr, rr := clientRect(t, a, list), clientRect(t, a, row40)
	if d := rr[1] - lr[1]; d < -0.5 || d > 0.5 {
		t.Errorf("the row is %v below the list's top", d)
	}

	// Measuring: a new element in the same call is laid out; its focus
	// patch still reaches the host with the update.
	tr.next = 10000
	mark := len(tr.ops)
	box := tr.el("div", "style", "height: 30px")
	tr.insert(body, box, 0)
	tr.op(14, box)
	raw, _ := json.Marshal(flatOps(tr.ops[mark:]))
	s, err := a.measure(box, string(raw))
	if err != nil || s == "" {
		t.Fatalf("measure: %q %v", s, err)
	}
	var m boxMetrics
	if err := json.Unmarshal([]byte(s), &m); err != nil || m.H != 30 || m.W != 390 {
		t.Fatalf("metrics %+v %v", m, err)
	}
	p := a.update()
	if len(patchesOf(p, "focus")) != 1 || a.Views()[elemKey(box)].H != 30 {
		t.Errorf("after measuring: %v", ops(p))
	}
	// The list's scroll metrics.
	s, _ = a.measure(list, "")
	_ = json.Unmarshal([]byte(s), &m)
	if m.SH <= m.CH || m.ST <= 0 || m.CH <= 0 {
		t.Errorf("list metrics %+v", m)
	}

	// A host scroll reaches a scroll listener.
	step([]any{9, list, "scroll"})
	a.ScrollScreen(a.top().id, list, 0, 20)
	if evs := a.rt.drain(); len(evs) == 0 || evs[len(evs)-1].Kind != "scroll" || evs[len(evs)-1].ID != list {
		t.Errorf("scroll events %+v", evs)
	}
}

func mustPath(t *testing.T, a *App, id int) *layout.Frame {
	t.Helper()
	_, path := a.pathTo(a.nodes[id])
	if path == nil {
		t.Fatalf("no frame for %d", id)
	}
	return path[len(path)-1]
}

func rowIndex(a *App, list int, n *html.Node) int {
	i := 0
	for c := a.nodes[list].FirstChild; c != nil; c = c.NextSibling {
		if c == n {
			return i
		}
		if c.Type == html.ElementNode {
			i++
		}
	}
	return -1
}

// flatOps flattens operations as the renderer drains them.
func flatOps(raw []json.RawMessage) []any {
	var out []any
	for _, r := range raw {
		var o []any
		_ = json.Unmarshal(r, &o)
		out = append(out, o...)
	}
	return out
}

// TestBlur: element.blur() (operation 28) tells the host to take the
// keyboard from the field, after focus() in the same update, and the
// field no longer counts as focused.
func TestBlur(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	field := tr.el("input", "type", "text")
	tr.insert(body, field, 0)
	a, _ := buildApp(t, tr, body, false, 0)
	step := func(ops ...[]any) []Patch {
		t.Helper()
		if err := a.apply(parsed(t, opsOf(ops...))); err != nil {
			t.Fatal(err)
		}
		return a.update()
	}
	p := step([]any{14, field})
	if len(patchesOf(p, "focus")) != 1 || a.scriptFocus != field {
		t.Fatalf("focus: %v, script focus %d", ops(p), a.scriptFocus)
	}
	a.focus = field
	p = step([]any{28, field})
	b := patchesOf(p, "blur")
	if len(b) != 1 || b[0].Key != elemKey(field) || b[0].S != a.top().id {
		t.Fatalf("blur: %v", ops(p))
	}
	if a.focus != 0 || a.focused != 0 || a.scriptFocus != 0 {
		t.Errorf("still focused: %d %d %d", a.focus, a.focused, a.scriptFocus)
	}
	// focus() then blur() in one update: the host blurs last.
	p = step([]any{14, field}, []any{28, field})
	var order []string
	for _, x := range p {
		if x.Op == "focus" || x.Op == "blur" {
			order = append(order, x.Op)
		}
	}
	if len(order) != 2 || order[0] != "focus" || order[1] != "blur" {
		t.Errorf("order %v", order)
	}
}
