// Package core runs the native todo app headless, for tests and
// measurements: the compiled Svelte bundle and its CSS (package bundle,
// written by go tool tern native bundle -o core/bundle) and the props it
// starts with. Package mobile at the repository's root does the rest.
package core

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/native/js"

	"nativetodo/core/bundle"
)

// Options are the app's mobile.Options, without a viewport.
func Options() mobile.Options {
	return mobile.Options{Bundle: func() *js.Realm { return bundle.New(mobile.SetupRealm) }, CSS: bundle.CSS}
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

// SwipeAction returns the node of the swipe action labeled label of the
// first view (in the order of their keys) that has one, or 0: the todos'
// delete button (Löschen) is one, since natively it is a swipe action.
func SwipeAction(a *mobile.App, label string) int {
	vs := a.Views()
	keys := make([]string, 0, len(vs))
	for k, v := range vs {
		if v.Swipe != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, act := range vs[k].SwipeActions() {
			if act.Label == label {
				return act.Node
			}
		}
	}
	return 0
}
