package mobile

import (
	"strings"
	"testing"
)

// gestureTree is a list of rows, each with swipe actions and a context
// menu, in a scroll view, with a refresher in the list and one outside.
type gestureTree struct {
	tr                        *tree
	body, list, inner, outer  int
	row, label, del, lead, it int
}

func newGestureTree() *gestureTree {
	g := &gestureTree{tr: newTree()}
	tr := g.tr
	g.body = tr.el("body")
	app := tr.el("div", "class", "app")
	g.outer = tr.el("div", "class", "head")
	tr.insert(g.outer, tr.text("Head"), 0)
	tr.insert(app, g.outer, 0)
	g.list = tr.el("div", "class", "list")
	g.inner = tr.el("div")
	tr.insert(g.list, g.inner, 0)
	tr.insert(app, g.list, 0)
	tr.insert(g.body, app, 0)

	g.row = tr.el("div", "class", "row")
	name := tr.el("span", "class", "name")
	tr.insert(name, tr.text("Milk"), 0)
	tr.insert(g.row, name, 0)
	// Trailing: Delete, destructive, with an icon; it shows × on the web.
	sw := tr.el("span", "data-native-swipe", "")
	g.del = tr.el("button", "aria-label", "Delete", "data-native-icon", "trash", "data-native-role", "destructive")
	tr.insert(g.del, tr.text("×"), 0)
	tr.insert(sw, g.del, 0)
	tr.insert(g.row, sw, 0)
	// Leading: Done, in a color.
	ld := tr.el("span", "hidden", "", "data-native-swipe", "leading")
	g.lead = tr.el("button", "data-native-color", "orange")
	g.label = tr.text("Done")
	tr.insert(g.lead, g.label, 0)
	tr.insert(ld, g.lead, 0)
	tr.insert(g.row, ld, 0)
	// A menu with a title, an item and a disabled one.
	m := tr.el("menu", "hidden", "", "data-native-contextmenu", "")
	tr.insert(m, tr.text("Milk"), 0)
	g.it = tr.el("button", "data-native-icon", "arrow.up")
	tr.insert(g.it, tr.text("To the top"), 0)
	tr.insert(m, g.it, 0)
	off := tr.el("button", "disabled", "")
	tr.insert(off, tr.text("Share\tit"), 0)
	tr.insert(m, off, 0)
	tr.insert(g.row, m, 0)
	tr.insert(g.inner, g.row, 0)
	return g
}

// steps applies the operations recorded since the last call, as an
// event's would be, and returns the patches.
func steps(t *testing.T, a *App, tr *tree, from *int) []Patch {
	t.Helper()
	ops := parsed(t, tr.ops[*from:])
	*from = len(tr.ops)
	a.out = a.out[:0]
	if err := a.apply(ops); err != nil {
		t.Fatal(err)
	}
	return a.update()
}

// TestSwipeAndMenu: an element's data-native-swipe and
// data-native-contextmenu children become its view's swipe actions and
// context menu, aren't drawn, and follow changes.
func TestSwipeAndMenu(t *testing.T) {
	g := newGestureTree()
	tr := g.tr
	tr.op(11, 1, g.body, "")
	a, _ := buildApp(t, tr, 0, false, 0)
	from := len(tr.ops)
	vs := a.Views()
	v := vs[elemKey(g.row)]
	want := "t\t" + itoa(g.del) + "\tDelete\ttrash\td\t\nl\t" + itoa(g.lead) + "\tDone\t\t\t1 0.647 0 1"
	if v.Swipe != want {
		t.Errorf("swipe %q, want %q", v.Swipe, want)
	}
	acts := v.SwipeActions()
	if len(acts) != 2 || acts[0].Leading || !acts[0].Destructive || !acts[1].Leading || acts[1].Color != "1 0.647 0 1" {
		t.Errorf("swipe actions %+v", acts)
	}
	title, items := v.MenuItems()
	if title != "Milk" || len(items) != 2 || items[0].Node != g.it || items[0].Icon != "arrow.up" ||
		items[1].Label != "Share it" || !items[1].Disabled {
		t.Errorf("menu %q %+v (%q)", title, items, v.Menu)
	}
	for _, n := range []int{g.del, g.lead, g.it} {
		if _, ok := vs[elemKey(n)]; ok {
			t.Errorf("action %d has a view", n)
		}
	}
	for _, x := range vs {
		if x.Kind == "text" && (x.Text == "×" || x.Text == "Done" || x.Text == "To the top") {
			t.Errorf("an action's text is drawn: %+v", x)
		}
	}

	// The leading action's label changes (a todo that is done now).
	tr.op(6, g.label, "Undo")
	steps(t, a, tr, &from)
	if acts := a.Views()[elemKey(g.row)].SwipeActions(); len(acts) != 2 || acts[1].Label != "Undo" {
		t.Errorf("after the label changed: %+v", acts)
	}
	// Without the attribute, the menu goes.
	menu := tr.parent[g.it]
	tr.op(8, menu, "data-native-contextmenu")
	p := steps(t, a, tr, &from)
	if v := a.Views()[elemKey(g.row)]; v.Menu != "" || v.Swipe == "" {
		t.Errorf("after removing data-native-contextmenu: %+v", v)
	}
	if !strings.Contains(ops(p), "set") {
		t.Errorf("no set patch for the row: %s", ops(p))
	}
}

func itoa(n int) string {
	var b []byte
	if n == 0 {
		return "0"
	}
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// TestRefresh: an element that listens to refresh gives the nearest
// scroll view at or above it pull to refresh, or the page; operation 20
// ends a refresh.
func TestRefresh(t *testing.T) {
	g := newGestureTree()
	tr := g.tr
	tr.op(11, 1, g.body, "")
	a, p := buildApp(t, tr, 0, false, 0)
	from := len(tr.ops)
	if v := a.Views()[elemKey(g.list)]; v.Kind != "scroll" || v.Refresh != 0 {
		t.Fatalf("list %+v", v)
	}
	for _, x := range p {
		if x.Op == "page" && x.N != 0 {
			t.Fatalf("the page refreshes: %+v", x)
		}
	}

	// A refresher inside the list: the list refreshes.
	tr.op(9, g.inner, "refresh")
	steps(t, a, tr, &from)
	if v := a.Views()[elemKey(g.list)]; v.Refresh != g.inner {
		t.Fatalf("list refresh %d, want %d", v.Refresh, g.inner)
	}
	// One outside it: the page.
	tr.op(9, g.outer, "refresh")
	p = steps(t, a, tr, &from)
	page := 0
	for _, x := range p {
		if x.Op == "page" {
			page = x.N
		}
	}
	if page != g.outer {
		t.Fatalf("page refresh %d, want %d: %s", page, g.outer, ops(p))
	}
	// Done: the host stops the spinner of the refresh on node inner.
	tr.op(20, g.inner)
	p = steps(t, a, tr, &from)
	if len(p) != 1 || p[0].Op != "refreshed" || p[0].N != g.inner || p[0].S != 1 {
		t.Fatalf("refreshed: %+v", p)
	}
	// Without listeners, neither refreshes.
	tr.op(10, g.inner, "refresh")
	tr.op(10, g.outer, "refresh")
	p = steps(t, a, tr, &from)
	if v := a.Views()[elemKey(g.list)]; v.Refresh != 0 {
		t.Fatalf("list still refreshes: %+v", v)
	}
	page = -1
	for _, x := range p {
		if x.Op == "page" {
			page = x.N
		}
	}
	if page != 0 {
		t.Fatalf("no page patch without the page's refresh: %s", ops(p))
	}
}

// TestFeedback: operation 19 is haptic feedback or a vibration; a long
// press and a drag are views that listen to contextmenu and pointermove.
func TestFeedback(t *testing.T) {
	g := newGestureTree()
	tr := g.tr
	tr.op(11, 1, g.body, "")
	a, _ := buildApp(t, tr, 0, false, 0)
	from := len(tr.ops)
	tr.op(19, 0, "light")
	tr.op(19, 0, "vibrate:200,100,200")
	tr.op(19, 0, "vibrate:")
	tr.op(9, g.row, "contextmenu")
	tr.op(9, g.outer, "pointermove")
	p := steps(t, a, tr, &from)
	if len(p) < 3 || p[0].Op != "haptic" || p[0].Title != "light" || p[1].Op != "vibrate" || p[1].Title != "200,100,200" ||
		p[2].Op != "vibrate" || p[2].Title != "" {
		t.Fatalf("feedback: %+v", p)
	}
	vs := a.Views()
	if v := vs[elemKey(g.row)]; !v.Press || v.Pan {
		t.Errorf("row %+v", v)
	}
	if v := vs[elemKey(g.outer)]; !v.Pan || v.Press {
		t.Errorf("head %+v", v)
	}
}

// TestMenuAroundLink: ContextMenu's markup natively, a plain div with a
// link (the row) and the hidden menu. The div has the menu, and the
// link still opens on a tap.
func TestMenuAroundLink(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	box := tr.el("div", "class", "tern-context")
	link := tr.el("a", "href", "/chat/room")
	tr.insert(link, tr.text("Grace Hopper"), 0)
	tr.insert(box, link, 0)
	m := tr.el("span", "hidden", "", "data-native-contextmenu", "")
	pin := tr.el("button", "type", "button")
	tr.insert(pin, tr.text("Pin"), 0)
	tr.insert(m, pin, 0)
	tr.insert(box, m, 0)
	tr.insert(body, box, 0)
	tr.op(11, 1, body, "")
	a, _ := buildApp(t, tr, 0, false, 0)
	vs := a.Views()
	v, ok := vs[elemKey(box)]
	if !ok {
		t.Fatalf("the context menu's element has no view")
	}
	if _, items := v.MenuItems(); len(items) != 1 || items[0].Label != "Pin" {
		t.Errorf("menu %q", v.Menu)
	}
	if l, ok := vs[elemKey(link)]; !ok || !l.Tap {
		t.Errorf("link view %+v", l)
	}
}

// TestMenuSections: a context menu's palette (data-native-palette), its
// groups and separators become numbered sections; a group's aria-label
// titles it; aria-pressed and aria-checked select an item; a palette
// item without an icon shows its text. A reaction set later selects it.
func TestMenuSections(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	bubble := tr.el("div", "class", "bubble")
	tr.insert(bubble, tr.text("Hello"), 0)
	m := tr.el("span", "hidden", "", "data-native-contextmenu", "")
	pal := tr.el("span", "role", "group", "aria-label", "Reactions", "data-native-palette", "")
	up := tr.el("button", "aria-label", "React with 👍", "aria-pressed", "false")
	tr.insert(up, tr.text("👍"), 0)
	heart := tr.el("button", "aria-label", "React with ❤️", "aria-pressed", "true")
	tr.insert(heart, tr.text("❤️"), 0)
	more := tr.el("button", "aria-label", "Add reaction…", "data-native-icon", "face.smiling")
	tr.insert(pal, up, 0)
	tr.insert(pal, heart, 0)
	tr.insert(pal, more, 0)
	tr.insert(m, pal, 0)
	reply := tr.el("button", "data-native-icon", "arrowshape.turn.up.left")
	tr.insert(reply, tr.text("Reply"), 0)
	tr.insert(m, reply, 0)
	tr.insert(m, tr.el("hr"), 0)
	grp := tr.el("span", "role", "group", "aria-label", "Danger")
	del := tr.el("button", "data-native-icon", "trash", "data-native-role", "destructive")
	tr.insert(del, tr.text("Delete"), 0)
	tr.insert(grp, del, 0)
	tr.insert(m, grp, 0)
	// An empty group and a separator at the end add no section.
	tr.insert(m, tr.el("span", "role", "group", "aria-label", "Nothing"), 0)
	tr.insert(m, tr.el("hr"), 0)
	tr.insert(bubble, m, 0)
	tr.insert(body, bubble, 0)
	tr.op(11, 1, body, "")
	a, _ := buildApp(t, tr, 0, false, 0)
	from := len(tr.ops)
	v := a.Views()[elemKey(bubble)]
	title, items := v.MenuItems()
	if title != "" || len(items) != 5 {
		t.Fatalf("menu %q %+v (%q)", title, items, v.Menu)
	}
	if it := items[0]; !it.Palette || it.Selected || it.Icon != "👍" || it.Label != "React with 👍" || it.Section != 0 {
		t.Errorf("👍 %+v", it)
	}
	if it := items[1]; !it.Palette || !it.Selected || it.Section != 0 {
		t.Errorf("❤️ %+v", it)
	}
	if it := items[2]; !it.Palette || it.Icon != "face.smiling" {
		t.Errorf("add %+v", it)
	}
	if it := items[3]; it.Palette || it.Section != 1 || it.Label != "Reply" {
		t.Errorf("reply %+v", it)
	}
	if it := items[4]; it.Section != 2 || !it.Destructive {
		t.Errorf("delete %+v", it)
	}
	if !strings.Contains(v.Menu, "0\tDanger\t\t\t2") || strings.Contains(v.Menu, "Reactions") || strings.Contains(v.Menu, "Nothing") {
		t.Errorf("section titles: %q", v.Menu)
	}
	// The user reacts with 👍: it is selected now.
	tr.op(7, up, "aria-pressed", "true")
	steps(t, a, tr, &from)
	if _, items := a.Views()[elemKey(bubble)].MenuItems(); len(items) != 5 || !items[0].Selected {
		t.Errorf("after reacting: %+v", items)
	}
	// data-native-align: the side a popup lines up with, on the title line.
	tr.op(7, m, "data-native-align", "end")
	steps(t, a, tr, &from)
	if v := a.Views()[elemKey(bubble)]; !strings.HasPrefix(v.Menu, "0\t\t\te\t0\n") {
		t.Errorf("aligned: %q", v.Menu)
	}
	if title, items := a.Views()[elemKey(bubble)].MenuItems(); title != "" || len(items) != 5 {
		t.Errorf("aligned: %q %+v", title, items)
	}
}

// TestMenuSubmenus: a role="menu" with an aria-label in a context menu is
// a submenu, in its section, with its icon and its items after it; one
// in it nests; its separators don't part it; an empty one is left out.
func TestMenuSubmenus(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	row := tr.el("div", "class", "row")
	tr.insert(row, tr.text("Notes"), 0)
	m := tr.el("menu", "hidden", "", "data-native-contextmenu", "")
	button := func(label string) int {
		b := tr.el("button")
		tr.insert(b, tr.text(label), 0)
		return b
	}
	tr.insert(m, button("Pin"), 0)
	tr.insert(m, tr.el("hr"), 0)
	grp := tr.el("div", "role", "group", "aria-label", "Arrange")
	move := tr.el("div", "role", "menu", "aria-label", "Move", "data-native-icon", "arrow.up.arrow.down")
	tr.insert(move, button("To top"), 0)
	tr.insert(move, tr.el("hr"), 0)
	tr.insert(move, button("Up"), 0)
	far := tr.el("div", "role", "menu", "aria-label", "Elsewhere")
	tr.insert(far, button("To the archive"), 0)
	tr.insert(move, far, 0)
	tr.insert(grp, move, 0)
	tr.insert(grp, tr.el("div", "role", "menu", "aria-label", "Empty"), 0)
	tr.insert(grp, button("Rename"), 0)
	tr.insert(m, grp, 0)
	tr.insert(row, m, 0)
	tr.insert(body, row, 0)
	tr.op(11, 1, body, "")
	a, _ := buildApp(t, tr, 0, false, 0)
	v := a.Views()[elemKey(row)]
	_, items := v.MenuItems()
	type want struct {
		label            string
		node             bool
		section, in, sub int
		icon             string
	}
	wants := []want{
		{"Pin", true, 0, 0, 0, ""},
		{"Move", false, 1, 0, 1, "arrow.up.arrow.down"},
		{"To top", true, 1, 1, 0, ""},
		{"Up", true, 1, 1, 0, ""},
		{"Elsewhere", false, 1, 1, 2, ""},
		{"To the archive", true, 1, 2, 0, ""},
		{"Rename", true, 1, 0, 0, ""},
	}
	if len(items) != len(wants) {
		t.Fatalf("items %+v (%q)", items, v.Menu)
	}
	for i, w := range wants {
		it := items[i]
		if it.Label != w.label || (it.Node != 0) != w.node || it.Section != w.section || it.In != w.in || it.Submenu != w.sub || it.Icon != w.icon {
			t.Errorf("item %d: %+v, want %+v", i, it, w)
		}
	}
	if !strings.Contains(v.Menu, "0\tMove\tarrow.up.arrow.down\tm\t1\t0\t1") || !strings.Contains(v.Menu, "0\tArrange\t\t\t1") || strings.Contains(v.Menu, "Empty") {
		t.Errorf("lines: %q", v.Menu)
	}
}
