// Command record runs the native-todo scenarios through package mobile,
// with the compiled bundle, layout and all, as the Go benchmarks in
// examples/native-todo/core do, and writes the calls mobile makes into
// the app's JavaScript as a trace (package trace). The replays then make
// the same calls in each engine, without layout or a host.
//
// The host functions the app calls (__tern_host) are counted by kind and
// printed: the replays' stub host must cover them.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Unfield/Tern/mobile"

	"nativetodo/core"
	"nativetodo/core/bundle"

	"yardstick/trace"
)

var verbose = flag.Bool("v", false, "print the first host call of each kind and its result")

// rec is an engine that records the calls into it.
type rec struct {
	mobile.Engine
	out   *[]trace.Record
	step  *string
	hosts map[string]int
}

func (r *rec) Call(name string, args ...any) (string, error) {
	s, err := r.Engine.Call(name, args...)
	if err != nil {
		return s, err
	}
	a := make([]any, len(args))
	for i, x := range args {
		if n, ok := x.(int); ok {
			x = float64(n)
		}
		a[i] = x
	}
	*r.out = append(*r.out, trace.Record{Kind: trace.Call, Step: *r.step, Len: len(s), Name: name, Args: a})
	return s, nil
}

func (r *rec) Bind(name string, fn mobile.HostFunc) error {
	return r.Engine.(mobile.HostBinder).Bind(name, func(args []any) (any, error) {
		k, _ := args[0].(string)
		r.hosts[k]++
		v, err := fn(args)
		if *verbose && k != "timer" && r.hosts[k] == 1 {
			fmt.Fprintf(os.Stderr, "host %q -> %#v %v\n", args, v, err)
		}
		return v, err
	})
}

type recorder struct {
	recs  []trace.Record
	step  string
	hosts map[string]int
}

func (rc *recorder) app(props string) *mobile.App {
	rc.recs = append(rc.recs, trace.Record{Kind: trace.Reset})
	o := core.Options()
	o.Bundle = nil
	o.Engine = func() (mobile.Engine, error) {
		e, err := mobile.RealmEngine(bundle.New(nil))
		if err != nil {
			return nil, err
		}
		return &rec{Engine: e, out: &rc.recs, step: &rc.step, hosts: rc.hosts}, nil
	}
	o.Width, o.Height = 402, 778
	a, err := mobile.New(o)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := a.Mount(props); err != nil {
		log.Fatal(err)
	}
	return a
}

func (rc *recorder) settle(a *mobile.App) {
	if _, err := a.Settle(5 * time.Second); err != nil {
		log.Fatal(err)
	}
}

func (rc *recorder) event(a *mobile.App, id int, typ, detail string) {
	if _, err := a.Event(id, typ, detail); err != nil {
		log.Fatal(err)
	}
}

func (rc *recorder) end() { rc.recs = append(rc.recs, trace.Record{Kind: trace.End}) }

func find(a *mobile.App, kind, label string) int {
	vs := a.Views()
	keys := make([]string, 0, len(vs))
	for k := range vs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := vs[k]
		if v.Kind == kind && (label == "" || v.Label == label || v.Hint == label) {
			return v.Node
		}
	}
	log.Fatalf("no %s %q", kind, label)
	return 0
}

func main() {
	out := flag.String("o", "trace.txt", "the trace file to write")
	n := flag.Int("n", 300, "samples per scenario (mount scenarios: n/10)")
	only := flag.String("only", "", "record only these scenarios (comma-separated: mountrows, openrows, toggle500, type1000, delete500)")
	flag.Parse()
	rc := &recorder{hosts: map[string]int{}}
	want := func(s string) bool { return *only == "" || slices.Contains(strings.Split(*only, ","), s) }

	// MountRows: a fresh realm mounts the app on the 1000-row tab (mount),
	// then the rows after the first ones follow, a timer apart (settle).
	// BenchmarkMountRows in examples/native-todo/core.
	for range max(*n/10, 5) {
		if !want("mountrows") {
			break
		}
		rc.step = "mountrows.mount"
		a := rc.app(core.Props(500, 1000, "rows"))
		rc.step = "mountrows.settle"
		rc.settle(a)
		rc.end()
		a.Close()
	}
	rc.step = trace.Untimed

	// OpenRows: from the todos (500) to the 1000-row tab (open, then the
	// rest of the rows: settle), and back (not timed). BenchmarkOpenRows.
	if want("openrows") {
		a := rc.app(core.Props(500, 1000, "todos"))
		rc.settle(a)
		rows, todos := find(a, "button", "1000 Zeilen"), find(a, "button", "Todos")
		for range max(*n/10, 5) {
			rc.step = "openrows.open"
			rc.event(a, rows, "click", "")
			rc.step = "openrows.settle"
			rc.settle(a)
			rc.end()
			rc.step = trace.Untimed
			rc.event(a, todos, "click", "")
			rc.settle(a)
		}
		a.Close()
	}

	// Toggle500: tick a todo in a list of 500. BenchmarkToggle500.
	if want("toggle500") {
		a := rc.app(core.Props(500, 10, "todos"))
		rc.settle(a)
		check := 0
		for _, v := range a.Views() {
			if v.Kind == "button" && (v.Label == "" || v.Label == "✓") {
				check = v.Node
				break
			}
		}
		for range *n {
			rc.step = "toggle500"
			rc.event(a, check, "click", "")
			rc.end()
		}
		rc.step = trace.Untimed
		a.Close()
	}

	// Type1000: type into the note field above the 1000-row list.
	// BenchmarkType1000.
	if want("type1000") {
		a := rc.app(core.Props(3, 1000, "rows"))
		rc.settle(a)
		note := find(a, "input", "Notiz")
		for i := range *n {
			rc.step = "type1000"
			rc.event(a, note, "input", fmt.Sprintf(`{"value":"%d"}`, i+1))
			rc.end()
		}
		rc.step = trace.Untimed
		a.Close()
	}

	// Delete500: delete the first todo of 500 (timed) and add one back
	// (not timed). BenchmarkDelete500.
	if want("delete500") {
		a := rc.app(core.Props(500, 10, "todos"))
		rc.settle(a)
		input := find(a, "input", "Was ist zu tun?")
		add := find(a, "button", "Hinzufügen")
		for range *n {
			x := core.SwipeAction(a, "Löschen")
			rc.step = "delete500"
			rc.event(a, x, "click", "")
			rc.end()
			rc.step = trace.Untimed
			rc.event(a, input, "input", `{"value":"neu"}`)
			rc.event(a, add, "click", "")
		}
		a.Close()
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	if err := trace.Write(f, rc.recs); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "record: %d records in %s; host calls by kind: %v\n", len(rc.recs), *out, rc.hosts)
}
