package dev_test

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Unfield/Tern/internal/nativeapp"
	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
)

// bundle is a tiny app as createNativeApp installs it: a <p> with text,
// which a click changes, after a microtask.
func bundle(text string) string {
	return `
let n = 0;
globalThis.app = {
	mount(props) {
		console.log('mount', JSON.parse(props));
		return JSON.stringify({ root: 1, ops: [[0, 1, 'body'], [0, 2, 'p'], [1, 3, ` + "`" + text + "`" + `], [4, 2, 3, 0], [4, 1, 2, 0], [9, 2, 'click']] });
	},
	event(id, type) {
		let ops = [];
		queueMicrotask(() => { n++ });
		ops.push([6, 3, ` + "`" + text + "`" + ` + ' ' + (n + 1)]);
		return JSON.stringify(ops);
	},
};
`
}

func TestEngine(t *testing.T) {
	var logs []string
	e, err := dev.NewEngine(bundle("hi"), "", func(level, msg string) { logs = append(logs, level+" "+msg) })
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	a, err := mobile.New(mobile.Options{Engine: func() (mobile.Engine, error) { return e, nil }, Width: 300, Height: 400})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Mount(`{"x":1}`); err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0] != `info mount {"x":1}` {
		t.Fatalf("console: %q", logs)
	}
	for i := 1; i <= 2; i++ {
		ps, err := a.Event(2, "click", "")
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(ps)
		if want := `"s":"hi ` + string(rune('0'+i)) + `"`; !strings.Contains(string(b), want) {
			t.Fatalf("click %d: %s, want %s (the microtask ran)", i, b, want)
		}
	}
}

// TestErrorMapped throws in a bundle with a source map: the error names
// the component's file and line.
func TestErrorMapped(t *testing.T) {
	js := "globalThis.app = {\n mount() {\n  throw new TypeError('nope');\n },\n};\n"
	// Line 3 (index 2), column 2 of app.js is line 12, column 4 of src/App.svelte.
	sm := `{"version":3,"sources":["../../src/App.svelte"],"names":[],"mappings":";;EAWI"}`
	e, err := dev.NewEngine(js, sm, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_, err = e.Call("mount", "{}")
	var se *mobile.ScriptError
	if !errors.As(err, &se) {
		t.Fatalf("%T %v", err, err)
	}
	if se.Message != "TypeError: nope" || se.File != "src/App.svelte" || se.Line != 12 {
		t.Fatalf("%+v", *se)
	}
	if f := dev.Format(err); !strings.Contains(f, "src/App.svelte:12:") {
		t.Fatalf("formatted: %s", f)
	}
}

func TestSourceMapLookup(t *testing.T) {
	// Two lines: "AAAA,IAAI" maps columns 0 and 4 of line 1; ";AACA" line 2.
	m, err := dev.ParseSourceMap([]byte(`{"version":3,"sources":["a.js"],"mappings":"AAAA,IAAI;AACA"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ line, col, wantLine, wantCol int }{
		{1, 1, 1, 1}, {1, 3, 1, 1}, {1, 5, 1, 5}, {1, 30, 1, 5}, {2, 1, 2, 5},
	} {
		_, l, col, ok := m.Lookup(c.line, c.col)
		if !ok || l != c.wantLine || col != c.wantCol {
			t.Errorf("%d:%d -> %d:%d %v, want %d:%d", c.line, c.col, l, col, ok, c.wantLine, c.wantCol)
		}
	}
	if _, _, _, ok := m.Lookup(3, 1); ok {
		t.Error("line 3 isn't mapped")
	}
}

// TestHostReload runs the dev protocol end to end: the dev host starts
// with the server's bundle, hears about a new one, reloads it, shows a
// failed build, and reports the reload's time.
func TestHostReload(t *testing.T) {
	srv := nativeapp.NewServer(json.RawMessage(`{"from":"tern.json"}`))
	var mu sync.Mutex
	var logs []dev.LogEntry
	srv.OnLog = func(e dev.LogEntry) { mu.Lock(); logs = append(logs, e); mu.Unlock() }
	ts := httptest.NewServer(srv)
	defer ts.Close()
	srv.Update(bundle("one"), "", "p { margin: 0 }")

	h := dev.NewHost(ts.URL, nil)
	defer h.Close()
	out, err := h.Start(300, 400, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"s":"one"`) {
		t.Fatalf("start: %.300s", out)
	}
	changed := make(chan struct{}, 4)
	h.Watch(func() { changed <- struct{}{} })
	wait := func() {
		t.Helper()
		select {
		case <-changed:
		case <-time.After(5 * time.Second):
			t.Fatal("no change notification")
		}
	}
	wait() // on connecting
	if out, err := h.Reload(); err != nil || out != "[]" {
		t.Fatalf("reload of the same version: %q %v", out, err)
	}

	srv.Building()
	srv.Update(bundle("two"), "", "p { margin: 0 }")
	wait()
	out, err = h.Reload()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, `[{"op":"reset"}`) || !strings.Contains(out, `"s":"two"`) {
		t.Fatalf("reload: %.300s", out)
	}
	h.Shown(3)

	srv.Fail("src/App.svelte:3:1\nUnexpected token")
	wait()
	if _, err := h.Reload(); err == nil || !strings.Contains(err.Error(), "Unexpected token") {
		t.Fatalf("a failed build: %v", err)
	}
	// The app still runs.
	if _, err := h.Event(2, "click", ""); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		var got *dev.LogEntry
		for i := range logs {
			if logs[i].Level == "reload" {
				got = &logs[i]
			}
		}
		mu.Unlock()
		if got != nil {
			if got.Version != 2 || got.Millis["total"] != 3 {
				t.Fatalf("reload report: %+v", *got)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no reload report: %+v", logs)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestRandom: the bundle's top-level code has crypto's random source.
func TestRandom(t *testing.T) {
	js := "const r = __tern_random(8);\nglobalThis.app = { mount() { return JSON.stringify({ root: 1, ops: [[0, 1, 'body'], [0, 2, 'p'], [1, 3, String(r.length) + ' ' + /^[0-9a-f]+$/.test(r)], [4, 2, 3, 0], [4, 1, 2, 0]] }); } };\n"
	e, err := dev.NewEngine(js, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	a, err := mobile.New(mobile.Options{Engine: func() (mobile.Engine, error) { return e, nil }, Width: 300, Height: 400})
	if err != nil {
		t.Fatal(err)
	}
	ps, err := a.Mount("{}")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(ps); !strings.Contains(string(b), `"16 true"`) {
		t.Fatalf("mount: %s", b)
	}
}
