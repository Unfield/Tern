package authsession

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Unfield/Tern/mobile/module"
)

// glue answers as a platform's glue would: with answer, or with err.
type glue struct {
	answer any
	err    error
	args   []any
	called bool
}

func (g *glue) Native(_ context.Context, _, _ string, args []any) (json.RawMessage, error) {
	g.called, g.args = true, args
	if g.err != nil {
		return nil, g.err
	}
	return json.Marshal(g.answer)
}

func (g *glue) Emit(string, string, any) {}
func (g *glue) DataDir() string          { return "" }

func call(t *testing.T, g *glue, args ...any) (string, error) {
	t.Helper()
	module.Unregister(Module.Name)
	if err := module.Register(Module); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { module.Unregister(Module.Name) })
	raw, _ := json.Marshal(args)
	out, err := module.Lookup(Module.Name).Call(module.NewCtx(context.Background(), Module.Name, g), "open", raw)
	return string(out), err
}

func name(err error) string {
	var e *module.Error
	if errors.As(err, &e) {
		return e.Name
	}
	return ""
}

func TestOpen(t *testing.T) {
	g := &glue{answer: "shelf://auth?code=1"}
	out, err := call(t, g, "https://id.example.com/authorize?x=1", "Shelf://", map[string]any{"ephemeral": true})
	if err != nil || out != `"shelf://auth?code=1"` {
		t.Fatalf("open = %s, %v", out, err)
	}
	if g.args[1] != "shelf" {
		t.Errorf("scheme sent as %v", g.args[1])
	}
	if o, ok := g.args[2].(*Options); !ok || !o.Ephemeral {
		t.Errorf("options sent as %#v", g.args[2])
	}

	// Closed without a callback.
	out, err = call(t, &glue{answer: nil}, "http://localhost:8080/login", "shelf")
	if err != nil || out != "null" {
		t.Fatalf("closed = %s, %v", out, err)
	}

	// A callback with another scheme isn't returned.
	if _, err := call(t, &glue{answer: "evil://x"}, "https://id.example.com/", "shelf"); name(err) != "OperationError" {
		t.Errorf("other scheme: %v", err)
	}

	for _, c := range [][2]string{
		{"ftp://example.com/", "shelf"},
		{"/login", "shelf"},
		{"https://example.com/", "https"},
		{"https://example.com/", "1abc"},
		{"https://example.com/", ""},
	} {
		g := &glue{}
		if _, err := call(t, g, c[0], c[1]); name(err) != "TypeError" || g.called {
			t.Errorf("open(%q, %q): %v, glue called %v", c[0], c[1], err, g.called)
		}
	}

	for glueErr, want := range map[string]string{"InvalidStateError": "InvalidStateError", "NotSupportedError": "NotSupportedError", "Weird": "OperationError"} {
		_, err := call(t, &glue{err: &module.Error{Name: glueErr, Message: "m"}}, "https://example.com/", "shelf")
		if name(err) != want {
			t.Errorf("glue %s: %v", glueErr, err)
		}
	}
}
