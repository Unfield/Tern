package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
)

// TestNative runs Offline Notes as Tern Native runs it on a phone,
// without the phone and without any server: every page renders on the
// device. It starts on the first tab, adds a note (whose ID is a
// crypto.randomUUID()), opens it with its route and parameter, goes
// back, shows the other tab, opens a deep link, and shows the 404 page
// for a path no route matches.
//
// It builds the native bundle with go tool tern native bundle, which
// needs Node; TERN_NATIVE_BUNDLE names a bundle's directory to use
// instead.
func TestNative(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the native bundle")
	}
	nativeWalk(t, start(t, quickJS(t, nativeBundle(t))))
}

// nativeWalk is TestNative's walk, which TestNativeCompiled repeats with
// the compiled bundle.
func nativeWalk(t *testing.T, n *nativeRun) {
	n.shows("No notes yet.")
	n.title("Notes")

	// A note: the form's submit handler adds it and goes to its page.
	home := n.top()
	n.fill("Title", "Milk")
	n.click("Add")
	if n.top() == home {
		t.Fatalf("the note's page wasn't pushed: %s", n.texts())
	}
	url := n.bridge.App().ScreenURL(n.top())
	if !regexp.MustCompile(`^http://localhost/notes/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(url) {
		t.Fatalf("the note's URL: %s", url)
	}
	id := url[strings.LastIndex(url, "/")+1:]
	// The notes' layout hides the tab bar on a note's page.
	if app := n.bridge.App(); !app.ScreenHidesTabs(n.top()) || app.ScreenHidesTabs(home) {
		t.Fatal("the note's page should hide the tab bar, the list not")
	}
	n.shows("Milk")
	n.shows("/notes/id.param")
	n.shows(id)

	// Back: the list has the note, and the field is empty again.
	n.rec(n.bridge.Back(home))
	n.settle()
	n.shows("Milk")
	if strings.Contains(n.texts(), "No notes yet.") {
		t.Fatalf("the list after back: %s", n.texts())
	}

	// A sheet: the bar's New presents /compose over the list, in a
	// stack of its own; Save goes to /, the page under it, which closes
	// it.
	n.barClick("New note")
	sheet := n.top()
	if sheet == home || n.bridge.App().ScreenTab(sheet) < 3 {
		t.Fatalf("the sheet's screen %d is in stack %d", sheet, n.bridge.App().ScreenTab(sheet))
	}
	n.title("New note")
	n.fill("New title", "Bread")
	n.click("Save")
	if n.top() != home {
		t.Fatalf("Save didn't close the sheet: %s", n.texts())
	}
	n.shows("Bread")
	// Swiped down: the host goes back to the list's screen.
	n.barClick("New note")
	if n.top() == home {
		t.Fatal("the sheet didn't open again")
	}
	n.rec(n.bridge.Back(home))
	n.settle()
	if n.top() != home || n.bridge.App().ScreenURL(sheet) != "" {
		t.Fatalf("back didn't close the sheet: %s", n.texts())
	}

	// The vault: biometrics need the platform's glue, which a test has
	// none of, so availability rejects and the page says so.
	n.rec(n.bridge.SelectTab(1))
	n.settle()
	n.shows("Biometrics run only in the app.")
	n.shows("NotSupportedError")

	// The other tab, opened the first time it is shown.
	n.rec(n.bridge.SelectTab(2))
	n.settle()
	n.shows("route /about")
	about := n.top()

	// An effect that throws: the error is reported (an error patch, which
	// the dev host shows on its error screen), what the click changed
	// shows, and the app goes on, as in a browser.
	out, err := n.bridge.Event(n.node("Fail an effect once"), "click", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"op":"error","title":"Error in click handler`) || !strings.Contains(out, "An effect failed once") {
		t.Fatalf("no error patch for the effect: %.300s", out)
	}
	n.settle()
	n.shows("Pressed 1 times")
	n.click("Fail an effect once")
	n.shows("Pressed 2 times")
	// A rejection in a timer that nothing handles is reported as well.
	n.rec(n.bridge.Event(n.node("Reject a promise"), "click", ""))
	if out := n.tickOut(); !strings.Contains(out, "Uncaught (in promise) Error: Nobody handles this rejection") {
		t.Fatalf("no error patch for the rejection: %.300s", out)
	}

	// The onboarding: the root layout shows a component in the page's
	// place, which hides the tab bar, and a button in a component of it
	// ends it. Its module's names (app, console, crypto, setTimeout, …)
	// are its own.
	n.click("Show the onboarding")
	n.shows("the onboarding, step welcome")
	if !n.bridge.App().ScreenHidesTabs(about) {
		t.Fatal("the onboarding should hide the tab bar")
	}
	n.click("Get started")
	n.shows("Step two: the server")
	n.click("Done")
	n.shows("Finished 1 times")
	if n.bridge.App().ScreenHidesTabs(about) {
		t.Fatal("the page after the onboarding should show the tab bar")
	}

	// The JS lab: BigInt, typed arrays, private class members, X25519,
	// ChaCha20 and Poly1305 compute what Node does.
	n.click("The JS lab")
	n.shows("JS lab")
	if strings.Contains(n.texts(), "FAIL") || !strings.Contains(n.texts(), "checks passed") {
		t.Fatalf("the lab: %s", n.texts())
	}
	// Each screen's page is its own: About, under the lab, still has
	// its URL and route.
	if below := n.screenTexts(about); !strings.Contains(below, "/about · route /about") {
		t.Fatalf("About's page under the lab: %s", below)
	}
	n.rec(n.bridge.Back(about))
	n.settle()

	// A deep link to the note: pushed on the tab shown (a tab at / takes
	// no links of its own).
	if err := n.bridge.OpenURL("offlinenotes://notes/" + id); err != nil {
		t.Fatal(err)
	}
	n.tick()
	n.shows(id)

	// A path no route matches: the app's error page, with no server to ask.
	n.rec(n.bridge.Back(about))
	n.settle()
	n.click("A page that doesn't exist")
	n.shows("404")
	n.shows("Not Found")
}

type nativeRun struct {
	t      *testing.T
	bridge *mobile.Bridge
	wake   chan struct{}
}

func (n *nativeRun) rec(_ string, err error) {
	n.t.Helper()
	if err != nil {
		var se *mobile.ScriptError
		if errors.As(err, &se) {
			n.t.Fatalf("%s\n%s", se.Message, se.Stack)
		}
		n.t.Fatal(err)
	}
}

// nativeBundle returns the directory of the app's native bundle, which
// it builds unless TERN_NATIVE_BUNDLE names one.
func nativeBundle(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("TERN_NATIVE_BUNDLE")
	if dir == "" {
		dir = filepath.Join(t.TempDir(), "bundle")
		cmd := exec.Command("go", "tool", "tern", "native", "bundle", "-o", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("tern native bundle: %v\n%s", err, out)
		}
	}
	return dir
}

// quickJS runs the bundle in dir in QuickJS, as tern native dev's dev
// host does; console.error fails the test.
func quickJS(t *testing.T, dir string) mobile.Options {
	t.Helper()
	js, err := os.ReadFile(filepath.Join(dir, "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile(filepath.Join(dir, "app.css"))
	if err != nil {
		t.Fatal(err)
	}
	return mobile.Options{CSS: string(css), Engine: func() (mobile.Engine, error) {
		return dev.NewEngine(string(js), "", func(level, msg string) {
			if level == "error" {
				t.Errorf("console.%s: %s", level, msg)
			}
		})
	}}
}

// start starts the app with no server, in a 393 by 700 point viewport.
func start(t *testing.T, o mobile.Options) *nativeRun {
	t.Helper()
	n := &nativeRun{t: t, bridge: mobile.NewBridge(mobile.Options{}), wake: make(chan struct{}, 1)}
	if err := n.bridge.SetServer("", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	n.bridge.SetAppName("Offline Notes")
	n.bridge.SetWake(func() {
		select {
		case n.wake <- struct{}{}:
		default:
		}
	})
	n.bridge.SetBundle(o)
	n.rec(n.bridge.Start(393, 700, ""))
	n.settle()
	return n
}

// settle delivers timers until none come for a while.
func (n *nativeRun) settle() {
	n.t.Helper()
	for {
		select {
		case <-n.wake:
			n.rec(n.bridge.Tick())
		case <-time.After(300 * time.Millisecond):
			return
		}
	}
}

// tickOut waits for the host's next tick and returns its patches.
func (n *nativeRun) tickOut() string {
	n.t.Helper()
	select {
	case <-n.wake:
	case <-time.After(2 * time.Second):
		n.t.Fatal("no tick")
	}
	out, err := n.bridge.Tick()
	n.rec(out, err)
	n.settle()
	return out
}

// tick runs the host's next tick, then settles.
func (n *nativeRun) tick() {
	n.t.Helper()
	n.rec(n.bridge.Tick())
	n.settle()
}

func (n *nativeRun) top() int {
	n.t.Helper()
	s := n.bridge.App().TopScreen()
	if s == 0 {
		n.t.Fatal("no screens")
	}
	return s
}

func (n *nativeRun) views() []mobile.View {
	var out []mobile.View
	for _, v := range n.bridge.App().ScreenViews(n.top()) {
		out = append(out, v)
	}
	return out
}

func (n *nativeRun) texts() string { return n.screenTexts(n.top()) }

// screenTexts is the text of screen id's views, which needn't be on top.
func (n *nativeRun) screenTexts(id int) string {
	var s []string
	for _, v := range n.bridge.App().ScreenViews(id) {
		if v.Text != "" {
			s = append(s, v.Text)
		}
	}
	return strings.Join(s, " | ")
}

func (n *nativeRun) shows(text string) {
	n.t.Helper()
	if !strings.Contains(n.texts(), text) {
		n.t.Fatalf("%q isn't shown: %s", text, n.texts())
	}
}

func (n *nativeRun) title(want string) {
	n.t.Helper()
	if got := n.bridge.App().ScreenTitle(n.top()); got != want {
		n.t.Fatalf("title %q, want %q", got, want)
	}
}

// node returns the node of the top screen's view whose text or label is
// s: a control's or a link's rather than that of the text in it.
func (n *nativeRun) node(s string) int {
	n.t.Helper()
	found := 0
	for _, v := range n.views() {
		if v.Text == s || v.Label == s {
			if v.Kind != "text" {
				return v.Node
			}
			found = v.Node
		}
	}
	if found != 0 {
		return found
	}
	n.t.Fatalf("no %q: %s", s, n.texts())
	return 0
}

func (n *nativeRun) click(s string) {
	n.t.Helper()
	id := n.node(s)
	// The host sends a tap only for a view that says it takes one.
	tappable := false
	for _, v := range n.views() {
		if v.Node == id && (v.Tap || v.Kind == "button") {
			tappable = true
		}
	}
	if !tappable {
		n.t.Fatalf("%q's view (node %d) takes no taps", s, id)
	}
	n.rec(n.bridge.Event(id, "click", ""))
	n.settle()
}

// barClick taps the top screen's navigation bar item labeled s.
func (n *nativeRun) barClick(s string) {
	n.t.Helper()
	for _, it := range n.bridge.App().ScreenBar(n.top()) {
		if it.Text == s {
			n.rec(n.bridge.Event(it.Node, "click", ""))
			n.settle()
			return
		}
	}
	n.t.Fatalf("no bar item %q", s)
}

func (n *nativeRun) fill(label, value string) {
	n.t.Helper()
	n.rec(n.bridge.Event(n.node(label), "input", `{"value":"`+value+`"}`))
	n.settle()
}
