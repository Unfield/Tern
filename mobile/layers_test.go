package mobile

import (
	"encoding/json"
	"fmt"
	"testing"
)

// TestLayers: what the renderer's top-layer attributes become. A modal
// alertdialog without fields is the system's alert, a modal dialog with
// one a sheet; an anchored popover floats under its button, as wide as
// it; a position: fixed element stays on screen; closing sends unlayer.
func TestLayers(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	open := tr.el("button", "style", "margin: 40px 0 0 20px; width: 120px; height: 30px")
	tr.insert(open, tr.text("Options"), 0)
	tr.insert(body, open, 0)

	alert := tr.el("dialog", "role", "alertdialog", "aria-labelledby", "t", "aria-describedby", "m")
	title := tr.el("h2", "id", "t")
	tr.insert(title, tr.text("Delete the project?"), 0)
	msg := tr.el("p", "id", "m")
	tr.insert(msg, tr.text("It can't be undone."), 0)
	cancel := tr.el("button", "data-native-role", "cancel")
	tr.insert(cancel, tr.text("Cancel"), 0)
	del := tr.el("button", "class", "danger")
	tr.insert(del, tr.text("Delete"), 0)
	for _, c := range []int{title, msg, cancel, del} {
		tr.insert(alert, c, 0)
	}
	tr.insert(body, alert, 0)

	sheet := tr.el("dialog", "role", "alertdialog", "style", "background-color: white")
	tr.insert(sheet, tr.el("input"), 0)
	tr.insert(body, sheet, 0)

	pop := tr.el("div", "popover", "", "style", "padding: 4px")
	tr.insert(pop, tr.text("Word wrap"), 0)
	tr.insert(body, pop, 0)

	toast := tr.el("div", "style", "position: fixed; left: 10px; right: 10px; bottom: 20px; height: 40px")
	tr.insert(body, toast, 0)

	a, p := buildApp(t, tr, body, false, 1e6)
	layers := func(ps []Patch) map[string]Patch {
		out := map[string]Patch{}
		for _, p := range ps {
			if p.Op == "layer" || p.Op == "unlayer" {
				out[p.Op+" "+p.Title] = p
			}
		}
		return out
	}
	step := func(ops ...[]any) map[string]Patch {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		return layers(a.update())
	}

	// The fixed element is a layer from the start, where it was laid out.
	if f, ok := layers(p)["layer fixed"]; !ok || f.DX != 10 || f.DY != 600-20-40 || f.W != 370 {
		t.Fatalf("fixed layer %+v in %v", f, layers(p))
	}

	ls := step([]any{7, alert, "open", ""}, []any{7, alert, modalAttr, ""})
	al, ok := ls["layer alert"]
	if !ok {
		t.Fatalf("no alert: %v", ls)
	}
	var got layerAlert
	if err := json.Unmarshal([]byte(al.Arg), &got); err != nil {
		t.Fatal(err)
	}
	want := layerAlert{Title: "Delete the project?", Message: "It can't be undone.", Actions: []alertAction{
		{Label: "Cancel", N: a.ids[a.nodes[cancel]], Role: "cancel"},
		{Label: "Delete", N: a.ids[a.nodes[del]], Role: "destructive"},
	}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("alert %+v, want %+v", got, want)
	}
	if ls := step([]any{8, alert, modalAttr}, []any{8, alert, "open"}); ls["unlayer "].N != al.N {
		t.Errorf("closing the alert: %v", ls)
	}

	ls = step([]any{7, sheet, "open", ""}, []any{7, sheet, modalAttr, ""})
	if s, ok := ls["layer sheet"]; !ok || s.W != 390 || s.BG == nil || *s.BG != [4]float64{1, 1, 1, 1} {
		t.Errorf("a dialog with a field: %v", ls)
	}

	ls = step([]any{7, pop, popoverAttr, ""}, []any{7, pop, anchorAttr, fmt.Sprintf("%d bottom start 4 1", open)})
	pl, ok := ls["layer popover"]
	if !ok || pl.DX != 20 || pl.DY != 40+30+4 || pl.W < 120 || pl.Type != "dismiss" {
		t.Errorf("popover %+v in %v", pl, ls)
	}
}

// TestDocumentElement: attributes of document.documentElement reach
// every screen's <html>, so that [data-theme] selectors match.
func TestDocumentElement(t *testing.T) {
	tr := newTree()
	doc := tr.el("html")
	body := tr.el("body")
	a, _ := buildApp(t, tr, body, false, 1e6)
	mark := len(tr.ops)
	tr.op(7, doc, "data-theme", "dark")
	if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
		t.Fatal(err)
	}
	a.update()
	if v, ok := attr(a.top().root, "data-theme"); !ok || v != "dark" {
		t.Errorf("data-theme on the screen's <html>: %q %v", v, ok)
	}
}

// scriptEngine is a bundle whose calls answer with fn's operations.
type scriptEngine struct {
	fn func(name string, args []any) []any
}

func (e *scriptEngine) Call(name string, args ...any) (string, error) {
	var ops []any
	if e.fn != nil {
		ops = e.fn(name, args)
	}
	if ops == nil {
		ops = []any{}
	}
	b, _ := json.Marshal(ops)
	return string(b), nil
}

func (e *scriptEngine) Close() {}

// TestPopoverDismiss: a tap outside a popover sends dismiss; when the
// app closes it, the host gets unlayer (and drops the popover's views
// and its catching of taps outside). One the app keeps open stops
// catching taps outside, so that later taps reach what they land on.
func TestPopoverDismiss(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	open := tr.el("button", "style", "margin: 40px 0 0 20px; width: 120px; height: 30px")
	tr.insert(open, tr.text("Pick"), 0)
	tr.insert(body, open, 0)
	pop := tr.el("div", "popover", "", popoverAttr, "", anchorAttr, fmt.Sprintf("%d bottom start 4 0", open))
	tr.insert(pop, tr.text("A calendar"), 0)
	tr.insert(body, pop, 0)
	a, p := buildApp(t, tr, body, false, 0)
	if ls := patchesOf(p, "layer"); len(ls) != 1 || ls[0].Type != "dismiss" {
		t.Fatalf("layers %+v", ls)
	}
	closes := true
	a.js = &scriptEngine{fn: func(name string, args []any) []any {
		if name == "event" && args[1] == "dismiss" && closes {
			return []any{8, pop, popoverAttr}
		}
		return nil
	}}
	p, err := a.Event(pop, "dismiss", "")
	if err != nil {
		t.Fatal(err)
	}
	if us := patchesOf(p, "unlayer"); len(us) != 1 || us[0].N != pop {
		t.Fatalf("closing it on a tap outside: %+v", p)
	}

	// Open again; this time the app keeps it open.
	if err := a.apply(parsed(t, opsOf([]any{7, pop, popoverAttr, ""}))); err != nil {
		t.Fatal(err)
	}
	if ls := patchesOf(a.update(), "layer"); len(ls) != 1 || ls[0].Type != "dismiss" {
		t.Fatalf("opened again: %+v", ls)
	}
	closes = false
	p, err = a.Event(pop, "dismiss", "")
	if err != nil {
		t.Fatal(err)
	}
	if ls := patchesOf(p, "layer"); len(ls) != 1 || ls[0].Type != "" || len(patchesOf(p, "unlayer")) != 0 {
		t.Fatalf("kept open: %+v", p)
	}
}

func opsOf(ops ...[]any) []json.RawMessage {
	var out []json.RawMessage
	for _, o := range ops {
		b, _ := json.Marshal(o)
		out = append(out, b)
	}
	return out
}

// TestLayerScheme: a dialog without colors of its own takes the
// scheme's, as Canvas does in a browser: a dark app (mobile.appearance)
// gets a dark sheet, whatever the phone's mode.
func TestLayerScheme(t *testing.T) {
	for _, tc := range []struct {
		appearance string
		bg         [4]float64
	}{
		{"light", [4]float64{1, 1, 1, 1}},
		{"dark", [4]float64{0x12 / 255.0, 0x12 / 255.0, 0x12 / 255.0, 1}},
	} {
		t.Run(tc.appearance, func(t *testing.T) {
			tr := newTree()
			body := tr.el("body")
			sheet := tr.el("dialog")
			tr.insert(sheet, tr.el("input"), 0)
			tr.insert(body, sheet, 0)
			a, err := build(Options{Width: 390, Height: 600, Margin: 1e6, Appearance: tc.appearance})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
				t.Fatal(err)
			}
			mark := len(tr.ops)
			tr.op(7, sheet, "open", "")
			tr.op(7, sheet, modalAttr, "")
			if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
				t.Fatal(err)
			}
			got := map[string][4]float64{}
			for _, p := range a.update() {
				if p.Op == "layer" && p.BG != nil {
					got[p.Title] = *p.BG
				}
			}
			bg, ok := got["sheet"]
			if !ok {
				t.Fatalf("no sheet with a background: %v", got)
			}
			for i := range bg {
				if d := bg[i] - tc.bg[i]; d > 0.01 || d < -0.01 {
					t.Fatalf("sheet background %v, want %v", bg, tc.bg)
				}
			}
		})
	}
}

// TestFill: an element fixed at the viewport's bottom gives the host the
// color it shows at its bottom edge, for the home indicator's area below
// the viewport; it changes with it, and goes when the element is no
// longer at the bottom.
func TestFill(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	room := tr.el("div", "style", "position: fixed; left: 0; right: 0; top: 0; bottom: 0; display: flex; flex-direction: column; background-color: black")
	list := tr.el("div", "style", "flex: 1")
	composer := tr.el("form", "style", "height: 50px; background-color: rgb(255, 0, 0)")
	tr.insert(room, list, 0)
	tr.insert(room, composer, 0)
	tr.insert(body, room, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	fills := func(ps []Patch) []Patch {
		var out []Patch
		for _, p := range ps {
			if p.Op == "fill" && p.Type == "" {
				out = append(out, p)
			}
		}
		return out
	}
	if f := fills(p); len(f) != 1 || f[0].BG == nil || *f[0].BG != [4]float64{1, 0, 0, 1} {
		t.Fatalf("fill %+v", f)
	}
	step := func(ops ...[]any) []Patch {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		return fills(a.update())
	}
	// The composer's color changes: so does the fill.
	if f := step([]any{7, composer, "style", "height: 50px; background-color: rgb(0, 0, 255)"}); len(f) != 1 || *f[0].BG != [4]float64{0, 0, 1, 1} {
		t.Fatalf("after a change: %+v", f)
	}
	// Not at the bottom: no fill.
	if f := step([]any{7, room, "style", "position: fixed; left: 0; right: 0; top: 0; height: 100px; background-color: black"}); len(f) != 1 || f[0].BG != nil {
		t.Fatalf("not at the bottom: %+v", f)
	}
}

// TestFillInFlow: a composer at the end of a column as tall as the
// viewport, not fixed, fills the area below the viewport too; a page that
// scrolls, or one with data-native-fill="none", doesn't.
func TestFillInFlow(t *testing.T) {
	tr := newTree()
	body := tr.el("body", "style", "margin: 0; background-color: rgb(0, 255, 0)")
	room := tr.el("div", "style", "height: 600px; display: flex; flex-direction: column")
	list := tr.el("div", "style", "flex: 1; overflow-y: auto; background-color: rgb(0, 0, 0)")
	tr.insert(list, tr.el("div", "style", "height: 2000px; background-color: rgb(1, 2, 3)"), 0)
	composer := tr.el("form", "style", "height: 50px; background-color: rgb(255, 0, 0)")
	tr.insert(room, list, 0)
	tr.insert(room, composer, 0)
	tr.insert(body, room, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	fills := func(ps []Patch) []Patch {
		var out []Patch
		for _, p := range ps {
			if p.Op == "fill" && p.Type == "" {
				out = append(out, p)
			}
		}
		return out
	}
	if f := fills(p); len(f) != 1 || f[0].BG == nil || *f[0].BG != [4]float64{1, 0, 0, 1} {
		t.Fatalf("fill %+v", f)
	}
	// Above the page: the list's background, which spans the width.
	var top *Patch
	for i := range p {
		if p[i].Op == "fill" && p[i].Type == "top" {
			top = &p[i]
		}
	}
	if top == nil || top.BG == nil || *top.BG != [4]float64{0, 0, 0, 1} {
		t.Fatalf("top fill %+v", top)
	}
	step := func(ops ...[]any) []Patch {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		return fills(a.update())
	}
	// The list at the bottom: its own background, not its content's.
	if f := step([]any{7, composer, "style", "height: 50px; display: none"}); len(f) != 1 || f[0].BG == nil || *f[0].BG != [4]float64{0, 0, 0, 1} {
		t.Fatalf("list at the bottom: %+v", f)
	}
	// Opted out.
	if f := step([]any{7, body, "data-native-fill", "none"}); len(f) != 1 || f[0].BG != nil {
		t.Fatalf("opted out: %+v", f)
	}
	// A page that scrolls runs under the home indicator: no fill.
	step([]any{8, body, "data-native-fill"})
	if f := step([]any{7, room, "style", "height: 1600px; display: flex; flex-direction: column"}); len(f) != 1 || f[0].BG != nil {
		t.Fatalf("scrolling page: %+v", f)
	}
}

// TestRemovedDialogCloses: an open dialog (and an open popover) taken out
// of the document closes, as in a browser: the host gets unlayer and
// drops its views.
func TestRemovedDialogCloses(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	wrap := tr.el("div")
	sheet := tr.el("dialog", "style", "background-color: white")
	tr.insert(sheet, tr.el("input"), 0)
	tr.insert(wrap, sheet, 0)
	tr.insert(body, wrap, 0)
	pop := tr.el("div", "popover", "")
	tr.insert(pop, tr.text("Menu"), 0)
	tr.insert(body, pop, 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	step := func(ops ...[]any) []Patch {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		return a.update()
	}
	if ls := patchesOf(step([]any{7, sheet, "open", ""}, []any{7, sheet, modalAttr, ""}, []any{7, pop, popoverAttr, ""}), "layer"); len(ls) != 2 {
		t.Fatalf("opened: %v", ls)
	}
	// The dialog goes with its parent; the popover by itself.
	mark := len(tr.ops)
	tr.remove(wrap)
	tr.remove(pop)
	if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
		t.Fatal(err)
	}
	us := patchesOf(a.update(), "unlayer")
	got := map[int]bool{}
	for _, u := range us {
		got[u.N] = true
	}
	if len(us) != 2 || !got[a.ids[a.nodes[sheet]]] && !got[sheet] || !got[a.ids[a.nodes[pop]]] && !got[pop] {
		t.Errorf("removed: unlayer %v", us)
	}
	if len(a.ScreenLayers(0)) != 0 {
		t.Errorf("layers left: %v", a.ScreenLayers(0))
	}
}

// TestFillPastParent: a scroll container that fills the viewport with
// negative margins, past its parent's box (overflow: visible), gives the
// colors above and below the page.
func TestFillPastParent(t *testing.T) {
	tr := newTree()
	body := tr.el("body", "style", "margin: 0; background-color: rgb(0, 255, 0)")
	main := tr.el("main", "style", "margin: 20px auto 8px; padding: 0 16px 32px")
	d := tr.el("div", "style", "box-sizing: border-box; height: 100dvh; overflow-y: auto; padding: 16px; margin: -20px -16px -40px; background-color: rgb(0, 0, 255)")
	tr.insert(d, tr.el("div", "style", "height: 2000px; background-color: rgb(255, 0, 0)"), 0)
	tr.insert(main, d, 0)
	tr.insert(body, main, 0)
	_, p := buildApp(t, tr, body, false, 1e6)
	var top, bottom *Patch
	for i := range p {
		if p[i].Op == "fill" && p[i].Type == "top" {
			top = &p[i]
		} else if p[i].Op == "fill" {
			bottom = &p[i]
		}
	}
	blue := [4]float64{0, 0, 1, 1}
	if top == nil || top.BG == nil || *top.BG != blue || bottom == nil || bottom.BG == nil || *bottom.BG != blue {
		t.Fatalf("top %+v, bottom %+v", top, bottom)
	}
}
