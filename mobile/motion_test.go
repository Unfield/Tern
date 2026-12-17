package mobile

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// spec24 is a transition spec as motion.ts sends it.
func spec24(t *testing.T, dur, delay float64, frames ...string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"d": dur, "l": delay, "f": frames})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// step applies the tree's operations since mark and updates.
func step(t *testing.T, a *App, h *host, tr *tree, mark int) []Patch {
	t.Helper()
	if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
		t.Fatal(err)
	}
	ps := a.update()
	h.apply(t, ps)
	return ps
}

func patchOf(ps []Patch, op, key string) *Patch {
	for i := range ps {
		if ps[i].Op == op && ps[i].Key == key {
			return &ps[i]
		}
	}
	return nil
}

// TestIntro: an element inserted with an intro plays it as its view
// appears; one already there as the screen first renders doesn't; with
// reduced motion only its opacity animates.
func TestIntro(t *testing.T) {
	fly := spec24(t, 100, 20, "transform: translate(0px, 20px); opacity: 0", "transform: translate(0px, 10px); opacity: 0.5", "transform: translate(0px, 0px); opacity: 1")
	for _, still := range []bool{false, true} {
		tr := newTree()
		body := tr.el("body")
		first := tr.el("div", "style", "height: 20px")
		tr.op(24, first, "in", fly)
		tr.insert(body, first, 0)
		a, p := buildApp(t, tr, body, false, 1e6)
		a.opts.ReducedMotion = still
		h := newHost()
		h.apply(t, p)
		if ad := patchOf(p, "add", elemKey(first)); ad == nil || ad.An != "" {
			t.Fatalf("first render: %+v", ad)
		}
		mark := len(tr.ops)
		second := tr.el("div", "style", "height: 20px")
		tr.op(24, second, "in", "#0")
		tr.insert(body, second, 0)
		ps := step(t, a, h, tr, mark)
		ad := patchOf(ps, "add", elemKey(second))
		want := "o 0.1 0.02 0,0.5,1;y 0.1 0.02 20,10,0"
		if still {
			want = "o 0.1 0.02 0,0.5,1"
		}
		if ad == nil || ad.An != want {
			t.Errorf("still %v: intro %+v, want %q", still, ad, want)
		}
	}
}

// TestOutroHolds: an outro without a size keeps its element in layout
// until it ends, its view inert and animated; then the element goes.
func TestOutroHolds(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	gone := tr.el("div", "style", "height: 20px")
	tr.op(24, gone, "out", spec24(t, 30, 0, "opacity: 1", "opacity: 0"))
	tr.insert(body, gone, 0)
	after := tr.el("div", "style", "height: 20px")
	tr.insert(body, after, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	h := newHost()
	h.apply(t, p)
	mark := len(tr.ops)
	tr.remove(gone)
	ps := step(t, a, h, tr, mark)
	an := patchOf(ps, "anim", elemKey(gone))
	if an == nil || an.An != "o 0.03 0 1,0" {
		t.Fatalf("outro: %v %+v", ops(ps), an)
	}
	if patchOf(ps, "del", elemKey(gone)) != nil || viewOf(t, a, after).Y != 20 {
		t.Fatalf("the element left before its outro ended: %v", ops(ps))
	}
	ps, err := a.Settle(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for !strings.Contains(ops(ps), "del "+elemKey(gone)) {
		time.Sleep(10 * time.Millisecond)
		more, err := a.Settle(time.Second)
		if err != nil {
			t.Fatal(err)
		}
		ps = append(ps, more...)
	}
	h.apply(t, ps)
	if y := viewOf(t, a, after).Y; y != 0 {
		t.Errorf("after the outro, y %v", y)
	}
}

// TestOutroCollapses: an outro that animates the height leaves layout at
// once; the view's ghost plays it, and what moved up moves along.
func TestOutroCollapses(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	gone := tr.el("div", "style", "height: 40px")
	tr.op(24, gone, "out", spec24(t, 200, 0, "overflow: hidden; height: 100px", "overflow: hidden; height: 50px", "overflow: hidden; height: 0px"))
	tr.insert(body, gone, 0)
	after := tr.el("div", "style", "height: 20px; background: red")
	tr.insert(body, after, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	h := newHost()
	h.apply(t, p)
	mark := len(tr.ops)
	tr.remove(gone)
	ps := step(t, a, h, tr, mark)
	del := patchOf(ps, "del", elemKey(gone))
	if del == nil || del.An != "h 0.2 0 1,0.5,0" {
		t.Fatalf("ghost: %v %+v", ops(ps), del)
	}
	moved := ""
	for _, p := range ps {
		if (p.Op == "shift" && p.From == elemKey(after)) || (p.Op == "set" && p.Key == elemKey(after)) {
			moved = p.An
		}
	}
	if moved != "pf 0.2 0 0,0.5,1" {
		t.Errorf("what moved up: %q in %v", moved, ops(ps))
	}
}

// TestFlipAndCSSTransitions: animate: moves a reordered element from
// where it was; a CSS transition of opacity animates a class change.
func TestFlipAndCSSTransitions(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	var rows []int
	for range 3 {
		r := tr.el("p", "style", "height: 20px; margin: 0")
		tr.op(24, r, "flip", `{"l":0,"e":[0,0.5,1],"ds":[[0,0],[100,300]]}`)
		tr.insert(body, r, 0)
		rows = append(rows, r)
	}
	fading := tr.el("div", "style", "height: 10px; transition: opacity 0.2s linear")
	tr.insert(body, fading, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	h := newHost()
	h.apply(t, p)
	mark := len(tr.ops)
	tr.insert(body, rows[2], rows[0]) // the last row first
	tr.op(7, fading, "style", "height: 10px; transition: opacity 0.2s linear; opacity: 0.5")
	ps := step(t, a, h, tr, mark)
	set := patchOf(ps, "set", elemKey(rows[0]))
	if set == nil || set.An != "pf 0.06 0 0,0.5,1" {
		t.Errorf("flip: %v %+v", ops(ps), set)
	}
	set = patchOf(ps, "set", elemKey(fading))
	if set == nil || !strings.HasPrefix(set.An, "po 0.2 0 0,") {
		t.Errorf("css transition: %+v", set)
	}
}

// TestCSSAnimation: a box that runs @keyframes carries the animation a
// host plays; with reduced motion only its fading.
func TestCSSAnimation(t *testing.T) {
	css := testCSS + `
.bar { display: block; width: 100px; height: 8px; animation: slide 1.2s ease-in-out infinite }
@keyframes slide { from { translate: -100% 0; opacity: 0.5 } to { translate: 300% 0 } }
`
	for _, still := range []bool{false, true} {
		a, err := build(Options{CSS: css, Width: 390, Height: 600, ReducedMotion: still})
		if err != nil {
			t.Fatal(err)
		}
		tr := newTree()
		body := tr.el("body")
		bar := tr.el("div", "class", "bar")
		tr.insert(body, bar, 0)
		if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		an := a.Views()[elemKey(bar)].Anim
		if !strings.HasPrefix(an, "@ inf none;o 1.2 0 0.5,") {
			t.Errorf("still %v: %q", still, an)
		}
		if moves := strings.Contains(an, ";x 1.2 0 -100,"); moves == still {
			t.Errorf("still %v: moves %v: %q", still, moves, an)
		}
	}
}
