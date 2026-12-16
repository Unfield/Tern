package core

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
)

func find(t testing.TB, a *mobile.App, kind, label string) int {
	t.Helper()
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
	t.Fatalf("no %s %q", kind, label)
	return 0
}

func count(a *mobile.App, kind string) int {
	n := 0
	for _, v := range a.Views() {
		if v.Kind == kind {
			n++
		}
	}
	return n
}

// TestFlow mounts the app and runs through what a user does, with the
// compiled bundle: bind:value on the todo field, bind:checked on the
// long list.
func TestFlow(t *testing.T) {
	a, _, err := New(402, 778, Props(3, 1000, "todos"))
	if err != nil {
		t.Fatal(err)
	}
	// Four tabs, Hinzufügen, three filters, and per todo a check (×
	// is a swipe action natively).
	if got := count(a, "button"); got != 4+1+3+3 {
		t.Fatalf("buttons: %d", got)
	}
	input := find(t, a, "input", "Was ist zu tun?")
	if _, err := a.Event(input, "input", `{"value":"Milch"}`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Event(find(t, a, "button", "Hinzufügen"), "click", ""); err != nil {
		t.Fatal(err)
	}
	if got := count(a, "button"); got != 4+1+3+4 {
		t.Fatalf("buttons after add: %d", got)
	}
	if v := a.Views()[fmt.Sprintf("e%d", input)]; v.Text != "" {
		t.Fatalf("bind:value didn't clear the field: %q", v.Text)
	}

	// The long list: views only near the screen, a note field and
	// checkboxes bound to the rows.
	if _, err := a.Event(find(t, a, "button", "1000 Zeilen"), "click", ""); err != nil {
		t.Fatal(err)
	}
	checks := count(a, "check")
	if checks < 10 || checks > 60 {
		t.Fatalf("%d checkboxes have views for 1000 rows", checks)
	}
	if len(a.Views()) > 400 {
		t.Fatalf("%d views on the list screen", len(a.Views()))
	}
	note := find(t, a, "input", "Notiz")
	if _, err := a.Event(note, "input", `{"value":"abc"}`); err != nil {
		t.Fatal(err)
	}
	counter := func() string {
		for _, v := range a.Views() {
			if v.Kind == "text" && len(v.Text) > 8 && v.Text[len(v.Text)-3:] == "✓" {
				return v.Text
			}
		}
		return ""
	}
	if got := counter(); got != "3 Zeichen · 143 ✓" {
		t.Fatalf("after typing: %q", got)
	}
	box := find(t, a, "check", "")
	on := a.Views()[fmt.Sprintf("e%d", box)].Checked
	if _, err := a.Event(box, "change", fmt.Sprintf(`{"checked":%v}`, !on)); err != nil {
		t.Fatal(err)
	}
	want := 143 + 1
	if on {
		want = 143 - 1
	}
	if got := counter(); got != fmt.Sprintf("3 Zeichen · %d ✓", want) {
		t.Fatalf("after ticking: %q", got)
	}
}

func mount(b *testing.B, props string) *mobile.App {
	a, _, err := New(402, 778, props)
	if err != nil {
		b.Fatal(err)
	}
	settle(b, a)
	return a
}

// settle renders what a long list renders after its first rows, as a
// host's run loop would over the next frames.
func settle(t testing.TB, a *mobile.App) {
	t.Helper()
	if _, err := a.Settle(5 * time.Second); err != nil {
		t.Fatal(err)
	}
}

// BenchmarkType1000 types into the note field above the 1000-row list.
func BenchmarkType1000(b *testing.B) {
	a := mount(b, Props(3, 1000, "rows"))
	note := find(b, a, "input", "Notiz")
	i := 0
	var js time.Duration
	for b.Loop() {
		i++
		if _, err := a.Event(note, "input", fmt.Sprintf(`{"value":"%d"}`, i)); err != nil {
			b.Fatal(err)
		}
		js += a.Last.JS
	}
	reportJS(b, js)
}

// reportJS reports js-µs/op: the part of each op spent in the app's
// JavaScript (mobile.Timing.JS: the calls into the bundle, with its
// promise jobs, and parsing the operations they return); the rest of
// ns/op is applying them, layout and the patches.
func reportJS(b *testing.B, js time.Duration) {
	b.ReportMetric(float64(js.Nanoseconds())/1e3/float64(b.N), "js-µs/op")
}

// BenchmarkToggle500 ticks a todo in a list of 500.
func BenchmarkToggle500(b *testing.B) {
	a := mount(b, Props(500, 10, "todos"))
	var check int
	for _, v := range a.Views() {
		if v.Kind == "button" && (v.Label == "" || v.Label == "✓") {
			check = v.Node
			break
		}
	}
	var js time.Duration
	for b.Loop() {
		if _, err := a.Event(check, "click", ""); err != nil {
			b.Fatal(err)
		}
		js += a.Last.JS
	}
	reportJS(b, js)
}

// BenchmarkScroll1000 scrolls the 1000-row list in steps.
func BenchmarkScroll1000(b *testing.B) {
	a := mount(b, Props(3, 1000, "rows"))
	scroller := 0
	for _, v := range a.Views() {
		if v.Kind == "scroll" {
			scroller = v.Node
		}
	}
	y := 0.0
	for b.Loop() {
		y += 40
		if y > 40000 {
			y = 0
		}
		a.Scroll(scroller, 0, y)
	}
}

// TestMemory bounds what the app keeps for the 1000-row screen: the Go
// heap after a collection. It was 50 MB before Phase 2's first
// milestone, about 22 MB after it.
func TestMemory(t *testing.T) {
	live := func() float64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return float64(m.HeapAlloc) / (1 << 20)
	}
	before := live()
	a, _, err := New(402, 778, Props(3, 1000, "rows"))
	if err != nil {
		t.Fatal(err)
	}
	settle(t, a)
	if a.Nodes() < 8000 {
		t.Fatalf("%d nodes: the list isn't all there", a.Nodes())
	}
	if mb := live() - before; mb > 30 {
		t.Errorf("the 1000-row screen keeps %.1f MB", mb)
	} else {
		t.Logf("the 1000-row screen keeps %.1f MB", mb)
	}
	runtime.KeepAlive(a)
}

// TestForm: the form tab's native controls, through the compiled bundle:
// a select, a text area, a range, a switch, a checkbox and a date, each
// with bind:, as the host sends their events.
func TestForm(t *testing.T) {
	a, _, err := New(402, 778, Props(3, 10, "form"))
	if err != nil {
		t.Fatal(err)
	}
	summary := func() string {
		for _, v := range a.Views() {
			if v.Kind == "text" && strings.Count(v.Text, "·") == 5 {
				return v.Text
			}
		}
		return ""
	}
	if got := summary(); got != "mittel · 1 Zeilen · 40 · an · offen · 2026-12-24" {
		t.Fatalf("summary %q", got)
	}
	sel := find(t, a, "select", "")
	if v := a.Views()[fmt.Sprintf("e%d", sel)]; v.Text != "Mittel" || v.Range != "1" {
		t.Fatalf("select %+v", v)
	}
	area := find(t, a, "textarea", "Mehrere Zeilen …")
	h := a.Views()[fmt.Sprintf("e%d", area)].H
	for _, e := range []struct {
		id         int
		typ, value string
	}{
		{sel, "change", `{"value":"hoch"}`},
		{area, "input", `{"value":"eins\nzwei\ndrei"}`},
		{find(t, a, "range", ""), "input", `{"value":"65"}`},
		{find(t, a, "switch", ""), "change", `{"checked":false}`},
		{find(t, a, "check", ""), "change", `{"checked":true}`},
		{find(t, a, "date", ""), "input", `{"value":"2027-01-06"}`},
	} {
		if _, err := a.Event(e.id, e.typ, e.value); err != nil {
			t.Fatal(err)
		}
	}
	if got := summary(); got != "hoch · 3 Zeilen · 65 · aus · erledigt · 2027-01-06" {
		t.Fatalf("summary after the events %q", got)
	}
	if v := a.Views()[fmt.Sprintf("e%d", sel)]; v.Text != "Hoch" {
		t.Fatalf("select after a change %+v", v)
	}
	if got := a.Views()[fmt.Sprintf("e%d", area)].H; got < h+15 {
		t.Fatalf("the text area is %v tall with three lines, %v with none", got, h)
	}
}

// BenchmarkMountRows starts the app on the 1000-row tab: the realm, the
// mount and the first layout, what a cold start on that tab runs in Go
// before its first frame; settle-µs/op is the rest of the list after it.
func BenchmarkMountRows(b *testing.B) {
	var rest time.Duration
	for b.Loop() {
		a, _, err := New(402, 778, Props(500, 1000, "rows"))
		if err != nil {
			b.Fatal(err)
		}
		t := time.Now()
		settle(b, a)
		rest += time.Since(t)
		a.Close()
	}
	b.ReportMetric(float64(rest.Microseconds())/float64(b.N), "settle-µs/op")
}

// BenchmarkMountTodos starts the app as it ships: 3 todos.
func BenchmarkMountTodos(b *testing.B) {
	for b.Loop() {
		a, _, err := New(402, 778, Props(3, 1000, "todos"))
		if err != nil {
			b.Fatal(err)
		}
		a.Close()
	}
}

// BenchmarkOpenRows switches from the todos to the 1000-row tab and back.
func BenchmarkOpenRows(b *testing.B) {
	a := mount(b, Props(openTodos, 1000, "todos"))
	rows := find(b, a, "button", "1000 Zeilen")
	todos := find(b, a, "button", "Todos")
	var open, rest, js time.Duration
	for b.Loop() {
		t := time.Now()
		pprof.Do(context.Background(), pprof.Labels("step", "open"), func(context.Context) {
			if _, err := a.Event(rows, "click", ""); err != nil {
				b.Fatal(err)
			}
		})
		open += time.Since(t)
		js += a.Last.JS
		t = time.Now()
		settle(b, a)
		rest += time.Since(t)
		if _, err := a.Event(todos, "click", ""); err != nil {
			b.Fatal(err)
		}
		settle(b, a) // all 500 todos again
	}
	b.ReportMetric(float64(open.Microseconds())/float64(b.N), "open-µs/op")
	b.ReportMetric(float64(js.Microseconds())/float64(b.N), "open-js-µs/op")
	b.ReportMetric(float64(rest.Microseconds())/float64(b.N), "settle-µs/op")
}

// openTodos is how many todos BenchmarkOpenRows has (the device bench's
// scenario has 500); OPEN_TODOS sets it.
var openTodos = func() int {
	if n, err := strconv.Atoi(os.Getenv("OPEN_TODOS")); err == nil {
		return n
	}
	return 500
}()

// BenchmarkDelete500 deletes the first todo of 500 and adds one back.
func BenchmarkDelete500(b *testing.B) {
	a := mount(b, Props(500, 10, "todos"))
	input := find(b, a, "input", "Was ist zu tun?")
	add := find(b, a, "button", "Hinzufügen")
	var del, js time.Duration
	for b.Loop() {
		x := SwipeAction(a, "Löschen")
		t := time.Now()
		pprof.Do(context.Background(), pprof.Labels("step", "delete"), func(context.Context) {
			if _, err := a.Event(x, "click", ""); err != nil {
				b.Fatal(err)
			}
		})
		del += time.Since(t)
		js += a.Last.JS
		if _, err := a.Event(input, "input", `{"value":"neu"}`); err != nil {
			b.Fatal(err)
		}
		if _, err := a.Event(add, "click", ""); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(del.Microseconds())/float64(b.N), "del-µs/op")
	b.ReportMetric(float64(js.Microseconds())/float64(b.N), "del-js-µs/op")
}
