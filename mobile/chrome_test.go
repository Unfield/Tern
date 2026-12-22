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
	out := tr.el("button", "type", "submit", "data-native-role", "destructive")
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
		m.Items[0].Node != admin || m.Items[0].Text != "Admin" || m.Items[1].Node != out || m.Items[1].Text != "Sign out" || m.Items[0].Bad || !m.Items[1].Bad {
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

// TestAppearance: mobile.appearance dark or light keeps the app in that
// scheme whatever the phone's, with or without dark styles, and
// prefers-color-scheme matches it; the look patch tells the host, with
// the tint.
func TestAppearance(t *testing.T) {
	css := `body { margin: 0; background-color: #fff; color: #000 } @media (prefers-color-scheme: dark) { body { background-color: #000; color: #fff } }`
	for _, tc := range []struct {
		appearance, css, tint string
		phoneDark, dark       bool
		look, lookTint        string
	}{
		{"dark", css, "#8B7CFF", false, true, "dark", "#8b7cffff"},
		{"dark", `body { margin: 0; background-color: #101014 }`, "#abc", false, true, "dark", "#aabbccff"},
		{"light", css, "", true, false, "light", ""},
		{"", css, "#12345680", true, true, "system", "#12345680"},
		{"system", `body { margin: 0 }`, "", true, false, "system", ""},
	} {
		a, err := build(Options{CSS: tc.css, Width: 390, Height: 600, Appearance: tc.appearance, Tint: tc.tint, Dark: tc.phoneDark})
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
		want := map[bool]string{true: "dark", false: "light"}[tc.dark]
		if s := patchesOf(ps, "scheme"); len(s) != 1 || s[0].Title != want {
			t.Fatalf("%s: scheme patch %+v", tc.appearance, s)
		}
		if l := patchesOf(ps, "look"); len(l) != 1 || l[0].Type != tc.look || l[0].Title != tc.lookTint {
			t.Fatalf("%s: look patch %+v", tc.appearance, l)
		}
		if v, _ := a.rt.call([]any{"media", "(prefers-color-scheme: dark)"}); v != tc.dark && tc.appearance != "system" {
			t.Errorf("%s: prefers-color-scheme: dark is %v", tc.appearance, v)
		}
		if tc.dark {
			// The user agent's styles are dark ones: light text.
			for k, v := range a.ScreenViews(1) {
				if strings.HasPrefix(k, "d") && v.Kind == "text" && v.Fill != [4]float64{1, 1, 1, 1} {
					t.Fatalf("%s: text %+v", tc.appearance, v)
				}
			}
		}
		// The phone switches: a forced app stays as it is.
		ps = a.SetDark(!tc.phoneDark)
		if tc.look != "system" {
			if s := patchesOf(ps, "scheme"); len(s) != 0 || a.Scheme() != want {
				t.Fatalf("%s: the phone switched: %s", tc.appearance, ops(ps))
			}
			if v, _ := a.rt.call([]any{"media", "(prefers-color-scheme: dark)"}); v != tc.dark {
				t.Errorf("%s: prefers-color-scheme after the phone switched: %v", tc.appearance, v)
			}
		}
		if len(patchesOf(ps, "look")) != 0 {
			t.Fatalf("a second look patch: %s", ops(ps))
		}
		a.rt.close()
	}
	for in, want := range map[string]string{"#FFF": "#ffffffff", "#0008": "#00000088", "#8B7CFF": "#8b7cffff", "#8b7cff80": "#8b7cff80", "red": "", "#12345": "", "#ggg": ""} {
		if got := normalizeHex(in); got != want {
			t.Errorf("normalizeHex(%q) = %q, want %q", in, got, want)
		}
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

// TestNavbar: data-native-navbar="hidden" or "transparent" sends a
// navbar patch for its screen, keeps the first <h1> in the page (no large
// title), and env(safe-area-inset-top) is SetSafeArea's on a transparent
// screen and SetStatusBar's on a hidden one.
func TestNavbar(t *testing.T) {
	css := testCSS + ` .hero { height: calc(env(safe-area-inset-top) + 100px) }`
	a, err := build(Options{CSS: css, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	root := tr.el("div", "data-native-navbar", "hidden")
	h1 := tr.el("h1")
	tr.insert(h1, tr.text("Home"), 0)
	hero := tr.el("div", "class", "hero")
	tr.insert(root, h1, 0)
	tr.insert(root, hero, 0)
	tr.insert(body, root, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	if ps := patchesOf(p, "navbar"); len(ps) != 1 || ps[0].S != 1 || ps[0].Type != "hidden" {
		t.Fatalf("navbar patches %+v", ps)
	}
	if _, ok := attr(a.nodes[h1], "data-tern-title"); ok {
		t.Fatal("the <h1> is a large title on a screen without a bar")
	}
	if ts := patchesOf(p, "title"); len(ts) != 0 {
		t.Fatalf("title patches %+v", ts)
	}
	heroH := func() float64 {
		t.Helper()
		f := frameOf(a.screens[1].frame, a.nodes[hero])
		if f == nil {
			t.Fatal("no hero")
		}
		return f.H
	}
	a.SetSafeArea(91, 0, 0, 0)
	if h := heroH(); h != 100 {
		t.Fatalf("hidden bar: env(safe-area-inset-top) is %v, want 0 (no status bar yet)", h-100)
	}
	// Without a bar, the page starts at the display's top: the status
	// bar's height.
	a.SetStatusBar(54)
	if h := heroH(); h != 154 {
		t.Fatalf("hidden bar: env(safe-area-inset-top) is %v, want the status bar's 54", h-100)
	}
	step := func(op ...any) []Patch {
		t.Helper()
		tr.ops = nil
		tr.op(op...)
		if err := a.apply(parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		return a.update()
	}
	if ps := patchesOf(step(7, root, "data-native-navbar", "transparent"), "navbar"); len(ps) != 1 || ps[0].Type != "transparent" {
		t.Fatalf("transparent: %+v", ps)
	}
	if h := heroH(); h != 191 {
		t.Fatalf("transparent bar: env(safe-area-inset-top) is %v, want 91", h-100)
	}
	a.SetSafeArea(103, 0, 0, 0)
	if h := heroH(); h != 203 {
		t.Fatalf("after SetSafeArea: env(safe-area-inset-top) is %v, want 103", h-100)
	}
	ps := step(8, root, "data-native-navbar")
	if nb := patchesOf(ps, "navbar"); len(nb) != 1 || nb[0].Type != "" {
		t.Fatalf("attribute removed: %+v", nb)
	}
	if ts := patchesOf(ps, "title"); len(ts) != 1 || ts[0].Title != "Home" {
		t.Fatalf("the large title is back: %+v", ts)
	}
	if h := heroH(); h != 100 {
		t.Fatalf("with a bar: env(safe-area-inset-top) is %v, want 0", h-100)
	}
}

// TestNavbarDefault: mobile.navbar is every screen's bar, and an element
// data-native-navbar overrides it; the innermost (last) element wins.
func TestNavbarDefault(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, Navbar: "hidden"})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	h1 := tr.el("h1")
	tr.insert(h1, tr.text("Home"), 0)
	tr.insert(body, h1, 0)
	tr.op(11, 1, body, "http://x/")
	body2 := tr.el("body")
	outer := tr.el("div", "data-native-navbar", "transparent")
	inner := tr.el("div", "data-native-navbar", "visible")
	tr.insert(outer, inner, 0)
	tr.insert(body2, outer, 0)
	tr.op(11, 2, body2, "http://x/2")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	if ps := patchesOf(p, "navbar"); len(ps) != 1 || ps[0].S != 1 || ps[0].Type != "hidden" {
		t.Fatalf("navbar patches %+v", ps)
	}
	if a.ScreenNavbar(2) != "" {
		t.Fatalf("the inner visible doesn't win: %q", a.ScreenNavbar(2))
	}
	if _, ok := attr(a.nodes[h1], "data-tern-title"); ok {
		t.Fatal("the <h1> became a large title")
	}
	tr.ops = nil
	tr.op(8, inner, "data-native-navbar")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if ps := patchesOf(a.update(), "navbar"); len(ps) != 1 || ps[0].S != 2 || ps[0].Type != "transparent" {
		t.Fatalf("after the inner one went: %+v", ps)
	}
}

// TestNavbarInline: data-native-navbar="inline", or mobile.navbar
// "inline", gives a stack's first screen a bar with a small title: its
// <title>, as a pushed screen's, while its first <h1> stays in the page.
func TestNavbarInline(t *testing.T) {
	for _, app := range []string{"", "inline"} {
		a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, AppName: "Shelf", Navbar: app})
		if err != nil {
			t.Fatal(err)
		}
		tr := newTree()
		body := tr.el("body")
		th := tr.el("tern-head")
		tt := tr.el("title")
		tr.insert(tt, tr.text("Chats · Shelf"), 0)
		tr.insert(th, tt, 0)
		tr.insert(body, th, 0)
		root := tr.el("div")
		if app == "" {
			root = tr.el("div", "data-native-navbar", "inline")
		}
		h1 := tr.el("h1")
		tr.insert(h1, tr.text("Chats header"), 0)
		tr.insert(root, h1, 0)
		tr.insert(body, root, 0)
		tr.op(11, 1, body, "http://x/")
		p, err := a.mount(0, parsed(t, tr.ops))
		if err != nil {
			t.Fatal(err)
		}
		if ps := patchesOf(p, "navbar"); len(ps) != 1 || ps[0].S != 1 || ps[0].Type != "inline" {
			t.Fatalf("navbar %q: navbar patches %+v", app, ps)
		}
		if _, ok := attr(a.nodes[h1], "data-tern-title"); ok {
			t.Fatalf("navbar %q: the <h1> became a large title", app)
		}
		if ts := patchesOf(p, "title"); len(ts) != 1 || ts[0].Title != "Chats" {
			t.Fatalf("navbar %q: title patches %+v", app, ts)
		}
		if a.ScreenNavbar(1) != "inline" {
			t.Fatalf("navbar %q: ScreenNavbar %q", app, a.ScreenNavbar(1))
		}
		// The page starts below the bar: no safe area inset.
		if sa := a.safeArea(a.ScreenNavbar(1)); sa != [4]float64{} {
			t.Fatalf("navbar %q: safe area %v", app, sa)
		}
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

// TestPageScrolls: the page patch says how the page scrolls, from <html>
// and <body>: overscroll-behavior none or contain, and overflow-y: hidden
// (not at all); a scroll view carries its own overscroll-behavior.
func TestPageScrolls(t *testing.T) {
	tr := newTree()
	body := tr.el("body", "style", "overscroll-behavior: none")
	list := tr.el("div", "class", "list", "style", "overscroll-behavior-y: contain")
	tr.insert(body, list, 0)
	tr.op(11, 1, body, "")
	a, p := buildApp(t, tr, 0, false, 0)
	mode := func(p []Patch) string {
		t.Helper()
		ps := patchesOf(p, "page")
		if len(ps) == 0 {
			t.Fatal("no page patch")
		}
		return ps[len(ps)-1].Type
	}
	if m := mode(p); m != "none" {
		t.Fatalf("overscroll-behavior: none: page %q", m)
	}
	if v := a.Views()[elemKey(list)]; v.Overscroll != "contain" {
		t.Fatalf("list overscroll %q", v.Overscroll)
	}
	from := len(tr.ops)
	tr.op(7, body, "style", "overflow: hidden")
	if m := mode(steps(t, a, tr, &from)); m != "hidden" {
		t.Fatalf("overflow: hidden: page %q", m)
	}
	tr.op(7, body, "style", "overflow-x: hidden")
	if m := mode(steps(t, a, tr, &from)); m != "" {
		t.Fatalf("overflow-x: hidden: page %q, want it to scroll", m)
	}
}

// TestSearchField: an <input data-native-search> is the screen's search
// field in the navigation bar, not drawn in the page; what the user types
// isn't sent back, what the app sets is.
func TestSearchField(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	wrap := tr.el("div", "data-native-search", "")
	in := tr.el("input", "type", "search", "placeholder", "Search chats")
	tr.insert(wrap, in, 0)
	tr.insert(body, wrap, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	ss := patchesOf(p, "search")
	if len(ss) != 1 || ss[0].S != 1 || ss[0].N != in || ss[0].Title != "Search chats" || ss[0].Type != "Search chats" || ss[0].Arg != "" {
		t.Fatalf("search patches %+v", ss)
	}
	for _, id := range []int{wrap, in} {
		if _, ok := a.ScreenViews(1)[elemKey(id)]; ok {
			t.Errorf("node %d of the search field is drawn", id)
		}
	}
	// The user types: the host has it, no patch.
	a.searchTyped(in, "ad")
	tr.ops = nil
	tr.op(7, in, "value", "ad")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if ss := patchesOf(a.update(), "search"); len(ss) != 0 {
		t.Fatalf("typed: %+v", ss)
	}
	// The app clears it: a patch with the value.
	tr.ops = nil
	tr.op(7, in, "value", "")
	tr.op(7, in, "aria-label", "Search")
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if ss := patchesOf(a.update(), "search"); len(ss) != 1 || ss[0].N != in || ss[0].Arg != "" || ss[0].Type != "Search" {
		t.Fatalf("cleared: %+v", ss)
	}
	// It leaves: a patch without a node.
	tr.ops = nil
	tr.remove(wrap)
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	if ss := patchesOf(a.update(), "search"); len(ss) != 1 || ss[0].N != 0 {
		t.Fatalf("removed: %+v", ss)
	}
}

// TestAvatarItem: a bar item with data-native-avatar is a round picture:
// its <img>, else the initials.
func TestAvatarItem(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	lead := tr.el("div", "data-native-bar", "leading")
	me := tr.el("a", "href", "/account", "aria-label", "Ada Lovelace", "data-native-avatar", "")
	img := tr.el("img", "src", "/me.png", "alt", "")
	tr.insert(me, img, 0)
	tr.insert(lead, me, 0)
	tr.insert(body, lead, 0)
	trail := tr.el("div", "data-native-bar", "")
	other := tr.el("button", "aria-label", "Team", "data-native-avatar", "tm")
	tr.insert(trail, other, 0)
	tr.insert(body, trail, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	bars := patchesOf(p, "bar")
	if len(bars) != 1 || len(bars[0].Bar) != 2 {
		t.Fatalf("bar patches %+v", bars)
	}
	if it := bars[0].Bar[0]; it.Node != me || !it.Lead || it.Avatar != "AL" || !strings.HasSuffix(it.Img, "/me.png") || it.Text != "Ada Lovelace" {
		t.Errorf("avatar %+v", it)
	}
	if it := bars[0].Bar[1]; it.Avatar != "tm" || it.Img != "" || it.Lead {
		t.Errorf("initials %+v", it)
	}
}

// TestBarMenuGroups: a bar menu's <hr> and role="group" make groups, a
// nested menu a submenu with its label, and menuitemradio and
// menuitemcheckbox items carry their aria-checked state and icon.
func TestBarMenuGroups(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	nav := tr.el("div", "data-native-bar", "menu")
	btn := func(parent int, label string, attrs ...string) int {
		b := tr.el("button", attrs...)
		tr.insert(b, tr.text(label), 0)
		tr.insert(parent, b, 0)
		return b
	}
	search := btn(nav, "Search", "data-native-icon", "magnifyingglass")
	sub := tr.el("div", "role", "menu", "aria-label", "Notifications", "data-native-icon", "bell")
	all := btn(sub, "All", "role", "menuitemradio", "aria-checked", "true")
	btn(sub, "Mentions", "role", "menuitemradio", "aria-checked", "false")
	tr.insert(nav, sub, 0)
	tr.insert(nav, tr.el("hr"), 0)
	pin := btn(nav, "Pinned", "role", "menuitemcheckbox", "aria-checked", "true")
	grp := tr.el("div", "role", "group")
	leave := btn(grp, "Leave", "data-native-role", "destructive")
	tr.insert(nav, grp, 0)
	tr.insert(body, nav, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	bars := patchesOf(p, "bar")
	if len(bars) != 1 || len(bars[0].Bar) != 1 {
		t.Fatalf("bar patches %+v", bars)
	}
	g := bars[0].Bar[0].Items
	if len(g) != 3 || !g[0].Group || !g[1].Group || !g[2].Group {
		t.Fatalf("groups %+v", g)
	}
	if len(g[0].Items) != 2 || g[0].Items[0].Node != search || g[0].Items[0].Icon != "magnifyingglass" {
		t.Errorf("first group %+v", g[0])
	}
	s := g[0].Items[1]
	if s.Text != "Notifications" || s.Icon != "bell" || s.Group || len(s.Items) != 2 ||
		s.Items[0].Node != all || s.Items[0].Check != "on" || !s.Items[0].Radio || s.Items[1].Check != "off" {
		t.Errorf("submenu %+v", s)
	}
	if len(g[1].Items) != 1 || g[1].Items[0].Node != pin || g[1].Items[0].Check != "on" || g[1].Items[0].Radio {
		t.Errorf("checkbox group %+v", g[1])
	}
	if len(g[2].Items) != 1 || g[2].Items[0].Node != leave || !g[2].Items[0].Bad {
		t.Errorf("last group %+v", g[2])
	}
}

// TestBarItemOnItself: a link or button that carries data-native-bar is
// itself the item, as one inside an element with it is.
func TestBarItemOnItself(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	acct := tr.el("a", "href", "/account", "data-native-bar", "leading", "data-native-avatar", "", "aria-label", "Ada Lovelace")
	tr.insert(body, acct, 0)
	wrap := tr.el("span", "data-native-bar", "trailing")
	compose := tr.el("button", "aria-label", "New chat", "data-native-icon", "square.and.pencil")
	tr.insert(wrap, compose, 0)
	tr.insert(body, wrap, 0)
	role := tr.el("div", "role", "button", "data-native-bar", "", "aria-label", "Info")
	tr.insert(body, role, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	bars := patchesOf(p, "bar")
	if len(bars) != 1 || len(bars[0].Bar) != 3 {
		t.Fatalf("bar patches %+v", bars)
	}
	got := bars[0].Bar
	if got[0].Node != acct || !got[0].Lead || got[0].Avatar != "AL" || got[0].Text != "Ada Lovelace" {
		t.Errorf("avatar on itself %+v", got[0])
	}
	if got[1].Node != compose || got[1].Lead || got[1].Icon != "square.and.pencil" {
		t.Errorf("wrapped item %+v", got[1])
	}
	if got[2].Node != role || got[2].Text != "Info" {
		t.Errorf("role=button item %+v", got[2])
	}
	if _, ok := a.ScreenViews(1)[elemKey(acct)]; ok {
		t.Error("the bar item is drawn in the page")
	}
}

// TestBarAvatarColors: an avatar bar item's initials take the colors of
// its circle as the page styles it, though natively it isn't drawn.
func TestBarAvatarColors(t *testing.T) {
	a, err := build(Options{CSS: testCSS + ".av { background: #ccfbf1; color: #0f766e }", Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	acct := tr.el("a", "href", "/account", "data-native-bar", "leading", "data-native-avatar", "", "aria-label", "Ada Lovelace")
	circle := tr.el("span", "class", "av")
	tr.insert(circle, tr.text("AL"), 0)
	tr.insert(acct, circle, 0)
	tr.insert(body, acct, 0)
	plain := tr.el("a", "href", "/b", "data-native-bar", "", "data-native-avatar", "", "aria-label", "Bo", "data-native-color", "#ff0000")
	tr.insert(body, plain, 0)
	tr.op(11, 1, body, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	var got []BarItem
	for _, b := range patchesOf(p, "bar") {
		got = b.Bar
	}
	if len(got) != 2 {
		t.Fatalf("bar %+v", got)
	}
	bg, fg := got[0].AvatarBg, got[0].AvatarFg
	if bg == nil || fg == nil || *bg != [4]float64{0.8, 0.984, 0.945, 1} || *fg != [4]float64{0.059, 0.463, 0.431, 1} {
		t.Errorf("avatar colors %v %v", bg, fg)
	}
	if bg, fg := got[1].AvatarBg, got[1].AvatarFg; bg == nil || fg == nil || *fg != [4]float64{1, 0, 0, 1} || *bg != [4]float64{1, 0, 0, 0.16} {
		t.Errorf("data-native-color avatar %v %v", bg, fg)
	}
}

// TestSearchKeepsBar: in a sheet the navigation bar and its items stay
// while the search field is edited (the patch's Key is "bar"); on a
// pushed or tab screen they move away, as the system's default.
// data-native-search-bar="visible" or "hidden" chooses either way.
func TestSearchKeepsBar(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	field := func(attrs ...string) (int, int) {
		b := tr.el("body")
		in := tr.el("input", append([]string{"data-native-search", ""}, attrs...)...)
		tr.insert(b, in, 0)
		return b, in
	}
	one, _ := field()
	tr.op(11, 1, one, "http://x/")
	p, err := a.mount(0, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	if ss := patchesOf(p, "search"); len(ss) != 1 || ss[0].Key != "" {
		t.Fatalf("a tab's screen: %+v", ss)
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
	p = step(func() {
		tr.op(25, 1, "sheet")
		tr.op(17, 2, 1)
		b, _ := field()
		tr.op(11, 2, b, "http://x/people")
	})
	if ss := patchesOf(p, "search"); len(ss) != 1 || ss[0].S != 2 || ss[0].Key != "bar" {
		t.Fatalf("a sheet's screen: %+v", ss)
	}
	p = step(func() {
		tr.op(17, 3, 1)
		b, _ := field("data-native-search-bar", "hidden")
		tr.op(11, 3, b, "http://x/people/more")
	})
	if ss := patchesOf(p, "search"); len(ss) != 1 || ss[0].S != 3 || ss[0].Key != "" {
		t.Fatalf("a sheet's screen with hidden: %+v", ss)
	}
	p = step(func() {
		tr.op(12, 3)
		tr.op(12, 2)
		tr.op(26, 1)
		b := tr.el("body")
		wrap := tr.el("div", "data-native-search", "", "data-native-search-bar", "visible")
		tr.insert(wrap, tr.el("input"), 0)
		tr.insert(b, wrap, 0)
		tr.op(11, 4, b, "http://x/chats")
	})
	if ss := patchesOf(p, "search"); len(ss) != 1 || ss[0].S != 4 || ss[0].Key != "bar" {
		t.Fatalf("a pushed screen with visible: %+v", ss)
	}
}
