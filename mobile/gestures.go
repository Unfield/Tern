package mobile

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Gestures beyond a tap, which the host recognizes with its platform's
// recognizers (see docs/native.md, Gestures, and ADR 0035). Each is
// plain markup or a DOM event, so the same component works in a browser:
//
//	data-native-swipe        an element whose links and buttons are the
//	                         swipe actions of its parent element: the
//	                         trailing edge's, or with "leading" the
//	                         leading edge's. Natively the element isn't
//	                         drawn; in a browser it is ordinary markup.
//	data-native-contextmenu  an element whose links and buttons are the
//	                         items of its parent's context menu, which a
//	                         long press opens; its other text is the
//	                         menu's title. Not drawn natively either.
//	oncontextmenu            a long press fires contextmenu (also when
//	                         a context menu opens), as a long press or a
//	                         right click does in a browser
//	onrefresh                pull to refresh: on the nearest scroll view
//	                         at or above the element, or the page. The
//	                         event's handler may return a promise (or
//	                         pass one to event.waitUntil); the spinner
//	                         stops when it settles.
//	onpointermove            a drag: pointerdown, pointermove and
//	                         pointerup (or pointercancel), as Pointer
//	                         Events, from the platform's pan recognizer
//
// An action or item is labeled by its aria-label, else its text;
// data-native-icon names its SF Symbol (Material icons on Android),
// data-native-role="destructive" makes it destructive (red), and on a
// swipe action data-native-color sets its color (a CSS color). Choosing
// one is a click on its element, as with bar items.
//
// The host gets a view's actions and items as lines (View.Swipe,
// View.Menu), one per action, fields separated by tabs:
//
//	Swipe  side node label icon flags color
//	Menu   node label icon flags
//
// side is l (leading) or t (trailing); flags has d for destructive and
// o for disabled; color is "red green blue alpha" or empty. A menu line
// with node 0 is the menu's title.

const (
	swipeAttr = "data-native-swipe"
	menuAttr  = "data-native-contextmenu"
)

func hasGestureAttr(n *html.Node) bool {
	_, s := attr(n, swipeAttr)
	_, m := attr(n, menuAttr)
	return s || m
}

// gestureItems fills in the swipe actions and the context menu of n's
// view, from n's children with data-native-swipe or
// data-native-contextmenu.
func (a *App) gestureItems(v *View, n *html.Node) {
	var sw, cm strings.Builder
	line := func(b *strings.Builder, fields ...string) {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		for i, f := range fields {
			if i > 0 {
				b.WriteByte('\t')
			}
			b.WriteString(f)
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || !a.gestures[c] {
			continue
		}
		if side, ok := attr(c, swipeAttr); ok {
			s := "t"
			if side == "leading" {
				s = "l"
			}
			items, _ := a.gestureActions(c)
			for _, it := range items {
				line(&sw, s, strconv.Itoa(it.node), it.label, it.icon, it.flags, it.color)
			}
		}
		if _, ok := attr(c, menuAttr); ok {
			items, title := a.gestureActions(c)
			if len(items) == 0 {
				continue
			}
			if title != "" {
				line(&cm, "0", title, "", "")
			}
			for _, it := range items {
				line(&cm, strconv.Itoa(it.node), it.label, it.icon, it.flags)
			}
		}
	}
	v.Swipe, v.Menu = sw.String(), cm.String()
}

// gestureAction is a swipe action or a menu item.
type gestureAction struct {
	node                      int
	label, icon, flags, color string
}

// gestureActions returns the links and buttons under c, and c's other
// text (a menu's title).
func (a *App) gestureActions(c *html.Node) ([]gestureAction, string) {
	var items []gestureAction
	var text []string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k.Type == html.TextNode:
				if t := strings.TrimSpace(k.Data); t != "" {
					text = append(text, t)
				}
			case k.Type != html.ElementNode || k.Data == "svg":
			case a.actionable(k):
				it := gestureAction{node: a.ids[k]}
				it.icon = clean(attrOr(k, "data-native-icon"))
				it.label = attrOr(k, "aria-label")
				if it.label == "" {
					it.label = strings.Join(strings.Fields(textOf(k)), " ")
				}
				it.label = clean(it.label)
				if it.label == "" && it.icon == "" {
					continue
				}
				if attrOr(k, "data-native-role") == "destructive" {
					it.flags += "d"
				}
				if hasAttr(k, "disabled") {
					it.flags += "o"
				}
				if s := attrOr(k, "data-native-color"); s != "" {
					if c, ok := layout.ParseColor(s); ok {
						c = col(c)
						it.color = strconv.FormatFloat(c[0], 'f', -1, 64) + " " + strconv.FormatFloat(c[1], 'f', -1, 64) + " " +
							strconv.FormatFloat(c[2], 'f', -1, 64) + " " + strconv.FormatFloat(c[3], 'f', -1, 64)
					}
				}
				items = append(items, it)
			default:
				walk(k)
			}
		}
	}
	walk(c)
	return items, clean(strings.Join(text, " "))
}

// clean makes s one field of a line: no tabs or line breaks.
func clean(s string) string {
	if !strings.ContainsAny(s, "\t\n\r") {
		return s
	}
	return strings.Join(strings.Fields(s), " ")
}

// findRefreshers finds, after layout, which scroll view (or page) each
// element that listens to refresh pulls: the nearest one that scrolls
// at or above it. Where two elements pull the same one, the first made
// wins. A scroll view whose refresher changed gets its view again.
func (a *App) findRefreshers() {
	if len(a.refreshers) == 0 && len(a.refreshOf) == 0 {
		pages := false
		for _, sc := range a.screens {
			pages = pages || sc.views.refresh != 0
		}
		if !pages {
			return
		}
	}
	old := a.refreshOf
	a.refreshOf = make(map[int]int, len(a.refreshers))
	for _, sc := range a.screens {
		sc.views.refresh = 0
	}
	for n := range a.refreshers {
		sc := a.screenOf(n)
		if sc == nil {
			continue
		}
		id, target := a.ids[n], 0
		for p := n; p != nil; p = p.Parent {
			if p.Type == html.ElementNode && sc.live.Scrolls(p) {
				target = a.ids[p]
				break
			}
		}
		if target == 0 {
			if r := sc.views.refresh; r == 0 || id < r {
				sc.views.refresh = id
			}
		} else if r := a.refreshOf[target]; r == 0 || id < r {
			a.refreshOf[target] = id
		}
	}
	stale := func(target int) {
		k := elemKey(target)
		for _, sc := range a.screens {
			if s := sc.views.shown[k]; s != nil {
				s.frame = nil // frameView again
			}
		}
	}
	for t, r := range old {
		if a.refreshOf[t] != r {
			stale(t)
		}
	}
	for t := range a.refreshOf {
		if _, ok := old[t]; !ok {
			stale(t)
		}
	}
}

// feedback is the patch for haptic feedback (renderer operation 19).
func feedback(what string) Patch {
	if p, ok := strings.CutPrefix(what, "vibrate:"); ok {
		return Patch{Op: "vibrate", Title: p}
	}
	return Patch{Op: "haptic", Title: what}
}

// refreshed is the patch that ends the refresh that fired on node id
// (renderer operation 20).
func (a *App) refreshed(id int) Patch {
	p := Patch{Op: "refreshed", N: id}
	if n := a.nodes[id]; n != nil {
		if sc := a.screenOf(n); sc != nil {
			p.S = sc.id
		}
	}
	return p
}

// Action is a swipe action or a context menu item of a view, as a host
// reads it from View.Swipe or View.Menu: choosing it is a click on Node.
type Action struct {
	Node        int
	Label, Icon string
	Leading     bool // a swipe action of the leading edge
	Destructive bool
	Disabled    bool
	// Color is a swipe action's color, "red green blue alpha" from 0 to
	// 1, or "".
	Color string
}

// SwipeActions returns the view's swipe actions, leading and trailing,
// in their order.
func (v View) SwipeActions() []Action {
	var out []Action
	for l := range strings.SplitSeq(v.Swipe, "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 6 {
			continue
		}
		n, _ := strconv.Atoi(f[1])
		out = append(out, Action{Node: n, Label: f[2], Icon: f[3], Leading: f[0] == "l",
			Destructive: strings.Contains(f[4], "d"), Disabled: strings.Contains(f[4], "o"), Color: f[5]})
	}
	return out
}

// MenuItems returns the view's context menu: its title and items.
func (v View) MenuItems() (title string, items []Action) {
	for l := range strings.SplitSeq(v.Menu, "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 4 {
			continue
		}
		n, _ := strconv.Atoi(f[0])
		if n == 0 {
			title = f[1]
			continue
		}
		items = append(items, Action{Node: n, Label: f[1], Icon: f[2],
			Destructive: strings.Contains(f[3], "d"), Disabled: strings.Contains(f[3], "o")})
	}
	return title, items
}
