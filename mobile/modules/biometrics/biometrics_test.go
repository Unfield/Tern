package biometrics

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
	method string
	args   []any
}

func (g *glue) Native(_ context.Context, _, method string, args []any) (json.RawMessage, error) {
	g.method, g.args = method, args
	if g.err != nil {
		return nil, g.err
	}
	return json.Marshal(g.answer)
}

func (g *glue) Emit(string, string, any) {}
func (g *glue) DataDir() string          { return "" }

func call(t *testing.T, g *glue, fn string, args ...any) (string, error) {
	t.Helper()
	r, err := module.DescribeModule(Module)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Funcs) != 2 {
		t.Fatalf("described %+v", r.Funcs)
	}
	module.Unregister(Module.Name)
	if err := module.Register(Module); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { module.Unregister(Module.Name) })
	raw, _ := json.Marshal(args)
	out, err := module.Lookup(Module.Name).Call(module.NewCtx(context.Background(), Module.Name, g), fn, raw)
	return string(out), err
}

func TestAvailability(t *testing.T) {
	for _, c := range []struct {
		answer Availability
		want   string
	}{
		{Availability{Kind: "faceId", Available: true, Reason: "lockedOut", Passcode: true}, `{"kind":"faceId","available":true,"passcode":true}`},
		{Availability{Kind: "fingerprint", Reason: "notEnrolled"}, `{"kind":"fingerprint","available":false,"reason":"notEnrolled","passcode":false}`},
		{Availability{Kind: "eyeball"}, `{"kind":"none","available":false,"reason":"notSupported","passcode":false}`},
	} {
		out, err := call(t, &glue{answer: c.answer}, "availability")
		if err != nil || out != c.want {
			t.Errorf("%+v: %s, %v; want %s", c.answer, out, err, c.want)
		}
	}
}

func TestAuthenticate(t *testing.T) {
	g := &glue{}
	if _, err := call(t, g, "authenticate", map[string]any{"reason": "Unlock the vault", "passcode": true}); err != nil {
		t.Fatal(err)
	}
	if o, ok := g.args[0].(Options); g.method != "authenticate" || !ok || o.Reason != "Unlock the vault" || !o.Passcode {
		t.Errorf("glue got %s %#v", g.method, g.args)
	}
	if _, err := call(t, &glue{}, "authenticate", map[string]any{}); err == nil || !strings.Contains(err.Error(), "give a reason") {
		t.Errorf("no reason: %v", err)
	}
	if _, err := call(t, &glue{}, "authenticate", map[string]any{"reason": strings.Repeat("x", MaxText+1)}); err == nil {
		t.Error("a long reason passed")
	}
	// The glue's outcomes keep their names; others become OperationError.
	for name, want := range map[string]string{"AbortError": "AbortError", "LockedOutError": "LockedOutError", "WeirdError": "OperationError"} {
		_, err := call(t, &glue{err: &module.Error{Name: name, Message: "m"}}, "authenticate", map[string]any{"reason": "r"})
		var e *module.Error
		if !errors.As(err, &e) || e.Name != want {
			t.Errorf("%s: %v, want %s", name, err, want)
		}
	}
}
