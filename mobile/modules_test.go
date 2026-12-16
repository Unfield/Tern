package mobile

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile/module"
)

var echoModule = &module.Module{
	Name: "echo",
	Setup: func(s *module.Setup) {
		// ask calls the glue and returns its answer with a prefix.
		s.Func("ask", func(c *module.Ctx, q string) (string, error) {
			var a string
			if err := c.NativeInto(&a, "ask", q); err != nil {
				return "", err
			}
			c.Emit("asked", q)
			return "glue says " + a, nil
		})
		s.Func("void", func() {})
		s.Event("asked", "")
		s.Event("raw", 0)
		s.Handle("raw", func(c *module.Ctx, v json.RawMessage) {
			var n int
			_ = json.Unmarshal(v, &n)
			c.Emit("raw", n*2)
		})
	},
}

// waitEvents drains r until it has n events.
func waitEvents(t *testing.T, r *runtime, n int) []hostEvent {
	t.Helper()
	var out []hostEvent
	deadline := time.Now().Add(2 * time.Second)
	for len(out) < n {
		if time.Now().After(deadline) {
			t.Fatalf("%d events, want %d: %+v", len(out), n, out)
		}
		out = append(out, r.drain()...)
		time.Sleep(time.Millisecond)
	}
	return out
}

// TestModuleCalls: a call runs on a goroutine, its glue call becomes a
// device patch, the host's answer reaches the waiting goroutine, and the
// result settles the app's request; events reach listeners only.
func TestModuleCalls(t *testing.T) {
	module.MustRegister(echoModule)
	defer module.Unregister("echo")
	r := newRuntime(nil, "", nil)
	defer r.close()

	// Nobody listens to asked yet: the event is dropped.
	if _, err := r.call([]any{"module", 7, "echo", "ask", `["hi"]`}); err != nil {
		t.Fatal(err)
	}
	evs := waitEvents(t, r, 1)
	p := nativePatch(evs[0])
	if p.Op != "device" || p.Title != "module" || p.N >= 0 || p.Arg != `{"args":["hi"],"method":"ask","module":"echo"}` {
		t.Fatalf("glue call %+v", p)
	}
	r.answer(p.N, `{"value":"hello"}`)
	evs = waitEvents(t, r, 1)
	if evs[0].Kind != deviceEvent || evs[0].ID != 7 || evs[0].Body != `{"value":"glue says hello"}` {
		t.Fatalf("result %+v", evs)
	}

	// Listening: the first listener tells the glue, events come.
	_, _ = r.call([]any{"module.listen", "echo", "asked", true})
	_, _ = r.call([]any{"module.listen", "echo", "asked", true})
	evs = waitEvents(t, r, 1)
	if p := nativePatch(evs[0]); p.Title != "module.listen" || p.Arg != `{"event":"asked","module":"echo","on":true}` {
		t.Fatalf("listen %+v", p)
	}
	_, _ = r.call([]any{"module", 8, "echo", "ask", `["again"]`})
	p = nativePatch(waitEvents(t, r, 1)[0])
	r.answer(p.N, `{"value":"yes"}`)
	evs = waitEvents(t, r, 2)
	if evs[0].Kind != moduleEvent || evs[0].Body != `{"event":"asked","module":"echo","value":"again"}` || evs[1].ID != 8 {
		t.Fatalf("event and result %+v", evs)
	}

	// A glue error keeps its name; a function without a result is undefined.
	_, _ = r.call([]any{"module", 9, "echo", "ask", `["x"]`})
	p = nativePatch(waitEvents(t, r, 1)[0])
	r.answer(p.N, `{"error":"NotAllowedError","message":"no"}`)
	if evs := waitEvents(t, r, 1); evs[0].Body != `{"error":"NotAllowedError","message":"no"}` {
		t.Fatalf("glue error %+v", evs)
	}
	_, _ = r.call([]any{"module", 10, "echo", "void", `[]`})
	if evs := waitEvents(t, r, 1); evs[0].Body != `{}` {
		t.Fatalf("void %+v", evs)
	}
	_, _ = r.call([]any{"module", 11, "nope", "x", `[]`})
	if evs := waitEvents(t, r, 1); !strings.Contains(evs[0].Body, `"error":"NotSupportedError"`) || !strings.Contains(evs[0].Body, "mobile.modules") {
		t.Fatalf("unknown module %+v", evs)
	}

	// The glue's event through the module's Go handler.
	_, _ = r.call([]any{"module.listen", "echo", "raw", true})
	waitEvents(t, r, 1)
	r.glueEmit("echo", "raw", "21")
	if evs := waitEvents(t, r, 1); evs[0].Body != `{"event":"raw","module":"echo","value":42}` {
		t.Fatalf("handled %+v", evs)
	}

	// The last listener going tells the glue.
	_, _ = r.call([]any{"module.listen", "echo", "asked", false})
	if evs := r.drain(); len(evs) != 0 {
		t.Fatalf("one listener is left: %+v", evs)
	}
	_, _ = r.call([]any{"module.listen", "echo", "asked", false})
	if evs := waitEvents(t, r, 1); !strings.Contains(evs[0].Body, `"on":false`) {
		t.Fatalf("unlisten %+v", evs)
	}
}

// TestModuleCallEnds: a call waiting for the glue ends with the app.
func TestModuleCallEnds(t *testing.T) {
	r := newRuntime(nil, "", nil)
	done := make(chan error, 1)
	go func() {
		_, err := r.Native(r.ctx, "echo", "ask", []any{})
		done <- err
	}()
	waitEvents(t, r, 1)
	r.close()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("no error")
		}
		if ae := errorAnswer(err); !strings.Contains(ae, "AbortError") {
			t.Errorf("as an answer: %s", ae)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the call is still waiting")
	}
}
