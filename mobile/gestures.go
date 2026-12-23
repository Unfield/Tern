package mobile

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Gestures beyond a tap, which the host recognizes with its platform's
// recognizers (see docs/native/gestures.md and ADR 0035). Each is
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
// A context menu's items come in sections, as a bar menu's do: an <hr>
// (or role="separator") parts them, and a role="group" holds one, titled
// by its aria-label. A group with data-native-palette is a palette: its
// items side by side, as icons, such as a chat message's quick
// reactions (iOS 17's UIMenu palette; a row on top of Android's popup).
// A palette item without data-native-icon shows its text, an emoji. An
// item with aria-checked="true" or aria-pressed="true" is selected: a
// checkmark, or in a palette a highlighted icon. A role="menu" with an
// aria-label is a submenu, titled by it, with data-native-icon's symbol:
// its items open from it (a child UIMenu; a submenu on Android). It may
// sit in a section, and hold submenus of its own; its separators and
// groups don't part it.
//
// The host gets a view's actions and items as lines (View.Swipe,
// View.Menu), one per action, fields separated by tabs:
//
//	Swipe  side node label icon flags color
//	Menu   node label icon flags section [submenu [id]]
//
// side is l (leading) or t (trailing); flags has d for destructive, o
// for disabled, s for selected and p for an item of a palette; color is
// "red green blue alpha" or empty; section numbers the item's section,
// from 0. A menu line with node 0 is the menu's title, or with a section
// above 0 that section's title. An item in a submenu has the submenu's
// id, from 1, as its sixth field. A submenu is a line with node 0, the
// flag m, the submenu it is in (0 for the menu itself) and its own id,
// before its items.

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
			items, title, heads := a.menuActions(c)
			if len(items) == 0 {
				continue
			}
			// data-native-align on the menu: the side of the box a popup
			// menu lines up with (Android; iOS places its own), e or l.
			align := ""
			switch attrOr(c, "data-native-align") {
			case "end":
				align = "e"
			case "start":
				align = "l"
			}
			if title != "" || align != "" {
				line(&cm, "0", title, "", align, "0")
			}
			titled := map[int]bool{}
			for _, it := range items {
				if h := heads[it.section]; h != "" && !titled[it.section] {
					titled[it.section] = true
					line(&cm, "0", h, "", "", strconv.Itoa(it.section))
				}
				switch {
				case it.id > 0:
					line(&cm, "0", it.label, it.icon, it.flags, strconv.Itoa(it.section), strconv.Itoa(it.sub), strconv.Itoa(it.id))
				case it.sub > 0:
					line(&cm, strconv.Itoa(it.node), it.label, it.icon, it.flags, strconv.Itoa(it.section), strconv.Itoa(it.sub))
				default:
					line(&cm, strconv.Itoa(it.node), it.label, it.icon, it.flags, strconv.Itoa(it.section))
				}
			}
		}
	}
	v.Swipe, v.Menu = sw.String(), cm.String()
}

// gestureAction is a swipe action or a menu item.
type gestureAction struct {
	node                      int
	label, icon, flags, color string
	section                   int
	// sub is the submenu the item is in, 0 for none; id is a submenu's
	// own, from 1, on the submenu itself.
	sub, id int
}

// menuActions returns a context menu's items in their sections (see
// above), c's other text outside its groups (the menu's title) and the
// sections' titles. The sections are numbered from 0 without gaps.
func (a *App) menuActions(c *html.Node) (items []gestureAction, title string, heads map[int]string) {
	heads = map[int]string{}
	var text []string
	sec := 0
	// next starts a new section, unless the current one is still empty.
	next := func() {
		if len(items) > 0 && items[len(items)-1].section == sec {
			sec++
		}
	}
	subs := 0
	// sub is the submenu the walk is in, 0 for the menu itself.
	var walk func(n *html.Node, palette, grouped bool, sub int)
	walk = func(n *html.Node, palette, grouped bool, sub int) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k.Type == html.TextNode:
				if t := strings.TrimSpace(k.Data); t != "" && !grouped {
					text = append(text, t)
				}
			case k.Type != html.ElementNode || k.Data == "svg":
			case attrOr(k, "role") == "menu" && clean(attrOr(k, "aria-label")) != "":
				// A submenu: its line, then its items; none, no line.
				subs++
				id := subs
				at := len(items)
				items = append(items, gestureAction{label: clean(attrOr(k, "aria-label")), icon: clean(attrOr(k, "data-native-icon")),
					flags: "m", section: sec, sub: sub, id: id})
				walk(k, false, true, id)
				if len(items) == at+1 {
					items = items[:at]
				}
			case sub > 0 && (k.Data == "hr" || attrOr(k, "role") == "separator"):
			case sub > 0 && (attrOr(k, "role") == "group" || hasAttr(k, "data-native-palette")):
				walk(k, false, true, sub)
			case k.Data == "hr" || attrOr(k, "role") == "separator":
				next()
			case attrOr(k, "role") == "group" || hasAttr(k, "data-native-palette"):
				next()
				pal := hasAttr(k, "data-native-palette")
				had := len(items)
				walk(k, pal, true, 0)
				if h := clean(attrOr(k, "aria-label")); h != "" && !pal && len(items) > had {
					heads[sec] = h
				}
				next()
			case a.actionable(k):
				it, ok := a.gestureAction(k)
				if !ok {
					continue
				}
				if v := attrOr(k, "aria-checked"); v == "true" || attrOr(k, "aria-pressed") == "true" {
					it.flags += "s"
				}
				if palette {
					it.flags += "p"
					if it.icon == "" {
						it.icon = clean(strings.Join(strings.Fields(textOf(k)), " "))
					}
				}
				it.section = sec
				it.sub = sub
				items = append(items, it)
			default:
				walk(k, palette, grouped, sub)
			}
		}
	}
	walk(c, false, false, 0)
	return items, clean(strings.Join(text, " ")), heads
}

// gestureAction reads a link or button as an action: its label, icon,
// flags and color; false when it has neither label nor icon.
func (a *App) gestureAction(k *html.Node) (gestureAction, bool) {
	it := gestureAction{node: a.ids[k]}
	it.icon = clean(attrOr(k, "data-native-icon"))
	it.label = attrOr(k, "aria-label")
	if it.label == "" {
		it.label = strings.Join(strings.Fields(textOf(k)), " ")
	}
	it.label = clean(it.label)
	if it.label == "" && it.icon == "" {
		return it, false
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
	return it, true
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
				it, ok := a.gestureAction(k)
				if !ok {
					continue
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
	// A context menu item's state: selected (checked), in a palette, and
	// its section, from 0.
	Selected, Palette bool
	Section           int
	// In is the submenu the item is in, 0 for the menu itself. A
	// submenu is an Action too, with Node 0 and its own Submenu id, from
	// 1, before its items.
	In, Submenu int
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
		sec := 0
		if len(f) > 4 {
			sec, _ = strconv.Atoi(f[4])
		}
		in := 0
		if len(f) > 5 {
			in, _ = strconv.Atoi(f[5])
		}
		if n == 0 && strings.Contains(f[3], "m") && len(f) > 6 {
			id, _ := strconv.Atoi(f[6])
			items = append(items, Action{Label: f[1], Icon: f[2], Section: sec, In: in, Submenu: id})
			continue
		}
		if n == 0 {
			if sec == 0 {
				title = f[1]
			}
			continue
		}
		items = append(items, Action{Node: n, Label: f[1], Icon: f[2], Section: sec, In: in,
			Destructive: strings.Contains(f[3], "d"), Disabled: strings.Contains(f[3], "o"),
			Selected: strings.Contains(f[3], "s"), Palette: strings.Contains(f[3], "p")})
	}
	return title, items
}
