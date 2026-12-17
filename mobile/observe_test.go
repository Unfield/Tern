package mobile

import (
	"encoding/json"
	"testing"
)

// TestObservers: a ResizeObserver hears an element's size after the
// layout, and again only when it changes; an IntersectionObserver hears
// whether a row is visible, and again when a scroll moves it out.
func TestObservers(t *testing.T) {
	tr, body, list := listTree(0, 3)
	a, _ := buildApp(t, tr, body, false, 0)
	events := func() map[string]observeEvent {
		out := map[string]observeEvent{}
		for _, e := range a.rt.drain() {
			if e.Kind != "resize" && e.Kind != "intersect" {
				continue
			}
			var ev observeEvent
			if err := json.Unmarshal([]byte(e.Body), &ev); err != nil {
				t.Fatal(err)
			}
			out[e.Kind+itoa(e.ID)] = ev
		}
		return out
	}
	step := func(ops ...[]any) {
		t.Helper()
		if err := a.apply(parsed(t, opsOf(ops...))); err != nil {
			t.Fatal(err)
		}
		a.update()
	}
	first := a.nodes[list].FirstChild
	for first.Type != 1+2 { // an element
		first = first.NextSibling
	}
	row := a.ids[first]
	a.observeCall([]any{"observe", 1, list, "resize", ""})
	a.observeCall([]any{"observe", 2, row, "intersect", `{"thresholds":[0,1]}`})
	step()
	evs := events()
	if r, ok := evs["resize1"]; !ok || r.W != 390-8 && r.W != 390 || r.H <= 0 {
		t.Fatalf("resize %+v in %v", r, evs)
	}
	if i, ok := evs["intersect2"]; !ok || !i.In || i.Ratio != 1 || i.Root == nil {
		t.Fatalf("intersect %+v in %v", i, evs)
	}
	// Nothing changed: nothing to tell.
	step([]any{7, list, "data-x", "1"})
	if evs = events(); len(evs) != 0 {
		t.Errorf("no change, but %v", evs)
	}
	// The list gets shorter: its observer hears it.
	step([]any{7, list, "style", "flex: none; height: 200px"})
	if r := events()["resize1"]; r.CH != 200 || r.H != 208 {
		t.Errorf("resized to %+v", r)
	}
	// The row scrolls out of the list's view... the root is the viewport,
	// and the list clips it: it scrolls out of the page's view when the
	// list scrolls far.
	a.ScrollScreen(a.top().id, list, 0, 2000)
	if i, ok := events()["intersect2"]; !ok || i.In {
		t.Errorf("scrolled away: %+v", i)
	}
	a.observeCall([]any{"observe", 1, list, "", ""})
	step([]any{7, list, "style", "flex: none; height: 100px"})
	if evs = events(); len(evs) != 0 {
		t.Errorf("unobserved, but %v", evs)
	}
}
