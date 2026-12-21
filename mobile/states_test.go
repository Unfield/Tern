package mobile

import "testing"

// TestStates: the pressed element matches :active while the host says a
// finger is down; a focused field matches :focus and :focus-visible,
// its wrapper :focus-within; a button focused by a tap isn't
// :focus-visible, one script focused is.
func TestStates(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	wrap := tr.el("div", "class", "wrap")
	field := tr.el("input", "class", "field")
	tr.insert(wrap, field, 0)
	tr.insert(body, wrap, 0)
	btn := tr.el("button", "class", "btn")
	tr.insert(btn, tr.text("Go"), 0)
	tr.insert(body, btn, 0)
	a, err := build(Options{CSS: `
body { margin: 0 }
.btn { height: 20px; display: block }
.btn:active { height: 30px }
.btn:focus { width: 100px }
.btn:focus-visible { width: 200px }
.field { height: 20px; display: block }
.field:focus { height: 40px }
.wrap { padding: 0 }
.wrap:focus-within { padding: 5px }
`, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	box := func(id int) boxMetrics {
		t.Helper()
		a.update()
		m, ok := a.metrics(a.nodes[id])
		if !ok {
			t.Fatalf("no box for %d", id)
		}
		return m
	}
	if h := box(btn).H; h != 20 {
		t.Fatalf("button %v high", h)
	}
	if _, err := a.Event(btn, activeEvent, `{"on":true}`); err != nil {
		t.Fatal(err)
	}
	if h := box(btn).H; h != 30 {
		t.Errorf("pressed: %v high", h)
	}
	if _, err := a.Event(btn, activeEvent, `{"on":false}`); err != nil {
		t.Fatal(err)
	}
	if h := box(btn).H; h != 20 {
		t.Errorf("released: %v high", h)
	}

	a.setFocus(field, false)
	if h, w := box(field).H, box(wrap).H; h != 46 || w != 56 {
		t.Errorf("focused field %v high, its wrapper %v", h, w)
	}
	a.setFocus(btn, false)
	if h, w, bw := box(field).H, box(wrap).H, box(btn).W; h != 26 || w != 26 || bw != 100 {
		t.Errorf("focus moved: field %v, wrapper %v, button %v wide", h, w, bw)
	}
	// Focus from script shows.
	if err := a.apply(parsed(t, opsOf([]any{14, btn}))); err != nil {
		t.Fatal(err)
	}
	if bw := box(btn).W; bw != 200 {
		t.Errorf("script focus: button %v wide", bw)
	}

	// CSS without the pseudo-classes: no attributes.
	b, _ := build(Options{CSS: `.btn { height: 20px }`, Width: 390, Height: 600})
	b.setActive(1, true)
	b.setFocus(1, true)
	if b.pressed != 0 || b.focused != 0 {
		t.Error("states without CSS for them")
	}
}

// TestUserInvalid: a field the renderer marked invalid (a blocked
// submit) matches :user-invalid and reads as invalid, until the mark
// goes.
func TestUserInvalid(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	field := tr.el("input", "class", "field", "required", "")
	tr.insert(body, field, 0)
	a, err := build(Options{CSS: `
body { margin: 0 }
.field { display: block; box-sizing: border-box; padding: 0; height: 20px }
.field:user-invalid { height: 30px }
`, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	check := func(h float64, invalid bool) {
		t.Helper()
		a.update()
		m, _ := a.metrics(a.nodes[field])
		v := a.Views()[elemKey(field)]
		if m.H != h || (v.AX&axInvalid != 0) != invalid {
			t.Errorf("field %v high, ax %b; want %v high, invalid %v", m.H, v.AX, h, invalid)
		}
	}
	check(20, false)
	if err := a.apply(parsed(t, opsOf([]any{7, field, "tern-user-invalid", ""}))); err != nil {
		t.Fatal(err)
	}
	check(30, true)
	if err := a.apply(parsed(t, opsOf([]any{8, field, "tern-user-invalid"}))); err != nil {
		t.Fatal(err)
	}
	check(20, false)
}
