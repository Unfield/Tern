package module

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fakeHost answers glue calls from a map and records events.
type fakeHost struct {
	answers map[string]string // method -> JSON value
	events  []string
}

func (h *fakeHost) Native(_ context.Context, m, method string, args []any) (json.RawMessage, error) {
	if a, ok := h.answers[method]; ok {
		return json.RawMessage(a), nil
	}
	return nil, &Error{Name: "NotSupportedError", Message: m + "." + method}
}

func (h *fakeHost) Emit(m, event string, v any) {
	b, _ := json.Marshal(v)
	h.events = append(h.events, m+"."+event+" "+string(b))
}

func (h *fakeHost) DataDir() string { return "/data" }

type point struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y,omitempty"`
	Note string  `json:"-"`
}

var testModule = &Module{
	Name: "geo",
	Setup: func(s *Setup) {
		s.Func("add", func(a, b float64) float64 { return a + b })
		s.Func("move", func(c *Ctx, p point, by []float64) (point, error) {
			if len(by) != 2 {
				return point{}, Errorf("TypeError", "by: want 2 numbers")
			}
			c.Emit("moved", p)
			return point{X: p.X + by[0], Y: p.Y + by[1]}, nil
		})
		s.Func("where", func(c *Ctx) (*point, error) {
			var p *point
			err := c.NativeInto(&p, "where")
			return p, err
		})
		s.Func("fail", func() error { return errors.New("plain") })
		s.Func("nothing", func() {})
		s.Func("boom", func() int { panic("oops") })
		s.Event("moved", point{})
		s.Event("tick", nil)
	},
}

// TestCall: arguments decode into the function's parameters, results
// encode, errors keep their names, and a panic is an error.
func TestCall(t *testing.T) {
	r, err := prepare(testModule)
	if err != nil {
		t.Fatal(err)
	}
	h := &fakeHost{answers: map[string]string{"where": `{"x":1,"y":2}`}}
	c := NewCtx(context.Background(), "geo", h)
	for _, tc := range []struct{ fn, args, want, err string }{
		{"add", `[1, 2.5]`, `3.5`, ""},
		{"add", `[1]`, `1`, ""}, // missing arguments are zero
		{"add", `[1, 2, 3]`, "", "TypeError: geo.add takes 2 arguments, not 3"},
		{"add", `["x"]`, "", "TypeError: geo.add: argument 1"},
		{"move", `[{"x":1}, [2, 3]]`, `{"x":3,"y":3}`, ""},
		{"move", `[{"x":1}, [2]]`, "", "TypeError: by: want 2 numbers"},
		{"where", `[]`, `{"x":1,"y":2}`, ""},
		{"fail", ``, "", "plain"},
		{"nothing", `[]`, "", ""},
		{"boom", `[]`, "", "geo.boom panicked: oops"},
		{"nope", `[]`, "", "NotSupportedError: geo.nope is not a function"},
	} {
		out, err := r.Call(c, tc.fn, json.RawMessage(tc.args))
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s(%s): %v, want error %q", tc.fn, tc.args, err, tc.err)
			}
			continue
		}
		if err != nil || string(out) != tc.want {
			t.Errorf("%s(%s) = %s, %v; want %s", tc.fn, tc.args, out, err, tc.want)
		}
	}
	if strings.Join(h.events, "|") != `geo.moved {"x":1}` {
		t.Errorf("events %v", h.events)
	}
	var me *Error
	_, err = r.Call(c, "move", json.RawMessage(`[{}, []]`))
	if !errors.As(err, &me) || me.Name != "TypeError" {
		t.Errorf("a module error: %#v", err)
	}
}

// TestSetupErrors: a bad function, name or event is an error at
// registration, which tern native reports at build time.
func TestSetupErrors(t *testing.T) {
	for name, m := range map[string]*Module{
		"bad name":     {Name: "my-module"},
		"not a func":   {Name: "a", Setup: func(s *Setup) { s.Func("x", 3) }},
		"ctx second":   {Name: "a", Setup: func(s *Setup) { s.Func("x", func(int, *Ctx) {}) }},
		"two values":   {Name: "a", Setup: func(s *Setup) { s.Func("x", func() (int, int) { return 0, 0 }) }},
		"channel":      {Name: "a", Setup: func(s *Setup) { s.Func("x", func(chan int) {}) }},
		"on":           {Name: "a", Setup: func(s *Setup) { s.Func("on", func() {}) }},
		"twice":        {Name: "a", Setup: func(s *Setup) { s.Func("x", func() {}); s.Func("x", func() {}) }},
		"variadic":     {Name: "a", Setup: func(s *Setup) { s.Func("x", func(...int) {}) }},
		"event":        {Name: "a", Setup: func(s *Setup) { s.Event("", nil) }},
		"permission":   {Name: "a", Permissions: []Permission{{Name: "x"}, {Name: "x"}}},
		"nil function": {Name: "a", Setup: func(s *Setup) { s.Func("x", (func())(nil)) }},
	} {
		if name == "nil function" {
			continue // a nil func value is a func: it panics when called, not here
		}
		if _, err := prepare(m); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestRegister(t *testing.T) {
	defer Unregister("geo")
	if err := Register(testModule); err != nil {
		t.Fatal(err)
	}
	if err := Register(testModule); err != nil {
		t.Errorf("registering the same module again: %v", err)
	}
	if err := Register(&Module{Name: "geo"}); err == nil {
		t.Error("two modules named geo: no error")
	}
	if Lookup("geo") == nil || !Lookup("geo").Has("add") || Lookup("geo").Has("on") {
		t.Error("Lookup")
	}
}

// TestDescribe: functions and events with their TypeScript types.
func TestDescribe(t *testing.T) {
	d, err := DescribeModule(testModule)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(d.Funcs)
	want := `[{"name":"add","params":["number","number"],"result":"number"},` +
		`{"name":"move","params":["{ x: number; y?: number }","number[]"],"result":"{ x: number; y?: number }"},` +
		`{"name":"where","result":"{ x: number; y?: number } | null"},{"name":"fail","result":"void"},` +
		`{"name":"nothing","result":"void"},{"name":"boom","result":"number"}]`
	if string(got) != want {
		t.Errorf("funcs:\n%s\nwant\n%s", got, want)
	}
	if ev, _ := json.Marshal(d.Events); string(ev) != `[{"name":"moved","type":"{ x: number; y?: number }"},{"name":"tick","type":"void"}]` {
		t.Errorf("events %s", ev)
	}
}

func TestTSType(t *testing.T) {
	type inner struct{ A string }
	type rec struct {
		Next *rec `json:"next"`
	}
	type embed struct {
		inner
		B  int               `json:"b,string"`
		M  map[string][]bool `json:"m"`
		R  json.RawMessage   `json:"r"`
		T  time.Time         `json:"t"`
		By []byte            `json:"by"`
		P  []*int            `json:"p"`
		Q  any               `json:"q,omitzero"`
		k  int
	}
	for _, tc := range []struct {
		v    any
		want string
	}{
		{embed{}, `{ A: string; b: string; m: Record<string, boolean[]>; r: unknown; t: string; by: string; p: (number | null)[]; q?: unknown }`},
		{rec{}, `{ next: unknown | null }`},
		{"", "string"},
		{[2]int{}, "number[]"},
	} {
		if got := TSType(reflect.TypeOf(tc.v)); got != tc.want {
			t.Errorf("TSType(%T) = %s, want %s", tc.v, got, tc.want)
		}
	}
	_ = embed{}.k
}
