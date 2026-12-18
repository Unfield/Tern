package js

import (
	"strings"
	"testing"
)

// TestCatchGoPanics: with CatchGoPanics, what compiled code can't do is
// an InternalError that catch sees; without it, the panic goes on (server
// rendering then falls back to the engine).
func TestCatchGoPanics(t *testing.T) {
	body := func() (int, Value) { panic(NotSupported("BigFeature")) }
	r := NewRealm()
	func() {
		defer func() {
			if _, ok := recover().(*Unsupported); !ok {
				t.Fatal("without CatchGoPanics, Unsupported should go on")
			}
		}()
		r.Try(body, func(Value) (int, Value) { return CtlNone, nil }, nil)
	}()

	r.CatchGoPanics = true
	var caught Value
	r.Try(body, func(v Value) (int, Value) { caught = v; return CtlNone, nil }, nil)
	if got := ToDisplay(caught); got != "InternalError: js: not supported natively: BigFeature" {
		t.Fatalf("caught %s", got)
	}
	// A Go runtime error carries Go's stack.
	r.Try(func() (int, Value) {
		var s []int
		i := 3
		return CtlNone, float64(s[i]) // index out of range
	}, func(v Value) (int, Value) { caught = v; return CtlNone, nil }, nil)
	if s, _ := caught.(*Object).Get("stack").(string); !strings.Contains(s, "goroutine") {
		t.Fatalf("stack %q", s)
	}
	// A rejection, for code in a promise job.
	p, _ := r.Global.Get("Promise").(*Object)
	pr := p.Get("resolve").(*Object).invoke(p, 1.0).(*Object)
	var reason Value
	Call(pr.Get("then"), pr, r.NewFunction("", 1, func(Value, []Value) Value { panic(NotSupported("in a job")) }))
	r.RunJobs()
	for _, v := range r.UnhandledRejections() {
		reason = v
	}
	if !strings.Contains(ToDisplay(reason), "in a job") {
		t.Fatalf("rejection %v", ToDisplay(reason))
	}
}
