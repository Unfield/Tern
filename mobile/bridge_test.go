package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// fakeEngine is a bundle that mounts a tree's operations.
type fakeEngine struct {
	root   int
	ops    []json.RawMessage
	closed *int
	fail   bool
}

func (e *fakeEngine) Call(name string, args ...any) (string, error) {
	switch name {
	case "mount":
		if e.fail {
			return "", &ScriptError{Message: "Error: boom"}
		}
		b, _ := json.Marshal(map[string]any{"root": e.root, "ops": e.ops})
		return string(b), nil
	case "event":
		return "[]", nil
	}
	return "", errors.New("no " + name)
}

func (e *fakeEngine) Close() { *e.closed++ }

// listTree is a page with a header of n words and a scrolling list of
// 300 rows; build again, it has other node ids (the code changed).
func listTree(skip, words int) (*tree, int, int) {
	tr := newTree()
	tr.next += skip
	body := tr.el("body")
	app := tr.el("div", "class", "app")
	tr.insert(body, app, 0)
	head := tr.el("div", "class", "head")
	tr.insert(head, tr.text(strings.Repeat("word ", words)), 0)
	tr.insert(app, head, 0)
	list := tr.el("div", "class", "list")
	tr.insert(app, list, 0)
	for i := range 300 {
		row(tr, list, i, 0)
	}
	return tr, body, list
}

// TestBridgeReload replaces the running app with a new bundle: the host
// gets a reset and the new views, the list keeps its scroll offset, the
// old engine is closed, and a bundle that fails leaves the old app.
func TestBridgeReload(t *testing.T) {
	closed := 0
	engine := func(tr *tree, root int, fail bool) Options {
		return Options{CSS: testCSS, Engine: func() (Engine, error) {
			return &fakeEngine{root: root, ops: tr.ops, closed: &closed, fail: fail}, nil
		}}
	}
	tr, body, list := listTree(0, 2)
	b := NewBridge(engine(tr, body, false))
	out, err := b.Start(390, 600, "{}")
	if err != nil {
		t.Fatal(err)
	}
	h := newHost()
	h.apply(t, decode(t, out))
	h.apply(t, decode(t, b.Scroll(list, 0, 5000)))

	tr2, body2, list2 := listTree(1000, 3)
	out, err = b.Reload(engine(tr2, body2, false))
	if err != nil {
		t.Fatal(err)
	}
	ps := decode(t, out)
	if ps[0].Op != "reset" {
		t.Fatalf("first patch %q, not reset", ps[0].Op)
	}
	h.apply(t, ps)
	if closed != 1 {
		t.Fatalf("%d engines closed, want the old one", closed)
	}
	if off := h.offsets[elemKey(list2)]; off != [2]float64{0, 5000} {
		t.Fatalf("the new list's offset: %v", off)
	}
	// The views are what a fresh app scrolled there shows.
	fresh := newHost()
	a, p := buildApp(t, tr2, body2, false, 0)
	fresh.apply(t, p)
	fresh.apply(t, a.Scroll(list2, 0, 5000))
	if !h.same(fresh) {
		t.Fatalf("after the reload:\n%s\nfresh:\n%s", h.dump(), fresh.dump())
	}

	if _, err := b.Reload(engine(tr, body, true)); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("a failing bundle: %v", err)
	}
	if closed != 2 {
		t.Fatalf("%d engines closed, want the failed one too", closed)
	}
	if _, err := b.Event(list2, "click", ""); err != nil {
		t.Fatalf("the old app should still run: %v", err)
	}
}

func decode(t *testing.T, s string) []Patch {
	t.Helper()
	var ps []Patch
	if err := json.Unmarshal([]byte(s), &ps); err != nil {
		t.Fatal(fmt.Errorf("%w: %.200s", err, s))
	}
	return ps
}
