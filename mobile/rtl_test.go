package mobile

import (
	"encoding/json"
	"testing"
)

func TestRTLLanguage(t *testing.T) {
	for tag, want := range map[string]bool{"ar": true, "ar-EG": true, "he-IL": true, "fa": true, "ur-PK": true, "en-US": false,
		"de": false, "az-Arab": true, "ku-Latn": false, "iw": true, "pa-Arab-PK": true, "": false} {
		if got := rtlLanguage(tag); got != want {
			t.Errorf("%q: %v", tag, got)
		}
	}
}

// TestRTLApp: mobile.dir auto with an Arabic phone lays screens out
// right to left and tells the host; the app can turn it back.
func TestRTLApp(t *testing.T) {
	css := testCSS + `.row { display: flex; height: 20px } .row > div { width: 50px }`
	for _, tc := range []struct {
		opts Options
		rtl  bool
	}{
		{Options{Dir: "auto", Languages: []string{"ar-EG"}}, true},
		{Options{Dir: "auto", Languages: []string{"en-US", "ar"}}, false},
		{Options{Dir: "rtl"}, true},
		{Options{}, false},
	} {
		o := tc.opts
		o.CSS, o.Width, o.Height = css, 390, 600
		a, err := build(o)
		if err != nil {
			t.Fatal(err)
		}
		tr := newTree()
		body := tr.el("body")
		row := tr.el("div", "class", "row")
		item := tr.el("div")
		tr.insert(row, item, 0)
		tr.insert(body, row, 0)
		ps, err := a.mount(body, parsed(t, tr.ops))
		if err != nil {
			t.Fatal(err)
		}
		dir := ""
		for _, p := range ps {
			if p.Op == "dir" {
				dir = p.Title
			}
		}
		if (dir == "rtl") != tc.rtl {
			t.Errorf("%+v: dir patch %q", tc.opts, dir)
		}
		v := a.Views()[elemKey(item)]
		if right := v.X > 300; right != tc.rtl {
			t.Errorf("%+v: item at %v", tc.opts, v.X)
		}
	}
}

// TestRTLDocument: document.documentElement.dir turns every screen and
// the host's chrome right to left, and back.
func TestRTLDocument(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	tr.insert(body, tr.el("div", "style", "height: 10px"), 0)
	a, _ := buildApp(t, tr, body, false, 1e6)
	step := func(ops ...[]any) string {
		t.Helper()
		mark := len(tr.ops)
		for _, o := range ops {
			tr.op(o...)
		}
		if err := a.apply(parsed(t, tr.ops[mark:])); err != nil {
			t.Fatal(err)
		}
		return dirOf(a.update())
	}
	mark := len(tr.ops)
	html := tr.el("html")
	ops := tr.ops[mark:]
	tr.ops = tr.ops[:mark]
	var first [][]any
	for _, o := range ops {
		var v []any
		_ = json.Unmarshal(o, &v)
		first = append(first, v)
	}
	if d := step(append(first, []any{7, html, "dir", "rtl"})...); d != "rtl" {
		t.Errorf("dir patch %q", d)
	}
	if d := step([]any{8, html, "dir"}); d != "ltr" {
		t.Errorf("dir patch %q", d)
	}
}

func dirOf(ps []Patch) string {
	for _, p := range ps {
		if p.Op == "dir" {
			return p.Title
		}
	}
	return ""
}
