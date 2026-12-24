package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
)

// TestNative runs the gallery as Tern Native runs it on a phone, without
// the phone: its pages in the native router, in QuickJS (as tern native
// dev's dev host does), against the app's server. It checks what Tern UI
// needs from Tern Native: the theme's custom properties, state
// pseudo-classes (a checked radio), round shapes and spinners, the top
// layer (a dialog as a sheet, a confirmation as an alert, a menu and a
// popover next to their buttons, a toast), and a form with a Go action.
//
// It builds the native bundle with go tool tern native bundle, which
// needs Node; TERN_NATIVE_BUNDLE names a bundle's directory to use
// instead.
func TestNative(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the native bundle")
	}
	nativeFlow(t, startNative(t, quickJS(t, nativeBundle(t))))
}

// nativeFlow is TestNative's walk through the gallery, which
// TestEnginesMatch repeats with the compiled bundle.
func nativeFlow(t *testing.T, n *nativeRun) {

	// Components: the theme resolves (the page's color is --tern-bg),
	// a spinner spins, an avatar is round.
	n.shows("Buttons")
	all := n.allViews()
	var spins, round int
	for _, v := range all {
		if v.Spin > 0 {
			spins++
		}
		if v.Radius > 0 && v.Radius*2 >= v.W-0.01 && v.W == v.H && v.W > 20 {
			round++
		}
	}
	if spins == 0 || round == 0 {
		t.Fatalf("%d spinning views, %d round ones", spins, round)
	}
	// ARIA flows into the views, for accessibility.
	status := 0
	for _, v := range all {
		if v.Role == "status" {
			status++
		}
	}
	if status == 0 {
		t.Fatal("no view with role status")
	}

	// Each radio group's value is checked: Plan's bound one and Build
	// machine's (in columns).
	checked := 0
	for _, v := range all {
		if v.Kind == "check" && v.Type == "radio" && v.Checked {
			checked++
		}
	}
	if checked != 2 {
		t.Fatalf("%d radio buttons checked, want 2", checked)
	}

	// Inputs.
	n.selectTab(1)
	n.title("Inputs")
	// The combobox's list opens as you type, as wide as its field, and
	// picking an option closes it.
	field := n.control("input", 0)
	n.fill("input", 0, "py")
	list := n.layer("popover")
	var fw float64
	for _, v := range n.views() {
		if v.Node == field {
			fw = v.W
		}
	}
	if list.W < fw-1 || fw == 0 {
		t.Fatalf("list %v wide, its field %v", list.W, fw)
	}
	n.shows("Python")
	n.tap("Python")
	n.noLayer("popover")
	n.shows("Language: py")
	// The calendar's weekday names are only the names.
	n.shows("Mon")
	if strings.Contains(n.texts(), "Mon,") {
		t.Fatal("weekday names with dates")
	}

	// Overlays: a dialog is a sheet; closing it removes it.
	n.selectTab(2)
	n.title("Overlays")
	n.tap("Open filters")
	l := n.layer("sheet")
	filters := l
	if l.W != 393 || l.H < 100 || l.BG == nil {
		t.Fatalf("sheet %+v", l)
	}
	n.shows("Narrow down what the list shows.")
	n.tap("Apply")
	n.noLayers()

	// Swiping the sheet down closes it as Escape does.
	n.tap("Open drawer")
	n.event(n.layer("sheet").N, "dismiss", "")
	n.noLayers()

	// A tap on a hover card's link opens the card as a sheet, rather than
	// following the link.
	n.tap("@ternkit")
	n.layer("sheet")
	n.shows("Svelte on the client, Go on the server.")
	n.event(n.layer("sheet").N, "dismiss", "")
	n.noLayers()
	n.title("Overlays")

	// A confirmation without fields is the system's alert.
	n.tap("Remove member")
	l = n.layer("alert")
	for _, want := range []string{`"title":"Remove Ada from the team?"`, `"message":"She loses access to every project right away."`, `"s":"Cancel"`, `"role":"cancel"`, `"s":"Remove"`, `"role":"destructive"`} {
		if !strings.Contains(l.Arg, want) {
			t.Fatalf("alert %s lacks %s", l.Arg, want)
		}
	}
	var remove int
	_, _ = fmt.Sscanf(l.Arg[strings.Index(l.Arg, `"s":"Remove"`):], `"s":"Remove","n":%d`, &remove)
	n.event(remove, "click", "")
	time.Sleep(400 * time.Millisecond) // the confirmation waits 300 ms
	n.settle()
	n.noLayer("alert")
	// Its toast stays on screen, where the toaster's position: fixed puts it.
	n.layer("fixed")

	// With a field it stays a sheet.
	n.tap("Delete project")
	if d := n.layer("sheet"); d.BG == nil || *d.BG != *filters.BG {
		t.Fatalf("sheet colors %v and %v", filters.BG, d.BG)
	}
	n.event(n.layer("sheet").N, "dismiss", "")

	// A menu opens next to its button; a tap outside closes it.
	n.tap("View options")
	m := n.layer("popover")
	if m.Type != "dismiss" || m.DY <= 0 || m.W < 150 {
		t.Fatalf("menu %+v", m)
	}
	n.shows("Word wrap")
	// Its box-shadow flows to the host.
	shadow := false
	for _, v := range n.views() {
		if v.Node == m.N && v.Shadow != "" {
			shadow = true
		}
	}
	if !shadow {
		t.Error("the menu has no shadow")
	}
	n.event(m.N, "dismiss", "")
	if n.has("Word wrap") {
		t.Fatal("the menu stayed open")
	}

	// Form: the sign-up action runs in Go and answers with field errors.
	n.selectTab(3)
	n.tap("Create account")
	n.shows("Name is required.")
	n.fill("input", 0, "Ada")
	n.fill("input", 1, "taken@example.com")
	n.fill("input", 2, "a long enough password")
	n.fill("input", 3, "a long enough password")
	n.event(n.control("select", 0), "change", `{"value":"dev"}`)
	n.event(n.control("check", 0), "change", `{"checked":true}`)
	n.tap("Create account")
	n.shows("That email already has an account.")
	n.fill("input", 1, "ada@example.com")
	n.tap("Create account")
	n.shows("Welcome, Ada.")

	// Apps: the chat starts at its newest message, and a message sent
	// shows and is scrolled to.
	n.selectTab(4)
	pages := n.top()
	n.tap("Apps")
	n.chat("Ship it?")
	n.fill("textarea", 0, "Scrolled to the end")
	n.event(n.labelled("Send"), "click", "")
	n.shows("Scrolled to the end")
	n.chat("Scrolled to the end")
	n.rec(n.bridge.Back(pages))
	n.settle()

	// Time: the event calendar's week opens at its scrollToHour, not at
	// its first hour.
	n.tap("Time")
	if y := n.offset(func(v mobile.View) bool { return v.Kind == "scroll" && v.ScrollY && v.CH > v.H && v.H > 500 }); y <= 0 {
		t.Fatalf("the calendar is at %v", y)
	}
	n.rec(n.bridge.Back(pages))
	n.settle()

	// Chat: the long thread, a VirtualList of measured rows, opens at its
	// newest message and keeps to it as one is sent.
	n.tap("Chat")
	// The thread's end is below the fold of the page: scroll the page to it.
	n.rec(n.bridge.Scroll(0, 0, 420), nil)
	n.settle()
	n.chat("Sounds good. Who is on call")
	n.fill("textarea", 0, "Sent from the native thread")
	n.event(n.labelled("Send"), "click", "")
	n.rec(n.bridge.Scroll(0, 0, 420), nil)
	n.settle()
	n.chat("Sent from the native thread")
	n.rec(n.bridge.Back(pages))
	n.settle()

	// Layout: the carousel's Next slide scrolls its track sideways.
	n.selectTab(4)
	n.tap("Layout")
	n.settle()
	next := 0
	for _, v := range n.allViews() {
		if v.Label == "Next slide" {
			next = v.Node
		}
	}
	if next == 0 {
		t.Fatal("no Next slide button")
	}
	n.event(next, "click", "")
	n.settle()
	if x := n.offsetX(func(v mobile.View) bool { return v.Kind == "scroll" && v.Label == "Slides" }); x <= 0 {
		t.Fatalf("the carousel is at %v", x)
	}
	n.rec(n.bridge.Back(pages))
	n.settle()

	// Right to left: a dir="rtl" section runs from the right, its
	// indeterminate progress bar moves (a CSS animation), and the app
	// turned right to left tells the host.
	n.selectTab(4)
	n.tapScrolling("Right to left")
	n.settle()
	save, cancel := n.labelled("שמירה"), n.labelled("ביטול")
	vs := n.allViews()
	var sx, cx float64
	anims := 0
	for _, v := range vs {
		switch v.Node {
		case save:
			sx = v.X
		case cancel:
			cx = v.X
		}
		if strings.HasPrefix(v.Anim, "@ inf") {
			anims++
		}
	}
	if save == 0 || cancel == 0 || sx <= cx {
		t.Fatalf("right to left: save at %v, cancel at %v", sx, cx)
	}
	if anims == 0 {
		t.Fatal("no view runs the progress bar's animation")
	}
	n.tap("Make the app right to left")
	if d := n.lastDir(); d != "rtl" {
		t.Fatalf("dir patch %q", d)
	}
	n.tap("Make the app left to right")
	if d := n.lastDir(); d != "ltr" {
		t.Fatalf("dir patch %q", d)
	}
	n.rec(n.bridge.Back(pages))
	n.settle()

	// More: every other page of the gallery opens on its own screen,
	// without an error, and back goes back.
	n.selectTab(4)
	n.title("More")
	more := n.top()
	for _, link := range []string{"Layout", "Data", "Developer tools", "Flows", "Dashboards", "Inspect", "Time", "Apps", "People picker", "Profile cards", "Sizes", "Right to left", "Pages", "Account", "Sign in", "Sign up", "Consent", "Editor"} {
		// The last links are below the fold.
		n.tapScrolling(link)
		top := n.top()
		if top == more {
			t.Fatalf("%s didn't open a screen", link)
		}
		if vs := n.views(); len(vs) < 5 {
			t.Errorf("%s: %d views", link, len(vs))
		}
		t.Logf("%s: %q, %d views", link, n.bridge.App().ScreenTitle(top), len(n.allViews()))
		n.rec(n.bridge.Back(more))
		n.settle()
		if n.top() != more {
			t.Fatalf("back from %s", link)
		}
	}

	// QR codes, opened by a link as an invite would open the app: its
	// query reaches the page (page.url.searchParams), and each code is
	// drawn as native shapes in a view that screen readers name.
	invite := "https://chat.keel.run/?server=native.example.org"
	if err := n.bridge.OpenURL("https://ui.example.com/qr?invite=" + url.QueryEscape(invite) + "&x=1#top"); err != nil {
		t.Fatal(err)
	}
	n.settle()
	n.title("QR codes")
	got := ""
	for _, v := range n.views() {
		if v.Kind == "input" {
			got = v.Text
			break
		}
	}
	if got != invite {
		t.Errorf("the link's query didn't reach the page: the field has %q", got)
	}
	var codes, named int
	for _, v := range n.allViews() {
		if v.Kind == "shape" && strings.Count(v.Text, "M") > 50 {
			codes++
		}
		if v.Role == "image" && v.Label == "QR code for joining Acme" {
			named++
		}
	}
	if codes < 2 || named != 1 {
		t.Errorf("QR codes: %d code shapes, %d named views", codes, named)
	}
	n.rec(n.bridge.Back(more))
	n.settle()
	if n.top() != more {
		t.Error("back from the linked QR page")
	}

	historyFlow(t, n, more)
	groupsFlow(t, n, more)
	swapFlow(t, n, more)
	accountFlow(t, n, more)
	photosFlow(t, n, more)
	bigPhotoFlow(t, n, more)
	submenuFlow(t, n, more)
	reorderFlow(t, n, more)
}

// submenuFlow: a room's context menu in the sortable list has a Move
// submenu (ContextMenu's MenuItem.items, a role="menu" in NativeMenu's
// markup) with its symbol, and its four items in it; choosing one moves
// the room.
func submenuFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Sortable list")
	sc := n.top()
	n.shows("Rooms with a menu")
	// The menu of a room below the top one: its To top is enabled.
	var items []mobile.Action
	for _, v := range a.ScreenViews(sc) {
		if strings.Contains(v.Menu, "\tMove\t") && strings.Contains(v.Menu, "Mark as read") {
			_, its := v.MenuItems()
			for _, it := range its {
				if it.Label == "To top" && !it.Disabled {
					items = its
				}
			}
			if items != nil {
				break
			}
		}
	}
	var move mobile.Action
	var in []string
	for _, it := range items {
		if it.Label == "Move" {
			move = it
		}
	}
	for _, it := range items {
		if move.Submenu > 0 && it.In == move.Submenu {
			in = append(in, it.Label)
		}
	}
	if move.Submenu == 0 || move.Icon != "arrow.up.arrow.down" || move.Node != 0 || strings.Join(in, ", ") != "To top, Up, Down, To bottom" {
		t.Fatalf("Move: %+v with %q of %+v", move, in, items)
	}
	for _, it := range items {
		if it.Label == "Leave room" && (it.In != 0 || !it.Destructive) {
			t.Errorf("Leave room: %+v", it)
		}
	}
	// Choosing To top, as the platform's menu does: a click on its button.
	for _, it := range items {
		if it.Label == "To top" {
			n.event(it.Node, "click", "")
		}
	}
	n.settle()
	if !regexp.MustCompile(`Last move: .+ from \d+ to 1\b`).MatchString(n.texts()) {
		t.Errorf("To top moved nothing: %s", n.texts())
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// reorderFlow: Reorder in the sortable page's bar menu puts its lists in
// the platform's reorder mode (SortableList's editing): each room is a
// row with a grip and the screen reader's moves, read as one element,
// without its context menu. The host's reorder events move rooms, by a
// drag (the row whose place it takes) and by a screen reader's action;
// taps in the rows do nothing. Done ends it, and the menus are back.
func reorderFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Sortable list")
	sc := n.top()
	n.shows("Rooms with a menu")
	bar := func(text string) int {
		var find func(its []mobile.BarItem) int
		find = func(its []mobile.BarItem) int {
			for _, it := range its {
				if it.Text == text && it.Node != 0 {
					return it.Node
				}
				if k := find(it.Items); k != 0 {
					return k
				}
			}
			return 0
		}
		k := find(a.ScreenBar(sc))
		if k == 0 {
			t.Fatalf("no %s in the bar: %+v", text, a.ScreenBar(sc))
		}
		return k
	}
	// The rooms' rows: the views whose label is a room's name.
	rows := func() map[string]mobile.View {
		out := map[string]mobile.View{}
		for _, v := range a.ScreenViews(sc) {
			for _, name := range []string{"Ada Lovelace", "Grace Hopper", "Platform team", "Alan Turing"} {
				if v.Reorder && strings.HasPrefix(v.Label, name) {
					out[name] = v
				}
			}
		}
		return out
	}
	if len(rows()) != 0 {
		t.Fatal("rows in reorder mode before Reorder")
	}
	n.event(bar("Reorder"), "click", "")
	bar("Done")
	r := rows()
	if len(r) != 4 {
		t.Fatalf("rooms in reorder mode: %+v", r)
	}
	if r["Ada Lovelace"].RowMoves != "down\tMove down\nbottom\tMove to bottom" || len(r["Grace Hopper"].ReorderMoves()) != 4 {
		t.Errorf("moves %q, %q", r["Ada Lovelace"].RowMoves, r["Grace Hopper"].RowMoves)
	}
	for _, v := range a.ScreenViews(sc) {
		if strings.Contains(v.Menu, "Mark as read") {
			t.Fatalf("a room still has its menu in reorder mode: %+v", v)
		}
	}
	// A tap in a row does nothing: a room's avatar or name.
	if p, err := n.bridge.Event(r["Alan Turing"].Node, "click", ""); err != nil || p != "" && p != "[]" && p != "null" {
		t.Errorf("a tap on a row in reorder mode: %q %v", p, err)
	}
	// A drag: Ada Lovelace onto Platform team's place.
	n.event(r["Ada Lovelace"].Node, "reorder", fmt.Sprintf(`{"to":%d}`, r["Platform team"].Node))
	if !strings.Contains(n.texts(), "Last move: Ada Lovelace (1) from 1 to 3") {
		t.Fatalf("the drag moved nothing: %s", n.texts())
	}
	// Ada is in the middle now: all four moves.
	if got := rows()["Ada Lovelace"].ReorderMoves(); len(got) != 4 {
		t.Errorf("Ada's moves at 3: %+v", got)
	}
	// The screen reader's Move to top.
	n.event(rows()["Alan Turing"].Node, "reorder", `{"move":"top"}`)
	if !strings.Contains(n.texts(), "Last move: Alan Turing (4) from 4 to 1") {
		t.Fatalf("Move to top moved nothing: %s", n.texts())
	}
	n.event(bar("Done"), "click", "")
	bar("Reorder")
	if len(rows()) != 0 {
		t.Error("rows in reorder mode after Done")
	}
	menus := 0
	for _, v := range a.ScreenViews(sc) {
		if strings.Contains(v.Menu, "Mark as read") {
			menus++
		}
	}
	if menus == 0 {
		t.Error("no room has its menu back after Done")
	}
	// Out of reorder mode a move from the host does nothing.
	before := n.texts()
	n.event(roomRow(a, sc, "Grace Hopper"), "reorder", `{"move":"top"}`)
	if n.texts() != before {
		t.Errorf("a move outside reorder mode: %s", n.texts())
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// roomRow returns the node of the sortable list's row of a room by its
// name, whatever its mode: the <li> around the room's name.
func roomRow(a *mobile.App, sc int, name string) int {
	vs := a.ScreenViews(sc)
	for k, v := range vs {
		if v.Text != name {
			continue
		}
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			if pv := vs[p]; pv.Role == "listitem" {
				return pv.Node
			}
		}
	}
	return 0
}

// bigPhotoFlow: a 2 MB landscape JPEG, from its URL and from a Blob's
// object URL (a data: URL in Tern Native), in an app's flex figure. The
// photo from the object URL is a media message too, though its image
// came after the bubble (ChatThread looks again once the snippet has
// drawn it). Each photo's time is a pill drawn over it: a later sibling
// of the view that holds the image, with its scrim and a light hairline
// that keeps its edge over a dark photo. fetch reads the object URL back.
func bigPhotoFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Chat with a big photo")
	for i := 0; i < 20 && !n.has("Photo loaded"); i++ {
		n.settle()
	}
	n.shows("Photo loaded: ")
	sc := n.top()
	vs := a.ScreenViews(sc)
	holds := func(k, kind string) bool {
		var walk func(string) bool
		walk = func(k string) bool {
			if vs[k].Kind == kind {
				return true
			}
			for _, c := range a.Children(k) {
				if walk(c) {
					return true
				}
			}
			return false
		}
		return walk(k)
	}
	pills := 0
	for k, v := range vs {
		if v.Kind != "box" || v.Fill[3] < 0.5 || v.Fill[3] > 0.6 || v.Fill[0] != 0 || v.Radius < v.H/2 {
			continue
		}
		pills++
		if v.BorderW <= 0 || v.BorderC[0] < 0.99 || v.BorderC[3] < 0.2 {
			t.Errorf("a time's pill without its hairline: %+v", v)
		}
		kids := a.Children(a.Parent(k))
		img, at := -1, -1
		for i, c := range kids {
			if c == k {
				at = i
			} else if img < 0 && holds(c, "image") {
				img = i
			}
		}
		if img < 0 || at < img {
			t.Errorf("a time's pill isn't over its photo: at %d, the photo at %d of %q", at, img, kids)
		}
	}
	// The light PNG and the tall one have pills too.
	if pills != 4 {
		t.Errorf("%d pills over photos, want 4", pills)
	}
	n.tap("Fetch the object URL")
	// The status wraps: its lines are runs of their own.
	fetched := func() bool { return strings.Contains(strings.ReplaceAll(n.texts(), " | ", " "), "bytes, a JPEG") }
	for i := 0; i < 10 && !fetched(); i++ {
		n.settle()
	}
	if !fetched() {
		t.Errorf("fetch didn't read the object URL back: %s", n.texts())
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// photosFlow: a chat's bubbles carry the platform's context menu
// (NativeMenu): the quick reactions as a palette, mine selected, then
// Reply, Copy and Edit with their symbols; a photo's menu has Save and
// Share, and neither Copy nor Edit.
func photosFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Chat with photos")
	sc := n.top()
	n.shows("Great shots")
	menus := map[string][]mobile.Action{}
	for k, v := range a.ScreenViews(sc) {
		if v.Menu == "" {
			continue
		}
		_, items := v.MenuItems()
		var text []string
		for c := range a.ScreenViews(sc) {
			for p := a.Parent(c); p != ""; p = a.Parent(p) {
				if p == k {
					text = append(text, a.ScreenViews(sc)[c].Text)
				}
			}
		}
		menus[strings.Join(text, " ")] = items
	}
	find := func(part string) []mobile.Action {
		for k, items := range menus {
			if strings.Contains(k, part) {
				return items
			}
		}
		t.Fatalf("no menu on a bubble with %q: %d menus", part, len(menus))
		return nil
	}
	labels := func(items []mobile.Action) string {
		var l []string
		for _, it := range items {
			l = append(l, it.Label+"/"+it.Icon)
		}
		return strings.Join(l, " ")
	}
	mine := find("Yes, ten works")
	if l := labels(mine); !strings.Contains(l, "Reply/arrowshape.turn.up.left") || !strings.Contains(l, "Copy text/doc.on.doc") ||
		!strings.Contains(l, "Edit/pencil") || !strings.Contains(l, "Delete/trash") {
		t.Errorf("my message's menu: %s", l)
	}
	if len(mine) == 0 || !mine[0].Palette || mine[0].Icon != "👍" {
		t.Errorf("the menu doesn't start with the reactions' palette: %+v", mine)
	}
	// The first message has my 👍: only it is selected.
	first := find("Here are the photos")
	sel := 0
	for _, it := range first {
		if it.Selected {
			sel++
			if it.Icon != "👍" {
				t.Errorf("%s is selected", it.Icon)
			}
		}
	}
	if sel != 1 {
		t.Errorf("%d reactions selected: %s", sel, labels(first))
	}
	// The photos' bubbles hold no text but their time.
	photos := 0
	for k, items := range menus {
		l := labels(items)
		if !strings.Contains(l, "Save/") {
			continue
		}
		photos++
		if !strings.Contains(l, "Share/square.and.arrow.up") || strings.Contains(l, "Copy") || strings.Contains(l, "Edit") {
			t.Errorf("a photo's menu (%q): %s", k, l)
		}
	}
	if photos != 4 {
		keys := []string{}
		for k, items := range menus {
			keys = append(keys, k+": "+labels(items))
		}
		t.Errorf("%d photos with Save in their menus: %q", photos, keys)
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// swapFlow: a screen whose content changes in place while its composer
// has the keyboard. The keyboard closes with the composer, and the
// signed-out content, as tall as the viewport, ends at its bottom again.
func swapFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Chat that signs out")
	sc := n.top()
	n.shows("Signing out for today.")
	bar := func(text string) int {
		for _, it := range a.ScreenBar(sc) {
			if it.Text == text {
				return it.Node
			}
		}
		t.Fatalf("no %s in the bar: %+v", text, a.ScreenBar(sc))
		return 0
	}
	// The composer has focus (the host's focus event): Hide keyboard's
	// document.activeElement.blur() tells the host to close the keyboard.
	field := n.labelled("Message")
	n.event(field, "focus", "")
	n.rec(n.bridge.Keyboard(300), nil)
	n.settle()
	from := len(n.log)
	n.event(bar("Hide keyboard"), "click", "")
	n.shows("The composer let go of the keyboard.")
	blurred := false
	for _, batch := range n.log[from:] {
		var ps []mobile.Patch
		_ = json.Unmarshal([]byte(batch), &ps)
		for _, p := range ps {
			if p.Op == "blur" && p.Key == fmt.Sprintf("e%d", field) {
				blurred = true
			}
		}
	}
	if !blurred {
		t.Errorf("blur() sent no blur patch for the composer: %v", n.log[from:])
	}
	// The host's blur, once the field let the keyboard go.
	n.event(field, "blur", "")
	n.rec(n.bridge.Keyboard(0), nil)
	n.settle()
	n.event(field, "focus", "")
	n.rec(n.bridge.Keyboard(300), nil)
	n.settle()
	n.event(bar("Sign out"), "click", "")
	n.shows("Signed out")
	if a.ScreenNavbar(sc) != "hidden" {
		t.Errorf("signed out, the navigation bar is %q", a.ScreenNavbar(sc))
	}
	n.rec(n.bridge.Keyboard(0), nil)
	n.settle()
	// The button's bottom in the page: its frame and its parents'.
	vs := a.ScreenViews(sc)
	bottom := -1.0
	for k, v := range vs {
		if strings.TrimSpace(v.Text) != "Sign in again" {
			continue
		}
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			if vs[p].Tap {
				k, v = p, vs[p]
				break
			}
		}
		y := v.Y + v.H
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			y += vs[p].Y
		}
		bottom = y
	}
	if bottom < 660 || bottom > 700 {
		t.Errorf("signed out, Sign in again ends at %v, not at the bottom of 700", bottom)
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// accountFlow: an account page laid out as a 100dvh grid whose lower row
// scrolls: the page fits the viewport and the scroll container ends at
// its bottom (where the host runs it on to the screen's edge). Its text
// fields' values sit at the rows' end, and the long email keeps its row
// as tall as the name's.
func accountFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Account page")
	sc := n.top()
	n.shows("Delete account")
	vs := a.ScreenViews(sc)
	abs := func(k string) (y float64) {
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			y += vs[p].Y
		}
		return y + vs[k].Y
	}
	var scroll string
	for k, v := range vs {
		if v.ScrollY && v.Kind == "scroll" {
			scroll = k
		}
	}
	if scroll == "" {
		t.Fatalf("no scroll container on the account page: %s", n.texts())
	}
	if end := abs(scroll) + vs[scroll].H; math.Abs(end-700) > 1 {
		t.Errorf("the account page's scroll container ends at %v, not at the viewport's bottom (700)", end)
	}
	var rows []float64
	for k, v := range vs {
		if v.Kind == "input" {
			if v.Align != "right" {
				t.Errorf("field %q is aligned %q, want right", v.Text, v.Align)
			}
			rows = append(rows, vs[a.Parent(k)].H)
		}
	}
	if len(rows) != 2 || math.Abs(rows[0]-rows[1]) > 1 || rows[0] > 60 {
		t.Errorf("the account fields' rows are %v tall", rows)
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// groupsFlow: a bottom dialog with a MultiCombobox, whose list opens in
// the dialog's sheet as wide as the field; its close button closes the
// dialog with the list open.
func groupsFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("Groups")
	groups := n.top()
	n.tap("New group")
	sheet := n.layer("sheet")
	field := 0
	for _, v := range n.allViews() {
		if v.Kind == "input" && v.Hint == "Add people" {
			field = v.Node
		}
	}
	if field == 0 {
		t.Fatalf("no people field: %s", n.texts())
	}
	n.event(field, "focus", "")
	n.event(field, "input", `{"value":"gr"}`)
	list := n.layer("popover")
	if list.P != sheet.Key {
		t.Errorf("the list is in %q, the dialog's sheet is %q", list.P, sheet.Key)
	}
	// As wide as the field's box, and taps outside it go on (Type
	// outside), as in a browser.
	box := a.ScreenViews(groups)[a.Parent(fmt.Sprintf("e%d", field))]
	if math.Abs(list.W-box.W) > 0.5 || list.Type != "outside" {
		t.Errorf("list %v wide (type %q), its field %v", list.W, list.Type, box.W)
	}
	n.tap("Grace Hopper")
	list = n.layer("popover")
	// A press in the field keeps it open; one elsewhere closes it.
	n.event(list.N, "outside", fmt.Sprintf(`{"at":%d}`, field))
	n.layer("popover")
	n.event(list.N, "outside", "{}")
	n.noLayer("popover")
	n.event(field, "input", `{"value":"a"}`)
	n.layer("popover")
	// The close button, with the list open, closes the dialog and the
	// list: the tap reaches it.
	n.event(n.labelled("Close"), "click", "")
	n.noLayer("sheet")
	n.noLayer("popover")
	// Create in the footer is the form's submit button (form="new-group")
	// though it sits outside the form: it submits the form, with the
	// group's name from the body.
	n.tap("New group")
	n.layer("sheet")
	name := 0
	for _, v := range n.allViews() {
		if v.Kind == "input" && v.Label == "Group name" {
			name = v.Node
		}
	}
	if name == 0 {
		t.Fatalf("no name field: %s", n.texts())
	}
	n.event(name, "input", `{"value":"Rust"}`)
	n.tap("Create")
	n.noLayer("sheet")
	if !strings.Contains(n.texts(), "Made Rust with 1 person") {
		t.Errorf("the footer's submit button didn't submit the form: %s", n.texts())
	}
	n.rec(n.bridge.Back(more))
	n.settle()
}

// historyFlow checks the history global natively: pushState adds entries
// to the screen that back() returns through without loading, back() pops
// the screen and closes a sheet from its first screen; a sheet keeps its
// bar while its search field is edited; and an alert's async onconfirm
// runs after the alert closed, so that it can navigate.
func historyFlow(t *testing.T, n *nativeRun, more int) {
	a := n.bridge.App()
	n.tapScrolling("History")
	hist := n.top()
	n.shows("Entry: none")
	n.tap("Push an entry")
	n.shows("Entry: 1")
	if u := a.ScreenURL(hist); !strings.HasSuffix(u, "/history?entry=1") {
		t.Errorf("after pushState the screen's URL is %q", u)
	}
	n.tap("Push an entry")
	n.shows("Entry: 2")
	n.shows("history.length is 4") // More, then History and its two entries
	n.tap("Go back")
	n.shows("Entry: 1")
	if n.top() != hist {
		t.Fatal("back() through a pushed entry popped the screen")
	}
	n.tap("Go back")
	n.shows("Entry: none")
	n.tap("Go back")
	if n.top() != more {
		t.Fatalf("back() from the history page: top %d, want %d", n.top(), more)
	}

	// A sheet: its search field keeps the bar, and Cancel, which calls
	// history.back(), closes it.
	n.tapScrolling("History")
	hist = n.top()
	n.tap("Add people in a sheet")
	sheet := n.top()
	if sheet == hist || a.ScreenTab(sheet) == a.ScreenTab(hist) {
		t.Fatalf("the sheet's screen %d is in stack %d, the page's %d", sheet, a.ScreenTab(sheet), a.ScreenTab(hist))
	}
	n.shows("Grace Hopper")
	keeps := false
	for _, batch := range n.log {
		var ps []mobile.Patch
		_ = json.Unmarshal([]byte(batch), &ps)
		for _, p := range ps {
			if p.Op == "search" && p.S == sheet && p.N != 0 {
				keeps = p.Key == "bar"
			}
		}
	}
	if !keeps {
		t.Error("the sheet's search field moves its bar away")
	}
	bar := func(label string) int {
		t.Helper()
		for _, it := range a.ScreenBar(n.top()) {
			if it.Text == label {
				return it.Node
			}
		}
		t.Fatalf("no bar item %q: %+v", label, a.ScreenBar(n.top()))
		return 0
	}
	n.event(bar("Add"), "click", "")
	n.shows("Added nobody")
	n.event(bar("Cancel"), "click", "")
	if n.top() != hist {
		t.Fatalf("Cancel (history.back()) in the sheet: top %d, want %d", n.top(), hist)
	}

	// An alert whose onconfirm opens a sheet at once: the alert is gone
	// with the tap, and the sheet opens.
	tapAlert := func(label string) {
		t.Helper()
		var al struct {
			Actions []struct {
				S string `json:"s"`
				N int    `json:"n"`
			} `json:"actions"`
		}
		if err := json.Unmarshal([]byte(n.layer("alert").Arg), &al); err != nil {
			t.Fatal(err)
		}
		for _, act := range al.Actions {
			if act.S == label {
				// The host closed the alert with the tap; it must not
				// come back while onconfirm runs.
				from := len(n.log)
				n.rec(n.bridge.Event(act.N, "click", ""))
				n.settle()
				for _, batch := range n.log[from:] {
					var ps []mobile.Patch
					_ = json.Unmarshal([]byte(batch), &ps)
					for _, p := range ps {
						if p.Op == "layer" && p.Title == "alert" {
							t.Fatalf("the alert showed again after a tap on %s: %+v", label, p)
						}
					}
				}
				return
			}
		}
		t.Fatalf("no %s in the alert: %+v", label, al)
	}
	n.tap("Add people after asking")
	tapAlert("Add people")
	if top := n.top(); top == hist || a.ScreenTab(top) == a.ScreenTab(hist) {
		t.Fatalf("onconfirm's goto didn't present the sheet: top %d", top)
	}
	n.shows("Grace Hopper")
	n.event(bar("Cancel"), "click", "")
	if n.top() != hist {
		t.Fatalf("back from the alert's sheet: top %d", n.top())
	}
	n.noLayer("alert")

	// An alert whose onconfirm waits, then goes back.
	n.tap("Leave this page")
	tapAlert("Leave")
	// onconfirm waits 400 ms, as long as settle waits for quiet.
	for i := 0; i < 10 && n.top() != more; i++ {
		time.Sleep(200 * time.Millisecond)
		n.settle()
	}
	if n.top() != more {
		t.Fatalf("onconfirm's history.back(): top %d, want %d", n.top(), more)
	}
}

// control returns the node of the top screen's i-th view of a kind.
func (n *nativeRun) control(kind string, i int) int {
	n.t.Helper()
	var ids []int
	for _, v := range n.views() {
		if v.Kind == kind {
			ids = append(ids, v.Node)
		}
	}
	if i >= len(ids) {
		n.t.Fatalf("no %s %d of %d: %s", kind, i, len(ids), n.texts())
	}
	return ids[i]
}

func (n *nativeRun) fill(kind string, i int, value string) {
	n.t.Helper()
	n.event(n.control(kind, i), "input", `{"value":"`+value+`"}`)
}

type nativeRun struct {
	t      *testing.T
	base   string
	bridge *mobile.Bridge
	wake   chan struct{}
	// log is every batch of patches the app made, for TestEnginesMatch.
	log []string
}

// rec keeps a batch of patches.
func (n *nativeRun) rec(out string, err error) {
	n.t.Helper()
	if err != nil {
		var se *mobile.ScriptError
		if errors.As(err, &se) {
			n.t.Fatalf("%s\n%s", se.Message, se.Stack)
		}
		n.t.Fatal(err)
	}
	if out != "" && out != "[]" && out != "null" {
		// Without the test server's address, which differs between runs.
		n.log = append(n.log, strings.ReplaceAll(out, n.base, "SERVER"))
	}
}

// lastDir is the direction the last dir patch told the host ("" none).
func (n *nativeRun) lastDir() string {
	n.settle()
	for i := len(n.log) - 1; i >= 0; i-- {
		var ps []mobile.Patch
		if json.Unmarshal([]byte(n.log[i]), &ps) != nil {
			continue
		}
		for j := len(ps) - 1; j >= 0; j-- {
			if ps[j].Op == "dir" {
				return ps[j].Title
			}
		}
	}
	return ""
}

// nativeBundle returns the directory of the gallery's native bundle,
// which it builds with go tool tern native bundle unless
// TERN_NATIVE_BUNDLE names one.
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

// quickJS returns options that run the bundle in dir in QuickJS, as tern
// native dev's dev host does; console.error fails the test.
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

// startNative starts the app's server and the gallery on it, with o's
// bundle, in a 393 by 700 point viewport.
func startNative(t *testing.T, o mobile.Options) *nativeRun {
	t.Helper()
	app, err := ternApp()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	t.Cleanup(srv.Close)
	n := &nativeRun{t: t, base: srv.URL, bridge: mobile.NewBridge(mobile.Options{}), wake: make(chan struct{}, 1)}
	if err := n.bridge.SetServer(srv.URL, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	n.bridge.SetAppName("Tern UI")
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

// settle delivers responses and timers until none come for a while.
func (n *nativeRun) settle() {
	n.t.Helper()
	for {
		select {
		case <-n.wake:
			n.rec(n.bridge.Tick())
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
	n.rec(n.bridge.SelectTab(i))
	n.settle()
}

// keys are the top screen's views' keys, in the document's order.
func (n *nativeRun) keys() []string {
	vs := n.bridge.App().ScreenViews(n.top())
	keys := make([]string, 0, len(vs))
	for k := range vs {
		keys = append(keys, k)
	}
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

// allViews scrolls through the top screen's page and returns every view
// that showed, then scrolls back to the top.
func (n *nativeRun) allViews() []mobile.View {
	n.t.Helper()
	seen := map[string]mobile.View{}
	for y := 0.0; y < 40000; y += 500 {
		n.rec(n.bridge.Scroll(0, 0, y), nil)
		n.settle()
		before := len(seen)
		for k, v := range n.bridge.App().ScreenViews(n.top()) {
			seen[k] = v
		}
		if len(seen) == before && y > 0 {
			break
		}
	}
	n.rec(n.bridge.Scroll(0, 0, 0), nil)
	n.settle()
	out := make([]mobile.View, 0, len(seen))
	for _, v := range seen {
		out = append(out, v)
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

// title checks the top screen's title, its <h1> (the large title).
func (n *nativeRun) title(want string) {
	n.t.Helper()
	if got := n.bridge.App().ScreenTitle(n.top()); got != want {
		n.t.Fatalf("title %q, want %q", got, want)
	}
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
	n.rec(n.bridge.Event(id, typ, detail))
	n.settle()
}

// labelled returns the node of the top screen's view labelled label.
func (n *nativeRun) labelled(label string) int {
	n.t.Helper()
	for _, v := range n.views() {
		if v.Label == label {
			return v.Node
		}
	}
	n.t.Fatalf("no view labelled %q", label)
	return 0
}

// chat checks that the chat shows text and that its scroller is
// scrolled to its end.
func (n *nativeRun) chat(text string) {
	n.t.Helper()
	if !n.has(text) {
		n.t.Fatalf("no %q", text)
	}
	var sc mobile.View
	y := n.offset(func(v mobile.View) bool {
		if v.Label == "Deploys" && v.Kind == "scroll" {
			sc = v
			return true
		}
		return false
	})
	if sc.CH <= sc.H || y < sc.CH-sc.H-1 {
		n.t.Fatalf("the chat is at %v of %v (%v high)", y, sc.CH, sc.H)
	}
}

// offset returns the vertical offset the app last gave the top screen's
// scroll view that is, or -1.
func (n *nativeRun) offset(is func(mobile.View) bool) float64 {
	n.t.Helper()
	var key string
	for _, v := range n.allViews() {
		if v.Node != 0 && is(v) {
			key = fmt.Sprintf("e%d", v.Node)
		}
	}
	if key == "" {
		n.t.Fatal("no such scroll view")
	}
	y := -1.0
	for _, batch := range n.log {
		var ps []mobile.Patch
		_ = json.Unmarshal([]byte(batch), &ps)
		for _, p := range ps {
			if p.Op == "offset" && p.Key == key {
				y = p.DY
			}
		}
	}
	return y
}

// offsetX returns the horizontal offset the app last gave the top
// screen's scroll view that is, or -1.
func (n *nativeRun) offsetX(is func(mobile.View) bool) float64 {
	n.t.Helper()
	var key string
	for _, v := range n.allViews() {
		if v.Node != 0 && is(v) {
			key = fmt.Sprintf("e%d", v.Node)
		}
	}
	if key == "" {
		n.t.Fatal("no such scroll view")
	}
	x := -1.0
	for _, batch := range n.log {
		var ps []mobile.Patch
		_ = json.Unmarshal([]byte(batch), &ps)
		for _, p := range ps {
			if p.Op == "offset" && p.Key == key {
				x = p.DX
			}
		}
	}
	return x
}

// tap taps the tappable view (a button or a link) around text.
func (n *nativeRun) tap(text string) {
	n.t.Helper()
	if !n.tryTap(text) {
		n.t.Fatalf("nothing tappable shows %q: %s", text, n.texts())
	}
}

// tryTap taps what shows text, if something on screen does.
func (n *nativeRun) tryTap(text string) bool {
	a := n.bridge.App()
	vs := a.ScreenViews(n.top())
	for _, k := range n.keys() {
		if strings.TrimSpace(vs[k].Text) != text {
			continue
		}
		for p := a.Parent(k); p != ""; p = a.Parent(p) {
			if v, ok := vs[p]; ok && v.Tap {
				n.event(v.Node, "click", "")
				return true
			}
		}
	}
	return false
}

// tapScrolling scrolls the top screen's page down until something
// tappable shows text, and taps it.
func (n *nativeRun) tapScrolling(text string) {
	n.t.Helper()
	for y := 0.0; y < 20000; y += 300 {
		n.rec(n.bridge.Scroll(0, 0, y), nil)
		n.settle()
		if n.tryTap(text) {
			return
		}
	}
	n.t.Fatalf("nothing tappable shows %q, scrolled to the end: %s", text, n.texts())
}

// layer returns the top screen's last layer of a kind.
func (n *nativeRun) layer(kind string) mobile.Patch {
	n.t.Helper()
	ls := n.bridge.App().ScreenLayers(n.top())
	for i := len(ls) - 1; i >= 0; i-- {
		if ls[i].Title == kind {
			return ls[i]
		}
	}
	n.t.Fatalf("no %s layer: %+v\n%s", kind, ls, n.texts())
	return mobile.Patch{}
}

func (n *nativeRun) noLayer(kind string) {
	n.t.Helper()
	for _, l := range n.bridge.App().ScreenLayers(n.top()) {
		if l.Title == kind {
			n.t.Fatalf("a %s layer: %+v", kind, l)
		}
	}
}

func (n *nativeRun) noLayers() {
	n.t.Helper()
	for _, l := range n.bridge.App().ScreenLayers(n.top()) {
		if (l.Title != "popover" && l.Title != "fixed") || l.Type == "dismiss" {
			n.t.Fatalf("a layer: %+v", l)
		}
	}
}
