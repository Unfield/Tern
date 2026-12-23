package mobile

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestControls: a select, a text area, a range, a switch and a date
// become their native views, with what the host needs; a select's value
// follows bind:value (its value attribute) and the input event's value.
func TestControls(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	sel := tr.el("select", "value", "b")
	for _, o := range [][2]string{{"a", "Apple"}, {"b", "Banana split"}, {"c", "Cherry"}} {
		op := tr.el("option", "value", o[0])
		tr.insert(op, tr.text(o[1]), 0)
		tr.insert(sel, op, 0)
	}
	area := tr.el("textarea", "value", "one", "placeholder", "Notes")
	rng := tr.el("input", "type", "range", "min", "0", "max", "10", "step", "2", "value", "4")
	sw := tr.el("input", "type", "checkbox", "switch", "", "checked", "")
	box := tr.el("input", "type", "checkbox")
	date := tr.el("input", "type", "date", "value", "2026-12-15", "min", "2026-01-01")
	for _, n := range []int{sel, area, rng, sw, box, date} {
		tr.insert(body, n, 0)
	}
	tr.op(11, 1, body, "")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	s := vs[elemKey(sel)]
	if s.Kind != "select" || s.Text != "Banana split" || s.Opts != "Apple\ta\nBanana split\tb\nCherry\tc" || s.Range != "1" {
		t.Errorf("select %+v", s)
	}
	if v := vs[elemKey(area)]; v.Kind != "textarea" || v.Text != "one" || v.Hint != "Notes" {
		t.Errorf("textarea %+v", v)
	}
	if v := vs[elemKey(rng)]; v.Kind != "range" || v.Text != "4" || v.Range != "0 10 2" || v.W != 129 {
		t.Errorf("range %+v", v)
	}
	if v := vs[elemKey(sw)]; v.Kind != "switch" || !v.Checked || v.W != 64 || v.H != 31 {
		t.Errorf("switch %+v", v)
	}
	if v := vs[elemKey(box)]; v.Kind != "check" || v.Checked {
		t.Errorf("checkbox %+v", v)
	}
	if v := vs[elemKey(date)]; v.Kind != "date" || v.Text != "2026-12-15" || v.Range != "2026-01-01 " {
		t.Errorf("date %+v", v)
	}
	// The options aren't drawn; the select is as wide as its longest.
	for k, v := range a.Views() {
		if v.Kind == "text" && a.Parent(k) == elemKey(sel) {
			t.Errorf("a select draws text: %+v", v)
		}
	}
	h1 := vs[elemKey(area)].H

	// The user picks Cherry (Event sets the value attribute from the
	// event's detail), and types two more lines.
	setAttr(a.nodes[sel], "value", "c")
	setAttr(a.nodes[area], "value", "one\ntwo\nthree")
	a.changed(a.nodes[sel])
	a.changed(a.nodes[area])
	a.update()
	vs = a.Views()
	if v := vs[elemKey(sel)]; v.Text != "Cherry" || v.Range != "2" || v.W != s.W {
		t.Errorf("select after a change %+v (was %v wide)", v, s.W)
	}
	if h := vs[elemKey(area)].H; h <= h1+10 {
		t.Errorf("the text area didn't grow with its lines: %v, then %v", h1, h)
	}
}

// TestSelectDefault: without a value, the selected option is the last
// with selected, else the first.
func TestSelectDefault(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	sel := tr.el("select")
	for i, l := range []string{"One", "Two", "Three"} {
		var op int
		if i == 1 {
			op = tr.el("option", "selected", "")
		} else {
			op = tr.el("option")
		}
		tr.insert(op, tr.text(l), 0)
		tr.insert(sel, op, 0)
	}
	tr.insert(body, sel, 0)
	a, _ := buildApp(t, tr, body, false, 0)
	if v := a.Views()[elemKey(sel)]; v.Text != "Two" || v.Opts != "One\tOne\nTwo\tTwo\nThree\tThree" {
		t.Errorf("select %+v", v)
	}
}

// TestMultipleAndColor: a <select multiple> shows its selected options'
// labels and sends their indexes, from the options' selected or a JSON
// value (bind:value, the host's change); a color input is a swatch.
func TestMultipleAndColor(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	sel := tr.el("select", "multiple", "")
	for _, o := range [][3]string{{"r", "Red", "selected"}, {"g", "Green", ""}, {"b", "Blue", "selected"}} {
		op := tr.el("option", "value", o[0])
		if o[2] != "" {
			op = tr.el("option", "value", o[0], "selected", "")
		}
		tr.insert(op, tr.text(o[1]), 0)
		tr.insert(sel, op, 0)
	}
	col := tr.el("input", "type", "color", "value", "#3A4CE0")
	bad := tr.el("input", "type", "color", "value", "blue")
	for _, n := range []int{sel, col, bad} {
		tr.insert(body, n, 0)
	}
	tr.op(11, 1, body, "")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	if v := vs[elemKey(sel)]; v.Kind != "select" || v.Type != "multiple" || v.Text != "Red, Blue" || v.Range != "0 2" || v.Role != "listbox" {
		t.Errorf("multiple %+v", v)
	}
	if v := vs[elemKey(col)]; v.Kind != "color" || v.Text != "#3a4ce0" || !v.Tap || v.W != 50 || v.H != 27 || v.Role != "button" {
		t.Errorf("color %+v", v)
	}
	if v := vs[elemKey(bad)]; v.Text != "#000000" {
		t.Errorf("not a color: %+v", v)
	}
	// bind:value, and the host's change: the values as JSON.
	set := func(v string) {
		t.Helper()
		b, _ := json.Marshal(v)
		ops, _ := parseOps(`[7, ` + itoa(sel) + `, "value", ` + string(b) + `]`)
		a.out = a.out[:0]
		if err := a.apply(ops); err != nil {
			t.Fatal(err)
		}
		a.update()
	}
	set(`["g"]`)
	if v := a.Views()[elemKey(sel)]; v.Text != "Green" || v.Range != "1" {
		t.Errorf("after change %+v", v)
	}
	set(`[]`)
	if v := a.Views()[elemKey(sel)]; v.Text != "" || v.Range != "" {
		t.Errorf("none %+v", v)
	}
}

// TestTextAreaLines: a text area tells the host its line height, and
// overflow: auto on it (a composer's) keeps it a text area rather than
// an empty scroll view.
func TestTextAreaLines(t *testing.T) {
	a, err := build(Options{CSS: testCSS + "textarea{font-size:16px;line-height:1.5;overflow:auto;padding:8px 12px}", Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	area := tr.el("textarea", "placeholder", "Message")
	tr.insert(body, area, 0)
	tr.op(11, 1, body, "")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	v := a.Views()[elemKey(area)]
	if v.Kind != "textarea" || v.LineH != 24 || v.Hint != "Message" || v.ScrollY {
		t.Errorf("textarea %+v", v)
	}
}

// TestEmptyFieldHeight: an empty text field without a placeholder is as
// tall as one with text, a line of its font, rather than only its
// padding (a plain space for its content collapsed); a text area too. A
// field stretched in a row (ListRow's) fills the row.
func TestEmptyFieldHeight(t *testing.T) {
	a, err := build(Options{CSS: testCSS + `input, textarea { padding: 4px 0; border: 0; font: inherit }
.r { display: flex; align-items: center; min-height: 44px; padding: 8px 0 }
.r input { flex: 1; align-self: stretch; margin: -8px 0; padding: 12px 0 }`, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	empty := tr.el("input")
	blank := tr.el("input", "value", "")
	hinted := tr.el("input", "placeholder", "Name")
	filled := tr.el("input", "value", "Ada")
	area := tr.el("textarea")
	row := tr.el("label", "class", "r")
	tr.insert(row, tr.text("Name"), 0)
	inRow := tr.el("input")
	tr.insert(row, inRow, 0)
	for _, n := range []int{empty, blank, hinted, filled, area, row} {
		tr.insert(body, n, 0)
	}
	tr.op(11, 1, body, "")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	want := vs[elemKey(filled)].H
	if want < 20 {
		t.Fatalf("a field with text is %v tall", want)
	}
	for name, id := range map[string]int{"no value": empty, "empty value": blank, "placeholder": hinted} {
		if h := vs[elemKey(id)].H; h != want {
			t.Errorf("%s: %v tall, want %v", name, h, want)
		}
	}
	if h := vs[elemKey(area)].H; h < want {
		t.Errorf("empty textarea: %v tall, want at least %v", h, want)
	}
	if v, r := vs[elemKey(inRow)], vs[elemKey(row)]; v.H != r.H || v.Y != 0 {
		t.Errorf("the field in the row is %v tall at %v, the row %v", v.H, v.Y, r.H)
	}
}

// TestLongFieldValue: a text field is one line tall however long its
// value, as a browser's (and UITextField, Android's single-line field)
// is: the text scrolls sideways in it rather than wrapping. In a row
// like ListRow's it keeps the row's height, and text-align: end reaches
// the host (View.Align), so the value sits at the row's end.
func TestLongFieldValue(t *testing.T) {
	a, err := build(Options{CSS: testCSS + `input { padding: 4px 0; border: 0; font: inherit }
.r { display: flex; align-items: center; min-height: 44px; padding: 8px 0 }
.r input { flex: 1.4; min-width: 0; align-self: stretch; margin: -8px 0; padding: 12px 0; text-align: end }
.g { display: grid; align-content: start }`, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("a long value that does not fit ", 6)
	tr := newTree()
	body := tr.el("body")
	short := tr.el("input", "value", "Ada")
	wide := tr.el("input", "value", long)
	row := tr.el("label", "class", "r")
	tr.insert(row, tr.text("Name"), 0)
	inRow := tr.el("input", "value", long)
	tr.insert(row, inRow, 0)
	row2 := tr.el("label", "class", "r")
	tr.insert(row2, tr.text("Name"), 0)
	inRow2 := tr.el("input", "value", "Ada")
	tr.insert(row2, inRow2, 0)
	// In an auto grid column too, which sizes to its rows' content.
	grid := tr.el("div", "class", "g")
	row3 := tr.el("label", "class", "r")
	tr.insert(row3, tr.text("Email"), 0)
	tr.insert(row3, tr.el("input", "value", long), 0)
	tr.insert(grid, row3, 0)
	for _, n := range []int{short, wide, row, row2, grid} {
		d := tr.el("div")
		tr.insert(d, n, 0)
		tr.insert(body, d, 0)
	}
	tr.op(11, 1, body, "")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	if h, w := vs[elemKey(wide)].H, vs[elemKey(short)].H; h != w {
		t.Errorf("a field with a long value is %v tall, one with a short one %v", h, w)
	}
	if w := vs[elemKey(wide)].W; w > 390 {
		t.Errorf("a field with a long value is %v wide, wider than the page", w)
	}
	if h, w := vs[elemKey(row)].H, vs[elemKey(row2)].H; h != w {
		t.Errorf("a row with a long value is %v tall, one with a short one %v", h, w)
	}
	if w := vs[elemKey(row3)].W; w > 390 {
		t.Errorf("a row with a long value in a grid is %v wide", w)
	}
	if v, w := vs[elemKey(wide)].W, vs[elemKey(short)].W; v > 200 || v < w {
		t.Errorf("a field with a long value is %v wide (a short one %v): it should be about 20 characters wide", v, w)
	}
	if f := a.top().frame; f.X+f.Extent[2] > 390.5 {
		t.Errorf("the page is %v wide: the long value's text overflows its field", f.X+f.Extent[2])
	}
	if v := vs[elemKey(inRow)]; v.Align != "right" || vs[elemKey(short)].Align != "" {
		t.Errorf("align: the row's field %q, a plain one %q", v.Align, vs[elemKey(short)].Align)
	}
}
