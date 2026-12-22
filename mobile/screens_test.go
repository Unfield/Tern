package mobile

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// TestImageViews: an <img> is an image view as large as its width and
// height attributes or its CSS say (the layout doesn't load images), with
// its URL resolved against the app's server, its object-fit and its alt.
func TestImageViews(t *testing.T) {
	a, err := build(Options{CSS: `.cover { width: 120px; height: 80px; object-fit: cover }`, Width: 390, Height: 600, BaseURL: "http://example.com/app/"})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	icon := tr.el("img", "src", "/icon.png", "width", "32", "height", "24", "alt", "Icon")
	cover := tr.el("img", "class", "cover", "src", "https://cdn.example.com/c.jpg")
	none := tr.el("img", "src", "data:image/png;base64,AAAA")
	link := tr.el("a", "href", "/links/1")
	tr.insert(link, tr.text("Open"), 0)
	for _, n := range []int{icon, cover, none, link} {
		tr.insert(body, n, 0)
	}
	if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	check := func(id int, w, h float64, src, fit, label string) {
		t.Helper()
		v := vs[elemKey(id)]
		if v.Kind != "image" || math.Abs(v.W-w) > 0.01 || math.Abs(v.H-h) > 0.01 || v.Src != src || v.Fit != fit || v.Label != label {
			t.Errorf("img %d: %+v", id, v)
		}
	}
	check(icon, 32, 24, "http://example.com/icon.png", "", "Icon") // a CSS px is a point
	check(cover, 120, 80, "https://cdn.example.com/c.jpg", "cover", "")
	check(none, 0, 0, "data:image/png;base64,AAAA", "", "")
	if v := vs[elemKey(link)]; !v.Tap {
		t.Errorf("a link isn't tappable: %+v", v)
	}
}

// TestImageNaturalSize: an <img> without a size is laid out again at the
// picture's once the host's load event says how large it is, as a
// browser does; in a flex figure at width: 100%; height: 100% it is as
// tall as the picture at its width. The app's handler gets the event.
func TestImageNaturalSize(t *testing.T) {
	a, err := build(Options{CSS: `body { margin: 0 } figure { display: flex; margin: 0; width: 200px } figure img { width: 100%; height: 100%; object-fit: contain }`, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	eng := &recEngine{}
	a.js = eng
	tr := newTree()
	body := tr.el("body")
	fig := tr.el("figure")
	img := tr.el("img", "src", "data:image/png;base64,AAAA", "alt", "Picture")
	tr.insert(fig, img, 0)
	tr.insert(body, fig, 0)
	tr.op(9, img, "load")
	if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if v := a.Views()[elemKey(img)]; v.W != 200 || v.H != 0 {
		t.Fatalf("before the picture loads: %v by %v", v.W, v.H)
	}
	if _, err := a.Event(img, "load", `{"naturalWidth":160,"naturalHeight":120}`); err != nil {
		t.Fatal(err)
	}
	if v := a.Views()[elemKey(img)]; v.W != 200 || v.H != 150 || v.Fit != "contain" {
		t.Errorf("with a 160 by 120 picture: %v by %v, fit %q", v.W, v.H, v.Fit)
	}
	if !slices.ContainsFunc(eng.calls, func(c string) bool { return strings.HasPrefix(c, "event ") && strings.Contains(c, " load ") }) {
		t.Errorf("the app's calls: %q", eng.calls)
	}
}

// TestScreens opens a second screen, as the router does when it pushes a
// page: it gets its own views and title, and closing it drops them.
func TestScreens(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, AppName: "Shelf"})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	one := tr.el("body")
	tr.insert(one, tr.el("p"), 0)
	title := tr.el("title")
	tr.insert(title, tr.text("Your shelf · Shelf"), 0)
	tr.insert(one, title, 0)
	tr.op(11, 1, one, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	ops := func(ps []Patch) map[string]Patch {
		m := map[string]Patch{}
		for _, p := range ps {
			if p.Op == "screen" || p.Op == "close" || p.Op == "title" || p.Op == "url" || p.Op == "focus" || p.Op == "open" {
				m[p.Op] = p
			}
		}
		return m
	}
	if m := ops(p); m["screen"].S != 1 || m["title"].Title != "Your shelf" {
		t.Fatalf("first screen: %+v", m)
	}

	tr.ops = nil
	two := tr.el("body")
	field := tr.el("input", "value", "x")
	tr.insert(two, field, 0)
	tr.op(11, 2, two, "http://x/links/1")
	tr.op(14, field)
	tr.op(13, 2, "http://x/links/1?tab=2")
	tr.op(15, 0, "https://go.dev/")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	m := ops(a.update())
	if m["screen"].S != 2 || m["focus"].Key != elemKey(field) || m["url"].URL != "http://x/links/1?tab=2" || m["open"].URL != "https://go.dev/" {
		t.Fatalf("second screen: %+v", m)
	}
	if got := a.Screens(); len(got) != 2 || a.ScreenURL(2) != "http://x/links/1?tab=2" {
		t.Fatalf("screens %v", got)
	}
	if len(a.ScreenViews(2)) == 0 || a.ScreenViews(2)[elemKey(field)].Kind != "input" {
		t.Fatal("no views on screen 2")
	}
	if _, ok := a.ScreenViews(1)[elemKey(field)]; ok {
		t.Fatal("screen 2's field is on screen 1")
	}
	if nav := a.NavState(); nav != `{"stack":["http://x/","http://x/links/1?tab=2"]}` {
		t.Fatalf("nav state %s", nav)
	}

	tr.ops = nil
	tr.op(12, 2)
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if m := ops(a.update()); m["close"].S != 2 || len(a.Screens()) != 1 {
		t.Fatalf("close: %+v, screens %v", m, a.Screens())
	}
	if _, ok := a.Views()[elemKey(field)]; ok {
		t.Fatal("a closed screen's views are left")
	}
}
