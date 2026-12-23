package mobile

import (
	"testing"
)

// reorderTree is a list of three rows, each with a name, a button that
// listens to click, swipe actions and a context menu.
type reorderTree struct {
	tr               *tree
	body, list       int
	rows, names, btn []int
}

func newReorderTree() *reorderTree {
	g := &reorderTree{tr: newTree()}
	tr := g.tr
	g.body = tr.el("body")
	app := tr.el("div", "class", "app")
	g.list = tr.el("ul", "class", "list", "aria-label", "Groceries")
	tr.insert(app, g.list, 0)
	tr.insert(g.body, app, 0)
	for _, name := range []string{"Milk", "Eggs", "Bread"} {
		r := tr.el("li", "class", "row")
		tr.op(9, r, "contextmenu")
		n := tr.el("span", "class", "name")
		tr.insert(n, tr.text(name), 0)
		tr.insert(r, n, 0)
		b := tr.el("button", "aria-label", "Open "+name)
		tr.op(9, b, "click")
		tr.insert(b, tr.text("›"), 0)
		tr.insert(r, b, 0)
		sw := tr.el("span", "data-native-swipe", "")
		del := tr.el("button", "aria-label", "Delete")
		tr.insert(sw, del, 0)
		tr.insert(r, sw, 0)
		m := tr.el("menu", "hidden", "", "data-native-contextmenu", "")
		it := tr.el("button")
		tr.insert(it, tr.text("Pin"), 0)
		tr.insert(m, it, 0)
		tr.insert(r, m, 0)
		tr.insert(g.list, r, 0)
		g.rows = append(g.rows, r)
		g.names = append(g.names, n)
		g.btn = append(g.btn, b)
	}
	return g
}

// TestReorderMode: data-native-reorder on a list puts its rows in reorder
// mode: a grip (Reorder), the screen reader's moves their places allow,
// read as one element, and no swipe actions, menu or long press in them.
// Moving a row updates the moves; leaving the mode brings the gestures
// back.
func TestReorderMode(t *testing.T) {
	g := newReorderTree()
	tr := g.tr
	tr.op(11, 1, g.body, "")
	a, _ := buildApp(t, tr, 0, false, 0)
	from := len(tr.ops)
	view := func(id int) View { return a.Views()[elemKey(id)] }
	for _, r := range g.rows {
		if v := view(r); v.Reorder || v.RowMoves != "" || v.Swipe == "" || v.Menu == "" || !v.Press {
			t.Fatalf("row before reorder mode: %+v", v)
		}
	}

	tr.op(7, g.list, reorderAttr, "")
	steps(t, a, tr, &from)
	want := []string{
		"down\tMove down\nbottom\tMove to bottom",
		"up\tMove up\ndown\tMove down\ntop\tMove to top\nbottom\tMove to bottom",
		"up\tMove up\ntop\tMove to top",
	}
	for i, r := range g.rows {
		v := view(r)
		if !v.Reorder || v.RowMoves != want[i] || v.Swipe != "" || v.Menu != "" || v.Press || v.Tap {
			t.Errorf("row %d in reorder mode: %+v", i, v)
		}
		if v.AX&axElement == 0 || v.Label == "" || v.Label[:3] != []string{"Mil", "Egg", "Bre"}[i] {
			t.Errorf("row %d is read as %q (ax %b)", i, v.Label, v.AX)
		}
		if b := view(g.btn[i]); b.Tap || b.Reorder {
			t.Errorf("button in row %d: %+v", i, b)
		}
	}
	if v := view(g.list); v.Reorder {
		t.Errorf("the list is a row: %+v", v)
	}
	if moves := view(g.rows[2]).ReorderMoves(); len(moves) != 2 || moves[0] != (ReorderMove{"up", "Move up"}) || moves[1].Move != "top" {
		t.Errorf("moves %+v", moves)
	}

	// Taps and presses in a row do nothing; the list itself still hears them.
	for _, c := range []struct {
		id   int
		typ  string
		drop bool
	}{
		{g.btn[0], "click", true},
		{g.rows[1], "contextmenu", true},
		{g.names[2], activeEvent, true},
		{g.rows[1], reorderEvent, false},
		{g.list, "click", false},
	} {
		if got := a.reorderDrops(c.id, c.typ); got != c.drop {
			t.Errorf("drops %s on %d: %v", c.typ, c.id, got)
		}
	}

	// The host's moves.
	for _, c := range []struct {
		row      int
		detail   string
		ok       bool
		from, to int
	}{
		{g.rows[0], `{"to":` + itoa(g.rows[2]) + `}`, true, 0, 2},
		{g.rows[2], `{"to":` + itoa(g.rows[0]) + `}`, true, 2, 0},
		{g.rows[1], `{"to":` + itoa(g.rows[1]) + `}`, false, 0, 0},
		{g.rows[1], `{"to":` + itoa(g.names[0]) + `}`, false, 0, 0},
		{g.rows[1], `{"move":"up"}`, true, 1, 0},
		{g.rows[1], `{"move":"down"}`, true, 1, 2},
		{g.rows[2], `{"move":"top"}`, true, 2, 0},
		{g.rows[0], `{"move":"bottom"}`, true, 0, 2},
		{g.rows[0], `{"move":"up"}`, false, 0, 0},
		{g.rows[2], `{"move":"down"}`, false, 0, 0},
		{g.btn[0], `{"move":"down"}`, false, 0, 0},
		{g.rows[0], `nope`, false, 0, 0},
	} {
		list, f, to, ok := a.reorderMove(c.row, c.detail)
		if ok != c.ok || ok && (a.ids[list] != g.list || f != c.from || to != c.to) {
			t.Errorf("move %d %s: %v %d→%d", c.row, c.detail, ok, f, to)
		}
	}

	// The app moves Bread to the top: the moves follow the places.
	tr.insert(g.list, g.rows[2], g.rows[0])
	steps(t, a, tr, &from)
	if v := view(g.rows[2]); v.RowMoves != want[0] {
		t.Errorf("Bread at the top: %q", v.RowMoves)
	}
	if v := view(g.rows[1]); v.RowMoves != want[2] {
		t.Errorf("Eggs at the bottom: %q", v.RowMoves)
	}
	if v := view(g.rows[0]); v.RowMoves != want[1] {
		t.Errorf("Milk in the middle: %q", v.RowMoves)
	}

	// Labels of the app's language.
	tr.op(7, g.list, reorderLabelsAttr, "Nach oben|Nach unten|An den Anfang|Ans Ende")
	steps(t, a, tr, &from)
	if v := view(g.rows[0]); v.RowMoves != "up\tNach oben\ndown\tNach unten\ntop\tAn den Anfang\nbottom\tAns Ende" {
		t.Errorf("translated moves %q", v.RowMoves)
	}

	// "false" is off, as is no attribute: the gestures are back.
	for _, off := range []func(){
		func() { tr.op(7, g.list, reorderAttr, "false") },
		func() { tr.op(8, g.list, reorderAttr) },
	} {
		tr.op(7, g.list, reorderAttr, "")
		steps(t, a, tr, &from)
		off()
		steps(t, a, tr, &from)
		for i, r := range g.rows {
			if v := view(r); v.Reorder || v.RowMoves != "" || v.Swipe == "" || v.Menu == "" || !v.Press {
				t.Errorf("row %d after reorder mode: %+v", i, v)
			}
			if b := view(g.btn[i]); !b.Tap && b.Kind != "button" {
				t.Errorf("button in row %d after reorder mode: %+v", i, b)
			}
		}
		if a.reorderDrops(g.btn[0], "click") {
			t.Error("a click still drops after reorder mode")
		}
	}

	// A list that goes away is forgotten.
	tr.op(7, g.list, reorderAttr, "")
	steps(t, a, tr, &from)
	tr.remove(g.list)
	steps(t, a, tr, &from)
	if len(a.reorders) != 0 {
		t.Errorf("reorders after the list went: %d", len(a.reorders))
	}
}

func TestCollapseRepeats(t *testing.T) {
	for in, want := range map[string]string{
		"Ada Lovelace Ada Lovelace 3 unread": "Ada Lovelace 3 unread",
		"Milk":                               "Milk",
		"a a a":                              "a",
		"Go to Go":                           "Go to Go",
		"":                                   "",
	} {
		if got := collapseRepeats(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
