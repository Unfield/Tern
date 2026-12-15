// Command headless drives the native pipeline without a phone: it mounts
// App.svelte, sends the events a user would, and prints the patches and
// where the time went. It is the Go side of the iOS app, measured alone.
//
//	go run ./cmd/headless            # 3 todos, a few interactions
//	go run ./cmd/headless -n 500     # a long list
//	go run ./cmd/headless -v         # print every patch
//	go run ./cmd/headless -full      # lay out everything on every event (the Phase 0 way)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Unfield/Tern/mobile"

	"nativetodo/core"
)

func main() {
	n := flag.Int("n", 3, "todos to start with")
	rows := flag.Int("rows", 1000, "rows in the long list")
	verbose := flag.Bool("v", false, "print the patches")
	width := flag.Float64("w", 402, "screen width in points")
	height := flag.Float64("h", 778, "screen height in points (the safe area of an iPhone 17)")
	full := flag.Bool("full", false, "lay out the whole tree on every event")
	prof := flag.String("cpuprofile", "", "write a CPU profile of the warm loops")
	memprof := flag.String("memprofile", "", "write a heap profile at the end")
	flag.Parse()
	if *memprof != "" {
		runtime.MemProfileRate = 64
	}

	t := time.Now()
	o := core.Options()
	o.Width, o.Height = *width, *height
	a, err := mobile.New(o)
	check(err)
	a.FullLayout(*full)
	boot := time.Since(t)
	t = time.Now()
	patches, err := a.Mount(core.Props(*n, *rows, "todos"))
	check(err)
	fmt.Printf("realm %v, mount+layout %v (%s), %d patches, %d views\n", boot.Round(time.Microsecond), time.Since(t).Round(time.Microsecond), timing(a.Last), len(patches), len(a.Views()))
	show(patches, *verbose)
	settle(a, "mount")
	mem("mount")

	find := func(kind, label string) int {
		if id := lookup(a, kind, label); id != 0 {
			return id
		}
		fmt.Fprintf(os.Stderr, "no %s %q\n", kind, label)
		os.Exit(1)
		return 0
	}
	step := func(name string, id int, typ, detail string) []mobile.Patch {
		t := time.Now()
		p, err := a.Event(id, typ, detail)
		check(err)
		fmt.Printf("%-30s %8v  %s\n", name, time.Since(t).Round(time.Microsecond), timing(a.Last))
		show(p, *verbose)
		return p
	}
	input := find("input", "Was ist zu tun?")
	for _, s := range []string{"M", "Mi", "Mil", "Milc", "Milch"} {
		step(fmt.Sprintf("type %q", s), input, "input", fmt.Sprintf(`{"value":%q}`, s))
	}
	step("tap Hinzufügen", find("button", "Hinzufügen"), "click", "")
	step("tap check (first)", firstCheck(a), "click", "")
	step("tap Erledigt filter", find("button", "Erledigt"), "click", "")
	step("tap Alle filter", find("button", "Alle"), "click", "")
	step("swipe Löschen (first)", core.SwipeAction(a, "Löschen"), "click", "")

	stop := func() {}
	if *prof != "" {
		f, err := os.Create(*prof)
		check(err)
		check(pprof.StartCPUProfile(f))
		stop = pprof.StopCPUProfile
	}
	warm(a, "toggle (todos)", 200, func() {
		_, err := a.Event(firstCheck(a), "click", "")
		check(err)
	})
	warm(a, "type (todos)", 200, func() {
		_, err := a.Event(input, "input", `{"value":"Milch kaufen"}`)
		check(err)
		_, err = a.Event(input, "input", `{"value":"Milch"}`)
		check(err)
	})

	// The long list.
	step(fmt.Sprintf("tap %d Zeilen", *rows), find("button", fmt.Sprintf("%d Zeilen", *rows)), "click", "")
	settle(a, "the list")
	fmt.Printf("    %d views on the list screen\n", len(a.Views()))
	mem("list open")
	note := find("input", "Notiz")
	text := ""
	warm(a, fmt.Sprintf("type (%d rows)", *rows), 200, func() {
		if len(text) > 30 {
			text = ""
		}
		text += "x"
		_, err := a.Event(note, "input", fmt.Sprintf(`{"value":%q}`, text))
		check(err)
	})
	box := find("check", "")
	warm(a, fmt.Sprintf("tick (%d rows)", *rows), 200, func() {
		on := a.Views()[key(a, box)].Checked
		_, err := a.Event(box, "change", fmt.Sprintf(`{"checked":%v}`, !on))
		check(err)
	})
	scroller := 0
	for k, v := range a.Views() {
		if v.Kind == "scroll" {
			scroller = v.Node
			_ = k
		}
	}
	var y float64
	var maxViews int
	warm(a, fmt.Sprintf("scroll (%d rows, 120 pt steps)", *rows), 300, func() {
		y += 120
		if y > 40000 {
			y = 0
		}
		a.Scroll(scroller, 0, y)
		maxViews = max(maxViews, len(a.Views()))
	})
	fmt.Printf("    at most %d views while scrolling\n", maxViews)
	stop()
	mem("after the bench")
	if *memprof != "" {
		f, err := os.Create(*memprof)
		check(err)
		check(pprof.WriteHeapProfile(f))
		f.Close()
	}
	runtime.KeepAlive(a)
}

// settle runs the timers a host would over the next frames, such as the
// rest of a long list, and prints how long they took in all.
func settle(a *mobile.App, what string) {
	t := time.Now()
	n := 0
	for {
		p, err := a.Settle(0)
		check(err)
		if len(p) > 0 || a.Pending() {
			n++
			continue
		}
		if _, err := a.Settle(5 * time.Millisecond); err != nil {
			check(err)
		}
		if !a.Pending() {
			break
		}
	}
	fmt.Printf("    settle %s: %v after it, %d nodes\n", what, time.Since(t).Round(time.Microsecond), a.Nodes())
}

// mem prints the Go heap after a collection: what the app keeps.
func mem(when string) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	mb := func(v uint64) float64 { return float64(v) / (1 << 20) }
	fmt.Printf("    memory %s: heap %.1f MB live (spans in use %.1f MB, idle not released %.1f MB), %d objects, sys %.1f MB\n",
		when, mb(m.HeapAlloc), mb(m.HeapInuse), mb(m.HeapIdle-m.HeapReleased), m.HeapObjects, mb(m.Sys))
	if os.Getenv("BYSIZE") != "" {
		var small uint64
		for _, c := range m.BySize {
			live := c.Mallocs - c.Frees
			small += live * uint64(c.Size)
			if live*uint64(c.Size) > 512<<10 {
				fmt.Printf("      class %5d: %7d live, %.1f MB\n", c.Size, live, mb(live*uint64(c.Size)))
			}
		}
		fmt.Printf("      small objects %.1f MB, large %.1f MB\n", mb(small), mb(m.HeapAlloc-small))
	}
}

// warm runs f rounds times and prints the average time per call.
func warm(a *mobile.App, name string, rounds int, f func()) {
	var total time.Duration
	var sum mobile.Timing
	var worst time.Duration
	for range rounds {
		t := time.Now()
		f()
		d := time.Since(t)
		total += d
		worst = max(worst, d)
		l := a.Last
		sum.JS += l.JS
		sum.Apply += l.Apply
		sum.Layout += l.Layout
		sum.Diff += l.Diff
		sum.Ops += l.Ops
		sum.Patches += l.Patches
	}
	r := time.Duration(rounds)
	fmt.Printf("%-30s %8v  js %v apply %v layout %v diff %v; %.1f ops, %.1f patches (worst %v, %d rounds)\n",
		name, (total / r).Round(time.Microsecond), (sum.JS / r).Round(time.Microsecond), (sum.Apply / r).Round(time.Microsecond), (sum.Layout / r).Round(time.Microsecond), (sum.Diff / r).Round(time.Microsecond),
		float64(sum.Ops)/float64(rounds), float64(sum.Patches)/float64(rounds), worst.Round(time.Microsecond), rounds)
}

// lookup finds a view's node by kind and label, hint or text.
func lookup(a *mobile.App, kind, label string) int {
	vs := a.Views()
	keys := make([]string, 0, len(vs))
	for k := range vs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := vs[k]
		if v.Kind == kind && (label == "" || v.Label == label || v.Hint == label || v.Text == label) {
			return v.Node
		}
	}
	return 0
}

func key(a *mobile.App, node int) string {
	for k, v := range a.Views() {
		if v.Node == node && k[0] == 'e' {
			return k
		}
	}
	return ""
}

// firstCheck is the round button of the first todo: the topmost check.
func firstCheck(a *mobile.App) int {
	type c struct {
		node int
		y    float64
	}
	var cs []c
	for k, v := range a.Views() {
		if v.Kind == "button" && (v.Label == "" || v.Label == "✓") {
			cs = append(cs, c{v.Node, absY(a, k)})
		}
	}
	slices.SortFunc(cs, func(a, b c) int {
		switch {
		case a.y < b.y:
			return -1
		case a.y > b.y:
			return 1
		}
		return 0
	})
	if len(cs) == 0 {
		fmt.Fprintln(os.Stderr, "no check button")
		os.Exit(1)
	}
	return cs[0].node
}

func absY(a *mobile.App, k string) float64 {
	vs := a.Views()
	y := 0.0
	for k != "" {
		y += vs[k].Y
		k = a.Parent(k)
	}
	return y
}

func timing(t mobile.Timing) string {
	return fmt.Sprintf("js %v apply %v layout %v diff %v; %d ops -> %d patches", t.JS.Round(time.Microsecond), t.Apply.Round(time.Microsecond), t.Layout.Round(time.Microsecond), t.Diff.Round(time.Microsecond), t.Ops, t.Patches)
}

func show(ps []mobile.Patch, verbose bool) {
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
