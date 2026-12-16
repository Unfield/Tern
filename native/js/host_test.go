package js

import (
	"testing"
	"time"
)

func TestRunawayRecursion(t *testing.T) {
	var f *Object
	f = tr.NewFunction("f", 0, func(Value, []Value) Value { return Call(f, Undefined) })
	err := catch(func() { Call(f, Undefined) })
	if err == nil || err.Kind != "RangeError" {
		t.Fatalf("got %v, want a RangeError", err)
	}
	if tr.depth != 0 {
		t.Fatalf("depth is %d after the error", tr.depth)
	}
}

func TestInterrupt(t *testing.T) {
	rt := NewRealm()
	loop := rt.NewFunction("loop", 0, func(Value, []Value) Value {
		for {
			rt.Tick()
		}
	})
	done := make(chan any)
	go func() {
		defer func() { done <- recover() }()
		Call(loop, Undefined)
	}()
	time.Sleep(10 * time.Millisecond)
	rt.Interrupt()
	select {
	case r := <-done:
		if r != any(ErrInterrupted) {
			t.Fatalf("got %v, want ErrInterrupted", r)
		}
	case <-time.After(time.Second):
		t.Fatal("the loop didn't stop")
	}
}

func TestHostFunc(t *testing.T) {
	rt := NewRealm()
	var got []any
	rt.HostFunc("host", func(args []any) (any, error) {
		got = args
		return "ok", nil
	})
	out := Call(rt.Global.Get("host"), Undefined, "a", 2.0, 2.5, true, Null)
	if out != "ok" || len(got) != 5 || got[0] != "a" || got[1] != 2 || got[2] != 2.5 || got[3] != true || got[4] != nil {
		t.Fatalf("got %v → %v", got, out)
	}
}

// Recursion that never loops, branching so it never gets deep either,
// still sees an interrupt: calls look at it every so often.
func TestInterruptRecursion(t *testing.T) {
	rt := NewRealm()
	var f *Object
	f = rt.NewFunction("f", 1, func(_ Value, args []Value) Value {
		if n := args[0].(float64); n > 0 {
			Call(f, Undefined, n-1)
			Call(f, Undefined, n-1)
		}
		return Undefined
	})
	done := make(chan any)
	go func() {
		defer func() { done <- recover() }()
		Call(f, Undefined, 60.0)
	}()
	time.Sleep(10 * time.Millisecond)
	rt.Interrupt()
	select {
	case r := <-done:
		if r != any(ErrInterrupted) {
			t.Fatalf("got %v, want ErrInterrupted", r)
		}
	case <-time.After(time.Second):
		t.Fatal("the recursion didn't stop")
	}
}

// Exceptions caught in JavaScript leave nothing behind: the calls they
// went through are unwound, so many of them don't add up to a
// RangeError, and the caller's arguments are intact.
func TestThrowUnwinds(t *testing.T) {
	rt := NewRealm()
	thrower := rt.NewFunction("thrower", 1, func(Value, []Value) Value { panic(TypeErrorf("no")) })
	var inner *Object
	inner = rt.NewFunction("inner", 2, func(_ Value, args []Value) Value {
		if n := args[0].(float64); n > 0 {
			return Call(inner, Undefined, n-1, args[1])
		}
		return Call(thrower, Undefined, args[1])
	})
	outer := rt.NewFunction("outer", 2, func(_ Value, args []Value) Value {
		for range MaxDepth {
			rt.Try(func() (int, Value) {
				Call(inner, Undefined, 5.0, "x")
				return CtlNone, nil
			}, func(Value) (int, Value) { return CtlNone, nil }, nil)
		}
		return args[0].(string) + args[1].(string)
	})
	if got := Call(outer, Undefined, "a", "b"); got != "ab" {
		t.Fatalf("got %v, want ab", got)
	}
	if rt.depth != 0 || len(rt.argStack) != 0 {
		t.Fatalf("depth %d, %d arguments left", rt.depth, len(rt.argStack))
	}
	for i, v := range rt.argStack[:cap(rt.argStack)] {
		if v != nil {
			t.Fatalf("argument %d still held: %v", i, v)
		}
	}
}

// A generator left in a try block and resumed deeper in the stack, where
// it throws and catches, unwinds to where it was resumed, not to where it
// entered the try block: the calls in between keep their depth and
// arguments.
func TestGeneratorUnwindsToResume(t *testing.T) {
	rt := NewRealm()
	thrower := rt.NewFunction("thrower", 0, func(Value, []Value) Value { panic(TypeErrorf("no")) })
	gf := rt.NewGeneratorFunction("g", 0, func(Value, []Value) func(*Gen) Value {
		return func(g *Gen) Value {
			_, v := rt.Try(func() (int, Value) {
				g.Yield(1.0)
				Call(thrower, Undefined, "x", "y")
				return CtlNone, nil
			}, func(Value) (int, Value) { return CtlReturn, "caught" }, nil)
			return v
		}
	})
	it := Call(gf, Undefined)
	rt.CallMethod(it, "next")
	var deep *Object
	var seen []int
	deep = rt.NewFunction("deep", 2, func(_ Value, args []Value) Value {
		if n := args[0].(float64); n > 0 {
			return Call(deep, Undefined, n-1, args[1])
		}
		d := rt.depth
		r := rt.CallMethod(it, "next")
		seen = append(seen, d, rt.depth)
		if args[1] != "kept" {
			t.Errorf("argument is %v after the generator", args[1])
		}
		return r
	})
	Call(deep, Undefined, 20.0, "kept")
	if len(seen) != 2 || seen[0] != seen[1] {
		t.Errorf("depth before and after resuming: %v", seen)
	}
	if rt.depth != 0 || len(rt.argStack) != 0 {
		t.Errorf("depth %d, %d arguments left", rt.depth, len(rt.argStack))
	}
}

// Direct calls (Enter and Exit, as compiled code makes them) see
// interrupts and stop runaway recursion as other calls do.
func TestEnterChecks(t *testing.T) {
	rt := NewRealm()
	var direct func(n int)
	direct = func(n int) {
		rt.Enter()
		if n > 0 {
			direct(n - 1)
			direct(n - 1)
		}
		rt.Exit()
	}
	done := make(chan any)
	go func() {
		defer func() { done <- recover() }()
		direct(60)
	}()
	time.Sleep(10 * time.Millisecond)
	rt.Interrupt()
	select {
	case r := <-done:
		if r != any(ErrInterrupted) {
			t.Fatalf("got %v, want ErrInterrupted", r)
		}
	case <-time.After(time.Second):
		t.Fatal("the recursion didn't stop")
	}

	rt = NewRealm()
	var forever func()
	forever = func() {
		rt.Enter()
		forever()
		rt.Exit()
	}
	mark := rt.Mark()
	err := func() (err any) {
		defer func() { err = recover() }()
		forever()
		return nil
	}()
	if th, ok := err.(*Throw); !ok || th.Kind != "RangeError" {
		t.Fatalf("got %v, want a RangeError", err)
	}
	rt.Unwind(mark)
	if rt.depth != 0 {
		t.Fatalf("depth %d after unwinding", rt.depth)
	}
}
