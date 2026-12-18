package mobile

import (
	"strings"
	"sync"
	"testing"

	"github.com/Unfield/Tern/native/js"
)

// TestRealmLog: in a release build (the compiled bundle), console goes to
// SetLog's function, and so do an unhandled rejection and an error a
// call returns, with its stack.
func TestRealmLog(t *testing.T) {
	var mu sync.Mutex
	var logs []string
	SetLog(func(level, msg string) {
		mu.Lock()
		logs = append(logs, level+" "+msg)
		mu.Unlock()
	})
	defer SetLog(nil)

	r := js.NewRealm()
	SetupRealm(r)
	app := r.NewPlainObject()
	app.Set("mount", r.NewFunction("mount", 1, func(js.Value, []js.Value) js.Value {
		// As @ternkit/tern's console polyfill calls it.
		js.Call(r.Global.Get(logName), js.Undefined, "info", "mounted")
		return `{"root":1,"ops":[[0,1,"body"]]}`
	}))
	app.Set("event", r.NewFunction("event", 3, func(_ js.Value, args []js.Value) js.Value {
		if js.ToNumber(args[0]) == 2 {
			panic(js.TypeErrorf("handler nope"))
		}
		// An async handler that failed, and nothing handled it.
		reject := r.Global.Get("Promise").(*js.Object).Get("reject")
		js.Call(reject, r.Global.Get("Promise"), js.TypeErrorf("async nope").In(r))
		return "[]"
	}))
	app.Set("flush", r.NewFunction("flush", 0, func(js.Value, []js.Value) js.Value { return "[]" }))
	r.Global.Set(AppGlobal, app)

	b := NewBridge(Options{Bundle: func() *js.Realm { return r }})
	if _, err := b.Start(300, 400, "{}"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Event(1, "click", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Event(2, "click", ""); err == nil {
		t.Fatal("the handler didn't fail")
	}
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(logs, "\n")
	for _, want := range []string{"info mounted", "error click handler (node 1): Uncaught (in promise) TypeError: async nope", "error click handler (node 2): TypeError: handler nope"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in the log:\n%s", want, all)
		}
	}
}
