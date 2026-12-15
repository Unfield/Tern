package core

import (
	"encoding/json"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
)

// rowViews returns the todos' rows (the views with swipe actions), top
// to bottom.
func rowViews(a *mobile.App) []mobile.View {
	var rows []mobile.View
	for _, v := range a.Views() {
		if v.Swipe != "" {
			rows = append(rows, v)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Y < rows[j].Y })
	return rows
}

func action(t *testing.T, acts []mobile.Action, label string) mobile.Action {
	t.Helper()
	for _, a := range acts {
		if a.Label == label {
			return a
		}
	}
	t.Fatalf("no action %q in %+v", label, acts)
	return mobile.Action{}
}

func hasPatch(ps []mobile.Patch, op, title string) bool {
	for _, p := range ps {
		if p.Op == op && (title == "" || p.Title == title) {
			return true
		}
	}
	return false
}

// TestGestures runs native-todo's gestures through both engines: swipe
// actions and a context menu on each todo, pull to refresh on the list,
// haptics, and dragging the card on the form tab. Both engines must make
// the same patches.
func TestGestures(t *testing.T) {
	for _, eng := range []string{"go", "quickjs"} {
		t.Run(eng, func(t *testing.T) {
			o := Options()
			if eng == "quickjs" {
				o = quickJS(t)
			}
			a, _ := newApp(t, o, Props(3, 10, "todos"))
			defer a.Close()
			rows := rowViews(a)
			if len(rows) != 3 {
				t.Fatalf("%d rows with swipe actions", len(rows))
			}

			// The first todo is done: its leading action reopens it.
			acts := rows[0].SwipeActions()
			del := action(t, acts, "Löschen")
			if del.Leading || !del.Destructive || del.Icon != "trash" {
				t.Fatalf("Löschen: %+v", del)
			}
			open := action(t, acts, "Offen")
			if !open.Leading || open.Color != "0.086 0.639 0.29 1" || open.Icon != "arrow.uturn.backward" {
				t.Fatalf("Offen: %+v", open)
			}
			// The second isn't: its leading action is Erledigt, with a
			// success haptic.
			p, err := a.Event(action(t, rows[1].SwipeActions(), "Erledigt").Node, "click", "")
			if err != nil {
				t.Fatal(err)
			}
			if !hasPatch(p, "haptic", "success") {
				t.Fatalf("no success haptic: %+v", p)
			}
			rows = rowViews(a)
			if l := action(t, rows[1].SwipeActions(), "Offen"); !l.Leading {
				t.Fatalf("the row's leading action didn't follow: %+v", rows[1].SwipeActions())
			}

			// The context menu: Nach oben moves the third todo up.
			title, items := rows[2].MenuItems()
			if title != "" || len(items) != 3 || items[1].Label != "Nach oben" || !items[2].Destructive {
				t.Fatalf("menu %q: %+v", title, items)
			}
			third := rows[2].Node
			if _, err := a.Event(items[1].Node, "click", ""); err != nil {
				t.Fatal(err)
			}
			if rows = rowViews(a); rows[0].Node != third {
				t.Fatalf("Nach oben: the first row is %d, not %d", rows[0].Node, third)
			}

			// Swipe to delete.
			if _, err := a.Event(action(t, rows[0].SwipeActions(), "Löschen").Node, "click", ""); err != nil {
				t.Fatal(err)
			}
			if n := len(rowViews(a)); n != 2 {
				t.Fatalf("%d rows after deleting", n)
			}

			// Pull to refresh: the list's scroll view, and the refresh
			// ends after the handler's promise (a 600 ms timer).
			list := 0
			for _, v := range a.Views() {
				if v.Kind == "scroll" && v.Refresh != 0 {
					list = v.Refresh
				}
			}
			if list == 0 {
				t.Fatal("no scroll view with pull to refresh")
			}
			p, err = a.Event(list, "refresh", "")
			if err != nil {
				t.Fatal(err)
			}
			if hasPatch(p, "refreshed", "") {
				t.Fatal("the refresh ended before its promise settled")
			}
			start := time.Now()
			var later []mobile.Patch
			for time.Since(start) < 3*time.Second && !hasPatch(later, "refreshed", "") {
				time.Sleep(20 * time.Millisecond)
				q, err := a.Tick()
				if err != nil {
					t.Fatal(err)
				}
				later = append(later, q...)
			}
			var done *mobile.Patch
			for i := range later {
				if later[i].Op == "refreshed" {
					done = &later[i]
				}
			}
			if done == nil || done.N != list || done.S != 1 {
				t.Fatalf("refreshed: %+v", later)
			}
			if d := time.Since(start); d < 400*time.Millisecond {
				t.Fatalf("the refresh ended after %v, before the handler's timer", d)
			}

			// The form tab's card follows a drag and springs back.
			if _, err := a.Event(find(t, a, "button", "Formular"), "click", ""); err != nil {
				t.Fatal(err)
			}
			card := 0
			for _, v := range a.Views() {
				if v.Pan {
					card = v.Node
				}
			}
			if card == 0 {
				t.Fatal("no view takes drags")
			}
			x0 := a.Views()[fmt.Sprintf("e%d", card)].X
			ptr := func(typ string, x, y float64, ms int) []mobile.Patch {
				d, _ := json.Marshal(map[string]any{"clientX": x, "clientY": y, "pointerId": 1, "pointerType": "touch", "isPrimary": true, "button": 0, "timeStamp": ms})
				p, err := a.Event(card, typ, string(d))
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			ptr("pointerdown", 100, 500, 1000)
			ptr("pointermove", 130, 510, 1016)
			ptr("pointermove", 160, 520, 1032)
			if x := a.Views()[fmt.Sprintf("e%d", card)].X; x != x0+60 {
				t.Fatalf("dragged by 60: x %v, was %v", x, x0)
			}
			p = ptr("pointerup", 160, 520, 1040)
			if !hasPatch(p, "haptic", "light") {
				t.Fatalf("no haptic at the end of the drag: %+v", p)
			}
			if x := a.Views()[fmt.Sprintf("e%d", card)].X; x != x0 {
				t.Fatalf("the card didn't spring back: x %v, was %v", x, x0)
			}
			// 60 by 20 px in the last 40 ms: 1581 px/s, shown on the card.
			found := false
			for _, v := range a.Views() {
				if v.Kind == "text" && v.Text == "Zieh mich · 1581 px/s" {
					found = true
				}
			}
			if !found {
				t.Fatal("no velocity on the card")
			}
		})
	}
}
