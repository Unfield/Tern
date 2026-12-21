package qrscanner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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
	return callFn(t, g, "scan", args...)
}

func callFn(t *testing.T, g *glue, fn string, args ...any) (string, error) {
	t.Helper()
	module.Unregister(Module.Name)
	if err := module.Register(Module); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { module.Unregister(Module.Name) })
	raw, _ := json.Marshal(args)
	out, err := module.Lookup(Module.Name).Call(module.NewCtx(context.Background(), Module.Name, g), fn, raw)
	return string(out), err
}

func name(err error) string {
	var e *module.Error
	if errors.As(err, &e) {
		return e.Name
	}
	return ""
}

func TestScan(t *testing.T) {
	g := &glue{answer: "https://chat.keel.run/?server=m.example.org"}
	out, err := call(t, g)
	if err != nil || out != `"https://chat.keel.run/?server=m.example.org"` {
		t.Fatalf("scan = %s, %v", out, err)
	}
	o, ok := g.args[0].(*Options)
	if !ok || o.Prompt == "" || o.Cancel != "Cancel" {
		t.Errorf("defaults not filled in: %#v", g.args[0])
	}

	g = &glue{answer: "x"}
	if _, err := call(t, g, map[string]any{"prompt": "Scan the invite", "cancel": "Abbrechen"}); err != nil {
		t.Fatal(err)
	}
	if o := g.args[0].(*Options); o.Prompt != "Scan the invite" || o.Cancel != "Abbrechen" {
		t.Errorf("options sent as %#v", o)
	}
}

// TestClosed: closing the scanner is null, not an error.
func TestClosed(t *testing.T) {
	out, err := call(t, &glue{answer: nil})
	if err != nil || out != "null" {
		t.Fatalf("scan = %s, %v", out, err)
	}
}

func TestErrors(t *testing.T) {
	for _, n := range Errors {
		_, err := call(t, &glue{err: &module.Error{Name: n, Message: "m"}})
		if name(err) != n {
			t.Errorf("%s came back as %v", n, err)
		}
	}
	_, err := call(t, &glue{err: &module.Error{Name: "SomethingElse"}})
	if name(err) != "OperationError" {
		t.Errorf("another name: %v", err)
	}
	g := &glue{}
	_, err = call(t, g, map[string]any{"prompt": strings.Repeat("x", MaxText+1)})
	if name(err) != "TypeError" || g.called {
		t.Errorf("a long prompt: %v, glue called %v", err, g.called)
	}
	_, err = call(t, &glue{answer: strings.Repeat("x", MaxResult+1)})
	if name(err) != "OperationError" {
		t.Errorf("a huge result: %v", err)
	}
}

func TestAvailability(t *testing.T) {
	for _, c := range []struct {
		glue *glue
		want string
	}{
		{&glue{answer: map[string]any{"available": true}}, `{"available":true}`},
		{&glue{answer: map[string]any{"available": true, "reason": "noCamera"}}, `{"available":true}`},
		{&glue{answer: map[string]any{"available": false, "reason": "noCamera"}}, `{"available":false,"reason":"noCamera"}`},
		{&glue{answer: map[string]any{"available": false, "reason": "odd"}}, `{"available":false,"reason":"notSupported"}`},
		// Glue without the function (an older host) is a platform
		// without a scanner.
		{&glue{err: &module.Error{Name: "NotSupportedError"}}, `{"available":false,"reason":"notSupported"}`},
	} {
		out, err := callFn(t, c.glue, "availability")
		if err != nil || out != c.want {
			t.Errorf("availability = %s, %v; want %s", out, err, c.want)
		}
	}
}
