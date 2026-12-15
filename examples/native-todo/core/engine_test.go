package core

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
)

// quickJS returns options that run the bundle (bundle/app.js, the source
// of the compiled bundle) in QuickJS, as tern native dev's dev host does.
func quickJS(t testing.TB) mobile.Options {
	t.Helper()
	js, err := os.ReadFile("bundle/app.js")
	if err != nil {
		t.Fatal(err)
	}
	o := Options()
	o.Bundle = nil
	o.Engine = func() (mobile.Engine, error) { return dev.NewEngine(string(js), "", nil) }
	return o
}

func newApp(t testing.TB, o mobile.Options, props string) (*mobile.App, []mobile.Patch) {
	t.Helper()
	o.Width, o.Height = 402, 778
	a, err := mobile.New(o)
	if err != nil {
		t.Fatal(err)
	}
	p, err := a.Mount(props)
	if err != nil {
		t.Fatal(err)
	}
	return a, p
}

// TestEnginesMatch runs the same flow with the compiled bundle and with
// the bundle in QuickJS: every step must make the same patches.
func TestEnginesMatch(t *testing.T) {
	props := Props(3, 1000, "todos")
	goApp, goP := newApp(t, Options(), props)
	qjApp, qjP := newApp(t, quickJS(t), props)
	defer qjApp.Close()
	same := func(step string, a, b []mobile.Patch) {
		t.Helper()
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if string(ja) != string(jb) {
			t.Fatalf("%s: the engines' patches differ:\ncompiled %d bytes: %.400s\nQuickJS  %d bytes: %.400s", step, len(ja), ja, len(jb), jb)
		}
		if len(a) == 0 && step != "scroll back" {
			t.Fatalf("%s: no patches", step)
		}
	}
	same("mount", goP, qjP)
	event := func(step, kind, label, typ, detail string) {
		t.Helper()
		id := find(t, goApp, kind, label)
		if id2 := find(t, qjApp, kind, label); id2 != id {
			t.Fatalf("%s: %s %q is node %d in Go, %d in QuickJS", step, kind, label, id, id2)
		}
		a, err := goApp.Event(id, typ, detail)
		if err != nil {
			t.Fatal(err)
		}
		b, err := qjApp.Event(id, typ, detail)
		if err != nil {
			t.Fatal(err)
		}
		same(step, a, b)
	}
	event("type", "input", "Was ist zu tun?", "input", `{"value":"Milch"}`)
	event("add", "button", "Hinzufügen", "click", "")
	event("type again", "input", "Was ist zu tun?", "input", `{"value":"Brot"}`)
	event("enter", "input", "Was ist zu tun?", "keydown", `{"key":"Enter"}`)
	event("filter done", "button", "Erledigt", "click", "")
	event("filter all", "button", "Alle", "click", "")
	event("rows tab", "button", "1000 Zeilen", "click", "")
	event("note", "input", "Notiz", "input", `{"value":"abc"}`)
	box := find(t, goApp, "check", "")
	on := goApp.Views()[fmt.Sprintf("e%d", box)].Checked
	event("tick", "check", "", "change", fmt.Sprintf(`{"checked":%v}`, !on))
	scroller := 0
	for _, v := range goApp.Views() {
		if v.Kind == "scroll" {
			scroller = v.Node
		}
	}
	same("scroll", goApp.Scroll(scroller, 0, 9000), qjApp.Scroll(scroller, 0, 9000))
	same("scroll back", goApp.Scroll(scroller, 0, 0), qjApp.Scroll(scroller, 0, 0))
	event("todos tab", "button", "Todos", "click", "")
}

// TestNodesBounded adds and deletes todos: the nodes the app keeps (Go's
// mirror of the tree) must not grow with them.
func TestNodesBounded(t *testing.T) {
	a, _ := newApp(t, Options(), Props(3, 10, "todos"))
	input := find(t, a, "input", "Was ist zu tun?")
	cycle := func() {
		if _, err := a.Event(input, "input", `{"value":"x"}`); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Event(find(t, a, "button", "Hinzufügen"), "click", ""); err != nil {
			t.Fatal(err)
		}
		// The new todo is last; its × is the last delete button.
		del := 0
		for _, v := range a.Views() {
			if v.Kind == "button" && v.Label == "×" && v.Node > del {
				del = v.Node
			}
		}
		if del == 0 {
			t.Fatal("no delete button")
		}
		if _, err := a.Event(del, "click", ""); err != nil {
			t.Fatal(err)
		}
	}
	cycle()
	before := a.Nodes()
	for range 50 {
		cycle()
	}
	if after := a.Nodes(); after > before+5 {
		t.Fatalf("the app keeps %d nodes after 50 adds and deletes, %d before", after, before)
	}
}

// BenchmarkEngines compares the compiled bundle with QuickJS.
func BenchmarkEngines(b *testing.B) {
	for _, eng := range []string{"go", "quickjs"} {
		opts := func() mobile.Options {
			if eng == "go" {
				return Options()
			}
			return quickJS(b)
		}
		b.Run("toggle500/"+eng, func(b *testing.B) {
			a, _ := newApp(b, opts(), Props(500, 10, "todos"))
			check := 0
			for _, v := range a.Views() {
				if v.Kind == "button" && (v.Label == "" || v.Label == "✓") {
					check = v.Node
					break
				}
			}
			for b.Loop() {
				if _, err := a.Event(check, "click", ""); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("type1000/"+eng, func(b *testing.B) {
			a, _ := newApp(b, opts(), Props(3, 1000, "rows"))
			note := find(b, a, "input", "Notiz")
			i := 0
			for b.Loop() {
				i++
				if _, err := a.Event(note, "input", fmt.Sprintf(`{"value":"%d"}`, i)); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("mount500/"+eng, func(b *testing.B) {
			for b.Loop() {
				a, _ := newApp(b, opts(), Props(500, 10, "todos"))
				a.Close()
			}
		})
	}
}
