package mobile

import (
	"strings"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Interaction states the app's CSS can style (internal/layout's live
// pseudo-classes): :active on the tappable element a finger is down on,
// which the host reports with the event "tern:active" ({"on": bool}),
// and :focus, :focus-visible and :focus-within for the focused element.
// Go marks the elements with attributes; an app whose CSS has none of
// these pseudo-classes pays nothing.

// activeEvent is the host's event for a press starting or ending; Go
// handles it, and JavaScript never sees it.
const activeEvent = "tern:active"

// pressEvent is what JavaScript hears when a press starts on a link: the
// router loads the link's data (preloadData) while the tap finishes.
const pressEvent = "tern:press"

// inLink reports whether node id is a link or inside one.
func (a *App) inLink(id int) bool {
	for n := a.nodes[id]; n != nil; n = n.Parent {
		if n.Type == html.ElementNode && n.Data == "a" {
			return hasAttr(n, "href")
		}
	}
	return false
}

// focusWithinDepth is how many of the focused element's ancestors
// restyle for :focus-within: a field's wrappers are close to it.
const focusWithinDepth = 3

// stateStyles notes which states the CSS styles.
func (a *App) stateStyles(css string) {
	a.styleActive = strings.Contains(css, ":active")
	a.styleFocus = strings.Contains(css, ":focus")
	a.styleHover = strings.Contains(css, ":hover")
}

// setActive marks node id pressed (on) or not.
func (a *App) setActive(id int, on bool) {
	if !a.styleActive {
		return
	}
	if old := a.nodes[a.pressed]; old != nil && (a.pressed != id || !on) {
		removeAttr(old, layout.ActiveAttr)
		a.changed(old)
	}
	a.pressed = 0
	if n := a.nodes[id]; n != nil && on {
		setAttr(n, layout.ActiveAttr, "")
		a.changed(n)
		a.pressed = id
	}
}

// setFocus marks node id focused, 0 nothing; visible is :focus-visible,
// which a text field has, and an element script focused.
func (a *App) setFocus(id int, visible bool) {
	if !a.styleFocus {
		return
	}
	if old := a.nodes[a.focused]; old != nil {
		removeAttr(old, layout.FocusAttr)
		removeAttr(old, layout.FocusVisibleAttr)
		a.changed(old)
		a.focusWithin(old, false)
	}
	a.focused = 0
	n := a.nodes[id]
	if n == nil {
		return
	}
	setAttr(n, layout.FocusAttr, "")
	if visible || textEntry(n) {
		setAttr(n, layout.FocusVisibleAttr, "")
	}
	a.changed(n)
	a.focusWithin(n, true)
	a.focused = id
}

// focusWithin marks n and its ancestors as containing the focus, or not.
func (a *App) focusWithin(n *html.Node, on bool) {
	for i, p := 0, n; p != nil && p.Type == html.ElementNode; i, p = i+1, p.Parent {
		if on {
			setAttr(p, layout.FocusWithinAttr, "")
		} else {
			removeAttr(p, layout.FocusWithinAttr)
		}
		if i > 0 && i <= focusWithinDepth {
			a.changed(p)
		}
	}
}

// textEntry reports whether n takes typing, which shows its focus
// whatever focused it.
func textEntry(n *html.Node) bool {
	switch n.Data {
	case "textarea", "select":
		return true
	case "input":
		switch t, _ := attr(n, "type"); t {
		case "button", "submit", "reset", "checkbox", "radio", "range", "color", "file", "image", "hidden":
			return false
		}
		return true
	}
	v, ok := attr(n, "contenteditable")
	return ok && v != "false"
}
