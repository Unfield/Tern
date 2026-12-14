// Package core is the native todo app's Go side: the compiled Svelte
// bundle (package bundle, written by gen.sh), its CSS, and the props it
// starts with. Package mobile at the repository's root does the rest.
package core

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/native/js"

	"nativetodo/core/bundle"
)

//go:embed app.css
var css string

// Options are the app's mobile.Options, without a viewport.
func Options() mobile.Options {
	return mobile.Options{Bundle: func() *js.Realm { return bundle.New(nil) }, CSS: css}
}

// New mounts the app in a viewport width by height points with props.
func New(width, height float64, props string) (*mobile.App, []mobile.Patch, error) {
	o := Options()
	o.Width, o.Height = width, height
	a, err := mobile.New(o)
	if err != nil {
		return nil, nil, err
	}
	p, err := a.Mount(props)
	return a, p, err
}

// Props returns the app's props: n todos, rows rows in the long list, and
// the tab it starts on ("todos" or "rows").
func Props(n, rows int, tab string) string {
	type todo struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}
	todos := []todo{
		{1, "Release v1.30 schreiben", true},
		{2, "Tern Native: Phase 1", false},
		{3, "Simulator-Screenshots", false},
	}
	for i := len(todos); i < n; i++ {
		todos = append(todos, todo{i + 1, fmt.Sprintf("Aufgabe %d mit etwas längerem Titel", i+1), i%3 == 0})
	}
	if n < len(todos) {
		todos = todos[:n]
	}
	if tab == "" {
		tab = "todos"
	}
	b, _ := json.Marshal(map[string]any{"todos": todos, "rows": rows, "tab": tab})
	return string(b)
}
