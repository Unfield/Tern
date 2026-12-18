package mobile

import (
	"strings"
	"testing"
)

// patchesOf returns the patches of an op, by screen.
func patchesOf(ps []Patch, op string) []Patch {
	var out []Patch
	for _, p := range ps {
		if p.Op == op {
			out = append(out, p)
		}
	}
	return out
}

// TestLargeTitle: the first screen of a stack takes its first <h1> as
// its (large) title, which the page then doesn't draw; a pushed screen
// keeps its <h1> and shows its <title>.
func TestLargeTitle(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, AppName: "Shelf"})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	screen := func(id int, title, h1 string) (head int) {
		body := tr.el("body")
		th := tr.el("tern-head")
		tt := tr.el("title")
		tr.insert(tt, tr.text(title), 0)
		tr.insert(th, tt, 0)
		tr.insert(body, th, 0)
		head = tr.el("h1")
		tr.insert(head, tr.text(h1), 0)
		tr.insert(body, head, 0)
		p := tr.el("p")
		tr.insert(p, tr.text("Text"), 0)
		tr.insert(body, p, 0)
		tr.op(11, id, body, "http://x/")
		return
	}
	h1 := screen(1, "Shelf", "Your shelf")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	if ts := patchesOf(p, "title"); len(ts) != 1 || ts[0].Title != "Your shelf" {
		t.Fatalf("title patches %+v", ts)
	}
	if v, ok := a.ScreenViews(1)[elemKey(h1)]; ok {
		t.Fatalf("the large title's <h1> is drawn: %+v", v)
	}

	tr.ops = nil
	h2 := screen(2, "The Go Blog · Shelf", "The Go Blog")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	p = a.update()
	if ts := patchesOf(p, "title"); len(ts) != 1 || ts[0].S != 2 || ts[0].Title != "The Go Blog" {
		t.Fatalf("pushed title patches %+v", ts)
	}
	if _, ok := a.ScreenViews(2)[elemKey(h2)]; !ok {
		t.Fatal("a pushed screen's <h1> isn't drawn")
	}

	// The heading's text changes: so does the title.
	tr.ops = nil
	tr.op(6, h1+1, "Your links")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if ts := patchesOf(a.update(), "title"); len(ts) != 1 || ts[0].Title != "Your links" {
		t.Fatalf("changed title %+v", ts)
	}
}

// TestBarItems: data-native-bar takes an element's links and buttons
// out of the page and into the navigation bar; "menu" makes them one
// menu titled with the element's other text.
func TestBarItems(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	nav := tr.el("nav", "data-native-bar", "menu", "data-native-icon", "person.crop.circle")
	admin := tr.el("a", "href", "/admin")
	tr.insert(admin, tr.text("Admin"), 0)
	who := tr.el("span")
	tr.insert(who, tr.text("Ada"), 0)
	form := tr.el("form")
	out := tr.el("button", "type", "submit")
	tr.insert(out, tr.text("Sign out"), 0)
	tr.insert(form, out, 0)
	for _, n := range []int{admin, who, form} {
		tr.insert(nav, n, 0)
	}
	tr.insert(body, nav, 0)
	plain := tr.el("div", "data-native-bar", "")
	add := tr.el("button", "aria-label", "Add", "data-native-icon", "plus")
	tr.insert(plain, add, 0)
	tr.insert(body, plain, 0)
	lead := tr.el("div", "data-native-bar", "leading")
	edit := tr.el("button")
	tr.insert(edit, tr.text("Edit"), 0)
	tr.insert(lead, edit, 0)
	tr.insert(body, lead, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	bars := patchesOf(p, "bar")
	if len(bars) != 1 {
		t.Fatalf("bar patches %+v", bars)
	}
	got := bars[0].Bar
	if len(got) != 3 {
		t.Fatalf("items %+v", got)
	}
	m := got[0]
	if m.Text != "Ada" || m.Icon != "person.crop.circle" || len(m.Items) != 2 ||
		m.Items[0].Node != admin || m.Items[0].Text != "Admin" || m.Items[1].Node != out || m.Items[1].Text != "Sign out" {
		t.Errorf("menu %+v", m)
	}
	if got[1].Node != add || got[1].Text != "Add" || got[1].Icon != "plus" || got[1].Lead {
		t.Errorf("plain item %+v", got[1])
	}
	if got[2].Node != edit || got[2].Text != "Edit" || !got[2].Lead {
		t.Errorf("leading item %+v", got[2])
	}
	for _, id := range []int{nav, admin, out, plain, lead} {
		if _, ok := a.ScreenViews(1)[elemKey(id)]; ok {
			t.Errorf("node %d of the bar is drawn", id)
		}
	}
	// The same items: no patch. The name changes: a patch.
	tr.ops = nil
	tr.op(6, who+1, "Ada L.")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if bars := patchesOf(a.update(), "bar"); len(bars) != 1 || bars[0].Bar[0].Text != "Ada L." {
		t.Fatalf("after a change: %+v", bars)
	}
	if bars := patchesOf(a.update(), "bar"); len(bars) != 0 {
		t.Fatalf("no change: %+v", bars)
	}
	// A menu of one action and no text is a plain item.
	tr.ops = nil
	tr.remove(who)
	tr.remove(admin)
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if bars := patchesOf(a.update(), "bar"); len(bars) != 1 || bars[0].Bar[0].Node != out || len(bars[0].Bar[0].Items) != 0 {
		t.Fatalf("one action: %+v", bars)
	}
}

// TestTabs: the router's tabs become a tabs patch, each screen is in a
// tab's stack, the first screen of each stack has a large title, and the
// navigation state keeps a stack for each tab.
func TestTabs(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	tr.op(16, 0, `[{"path":"/","title":"Shelf","icon":"books.vertical"},{"path":"/search","title":"Search","icon":"magnifyingglass"}]`)
	screen := func(id, tab int, url, h1 string) int {
		body := tr.el("body")
		h := tr.el("h1")
		tr.insert(h, tr.text(h1), 0)
		tr.insert(body, h, 0)
		tr.op(17, id, tab)
		tr.op(11, id, body, url)
		return h
	}
	screen(1, 0, "http://x/", "Your shelf")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	if ts := patchesOf(p, "tabs"); len(ts) != 1 || len(ts[0].Tabs) != 2 || ts[0].Tabs[1] != (Tab{"/search", "Search", "magnifyingglass"}) {
		t.Fatalf("tabs patch %+v", ts)
	}
	tr.ops = nil
	screen(2, 0, "http://x/links/1", "The Go Blog")
	tr.op(18, 1)
	h3 := screen(3, 1, "http://x/search", "Search")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	p = a.update()
	var tabs []int
	for _, s := range patchesOf(p, "screen") {
		tabs = append(tabs, s.Tab)
	}
	if len(tabs) != 2 || tabs[0] != 0 || tabs[1] != 1 {
		t.Fatalf("screens' tabs %v", tabs)
	}
	if ts := patchesOf(p, "tab"); len(ts) != 1 || ts[0].Tab != 1 {
		t.Fatalf("tab patches %+v", ts)
	}
	// Screen 3 is the first of its stack: a large title, not drawn.
	if a.ScreenTitle(3) != "Search" || a.TopScreen() != 3 {
		t.Fatalf("screen 3: %q, top %d", a.ScreenTitle(3), a.TopScreen())
	}
	if _, ok := a.ScreenViews(3)[elemKey(h3)]; ok {
		t.Fatal("the search tab's <h1> is drawn")
	}
	if nav := a.NavState(); nav != `{"tab":1,"tabs":[["http://x/","http://x/links/1"],["http://x/search"]]}` {
		t.Fatalf("nav state %s", nav)
	}
}

// TestDark: an app with dark styles is laid out again when the phone
// turns dark, with a scheme patch; one without stays light.
func TestDark(t *testing.T) {
	css := `body { margin: 0; background-color: #fff; color: #000 } @media (prefers-color-scheme: dark) { body { background-color: #000; color: #fff } }`
	for _, tc := range []struct {
		css  string
		dark bool
	}{{css, true}, {`body { margin: 0; background-color: #fff }`, false}} {
		a, err := build(Options{CSS: tc.css, Width: 390, Height: 600})
		if err != nil {
			t.Fatal(err)
		}
		tr := newTree()
		body := tr.el("body")
		p := tr.el("p")
		tr.insert(p, tr.text("Hello"), 0)
		tr.insert(body, p, 0)
		tr.op(11, 1, body, "")
		ps, err := a.mount(0, parsed(t, tr.ops))
		if err != nil {
			t.Fatal(err)
		}
		if s := patchesOf(ps, "scheme"); len(s) != 1 || s[0].Title != "light" {
			t.Fatalf("first scheme patch %+v", s)
		}
		ps = a.SetDark(true)
		s := patchesOf(ps, "scheme")
		pages := patchesOf(ps, "page")
		if !tc.dark {
			if len(s) != 0 || len(pages) != 0 || a.Scheme() != "light" {
				t.Fatalf("an app without dark styles: %s", ops(ps))
			}
			continue
		}
		if len(s) != 1 || s[0].Title != "dark" || len(pages) != 1 || *pages[0].BG != [4]float64{0, 0, 0, 1} {
			t.Fatalf("dark: %s", ops(ps))
		}
		var text View
		for k, v := range a.ScreenViews(1) {
			if strings.HasPrefix(k, "d") && v.Kind == "text" {
				text = v
			}
		}
		if text.Fill != [4]float64{1, 1, 1, 1} {
			t.Fatalf("text in dark mode: %+v", text)
		}
		if s := patchesOf(a.SetDark(false), "scheme"); len(s) != 1 || s[0].Title != "light" {
			t.Fatalf("back to light: %+v", s)
		}
	}
	if !hasDarkQuery("@media (prefers-color-scheme:\n dark){}") || hasDarkQuery("@media (prefers-color-scheme: light){}") {
		t.Error("hasDarkQuery")
	}
}

// TestHiddenTabs: a screen with data-native-tabs="hidden" hides the tab
// bar, and shows it again when the attribute goes or changes.
func TestHiddenTabs(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	tr.insert(body, tr.el("p"), 0)
	tr.op(11, 1, body, "http://x/")
	body2 := tr.el("body")
	root := tr.el("div", "data-native-tabs", "hidden")
	tr.insert(body2, root, 0)
	tr.op(11, 2, body2, "http://x/chat")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	if ps := patchesOf(p, "tabbar"); len(ps) != 1 || ps[0].S != 2 || ps[0].Type != "hidden" {
		t.Fatalf("tabbar patches %+v", ps)
	}
	step := func(op ...any) []Patch {
		t.Helper()
		tr.ops = nil
		tr.op(op...)
		if err := a.apply(parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		return patchesOf(a.update(), "tabbar")
	}
	if ps := step(7, root, "data-native-tabs", "shown"); len(ps) != 1 || ps[0].S != 2 || ps[0].Type != "" {
		t.Fatalf("changed to shown: %+v", ps)
	}
	if ps := step(7, root, "data-native-tabs", "hidden"); len(ps) != 1 || ps[0].Type != "hidden" {
		t.Fatalf("hidden again: %+v", ps)
	}
	if ps := step(8, root, "data-native-tabs"); len(ps) != 1 || ps[0].Type != "" {
		t.Fatalf("attribute removed: %+v", ps)
	}
	if ps := step(7, root, "class", "x"); len(ps) != 0 {
		t.Fatalf("no change: %+v", ps)
	}
}

// TestPresented: a presented stack (a sheet) is shown over the app's,
// its screen on top, until it is dismissed.
func TestPresented(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	tr.insert(body, tr.el("p"), 0)
	tr.op(11, 1, body, "http://x/")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	step := func(ops func()) []Patch {
		t.Helper()
		tr.ops = nil
		ops()
		if err := a.apply(parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		return a.update()
	}
	p := step(func() {
		tr.op(25, 1, "sheet")
		tr.op(17, 2, 1)
		b := tr.el("body")
		tr.insert(b, tr.el("p"), 0)
		tr.op(11, 2, b, "http://x/compose")
	})
	if ps := patchesOf(p, "present"); len(ps) != 1 || ps[0].Tab != 1 || ps[0].Type != "sheet" {
		t.Fatalf("present patches %+v", ps)
	}
	if a.TopScreen() != 2 || a.ScreenTab(2) != 1 {
		t.Fatalf("top %d, its stack %d", a.TopScreen(), a.ScreenTab(2))
	}
	if s := a.NavState(); strings.Contains(s, "compose") {
		t.Errorf("a reload would open the sheet's page in the app's stack: %s", s)
	}
	p = step(func() {
		tr.op(12, 2)
		tr.op(26, 1)
	})
	if ps := patchesOf(p, "dismiss"); len(ps) != 1 || ps[0].Tab != 1 {
		t.Fatalf("dismiss patches %+v", ps)
	}
	if a.TopScreen() != 1 {
		t.Fatalf("top after dismiss: %d", a.TopScreen())
	}
}
