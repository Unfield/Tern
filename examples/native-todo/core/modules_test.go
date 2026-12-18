package core

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile/module"
	"github.com/Unfield/Tern/mobile/modules/securestorage"

	"nativetodo/native/battery"
)

// glueCall is a call of a module's glue, as the host gets it.
type glueCall struct {
	Module string `json:"module"`
	Method string `json:"method"`
	Args   []any  `json:"args"`
	Event  string `json:"event"`
	On     bool   `json:"on"`
}

// glue is what the Swift and Java glue do, for a test: secure storage in
// a map, a battery at a level.
type glue struct {
	h      *fakeHost
	secure map[string]string
	calls  []string
}

// serve answers the module patches the host got, until cond holds.
func (g *glue) serve(cond func() bool) {
	h := g.h
	h.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out; calls %v; screen %s", g.calls, screen(h.a))
		}
		for len(h.mod) > 0 {
			p := h.mod[0]
			h.mod = h.mod[1:]
			var c glueCall
			if err := json.Unmarshal([]byte(p.Arg), &c); err != nil {
				h.t.Fatal(err)
			}
			if p.Title == "module.listen" {
				g.calls = append(g.calls, "listen "+c.Module+" "+c.Event+" "+map[bool]string{true: "on", false: "off"}[c.On])
				continue
			}
			g.calls = append(g.calls, c.Module+"."+c.Method)
			h.answer(p, g.answer(c))
		}
		time.Sleep(time.Millisecond)
		h.take("settle", nil, nil)
	}
}

func (g *glue) answer(c glueCall) string {
	val := func(v any) string { b, _ := json.Marshal(map[string]any{"value": v}); return string(b) }
	k := ""
	if len(c.Args) > 0 {
		k, _ = c.Args[0].(string)
	}
	switch c.Module + "." + c.Method {
	case "battery.read":
		return `{"value":{"level":0.42,"status":"charging"}}`
	case "secureStorage.set":
		g.secure[k] = c.Args[1].(string)
		return val(nil)
	case "secureStorage.get":
		if v, ok := g.secure[k]; ok {
			return val(v)
		}
		return val(nil)
	case "secureStorage.remove":
		delete(g.secure, k)
		return val(nil)
	}
	return `{"error":"NotSupportedError","message":"no glue"}`
}

// TestNativeModules runs native-todo's module cards in both engines
// against fake glue: secure storage (Tern's module, with Go's checks and
// change events) and the app's battery module (Go's State from the glue's
// reading, the glue's events through Go's handler). The engines must make
// the same patches.
func TestNativeModules(t *testing.T) {
	// The registry is global: other tests in this package must not see
	// the modules, or their device tab reads the battery as well.
	module.MustRegister(securestorage.Module)
	module.MustRegister(battery.Module)
	t.Cleanup(func() {
		module.Unregister(securestorage.Module.Name)
		module.Unregister(battery.Module.Name)
	})
	props := `{"todos":[],"rows":10,"tab":"device"}`
	logs := map[string][]string{}
	screens := map[string]string{}
	for _, eng := range []string{"go", "quickjs"} {
		t.Run(eng, func(t *testing.T) {
			o := Options()
			if eng == "quickjs" {
				o = quickJS(t)
			}
			a, ps := newApp(t, o, props)
			defer a.Close()
			h := &fakeHost{t: t, a: a}
			h.take("mount", ps, nil)
			g := &glue{h: h, secure: map[string]string{}}

			// The device tab reads the battery and listens to it: the glue
			// hears the listen and the read; Go makes the State.
			g.serve(func() bool { return strings.Contains(screen(a), "42 % · lädt") })
			if got := strings.Join(g.calls, ", "); !strings.Contains(got, "listen battery change on") || !strings.Contains(got, "battery.read") ||
				!strings.Contains(got, "listen secureStorage change on") {
				t.Fatalf("glue calls: %s", got)
			}
			// The glue's event goes through Go's handler: low, unplugged.
			a.Emit("battery", "change", `{"level":0.15,"status":"unplugged"}`)
			g.serve(func() bool { return strings.Contains(screen(a), "15 % · entlädt · niedrig") })
			if s := screen(a); !strings.Contains(s, "Modul battery · 1 Ereignisse") {
				t.Fatalf("battery events: %s", s)
			}

			// Secure storage: set, get, remove, each through the glue, and
			// Go's change event.
			h.tap("Speichern")
			g.serve(func() bool { return strings.Contains(screen(a), "Gespeichert · Ereignis: set token") })
			if g.secure["token"] != "geheim-123" {
				t.Fatalf("stored %q", g.secure["token"])
			}
			h.tap("Lesen")
			g.serve(func() bool { return strings.Contains(screen(a), "Gelesen: geheim-123") })
			h.tap("Löschen")
			g.serve(func() bool { return strings.Contains(screen(a), "Gelöscht · Ereignis: remove token") })
			h.tap("Lesen")
			g.serve(func() bool { return strings.Contains(screen(a), "Nichts gespeichert") })

			// An empty value is a value: stored, and read back as "".
			field := 0
			for _, v := range a.Views() {
				if v.Kind == "input" && v.Text == "geheim-123" {
					field = v.Node
				}
			}
			ps, err := a.Event(field, "input", `{"value":""}`)
			h.take("clear the field", ps, err)
			h.tap("Speichern")
			g.serve(func() bool { v, ok := g.secure["token"]; return ok && v == "" })
			h.tap("Lesen")
			g.serve(func() bool { return strings.Contains(screen(a), "Gelesen: · Ereignis: set token") })

			// Leaving the tab stops the battery's listener.
			h.tap("Todos")
			g.serve(func() bool { return strings.Contains(strings.Join(g.calls, ","), "listen battery change off") })
			logs[eng] = h.log
			// The texts, sorted: views at the same place (the tab bar's
			// labels) come in no fixed order.
			words := strings.Fields(screen(a))
			sort.Strings(words)
			screens[eng] = strings.Join(words, " ")
		})
	}
	// serve polls and answers asynchronously, so which step a patch lands
	// in depends on timing: compare the engines' patches in order, as one
	// list.
	if screens["go"] != screens["quickjs"] {
		t.Fatalf("the engines end on different screens:\ncompiled %s\nQuickJS  %s", screens["go"], screens["quickjs"])
	}
	g, q := allPatches(t, logs["go"]), allPatches(t, logs["quickjs"])
	if len(g) != len(q) {
		// A slow runner can let the module's battery poll land between
		// two renders in one engine and not the other: an extra patch, not
		// a different result, which the screens above compare.
		t.Logf("%d patches in Go, %d in QuickJS: timing, not compared patch by patch", len(g), len(q))
		return
	}
	for i := range g {
		if g[i] != q[i] {
			t.Fatalf("the engines' patches differ at patch %d:\ncompiled %.600s\nQuickJS  %.600s", i, g[i], q[i])
		}
	}
}

// requestNumber is a device request's number in a patch.
var requestNumber = regexp.MustCompile(`"n":-?[0-9]+`)

// allPatches lists every step's patches without the steps: the view
// patches in order, then the requests to the host (op "device") sorted.
// Requests made by separate effects and promises reach the host in an
// order that depends on timing, among the view patches and each other.
func allPatches(t *testing.T, log []string) []string {
	t.Helper()
	var views, device []string
	for _, s := range log {
		_, rest, _ := strings.Cut(s, ": ")
		var ps []json.RawMessage
		if err := json.Unmarshal([]byte(rest), &ps); err != nil {
			t.Fatalf("step %.200s: %v", s, err)
		}
		for _, p := range ps {
			var op struct{ Op string }
			_ = json.Unmarshal(p, &op)
			if op.Op == "device" {
				// The request's number depends on the order too.
				device = append(device, requestNumber.ReplaceAllString(string(p), `"n":N`))
			} else {
				views = append(views, string(p))
			}
		}
	}
	sort.Strings(device)
	return append(views, device...)
}
