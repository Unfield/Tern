package mobile

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

// host is a host's views as the patches leave them: what the Swift host
// keeps, without UIKit.
type host struct {
	views   map[string]*hostView
	offsets map[string][2]float64
	pageH   float64
}

type hostView struct {
	v    View
	p    string
	kids []string
}

func newHost() *host {
	return &host{views: map[string]*hostView{"": {}}, offsets: map[string][2]float64{}}
}

func (h *host) apply(t *testing.T, ps []Patch) {
	t.Helper()
	insert := func(k, p, after string) {
		pv := h.views[p]
		if pv == nil {
			t.Fatalf("no parent %q for %q", p, k)
		}
		i := 0
		if after != "" {
			i = slices.Index(pv.kids, after) + 1
			if i == 0 {
				t.Fatalf("%q: no sibling %q in %q", k, after, p)
			}
		}
		pv.kids = slices.Insert(pv.kids, i, k)
		h.views[k].p = p
	}
	detach := func(k string) {
		hv := h.views[k]
		pv := h.views[hv.p]
		i := slices.Index(pv.kids, k)
		if i < 0 {
			t.Fatalf("%q isn't a child of %q", k, hv.p)
		}
		pv.kids = slices.Delete(pv.kids, i, i+1)
	}
	var drop func(k string)
	drop = func(k string) {
		for _, c := range h.views[k].kids {
			drop(c)
		}
		delete(h.views, k)
	}
	for _, p := range ps {
		switch p.Op {
		case "page":
			h.pageH = p.H
		case "add":
			if h.views[p.Key] != nil {
				t.Fatalf("add of %q, which exists", p.Key)
			}
			h.views[p.Key] = &hostView{v: *p.View}
			insert(p.Key, p.P, p.After)
		case "set":
			hv := h.views[p.Key]
			if hv == nil {
				t.Fatalf("set of %q, which doesn't exist", p.Key)
			}
			hv.v = *p.View
		case "del":
			if h.views[p.Key] == nil {
				t.Fatalf("del of %q, which doesn't exist", p.Key)
			}
			detach(p.Key)
			drop(p.Key)
		case "move":
			if h.views[p.Key] == nil {
				t.Fatalf("move of %q, which doesn't exist", p.Key)
			}
			detach(p.Key)
			insert(p.Key, p.P, p.After)
		case "shift":
			pv := h.views[p.P]
			i, j := slices.Index(pv.kids, p.From), slices.Index(pv.kids, p.To)
			if i < 0 || j < i {
				t.Fatalf("shift %q..%q in %q: not children in order", p.From, p.To, p.P)
			}
			for _, k := range pv.kids[i : j+1] {
				v := &h.views[k].v
				v.X, v.Y = round(v.X+p.DX), round(v.Y+p.DY)
			}
		case "reset":
			h.views = map[string]*hostView{"": {}}
		case "screen", "close", "title", "url", "focus", "open", "scheme", "look", "tabs", "tab", "bar", "fill":
			// One screen in these tests.
		case "anim":
			if h.views[p.Key] == nil {
				t.Fatalf("anim of %q, which doesn't exist", p.Key)
			}
		case "offset":
			if h.views[p.Key] == nil {
				t.Fatalf("offset of %q, which doesn't exist", p.Key)
			}
			h.offsets[p.Key] = [2]float64{p.DX, p.DY}
		default:
			t.Fatalf("unknown op %q", p.Op)
		}
	}
}

// same reports whether two hosts have the same views, positions within
// a fiftieth of a point (shifts round).
func (h *host) same(o *host) bool {
	var eq func(a, b string) bool
	eq = func(a, b string) bool {
		x, y := h.views[a], o.views[b]
		if a != b || x == nil || y == nil || len(x.kids) != len(y.kids) {
			return false
		}
		vx, vy := x.v, y.v
		if math.Abs(vx.X-vy.X) > 0.02 || math.Abs(vx.Y-vy.Y) > 0.02 {
			return false
		}
		vx.X, vx.Y = vy.X, vy.Y
		if vx != vy {
			return false
		}
		for i := range x.kids {
			if !eq(x.kids[i], y.kids[i]) {
				return false
			}
		}
		return true
	}
	return eq("", "")
}

// dump is the host's tree as text, to compare two hosts.
func (h *host) dump() string {
	var b strings.Builder
	var walk func(k string, depth int)
	walk = func(k string, depth int) {
		hv := h.views[k]
		if k != "" {
			v, _ := json.Marshal(hv.v)
			fmt.Fprintf(&b, "%s%s %s\n", strings.Repeat("  ", depth), k, v)
		}
		for _, c := range hv.kids {
			walk(c, depth+1)
		}
	}
	walk("", -1)
	return b.String()
}

// tree builds renderer operations, as @ternkit/tern/native records them.
type tree struct {
	ops    []json.RawMessage
	next   int
	kids   map[int][]int
	parent map[int]int
	tag    map[int]string
}

func newTree() *tree {
	return &tree{next: 1, kids: map[int][]int{}, parent: map[int]int{}, tag: map[int]string{}}
}

func (tr *tree) op(v ...any) {
	b, _ := json.Marshal(v)
	tr.ops = append(tr.ops, b)
}

func (tr *tree) el(tag string, attrs ...string) int {
	id := tr.next
	tr.next++
	tr.tag[id] = tag
	tr.op(0, id, tag)
	for i := 0; i+1 < len(attrs); i += 2 {
		tr.op(7, id, attrs[i], attrs[i+1])
	}
	return id
}

func (tr *tree) text(s string) int {
	id := tr.next
	tr.next++
	tr.tag[id] = "#text"
	tr.op(1, id, s)
	return id
}

// insert puts id into parent before anchor (0: at the end).
func (tr *tree) insert(parent, id, anchor int) {
	if old, ok := tr.parent[id]; ok {
		tr.kids[old] = slices.DeleteFunc(tr.kids[old], func(c int) bool { return c == id })
	}
	ks := tr.kids[parent]
	i := len(ks)
	if anchor != 0 {
		i = slices.Index(ks, anchor)
	}
	tr.kids[parent] = slices.Insert(ks, i, id)
	tr.parent[id] = parent
	tr.op(4, parent, id, anchor)
}

func (tr *tree) remove(id int) {
	p := tr.parent[id]
	tr.kids[p] = slices.DeleteFunc(tr.kids[p], func(c int) bool { return c == id })
	delete(tr.parent, id)
	tr.op(5, id)
}

const testCSS = `
body { margin: 0; font-family: Go; font-size: 16px }
.app { display: flex; flex-direction: column; height: 100vh }
.head { padding: 8px; background-color: #eee }
.list { flex: 1; overflow-y: auto; padding: 4px }
.row { display: flex; align-items: center; gap: 8px; padding: 6px; border-bottom: 1px solid #ddd; background-color: white }
.row.big { padding: 18px }
.row.hide { display: none }
.row.red .name { color: red; text-decoration: line-through }
.name { flex: 1 }
.tag { padding: 2px 6px; border-radius: 4px; background-color: #def }
button { border: none; padding: 4px 8px; border-radius: 6px }
.clip { overflow: hidden; height: 40px; border-radius: 8px }
`

// buildApp makes an app without a bundle for the tree's operations so far.
func buildApp(t *testing.T, tr *tree, root int, full bool, margin float64) (*App, []Patch) {
	t.Helper()
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, Margin: margin})
	if err != nil {
		t.Fatal(err)
	}
	a.FullLayout(full)
	p, err := a.mount(root, parsed(t, tr.ops))
	if err != nil {
		t.Fatal(err)
	}
	return a, p
}

func row(tr *tree, list, i int, anchor int) int {
	r := tr.el("div", "class", "row")
	tr.op(9, r, "click")
	name := tr.el("span", "class", "name")
	tr.insert(name, tr.text(fmt.Sprintf("Row %d with some words that may wrap", i)), 0)
	tr.insert(r, name, 0)
	if i%3 == 0 {
		tag := tr.el("span", "class", "tag")
		tr.insert(tag, tr.text("#"+fmt.Sprint(i)), 0)
		tr.insert(r, tag, 0)
	}
	b := tr.el("button")
	tr.insert(b, tr.text("×"), 0)
	tr.insert(r, b, 0)
	tr.insert(list, r, anchor)
	return r
}

// TestIncrementalMatchesFull edits a tree at random and checks, after
// every edit, that the host's views after the incremental patches are
// what a fresh app with full layout makes of the same tree.
func TestIncrementalMatchesFull(t *testing.T) {
	for _, margin := range []float64{1e6, 150} {
		t.Run(fmt.Sprint("margin ", margin), func(t *testing.T) {
			for seed := range uint64(4) {
				randomEdits(t, seed, margin)
			}
		})
	}
}

func randomEdits(t *testing.T, seed uint64, margin float64) {
	rnd := rand.New(rand.NewPCG(seed, 7))
	tr := newTree()
	body := tr.el("body")
	app := tr.el("div", "class", "app")
	tr.insert(body, app, 0)
	head := tr.el("div", "class", "head")
	title := tr.text("Title")
	tr.insert(head, title, 0)
	tr.insert(app, head, 0)
	clip := tr.el("div", "class", "clip")
	tr.insert(clip, tr.text(strings.Repeat("clipped text ", 20)), 0)
	tr.insert(app, clip, 0)
	list := tr.el("div", "class", "list")
	tr.insert(app, list, 0)
	var rows []int
	for i := range 40 {
		rows = append(rows, row(tr, list, i, 0))
	}
	a, p := buildApp(t, tr, body, false, margin)
	h := newHost()
	h.apply(t, p)
	scrollY := 0.0
	n := len(rows)
	for step := range 60 {
		mark := len(tr.ops)
		what := rnd.IntN(8)
		switch {
		case what == 0 && len(rows) > 0: // remove a row
			i := rnd.IntN(len(rows))
			tr.remove(rows[i])
			rows = slices.Delete(rows, i, i+1)
		case what == 1: // insert a row
			i := rnd.IntN(len(rows) + 1)
			anchor := 0
			if i < len(rows) {
				anchor = rows[i]
			}
			rows = slices.Insert(rows, i, row(tr, list, n, anchor))
			n++
		case what == 2 && len(rows) > 1: // move a row
			i, j := rnd.IntN(len(rows)), rnd.IntN(len(rows))
			r := rows[i]
			rows = slices.Delete(rows, i, i+1)
			anchor := 0
			if j < len(rows) {
				anchor = rows[j]
			}
			tr.insert(list, r, anchor)
			rows = slices.Insert(rows, min(j, len(rows)), r)
		case what == 3 && len(rows) > 0: // restyle a row
			r := rows[rnd.IntN(len(rows))]
			cls := []string{"row", "row big", "row red", "row hide", "row big red"}[rnd.IntN(5)]
			tr.op(7, r, "class", cls)
		case what == 4 && len(rows) > 0: // change a row's text
			r := rows[rnd.IntN(len(rows))]
			name := tr.kids[r][0]
			tr.op(6, tr.kids[name][0], strings.Repeat("word ", rnd.IntN(12)+1))
		case what == 5:
			tr.op(6, title, fmt.Sprintf("Title %d", step))
		case what == 6: // scroll the list
			scrollY = float64(rnd.IntN(2000))
		default: // remove the first row, which moves all the others
			if len(rows) > 0 {
				tr.remove(rows[0])
				rows = rows[1:]
			}
		}
		var ps []Patch
		if len(tr.ops) > mark {
			if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
				t.Fatal(err)
			}
			a.top().views.scrolled(list, 0, scrollY)
			ps = a.update()
		} else {
			ps = a.Scroll(list, 0, scrollY)
		}
		h.apply(t, ps)

		b, bp := buildApp(t, tr, body, true, margin)
		b.top().views.scrolled(list, 0, scrollY)
		bp = append(bp, b.update()...)
		want := newHost()
		want.apply(t, bp)
		if !h.same(want) {
			got, exp := h.dump(), want.dump()
			t.Fatalf("seed %d step %d (edit %d): incremental views differ from a fresh layout:\n%s", seed, step, what, diffLines(got, exp))
		}
	}
}

func diffLines(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	var out strings.Builder
	for i := 0; i < max(len(al), len(bl)); i++ {
		var x, y string
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if x != y {
			fmt.Fprintf(&out, "line %d\n  got:  %s\n  want: %s\n", i, x, y)
			if out.Len() > 2000 {
				break
			}
		}
	}
	return out.String()
}

// TestDeleteFirstOf500 checks that deleting the first row of a long list
// costs a few patches, not one per row below it.
func TestDeleteFirstOf500(t *testing.T) {
	for _, margin := range []float64{1e6, 0} {
		tr := newTree()
		body := tr.el("body")
		list := tr.el("div", "class", "rows")
		tr.insert(body, list, 0)
		var rows []int
		for i := range 500 {
			rows = append(rows, row(tr, list, i, 0))
		}
		a, p := buildApp(t, tr, body, false, margin)
		h := newHost()
		h.apply(t, p)
		views := len(a.Views())
		mark := len(tr.ops)
		tr.remove(rows[0])
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		ps := a.update()
		h.apply(t, ps)
		// The page, the three containers that got shorter, the row and one
		// shift for the rows below it; and adds for rows that came into
		// view.
		other := 0
		for _, p := range ps {
			if p.Op != "add" {
				other++
			}
		}
		if other > 6 {
			t.Errorf("margin %v: deleting the first of 500 rows (%d views) took %d patches: %v", margin, views, len(ps), ops(ps))
		}
		t.Logf("margin %v: %d views, %d patches: %v", margin, views, len(ps), ops(ps))
	}
}

func ops(ps []Patch) string {
	var s []string
	for _, p := range ps {
		s = append(s, p.Op+" "+p.Key+p.From)
	}
	return strings.Join(s, ", ")
}

// TestWindowing checks that a long list in a scroll view has views only
// near what is visible, and that scrolling brings the right rows.
func TestWindowing(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	app := tr.el("div", "class", "app")
	tr.insert(body, app, 0)
	list := tr.el("div", "class", "list")
	tr.insert(app, list, 0)
	var rows []int
	for i := range 1000 {
		rows = append(rows, row(tr, list, i, 0))
	}
	a, p := buildApp(t, tr, body, false, 300)
	h := newHost()
	h.apply(t, p)
	shown := func() []int {
		var out []int
		for _, k := range h.views[elemKey(list)].kids {
			if k[0] == 'e' {
				out = append(out, h.views[k].v.Node)
			}
		}
		return out
	}
	first := shown()
	if len(first) == 0 || len(first) > 40 || first[0] != rows[0] {
		t.Fatalf("rows shown at the top: %d, first %v", len(first), first[:min(3, len(first))])
	}
	sv := h.views[elemKey(list)].v
	if sv.Kind != "scroll" || sv.CH < 30000 {
		t.Fatalf("list view: %+v", sv)
	}
	h.apply(t, a.Scroll(list, 0, 20000))
	mid := shown()
	if len(mid) > 40 {
		t.Fatalf("%d rows shown in the middle", len(mid))
	}
	for _, id := range mid {
		k := elemKey(id)
		y := h.views[k].v.Y
		if y < 20000-300-60 || y > 20000+600+300 {
			t.Errorf("row %s at y %v is far from the visible area", k, y)
		}
	}
	if total := len(h.views); total > 200 {
		t.Errorf("%d views for 1000 rows", total)
	}
}

func parsed(t *testing.T, raw []json.RawMessage) []op {
	t.Helper()
	var b []byte
	b = append(b, '[')
	for i, r := range raw {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, r...)
	}
	b = append(b, ']')
	ops, err := parseOps(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return ops
}

func TestParseOps(t *testing.T) {
	ops, err := parseOps(` [[0, 1, "div"], [7,1,"title","a \"b\" \u00e9"],[4,2,3,0],[6,5,""], [9, 1.0, "click"]] `)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 5 || ops[0].str[2] != "div" || ops[1].str[3] != `a "b" é` || ops[2].num[3] != 0 || ops[2].num[2] != 3 || ops[3].n != 3 || ops[4].num[1] != 1 {
		t.Fatalf("%+v", ops)
	}
	for _, bad := range []string{"", "[", "[[1,", `[["x]]`, "[1]"} {
		if _, err := parseOps(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

// TestParseFlatOps reads operations as the renderer writes them: flat,
// each kind followed by its arguments, and keeps no substring of the
// JSON it came in.
func TestParseFlatOps(t *testing.T) {
	ops, err := parseOps(` [0, 1, "div", 7,1,"title","a \"b\" é", 4,2,3,0, 6,5,"", 9, 1.0, "click", 2, 8, 11, 1, 2, "/x"] `)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 7 || ops[0].str[2] != "div" || ops[1].str[3] != `a "b" é` || ops[2].num[3] != 0 || ops[2].num[2] != 3 ||
		ops[3].n != 3 || ops[4].num[1] != 1 || ops[5].num[1] != 8 || ops[6].str[3] != "/x" {
		t.Fatalf("%+v", ops)
	}
	for _, bad := range []string{"[0, 1]", "[99, 1]", `[1, 2, "x" 3]`, "[0, 1, \"div\",]"} {
		if _, err := parseOps(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

// TestTrim: a bridge returns memory to the system a moment after a call
// that allocated a lot, and not after one that didn't.
func TestTrim(t *testing.T) {
	tr := newTrimmer()
	tr.after()
	keep := make([]byte, 2*trimAfter)
	tr.after()
	tr.mu.Lock()
	armed := tr.timer != nil
	tr.mu.Unlock()
	if !armed {
		t.Fatal("no trim after allocating", len(keep))
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		tr.mu.Lock()
		n := tr.trims
		tr.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the heap wasn't trimmed")
		}
		time.Sleep(50 * time.Millisecond)
	}
	tr.after()
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if tr.timer.Stop() {
		t.Error("a trim is due without allocating")
	}
}
