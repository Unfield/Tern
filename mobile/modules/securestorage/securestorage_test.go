package securestorage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Unfield/Tern/mobile/module"
)

// glue is secure storage's glue in a map.
type glue struct {
	items  map[string]string
	calls  int
	events []string
	last   []any
}

func (g *glue) Native(_ context.Context, _, method string, args []any) (json.RawMessage, error) {
	g.calls++
	g.last = args
	k := ""
	if len(args) > 0 {
		k, _ = args[0].(string)
	}
	var v any
	switch method {
	case "set":
		g.items[k] = args[1].(string)
	case "get":
		if s, ok := g.items[k]; ok {
			v = s
		}
	case "remove":
		delete(g.items, k)
	case "keys":
		ks := []string{}
		for k := range g.items {
			ks = append(ks, k)
		}
		v = ks
	case "clear":
		g.items = map[string]string{}
	}
	return json.Marshal(v)
}

func (g *glue) Emit(_, event string, v any) {
	b, _ := json.Marshal(v)
	g.events = append(g.events, event+" "+string(b))
}

func (g *glue) DataDir() string { return "" }

func TestSecureStorage(t *testing.T) {
	r, err := module.DescribeModule(Module)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Funcs) != 5 || r.Funcs[0].Result != "string | null" {
		t.Fatalf("described %+v", r.Funcs)
	}
	module.MustRegister(Module)
	m := module.Lookup("secureStorage")
	g := &glue{items: map[string]string{}}
	c := module.NewCtx(context.Background(), "secureStorage", g)
	call := func(fn, args string) (string, error) {
		out, err := m.Call(c, fn, json.RawMessage(args))
		return string(out), err
	}
	if out, err := call("get", `["token"]`); err != nil || out != "null" {
		t.Fatalf("get of nothing: %s %v", out, err)
	}
	if _, err := call("set", `["token", "s3cret"]`); err != nil {
		t.Fatal(err)
	}
	if out, _ := call("get", `["token"]`); out != `"s3cret"` {
		t.Fatalf("get: %s", out)
	}
	if out, _ := call("keys", `[]`); out != `["token"]` {
		t.Fatalf("keys: %s", out)
	}
	if _, err := call("remove", `["token"]`); err != nil {
		t.Fatal(err)
	}
	if _, err := call("clear", `[]`); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(g.events, "|"); got != `change {"key":"token","op":"set"}|change {"key":"token","op":"remove"}|change {"key":"","op":"clear"}` {
		t.Errorf("events %s", got)
	}
	// Go's checks: the glue never sees these.
	calls := g.calls
	for args, want := range map[string]string{
		`[""]`:         "can't be empty",
		`["a\u0007b"]`: "control characters",
		`["` + strings.Repeat("k", MaxKey+1) + `"]`: "at most 256",
	} {
		if _, err := call("get", args); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("get(%.20s): %v, want %q", args, err, want)
		}
	}
	big, _ := json.Marshal([]string{"k", strings.Repeat("v", MaxValue+1)})
	if _, err := call("set", string(big)); err == nil || !strings.Contains(err.Error(), "QuotaExceededError") {
		t.Errorf("a large value: %v", err)
	}
	if _, err := call("set", `["k", "v", {"passcode": true}]`); err == nil || !strings.Contains(err.Error(), "set biometrics too") {
		t.Errorf("passcode without biometrics: %v", err)
	}
	if g.calls != calls {
		t.Errorf("the glue got %d calls Go should have refused", g.calls-calls)
	}
	// Options reach the glue: what the item needs, the prompt's texts.
	if _, err := call("set", `["vault", "key", {"biometrics": true, "passcode": true}]`); err != nil {
		t.Fatal(err)
	}
	if o, ok := g.last[2].(*SetOptions); !ok || !o.Biometrics || !o.Passcode {
		t.Errorf("set's options: %#v", g.last)
	}
	if _, err := call("get", `["vault", {"reason": "Open the vault", "passcode": true}]`); err != nil {
		t.Fatal(err)
	}
	if o, ok := g.last[1].(*GetOptions); !ok || o.Reason != "Open the vault" || o.Passcode {
		t.Errorf("get's options: %#v", g.last)
	}
}
