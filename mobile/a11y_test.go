package mobile

import (
	"strings"
	"testing"
)

// TestAccessibility: roles, names, states, values and grouping, from
// markup as Tern UI and apps write it, to what the views carry.
func TestAccessibility(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	add := func(parent int, tag string, text string, attrs ...string) int {
		id := tr.el(tag, attrs...)
		if text != "" {
			tr.insert(id, tr.text(text), 0)
		}
		tr.insert(parent, id, 0)
		return id
	}

	h2 := add(body, "h2", "Settings")
	h3 := add(body, "div", "Network", "role", "heading", "aria-level", "3")
	para := add(body, "p", "Hello ")
	add(para, "b", "world")
	closeB := add(body, "button", "", "aria-label", "Close")
	icon := add(closeB, "svg", "", "aria-hidden", "true", "width", "10", "height", "10")
	_ = icon
	save := add(body, "button", "Save ")
	add(save, "span", "→", "aria-hidden", "true")
	link := add(body, "a", "Docs", "href", "/docs")
	logo := add(body, "img", "", "alt", "Logo", "width", "20", "height", "20")
	deco := add(body, "img", "", "alt", "", "width", "20", "height", "20")
	all := add(body, "div", "All", "role", "checkbox", "aria-checked", "mixed")
	wifi := add(body, "button", "Wi-Fi", "role", "switch", "aria-checked", "true")
	remember := add(body, "label", "Remember me ", "style", "display: block")
	check := add(remember, "input", "", "type", "checkbox", "checked", "")
	emailL := add(body, "label", "Email", "for", "email", "style", "display: block")
	email := add(body, "input", "", "id", "email", "aria-describedby", "hint", "aria-invalid", "true", "aria-errormessage", "err", "required", "")
	add(body, "p", "We never share it.", "id", "hint")
	add(body, "p", "Enter an email.", "id", "err")
	tabs := add(body, "div", "", "role", "tablist")
	tab1 := add(tabs, "button", "Account", "role", "tab", "aria-selected", "true")
	tab2 := add(tabs, "button", "Billing", "role", "tab", "aria-selected", "false")
	slider := add(body, "div", "", "role", "slider", "aria-valuenow", "30", "aria-valuemin", "0", "aria-valuemax", "50", "aria-label", "Volume", "style", "height: 10px")
	progress := add(body, "div", "", "role", "progressbar", "aria-valuenow", "25", "aria-label", "Upload", "style", "height: 4px")
	list := add(body, "ul", "")
	one := add(list, "li", "One")
	two := add(list, "li", "Two ")
	edit := add(two, "button", "Edit")
	gone := add(body, "div", "Secret", "aria-hidden", "true")
	menu := add(body, "button", "Options", "aria-expanded", "false", "aria-haspopup", "menu")
	bold := add(body, "button", "B", "aria-pressed", "true")
	off := add(body, "button", "Send", "disabled", "")
	rowB := add(body, "div", "Open file")
	tr.op(9, rowB, "click")
	// A card that listens to click (a click on its buttons bubbles up to
	// it) isn't one button: its buttons are read and pressed each.
	card := add(body, "div", "")
	tr.op(9, card, "click")
	reply := add(card, "button", "Reply")
	react := add(card, "button", "React")
	combo := add(body, "button", "Medium", "role", "combobox", "aria-label", "Size")
	group := add(body, "div", "", "role", "group", "aria-label", "Text style")
	add(group, "button", "Italic")

	a, _ := buildApp(t, tr, body, false, 1e6)
	vs := a.Views()
	view := func(id int) View {
		t.Helper()
		v, ok := vs[elemKey(id)]
		if !ok {
			t.Fatalf("no view for node %d", id)
		}
		return v
	}
	type want struct {
		role, label string
		ax          int
		level       int
		value, desc string
		span, set   string
	}
	for _, c := range []struct {
		name string
		id   int
		want want
	}{
		{"h2", h2, want{role: "heading", label: "Settings", ax: axElement, level: 2}},
		{"role heading", h3, want{role: "heading", label: "Network", ax: axElement, level: 3}},
		{"a paragraph is one element", para, want{role: "text", label: "Hello world", ax: axElement}},
		{"aria-label", closeB, want{role: "button", label: "Close", ax: axElement}},
		{"aria-hidden text isn't in the name", save, want{role: "button", label: "Save", ax: axElement}},
		{"link", link, want{role: "link", label: "Docs", ax: axElement}},
		{"image", logo, want{role: "image", label: "Logo", ax: axElement}},
		{"decorative image", deco, want{ax: axHidden}},
		{"mixed checkbox", all, want{role: "checkbox", label: "All", ax: axElement | axMixed}},
		{"switch", wifi, want{role: "switch", label: "Wi-Fi", ax: axElement | axChecked}},
		{"checkbox in a label: read as the label", check, want{ax: axHidden}},
		{"the label of a checkbox", remember, want{role: "checkbox", label: "Remember me", ax: axElement | axChecked}},
		{"label for", emailL, want{ax: axHidden}},
		{"field", email, want{role: "textbox", label: "Email", ax: axElement | axInvalid | axRequired, desc: "We never share it. Enter an email."}},
		{"tab list", tabs, want{role: "tablist", set: "0 2"}},
		{"selected tab", tab1, want{role: "tab", label: "Account", ax: axElement | axSelected, set: "1 2"}},
		{"tab", tab2, want{role: "tab", label: "Billing", ax: axElement, set: "2 2"}},
		{"slider", slider, want{role: "slider", label: "Volume", ax: axElement | axAdjustable, value: "30", span: "0 50 30"}},
		{"progress", progress, want{role: "progressbar", label: "Upload", ax: axElement, value: "25%", span: "0 100 25"}},
		{"list", list, want{role: "list", set: "0 2"}},
		{"a row is one element", one, want{role: "listitem", label: "One", ax: axElement, set: "1 2"}},
		{"a row with a button isn't", two, want{role: "listitem", set: "2 2"}},
		{"the button in it", edit, want{role: "button", label: "Edit", ax: axElement}},
		{"aria-hidden", gone, want{ax: axHidden}},
		{"collapsed", menu, want{role: "button", label: "Options", ax: axElement | axCollapsed}},
		{"pressed", bold, want{role: "button", label: "B", ax: axElement | axToggle | axPressed}},
		{"disabled", off, want{role: "button", label: "Send", ax: axElement | axDisabled}},
		{"a box that listens to click", rowB, want{role: "button", label: "Open file", ax: axElement}},
		{"a box that listens to click, with buttons", card, want{}},
		{"its first button", reply, want{role: "button", label: "Reply", ax: axElement}},
		{"its second button", react, want{role: "button", label: "React", ax: axElement}},
		{"combobox", combo, want{role: "combobox", label: "Size", ax: axElement, value: "Medium"}},
		{"group", group, want{role: "group", label: "Text style"}},
	} {
		v := view(c.id)
		got := want{v.Role, v.Label, v.AX, v.Level, v.Value, v.Desc, v.Span, v.Set}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
	if v := view(remember); !v.Tap {
		t.Error("a tap on the label doesn't toggle its checkbox")
	}
}

// TestAccessibilityUpdates: a name follows its text, and a state its
// attribute.
func TestAccessibilityUpdates(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	b := tr.el("button", "aria-expanded", "false")
	label := tr.text("Show")
	tr.insert(b, label, 0)
	tr.insert(body, b, 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	step := func(ops ...[]any) View {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		a.update()
		return a.Views()[elemKey(b)]
	}
	if v := step([]any{6, label, "Hide"}, []any{7, b, "aria-expanded", "true"}); v.Label != "Hide" || v.AX != axElement|axExpanded {
		t.Errorf("after the change: %q %b", v.Label, v.AX)
	}
}

// TestLabelledByFollows: a name or hint from another element
// (aria-labelledby, aria-describedby) changes when only that element's
// text does.
func TestLabelledByFollows(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	h := tr.el("h2", "id", "title")
	words := tr.text("Inbox")
	tr.insert(h, words, 0)
	tr.insert(body, h, 0)
	hint := tr.el("p", "id", "help")
	help := tr.el("span")
	tr.insert(help, tr.text("3 unread"), 0)
	tr.insert(hint, help, 0)
	tr.insert(body, hint, 0)
	list := tr.el("div", "role", "region", "aria-labelledby", "title", "aria-describedby", "help", "style", "height: 20px")
	tr.insert(body, list, 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	if v := a.Views()[elemKey(list)]; v.Label != "Inbox" || v.Desc != "3 unread" {
		t.Fatalf("at first: %q %q", v.Label, v.Desc)
	}
	mark := len(tr.ops)
	step := func(ops ...[]any) View {
		t.Helper()
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		mark = len(tr.ops)
		a.update()
		return a.Views()[elemKey(list)]
	}
	if v := step([]any{6, words, "Archive"}); v.Label != "Archive" {
		t.Errorf("name after the heading's text changed: %q", v.Label)
	}
	// Deeper: a child of the hint gets new text.
	more := tr.text("5 unread")
	if v := step([]any{5, help}, []any{1, more, "5 unread"}, []any{4, hint, more, 0}); v.Desc != "5 unread" {
		t.Errorf("hint after its children changed: %q", v.Desc)
	}
	// A new reference counts too.
	if v := step([]any{7, list, "aria-labelledby", "help"}, []any{6, more, "7 unread"}); v.Label != "7 unread" {
		t.Errorf("after aria-labelledby changed: %q", v.Label)
	}
}

// TestLandmarks: landmarks carry axLandmark for the rotor: the page's
// header and footer, nav, main, aside, search, and a section or form
// only when named.
func TestLandmarks(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	add := func(parent int, tag string, attrs ...string) int {
		id := tr.el(tag, append([]string{"style", "display: block; height: 20px"}, attrs...)...)
		tr.insert(id, tr.el("button"), 0) // something inside, so it is a container
		tr.insert(parent, id, 0)
		return id
	}
	header := add(body, "header")
	nav := add(body, "nav", "aria-label", "Sections")
	main := add(body, "main")
	art := add(main, "article")
	artHeader := add(art, "header")
	named := add(main, "section", "aria-label", "Recent")
	plain := add(main, "section")
	form := add(main, "form")
	aside := add(body, "aside")
	footer := add(body, "footer")
	custom := add(body, "div", "role", "search")
	a, _ := buildApp(t, tr, body, false, 1e6)
	vs := a.Views()
	for id, want := range map[int]string{header: "banner", nav: "navigation", main: "main", named: "region", aside: "complementary", footer: "contentinfo", custom: "search"} {
		v := vs[elemKey(id)]
		if v.Role != want || v.AX&axLandmark == 0 {
			t.Errorf("%s: role %q, ax %b", want, v.Role, v.AX)
		}
	}
	if v := vs[elemKey(nav)]; v.Label != "Sections" {
		t.Errorf("nav's name %q", v.Label)
	}
	for _, id := range []int{art, artHeader, plain, form} {
		if v := vs[elemKey(id)]; v.AX&axLandmark != 0 {
			t.Errorf("not a landmark: %+v", v)
		}
	}
}

// TestLiveRegions: what changes in a live region is announced; what was
// there when the screen opened is not.
func TestLiveRegions(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	status := tr.el("span", "role", "status")
	tr.insert(body, status, 0)
	toasts := tr.el("ol", "aria-live", "polite", "aria-relevant", "additions")
	tr.insert(body, toasts, 0)
	first := tr.el("li")
	tr.insert(first, tr.text("Saved"), 0)
	tr.insert(toasts, first, 0)
	atomic := tr.el("div", "aria-live", "assertive", "aria-atomic", "true")
	count := tr.text("3")
	tr.insert(atomic, tr.text("Items: "), 0)
	tr.insert(atomic, count, 0)
	tr.insert(body, atomic, 0)
	a, p := buildApp(t, tr, body, false, 1e6)
	said := func(ps []Patch) []string {
		var out []string
		for _, p := range ps {
			if p.Op == "announce" {
				out = append(out, p.Type+": "+p.Title)
			}
		}
		return out
	}
	if s := said(p); len(s) > 0 {
		t.Fatalf("mount announced %v", s)
	}
	mark := len(tr.ops)
	step := func(ops ...[]any) []string {
		t.Helper()
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		mark = len(tr.ops)
		return said(a.update())
	}
	msg := tr.text("Copied")
	if s := step([]any{1, msg, "Copied"}, []any{4, status, msg, 0}); strings.Join(s, "|") != "polite: Copied" {
		t.Errorf("status: %v", s)
	}
	second := tr.el("li")
	tr.insert(second, tr.text("Deleted"), 0)
	undo := tr.el("button")
	tr.insert(undo, tr.text("Undo"), 0)
	tr.insert(second, undo, 0)
	tr.insert(toasts, second, 0)
	if s := step(); strings.Join(s, "|") != "polite: Deleted" {
		t.Errorf("a toast added: %v", s)
	}
	tr.remove(first)
	if s := step(); len(s) > 0 {
		t.Errorf("a toast removed: %v", s)
	}
	if s := step([]any{6, count, "4"}); strings.Join(s, "|") != "assertive: Items: 4" {
		t.Errorf("atomic: %v", s)
	}
	alert := tr.el("p", "role", "alert")
	tr.insert(alert, tr.text("Enter a name"), 0)
	tr.insert(body, alert, 0)
	if s := step(); strings.Join(s, "|") != "assertive: Enter a name" {
		t.Errorf("an alert appears: %v", s)
	}
	if s := step(); len(s) > 0 {
		t.Errorf("nothing changed: %v", s)
	}
}

// TestLayerFocus: a popover takes accessibility focus when it opens, and
// gives it back to what opened it when it closes.
func TestLayerFocus(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	open := tr.el("button")
	tr.insert(open, tr.text("Options"), 0)
	tr.insert(body, open, 0)
	pop := tr.el("div", "popover", "", "role", "menu")
	item := tr.el("div", "role", "menuitem")
	tr.insert(item, tr.text("Copy"), 0)
	tr.insert(pop, item, 0)
	tr.insert(body, pop, 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	focus := func(ps []Patch) []string {
		var out []string
		for _, p := range ps {
			if p.Op == "focus" {
				out = append(out, p.Key+" "+p.Type)
			}
		}
		return out
	}
	step := func(ops ...[]any) []string {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		return focus(a.update())
	}
	a.lastTap = open
	anchor := itoa(open) + " bottom start 6 0"
	if f := step([]any{7, pop, popoverAttr, ""}, []any{7, pop, anchorAttr, anchor}); strings.Join(f, "|") != elemKey(pop)+" a11y" {
		t.Errorf("open: %v", f)
	}
	if f := step([]any{8, pop, popoverAttr}); strings.Join(f, "|") != elemKey(open)+" a11y" {
		t.Errorf("close: %v", f)
	}
	// The app's own focus() wins.
	a.lastTap = open
	step([]any{7, pop, popoverAttr, ""})
	if f := step([]any{8, pop, popoverAttr}, []any{14, item}); strings.Join(f, "|") != elemKey(item)+" " {
		t.Errorf("close with focus(): %v", f)
	}
}

// TestPreferences: the text size scales rem and em, not px; reduced
// motion and more contrast reach media queries; a change lays out again.
func TestPreferences(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	rem := tr.el("p", "style", "font-size: 1rem; margin: 0")
	tr.insert(rem, tr.text("Scaled"), 0)
	tr.insert(body, rem, 0)
	px := tr.el("p", "style", "font-size: 14px; margin: 0")
	tr.insert(px, tr.text("Fixed"), 0)
	tr.insert(body, px, 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	sizes := func() (float64, float64) {
		var s, f float64
		for _, v := range a.Views() {
			switch v.Text {
			case "Scaled":
				s = v.Size
			case "Fixed":
				f = v.Size
			}
		}
		return s, f
	}
	// testCSS sets body's font-size in px: rem is the root's.
	if s, f := sizes(); s != 16 || f != 14 {
		t.Fatalf("default sizes %v %v", s, f)
	}
	ps := a.SetPreferences(Preferences{TextScale: 1.5, ReducedMotion: true, MoreContrast: true})
	if len(ps) == 0 {
		t.Fatal("no patches for a new text size")
	}
	if s, f := sizes(); s != 24 || f != 14 {
		t.Errorf("at 1.5: %v %v", s, f)
	}
	for q, want := range map[string]bool{
		"(prefers-reduced-motion: reduce)":  true,
		"(prefers-contrast: more)":          true,
		"(prefers-contrast: no-preference)": false,
	} {
		if a.matchMedia(q) != want {
			t.Errorf("%s: %v", q, !want)
		}
	}
	a.SetPreferences(Preferences{TextScale: 5})
	if s, _ := sizes(); s != 16*MaxTextScale {
		t.Errorf("capped: %v", s)
	}
	if ps := a.SetPreferences(Preferences{TextScale: 5}); len(ps) != 0 {
		t.Errorf("the same preferences again: %d patches", len(ps))
	}
}

// TestAccessibilityLabels: a label around its radio button is read as
// the radio button, its description once, and text that names a switch
// isn't read again on its own.
func TestAccessibilityLabels(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	add := func(parent int, tag string, text string, attrs ...string) int {
		id := tr.el(tag, attrs...)
		if text != "" {
			tr.insert(id, tr.text(text), 0)
		}
		tr.insert(parent, id, 0)
		return id
	}
	plan := add(body, "label", "Team ", "style", "display: block")
	add(plan, "input", "", "type", "radio", "aria-describedby", "team-d")
	add(plan, "span", "Up to 20", "id", "team-d")
	sw := add(body, "div", "")
	add(sw, "button", "", "role", "switch", "aria-checked", "false", "aria-labelledby", "sw-l")
	swLabel := add(sw, "div", "Alerts", "id", "sw-l")
	tr.op(9, swLabel, "click")
	add(body, "span", "Size", "id", "size-l")
	combo := add(body, "button", "", "role", "combobox", "id", "size", "aria-labelledby", "size-l size", "style", "display: block")
	add(combo, "span", "Medium")
	table := add(body, "table", "", "role", "grid")
	cell := add(add(table, "tr", ""), "td", "", "aria-selected", "true")
	day := add(cell, "button", "", "aria-label", "Monday")
	add(body, "span", "Due date", "id", "due-l")
	due := add(body, "button", "", "aria-labelledby", "due-l due-v")
	add(due, "span", "Pick a date", "id", "due-v")
	a, _ := buildApp(t, tr, body, false, 1e6)
	vs := a.Views()
	if v := vs[elemKey(due)]; v.Label != "Due date" || v.Value != "Pick a date" {
		t.Errorf("button named by its label and its text: %q, value %q", v.Label, v.Value)
	}
	if v := vs[elemKey(combo)]; v.Label != "Size" || v.Value != "Medium" {
		t.Errorf("combobox named by its label and itself: %q, value %q", v.Label, v.Value)
	}
	if v := vs[elemKey(day)]; v.AX&axSelected == 0 {
		t.Errorf("button in a selected cell: ax %d", v.AX)
	}
	if v := vs[elemKey(plan)]; v.Role != "radio" || v.Label != "Team" || v.Desc != "Up to 20" || v.AX != axElement {
		t.Errorf("radio label: %+v", v)
	}
	if v := vs[elemKey(swLabel)]; v.AX != axHidden {
		t.Errorf("switch label: ax %d", v.AX)
	}
}

// TestMenuKeepsTextBlock: a box whose context menu (hidden markup of
// buttons) is in it is still read as one block of text, as a chat
// bubble whose text wraps onto two lines.
func TestMenuKeepsTextBlock(t *testing.T) {
	tr := newTree()
	body := tr.el("body", "style", "margin: 0")
	b := tr.el("div", "style", "width: 120px")
	tx := tr.el("span")
	tr.insert(tx, tr.text("Agreed, that was the slow part."), 0)
	tr.insert(b, tx, 0)
	m := tr.el("span", "hidden", "", "data-native-contextmenu", "")
	reply := tr.el("button")
	tr.insert(reply, tr.text("Reply"), 0)
	tr.insert(m, reply, 0)
	tr.insert(b, m, 0)
	tr.insert(body, b, 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	v := a.Views()[elemKey(b)]
	if v.Label != "Agreed, that was the slow part." || v.AX&axElement == 0 {
		t.Errorf("the bubble reads %q (%b)", v.Label, v.AX)
	}
}
