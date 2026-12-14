// Command headless drives the native pipeline without a phone: it mounts
// App.svelte, sends the events a user would, and prints the patches and
// where the time went. It is the Go side of the iOS app, measured alone.
//
//	go run ./cmd/headless            # 3 todos, a few interactions
//	go run ./cmd/headless -n 500     # a long list
//	go run ./cmd/headless -v         # print every patch
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	"nativetodo/core"
)

func main() {
	n := flag.Int("n", 3, "todos to start with")
	verbose := flag.Bool("v", false, "print the patches")
	width := flag.Float64("w", 402, "screen width in points")
	prof := flag.String("cpuprofile", "", "write a CPU profile of the warm loop")
	flag.Parse()

	t := time.Now()
	a, err := core.New(*width)
	check(err)
	boot := time.Since(t)
	t = time.Now()
	patches, err := a.Mount(core.Seed(*n))
	check(err)
	fmt.Printf("realm %v, mount+layout %v (%s), %d patches\n", boot.Round(time.Microsecond), time.Since(t).Round(time.Microsecond), timing(a.Last), len(patches))
	show(patches, *verbose)

	// Find nodes by what the user would see.
	find := func(kind, label string) int {
		for _, p := range all(a) {
			if p.Kind == kind && (label == "" || p.Label == label || p.Hint == label) {
				return p.Node
			}
		}
		fmt.Fprintf(os.Stderr, "no %s %q\n", kind, label)
		os.Exit(1)
		return 0
	}
	input := find("input", "Was ist zu tun?")
	step := func(name string, id int, typ, detail string) []core.Patch {
		t := time.Now()
		p, err := a.Event(id, typ, detail)
		check(err)
		fmt.Printf("%-28s %8v  %s\n", name, time.Since(t).Round(time.Microsecond), timing(a.Last))
		show(p, *verbose)
		return p
	}
	for i, s := range []string{"M", "Mi", "Mil", "Milc", "Milch"} {
		step(fmt.Sprintf("type %q", s), input, "input", fmt.Sprintf(`{"value":%q}`, s))
		_ = i
	}
	step("tap Hinzufügen", find("button", "Hinzufügen"), "click", "")
	step("tap check (first)", firstCheck(a), "click", "")
	step("tap Erledigt filter", find("button", "Erledigt"), "click", "")
	step("tap Alle filter", find("button", "Alle"), "click", "")
	step("tap × (first)", find("button", "×"), "click", "")

	// Warm: toggle the first todo many times.
	const rounds = 200
	id := firstCheck(a)
	if *prof != "" {
		f, err := os.Create(*prof)
		check(err)
		check(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	var total time.Duration
	var sum core.Timing
	for range rounds {
		t := time.Now()
		_, err := a.Event(id, "click", "")
		check(err)
		total += time.Since(t)
		l := a.Last
		sum.JS += l.JS
		sum.Apply += l.Apply
		sum.Layout += l.Layout
		sum.Diff += l.Diff
		sum.Ops += l.Ops
		sum.Patches += l.Patches
	}
	fmt.Printf("toggle (warm, %d rounds): %v per event; js %v, apply %v, layout %v, diff %v; %.1f ops, %.1f patches\n",
		rounds, total/rounds, sum.JS/rounds, sum.Apply/rounds, sum.Layout/rounds, sum.Diff/rounds, float64(sum.Ops)/rounds, float64(sum.Patches)/rounds)
}

func firstCheck(a *core.App) int {
	var best *core.View
	for _, v := range all(a) {
		if v.Kind == "button" && (v.Label == "" || v.Label == "✓") && (best == nil || v.Y < best.Y) {
			b := v
			best = &b
		}
	}
	return best.Node
}

func all(a *core.App) []core.View {
	vs := a.Views()
	out := make([]core.View, 0, len(vs))
	keys := make([]string, 0, len(vs))
	for k := range vs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, vs[k])
	}
	return out
}

func timing(t core.Timing) string {
	return fmt.Sprintf("js %v apply %v layout %v diff %v; %d ops -> %d patches", t.JS.Round(time.Microsecond), t.Apply.Round(time.Microsecond), t.Layout.Round(time.Microsecond), t.Diff.Round(time.Microsecond), t.Ops, t.Patches)
}

func show(ps []core.Patch, verbose bool) {
	if !verbose {
		return
	}
	for _, p := range ps {
		b, _ := json.Marshal(p)
		fmt.Println("   ", strings.TrimSpace(string(b)))
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
