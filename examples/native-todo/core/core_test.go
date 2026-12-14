package core

import (
	"strconv"
	"testing"
)

// BenchmarkAdd500 adds a todo to a list of 500, for profiling.
func BenchmarkAdd500(b *testing.B) {
	a, err := New(402)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := a.Mount(Seed(500)); err != nil {
		b.Fatal(err)
	}
	var input, add int
	for _, v := range a.Views() {
		switch {
		case v.Kind == "input":
			input = v.Node
		case v.Kind == "button" && v.Label == "Hinzufügen":
			add = v.Node
		}
	}
	for b.Loop() {
		a.Event(input, "input", `{"value":"x"}`)
		a.Event(add, "click", "")
	}
}

// TestFlow mounts the app and runs through what a user does.
func TestFlow(t *testing.T) {
	a, err := New(402)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Mount(Seed(3)); err != nil {
		t.Fatal(err)
	}
	count := func(kind string) int {
		n := 0
		for _, v := range a.Views() {
			if v.Kind == kind {
				n++
			}
		}
		return n
	}
	if got := count("button"); got != 1+3+3*2 {
		t.Fatalf("buttons: %d", got)
	}
	var input, add int
	for _, v := range a.Views() {
		switch {
		case v.Kind == "input":
			input = v.Node
		case v.Kind == "button" && v.Label == "Hinzufügen":
			add = v.Node
		}
	}
	if _, err := a.Event(input, "input", `{"value":"Milch"}`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Event(add, "click", ""); err != nil {
		t.Fatal(err)
	}
	if got := count("button"); got != 1+3+4*2 {
		t.Fatalf("buttons after add: %d", got)
	}
	if a.Views()["b"+strconv.Itoa(input)].Text != "" {
		t.Fatal("input not cleared")
	}
}

// BenchmarkLayout500 lays out a list of 500 todos again, unchanged.
func BenchmarkLayout500(b *testing.B) {
	a, err := New(402)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := a.Mount(Seed(500)); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		a.update()
	}
}
