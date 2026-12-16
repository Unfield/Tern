package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
)

// TestNative runs Shelf as Tern Native runs it on an iPhone, without the
// iPhone: its pages in the native router, in QuickJS (as tern native
// dev's dev host does), against the app's server. It signs in, saves a
// link (a form action), opens it (a pushed screen), marks it read (an
// action on that screen), goes back (the list loads again), reloads the
// bundle (the screens stay), and starts again with the cookies the app
// kept ("Keep me signed in").
//
// It builds the native bundle with go tool tern native bundle, which
// needs Node; TERN_NATIVE_BUNDLE names a bundle's directory to use
// instead.
func TestNative(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the native bundle")
	}
	dir := os.Getenv("TERN_NATIVE_BUNDLE")
	if dir == "" {
		dir = filepath.Join(t.TempDir(), "bundle")
		cmd := exec.Command("go", "tool", "tern", "native", "bundle", "-o", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("tern native bundle: %v\n%s", err, out)
		}
	}
	js, err := os.ReadFile(filepath.Join(dir, "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile(filepath.Join(dir, "app.css"))
	if err != nil {
		t.Fatal(err)
	}
	app, err := newApp(filepath.Join(t.TempDir(), "shelf.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	defer srv.Close()
	defer func() { _ = app.Close() }()
	data := t.TempDir()
	opts := mobile.Options{CSS: string(css), Engine: func() (mobile.Engine, error) {
		return dev.NewEngine(string(js), "", func(level, msg string) { t.Logf("console.%s: %s", level, msg) })
	}}

	n := newNativeRun(t, srv.URL, data, opts)
	// Two tabs (tern.json's mobile.tabs): Shelf's stack opens first.
	if tabs, active := n.bridge.App().Tabs(); len(tabs) != 2 || tabs[1].Path != "/search" || tabs[1].Icon != "magnifyingglass" || active != 0 {
		t.Fatalf("tabs %+v, active %d", tabs, active)
	}
	n.screen(1, "Sign in", "/login?next=%2F")
	// Signed out, the account menu is a Sign in button in the bar.
	n.barHas("Sign in")
	// Sign up: the sign-in page links to it; the link replaces nothing,
	// it pushes.
	n.tap("Create an account")
	n.screen(2, "Create an account", "/signup")
	n.fill(0, "Ada")
	n.fill(1, "ada@example.com")
	n.fill(2, "a long enough password")
	n.enter(2)
	// A redirect after the action to a tab's page: the tab's stack is
	// that page alone. It is the first screen of its stack, so its <h1> is
	// its large title, and isn't drawn in the page.
	n.screen(1, "Your shelf", "/")
	if n.has("Your shelf") {
		t.Fatalf("the page draws its title: %s", n.texts())
	}
	// The account's links are a menu in the bar, titled with the name.
	if bar := n.bridge.App().ScreenBar(n.top()); len(bar) != 1 || bar[0].Text != "Ada" || len(bar[0].Items) != 1 || bar[0].Items[0].Text != "Sign out" || bar[0].Icon != "person.crop.circle" {
		t.Fatalf("bar: %+v", bar)
	}
	if n.has("Sign out") {
		t.Fatalf("the page draws the bar's items: %s", n.texts())
	}
	n.fill(1, "https://go.dev/blog")
	n.fill(2, "The Go Blog")
	n.tap("Save")
	n.shows("The Go Blog")
	// The form is reset after it saved.
	for _, v := range n.views() {
		if v.Kind == "input" && v.Text != "" {
			t.Fatalf("a field keeps %q after saving", v.Text)
		}
	}
	n.tap("The Go Blog")
	n.screen(2, "The Go Blog", "/links/1")
	// A pushed screen keeps its <h1> and has the <title>.
	n.shows("The Go Blog")
	n.tap("Mark as read")
	n.shows("Mark as unread")
	// Hot reload: the same screens again, each loaded afresh.
	n.reload()
	n.screen(2, "The Go Blog", "/links/1")
	n.back()
	n.screen(1, "Your shelf", "/")
	if n.has("The Go Blog") {
		t.Fatal("the list shows a read link under To read: it didn't load again")
	}

	// The search tab: its stack opens when it's first shown.
	n.selectTab(1)
	n.screen(2, "Search", "/search")
	if got := n.bridge.App().ScreenTab(n.top()); got != 1 {
		t.Fatalf("the search screen is in tab %d", got)
	}
	n.selectTab(0)
	n.screen(2, "Your shelf", "/")
	// A reload keeps both tabs' stacks and the tab shown.
	n.reload()
	n.screen(2, "Your shelf", "/")
	n.selectTab(1)
	n.screen(2, "Search", "/search")
	n.fill(0, "go")
	n.shows("All results for “go”")
	n.selectTab(0)
	if got := n.bridge.App().ScreenTab(n.top()); got != 0 {
		t.Fatalf("after searching, tab 0 shows a screen of tab %d", got)
	}
	n.shows("To read")

	// Swipe actions (the list's hidden forms): Read marks a link read, so
	// it leaves To read; Delete deletes one.
	n.fill(1, "https://go.dev/doc")
	n.fill(2, "Go docs")
	n.tap("Save")
	n.fill(1, "https://pkg.go.dev")
	n.fill(2, "Packages")
	n.tap("Save")
	n.shows("Go docs")
	if a := n.swipeAction("Go docs", "Delete"); !a.Destructive || a.Icon != "trash" || a.Leading {
		t.Fatalf("delete action: %+v", a)
	}
	n.event(n.swipeAction("Go docs", "Read").Node, "click", "")
	if n.has("Go docs") || !n.has("Packages") {
		t.Fatalf("after Read: %s", n.texts())
	}
	n.event(n.swipeAction("Packages", "Delete").Node, "click", "")
	if n.has("Packages") {
		t.Fatalf("after Delete: %s", n.texts())
	}
	n.screen(0, "Your shelf", "/")

	// Sign out, and in with Keep me signed in: a new app with the same
	// data directory starts signed in.
	n.barTap("Sign out")
	n.screen(0, "Sign in", "/login")
	n.fill(0, "ada@example.com")
	n.fill(1, "a long enough password")
	n.check(0)
	n.enter(1)
	n.screen(0, "Your shelf", "/")
	n.bridge.App().Close()

	again := newNativeRun(t, srv.URL, data, opts)
	again.screen(1, "Your shelf", "/")
	again.tap("Read")
	again.shows("The Go Blog")
}

// nativeRun drives a Bridge as the iOS host does.
type nativeRun struct {
	t      *testing.T
	base   string
	bridge *mobile.Bridge
	opts   mobile.Options
	wake   chan struct{}
}

func newNativeRun(t *testing.T, base, data string, o mobile.Options) *nativeRun {
	t.Helper()
	n := &nativeRun{t: t, base: base, bridge: mobile.NewBridge(mobile.Options{}), opts: o, wake: make(chan struct{}, 1)}
	if err := n.bridge.SetServer(base, data); err != nil {
		t.Fatal(err)
	}
	n.bridge.SetAppName("Shelf")
	n.bridge.SetWake(func() {
		select {
		case n.wake <- struct{}{}:
		default:
		}
	})
	n.bridge.SetBundle(o)
	if _, err := n.bridge.Start(393, 700, ""); err != nil {
		t.Fatal(err)
	}
	n.settle()
	return n
}

// settle delivers responses and timers until none come for a while.
func (n *nativeRun) settle() {
	n.t.Helper()
	for {
		select {
		case <-n.wake:
			if _, err := n.bridge.Tick(); err != nil {
				n.t.Fatal(err)
			}
		case <-time.After(400 * time.Millisecond):
			return
		}
	}
}

func (n *nativeRun) top() int {
	s := n.bridge.App().TopScreen()
	if s == 0 {
		n.t.Fatal("no screens")
	}
	return s
}

func (n *nativeRun) selectTab(i int) {
	n.t.Helper()
	if _, err := n.bridge.SelectTab(i); err != nil {
		n.t.Fatal(err)
	}
	n.settle()
}

// barItem finds the top screen's bar item (or menu item) with text.
func (n *nativeRun) barItem(text string) (mobile.BarItem, bool) {
	var find func(items []mobile.BarItem) (mobile.BarItem, bool)
	find = func(items []mobile.BarItem) (mobile.BarItem, bool) {
		for _, it := range items {
			if it.Text == text && it.Node != 0 {
				return it, true
			}
			if it, ok := find(it.Items); ok {
				return it, true
			}
		}
		return mobile.BarItem{}, false
	}
	return find(n.bridge.App().ScreenBar(n.top()))
}

func (n *nativeRun) barHas(text string) {
	n.t.Helper()
	if _, ok := n.barItem(text); !ok {
		n.t.Fatalf("the bar has no %q: %+v", text, n.bridge.App().ScreenBar(n.top()))
	}
}

// swipeAction returns the swipe action labeled label of the row that
// shows text.
func (n *nativeRun) swipeAction(text, label string) mobile.Action {
	n.t.Helper()
	a := n.bridge.App()
	vs := a.ScreenViews(n.top())
	for _, k := range n.keys() {
		if strings.TrimSpace(vs[k].Text) != text {
			continue
		}
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			for _, act := range vs[p].SwipeActions() {
				if act.Label == label {
					return act
				}
			}
		}
	}
	n.t.Fatalf("no swipe action %q on %q: %s", label, text, n.texts())
	return mobile.Action{}
}

// barTap taps a bar item, as the host does: a click on its element.
func (n *nativeRun) barTap(text string) {
	n.t.Helper()
	it, ok := n.barItem(text)
	if !ok {
		n.t.Fatalf("the bar has no %q: %+v", text, n.bridge.App().ScreenBar(n.top()))
	}
	n.event(it.Node, "click", "")
}

// screen checks the top screen: how many there are (0: any), its title
// and its URL's path and query.
func (n *nativeRun) screen(count int, title, path string) {
	n.t.Helper()
	a := n.bridge.App()
	top := n.top()
	if got := a.ScreenTitle(top); got != title || a.ScreenURL(top) != n.base+path || (count > 0 && len(a.Screens()) != count) {
		n.t.Fatalf("top screen: %d screens, %q at %s; want %d, %q at %s\n%s", len(a.Screens()), got, a.ScreenURL(top), count, title, path, n.texts())
	}
}

// keys are the top screen's views' keys, in the document's order (by
// node, then by run).
func (n *nativeRun) keys() []string {
	vs := n.bridge.App().ScreenViews(n.top())
	keys := make([]string, 0, len(vs))
	for k := range vs {
		keys = append(keys, k)
	}
	// e12 is node 12's view, d12.3 its third run of text.
	order := func(k string) (int, int) {
		var node, run int
		_, _ = fmt.Sscanf(k[1:], "%d.%d", &node, &run)
		return node, run
	}
	sort.Slice(keys, func(i, j int) bool {
		a, ar := order(keys[i])
		b, br := order(keys[j])
		if a != b {
			return a < b
		}
		return ar < br
	})
	return keys
}

func (n *nativeRun) views() []mobile.View {
	vs := n.bridge.App().ScreenViews(n.top())
	var out []mobile.View
	for _, k := range n.keys() {
		out = append(out, vs[k])
	}
	return out
}

func (n *nativeRun) texts() string {
	var s []string
	for _, v := range n.views() {
		if v.Text != "" {
			s = append(s, v.Text)
		}
	}
	return strings.Join(s, " | ")
}

func (n *nativeRun) has(text string) bool { return strings.Contains(n.texts(), text) }

func (n *nativeRun) shows(text string) {
	n.t.Helper()
	if !n.has(text) {
		n.t.Fatalf("%q isn't shown: %s", text, n.texts())
	}
}

func (n *nativeRun) event(id int, typ, detail string) {
	n.t.Helper()
	if _, err := n.bridge.Event(id, typ, detail); err != nil {
		n.t.Fatal(err)
	}
	n.settle()
}

// tap taps the tappable view (a button or a link) around text: the
// innermost element that both shows it and is tappable.
func (n *nativeRun) tap(text string) {
	n.t.Helper()
	a := n.bridge.App()
	vs := a.ScreenViews(n.top())
	for _, k := range n.keys() {
		if strings.TrimSpace(vs[k].Text) != text {
			continue
		}
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			if v, ok := vs[p]; ok && v.Tap {
				n.event(v.Node, "click", "")
				return
			}
		}
	}
	n.t.Fatalf("nothing tappable shows %q: %s", text, n.texts())
}

func (n *nativeRun) field(i int) int {
	n.t.Helper()
	var ids []int
	for _, v := range n.views() {
		if v.Kind == "input" {
			ids = append(ids, v.Node)
		}
	}
	if i >= len(ids) {
		n.t.Fatalf("no field %d of %d: %s", i, len(ids), n.texts())
	}
	return ids[i]
}

func (n *nativeRun) fill(i int, value string) {
	n.t.Helper()
	n.event(n.field(i), "input", `{"value":"`+value+`"}`)
}

func (n *nativeRun) enter(i int) {
	n.t.Helper()
	n.event(n.field(i), "keydown", `{"key":"Enter"}`)
}

func (n *nativeRun) check(i int) {
	n.t.Helper()
	var ids []int
	for _, v := range n.views() {
		if v.Kind == "check" {
			ids = append(ids, v.Node)
		}
	}
	if i >= len(ids) {
		n.t.Fatalf("no checkbox %d", i)
	}
	n.event(ids[i], "change", `{"checked":true}`)
	n.event(ids[i], "click", "")
}

func (n *nativeRun) back() {
	n.t.Helper()
	a := n.bridge.App()
	var s []int
	for _, id := range a.Screens() {
		if a.ScreenTab(id) == a.ScreenTab(n.top()) {
			s = append(s, id)
		}
	}
	if _, err := n.bridge.Back(s[len(s)-2]); err != nil {
		n.t.Fatal(err)
	}
	n.settle()
}

func (n *nativeRun) reload() {
	n.t.Helper()
	if _, err := n.bridge.Reload(n.opts); err != nil {
		n.t.Fatal(err)
	}
	n.settle()
}
