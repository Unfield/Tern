package mobile

import (
	"encoding/json"
	"time"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Hover, where a mouse or trackpad points (a Mac; an iPad with a
// pointer). The host reports the element under the pointer with the
// event "tern:hover" when it changes ({"x": …, "y": …} in the page's
// coordinates; node 0 when the pointer left the window). Go marks that
// element and its ancestors for :hover (an app whose CSS has no :hover
// pays nothing) and, when one of the elements the pointer left or
// entered listens, JavaScript fires what a browser does:
// pointerout/mouseout and pointerover/mouseover on the old and new
// element (they bubble), pointerleave/mouseleave and
// pointerenter/mouseenter on each element left or entered (they don't).
// The host sends pointermove to the element under the pointer while it
// moves, when an element there listens for pointermove or mousemove
// (View.Moves).

// hoverEvent is the host's event for the element under the pointer.
const hoverEvent = "tern:hover"

// hoverTypes are the events a change of the hovered element fires.
var hoverTypes = []string{"pointerover", "pointerout", "pointerenter", "pointerleave", "mouseover", "mouseout", "mouseenter", "mouseleave"}

// hover handles tern:hover: id is the element under the pointer, 0 none.
func (a *App) hover(t time.Time, id int, detail string) ([]Patch, error) {
	if a.nodes[id] == nil {
		id = 0
	}
	from := a.hovered
	if a.nodes[from] == nil {
		from = 0
	}
	if id == from {
		return nil, nil
	}
	a.hovered = id
	if a.styleHover {
		a.markHover(a.nodes[from], a.nodes[id])
	}
	if !a.hoverHeard(from) && !a.hoverHeard(id) {
		if a.styleHover {
			return a.update(), nil
		}
		return nil, nil
	}
	var d map[string]any
	_ = json.Unmarshal([]byte(detail), &d)
	if d == nil {
		d = map[string]any{}
	}
	d["from"], d["to"] = from, id
	b, _ := json.Marshal(d)
	target := id
	if target == 0 {
		target = from
	}
	out, err := a.call("event", target, hoverEvent, string(b))
	if err != nil {
		return nil, err
	}
	return a.after(t, out)
}

// markHover moves :hover from the element old and its ancestors to n and
// its ancestors: only the elements whose state changes restyle.
func (a *App) markHover(old, n *html.Node) {
	in := map[*html.Node]bool{}
	for p := n; p != nil && p.Type == html.ElementNode; p = p.Parent {
		in[p] = true
	}
	for p := old; p != nil && p.Type == html.ElementNode; p = p.Parent {
		if !in[p] {
			removeAttr(p, layout.HoverAttr)
			a.changed(p)
		}
	}
	for p := n; p != nil && p.Type == html.ElementNode; p = p.Parent {
		if !hasAttr(p, layout.HoverAttr) {
			setAttr(p, layout.HoverAttr, "")
			a.changed(p)
		}
	}
}

// hoverHeard reports whether element id or one of its ancestors listens
// for an event a change of the hovered element fires.
func (a *App) hoverHeard(id int) bool {
	for n := a.nodes[id]; n != nil; n = n.Parent {
		if ls := a.listens[a.ids[n]]; ls != nil {
			for _, t := range hoverTypes {
				if ls[t] {
					return true
				}
			}
		}
	}
	return false
}
