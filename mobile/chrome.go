package mobile

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// The app's chrome: what the host shows around a screen's views rather
// than in them. A screen's title (and large title), its navigation bar's
// items, and the tab bar.
//
// Titles. The first screen of a stack shows a large title: the text of
// the page's first <h1>, which the page then doesn't draw (the bar
// shows it). Other screens, and a first screen without an <h1>, show
// the page's <title>, without the app's name at its end.
//
// Bar items. An element with data-native-bar puts its links and buttons
// into the screen's navigation bar and isn't drawn in the page:
//
//	data-native-bar            each link or button is a bar button
//	data-native-bar="leading"  the same, on the bar's leading side
//	data-native-bar="menu"     one bar button with a menu of them; the
//	                           element's other text is the menu's title,
//	                           data-native-icon its SF Symbol
//
// A link or button is labeled by its aria-label, else its text; with
// data-native-icon="name" it shows that SF Symbol instead, with
// data-native-avatar a round picture (its first <img>, else the
// attribute's initials), and data-native-role="destructive" makes a
// menu's item red. A tap on an item is a click on its element: a link
// navigates, a submit button submits its form.
//
// Search. An <input> with data-native-search (or the first one inside
// an element with it) is the screen's search field in the navigation
// bar, and isn't drawn in the page: UISearchController on iOS, a
// SearchView under the bar on Android. A "search" patch (Search, nil to
// remove it) tells the host; what the user types comes back as the
// input's input events, Return as keydown Enter and search, and the
// clear and Cancel buttons as an empty value with input and search.
// While the field is edited, the bar and its items stay in a sheet or a
// full-screen page and move away elsewhere (iOS; Android's bar always
// stays): data-native-search-bar="visible" or "hidden" on the input or
// the element with data-native-search chooses. The patch's Key is "bar"
// when the bar stays.
//
// Tabs: tern.json's mobile.tabs, which the router gets from the native
// build (see docs/native/navigation.md). A screen with an element
// data-native-tabs="hidden" (a layout's root, say) hides the tab bar
// while it is on top: a "tabbar" patch with type "hidden" or "".
//
// Navigation bar. tern.json's mobile.navbar is every screen's (Options.
// Navbar), and an element data-native-navbar="visible", "inline",
// "hidden" or "transparent" overrides it for its screen. "inline" is a
// bar with a small title on a stack's first screen too, from the page's
// <title> as a pushed screen's. A screen with "hidden"
// has no navigation bar: its page starts at the top of the display,
// under the status bar, whose height is env(safe-area-inset-top). With
// "transparent" the bar has no background and no title, only the back
// button and the bar items, and the page runs under it and the status
// bar: env(safe-area-inset-top) is how much of it they cover. Either way
// the page's first <h1> stays in the page (no large title). A "navbar"
// patch with type "inline", "hidden", "transparent" or "" tells the host.

const (
	barAttr    = "data-native-bar"
	tabsAttr   = "data-native-tabs"
	navbarAttr = "data-native-navbar"
	searchAttr = "data-native-search"
	// searchBarAttr says whether the navigation bar stays while the
	// search field is edited: "visible" or "hidden".
	searchBarAttr = "data-native-search-bar"
	avatarAttr    = "data-native-avatar"
)

// Tab is one tab of the tab bar: the path of its first page, its title
// and its SF Symbol.
type Tab struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Icon  string `json:"icon,omitempty"`
}

// BarItem is an item of a screen's navigation bar: a button that taps
// node N, or, with Items, a menu (Text its title).
type BarItem struct {
	Node int    `json:"n,omitempty"`
	Text string `json:"s,omitempty"`
	Icon string `json:"i,omitempty"`
	Lead bool   `json:"lead,omitempty"`
	Off  bool   `json:"off,omitempty"`
	// Bad is a destructive item (data-native-role="destructive"), red
	// in a menu.
	Bad   bool      `json:"bad,omitempty"`
	Items []BarItem `json:"items,omitempty"`
	// Avatar is the initials of an item with data-native-avatar, which
	// the host draws as a circle: Img, the URL of the first <img> in
	// it, when it has one and it loads, else the initials.
	Avatar string `json:"av,omitempty"`
	Img    string `json:"img,omitempty"`
	// AvatarBg and AvatarFg are the colors the initials are drawn in:
	// the background and color of the first element at or in the item
	// that has a background (Avatar's circle), as the page draws them.
	// data-native-color on the item sets them instead; without either,
	// the item's text color.
	AvatarBg *[4]float64 `json:"avbg,omitempty"`
	AvatarFg *[4]float64 `json:"avfg,omitempty"`
	// In a menu: Group is a group of Items shown in place, between
	// separators (an <hr> or role="group"); an item with Items and no
	// Group is a submenu (a nested data-native-bar="menu" or role="menu").
	// Check is "on" or "off" for a role="menuitemcheckbox" or
	// "menuitemradio" item (aria-checked), Radio for the latter.
	Group bool   `json:"grp,omitempty"`
	Check string `json:"chk,omitempty"`
	Radio bool   `json:"radio,omitempty"`
}

// Search is a screen's search field in the navigation bar (data-native-
// search): the <input> it stands for (Node), its placeholder, its
// accessible name and its value.
type Search struct {
	Node        int    `json:"n"`
	Placeholder string `json:"ph,omitempty"`
	Label       string `json:"s,omitempty"`
	Value       string `json:"v,omitempty"`
	// KeepBar keeps the navigation bar and its items while the field is
	// being edited: by default in a sheet or a full-screen page, else
	// with data-native-search-bar="visible" ("hidden" moves it away).
	KeepBar bool `json:"bar,omitempty"`
}

// setTabs sets the tab bar's tabs, from the router's JSON.
func (a *App) setTabs(js string) error {
	var tabs []Tab
	if err := json.Unmarshal([]byte(js), &tabs); err != nil {
		return fmt.Errorf("mobile: tabs: %w", err)
	}
	a.tabs = tabs
	if a.active >= len(tabs) {
		a.active = 0
	}
	a.out = append(a.out, Patch{Op: "tabs", Tabs: tabs})
	return nil
}

// Tabs returns the tab bar's tabs (none without a tab bar) and the
// active one.
func (a *App) Tabs() ([]Tab, int) { return a.tabs, a.active }

// TopScreen returns the screen on top of the stack shown (of the tab
// shown, with tabs), or 0.
func (a *App) TopScreen() int {
	if sc := a.top(); sc != nil {
		return sc.id
	}
	return 0
}

// ScreenBar returns a screen's navigation bar items.
func (a *App) ScreenBar(id int) []BarItem {
	if sc := a.screens[id]; sc != nil {
		return sc.items
	}
	return nil
}

// ScreenHidesTabs reports whether a screen hides the tab bar while it is
// on top (data-native-tabs="hidden").
func (a *App) ScreenHidesTabs(id int) bool {
	sc := a.screens[id]
	return sc != nil && sc.noTabs
}

// ScreenNavbar returns a screen's navigation bar: "" (a bar with its
// title), inline (a small title), hidden or transparent
// (data-native-navbar).
func (a *App) ScreenNavbar(id int) string {
	if sc := a.screens[id]; sc != nil {
		return sc.navbar
	}
	return ""
}

// SetSafeArea sets what env(safe-area-inset-top), -right, -bottom and
// -left are on a screen whose page runs under a transparent navigation
// bar (data-native-navbar="transparent"): the status bar and the bar at
// the top, in CSS pixels. Other screens' pages are inside the safe area,
// where they are 0, except under a hidden bar (SetStatusBar). It returns
// the patches.
func (a *App) SetSafeArea(top, right, bottom, left float64) []Patch {
	return a.setInsets(func() { a.opts.SafeArea = [4]float64{top, right, bottom, left} })
}

// SetStatusBar sets env(safe-area-inset-top) on a screen without a
// navigation bar (data-native-navbar="hidden"), whose page starts at the
// top of the display: the status bar's height, in CSS pixels. It returns
// the patches.
func (a *App) SetStatusBar(top float64) []Patch {
	return a.setInsets(func() { a.opts.StatusBar = top })
}

// setInsets runs set, which changes the insets, and lays out again the
// screens whose env(safe-area-inset-*) changed.
func (a *App) setInsets(set func()) []Patch {
	a.Last = Timing{}
	a.out = a.out[:0]
	was := map[*screen][4]float64{}
	for _, sc := range a.screens {
		was[sc] = a.safeArea(sc.navbar)
	}
	set()
	for _, sc := range a.screens {
		if a.safeArea(sc.navbar) != was[sc] {
			sc.live = a.newLive(sc)
			sc.dirty = true
		}
	}
	return a.update()
}

// safeArea is env(safe-area-inset-top, -right, -bottom, -left) on a
// screen with the navigation bar nb: under a transparent bar, the status
// bar and the bar; without a bar, the status bar; else nothing, as the
// page starts below them.
func (a *App) safeArea(nb string) [4]float64 {
	switch nb {
	case "transparent":
		return a.opts.SafeArea
	case "hidden":
		return [4]float64{a.opts.StatusBar, 0, 0, 0}
	}
	return [4]float64{}
}

// ScreenTab returns the tab whose stack a screen is in.
func (a *App) ScreenTab(id int) int {
	if sc := a.screens[id]; sc != nil {
		return sc.tab
	}
	return 0
}

// SelectTab tells a router app that the user chose tab i, and returns
// the patches: the tab's first screen opens when it is first chosen.
func (a *App) SelectTab(i int) ([]Patch, error) {
	if i < 0 || i >= len(a.tabs) {
		return nil, nil
	}
	a.active = i
	t := time.Now()
	out, err := a.call("tab", i)
	if err != nil {
		return nil, err
	}
	return a.after(t, out)
}

// isRoot reports whether sc is the first screen of its stack.
func (a *App) isRoot(sc *screen) bool {
	for _, id := range a.order {
		if o := a.screens[id]; o.tab == sc.tab {
			return o == sc
		}
	}
	return false
}

// chromePatches finds each screen's title and bar items, and returns a
// patch for each that changed.
func (a *App) chromePatches() []Patch {
	if len(a.titles) == 0 && len(a.heads) == 0 && len(a.bars) == 0 && len(a.searches) == 0 && !a.searchSet && len(a.tabHiders) == 0 && !a.noTabs && len(a.navbars) == 0 && !a.navbarSet && (a.opts.Navbar == "" || a.opts.Navbar == "visible") {
		return nil
	}
	titles := map[*screen]*html.Node{}
	for n := range a.titles {
		if sc := a.screenOf(n); sc != nil {
			// The last: a page's comes after its layouts'.
			if b := titles[sc]; b == nil || a.ids[n] > a.ids[b] {
				titles[sc] = n
			}
		}
	}
	heads := map[*screen]*html.Node{}
	for n := range a.heads {
		if sc := a.screenOf(n); sc != nil && !inside(n, "tern-head") {
			if b := heads[sc]; b == nil || before(n, b) {
				heads[sc] = n
			}
		}
	}
	bars := map[*screen][]*html.Node{}
	for n := range a.bars {
		if sc := a.screenOf(n); sc != nil {
			bars[sc] = append(bars[sc], n)
		}
	}
	searches := map[*screen]*html.Node{}
	for n := range a.searches {
		in := searchInput(n)
		if in == nil {
			continue
		}
		if sc := a.screenOf(n); sc != nil {
			if b := searches[sc]; b == nil || before(in, b) {
				searches[sc] = in
			}
		}
	}
	a.searchSet = len(searches) > 0
	noTabs := map[*screen]bool{}
	for n := range a.tabHiders {
		if v, _ := attr(n, tabsAttr); v == "hidden" {
			if sc := a.screenOf(n); sc != nil {
				noTabs[sc] = true
			}
		}
	}
	a.noTabs = len(noTabs) > 0
	// A screen's bar: the app's (mobile.navbar), unless an element says
	// otherwise; the last in document order wins, so a page's element
	// overrides one around it in a layout.
	byScreen := map[*screen][]*html.Node{}
	for n := range a.navbars {
		v, _ := attr(n, navbarAttr)
		if v != "visible" && v != "inline" && v != "hidden" && v != "transparent" {
			continue
		}
		if sc := a.screenOf(n); sc != nil {
			byScreen[sc] = append(byScreen[sc], n)
		}
	}
	navbars := map[*screen]string{}
	for sc, ns := range byScreen {
		sortDoc(ns)
		navbars[sc], _ = attr(ns[len(ns)-1], navbarAttr)
	}
	a.navbarSet = len(navbars) > 0
	var out []Patch
	for _, id := range a.order {
		sc := a.screens[id]
		if noTabs[sc] != sc.noTabs {
			sc.noTabs = noTabs[sc]
			p := Patch{Op: "tabbar", S: sc.id}
			if sc.noTabs {
				p.Type = "hidden"
			}
			out = append(out, p)
		}
		nb := navbars[sc]
		if nb == "" {
			nb = a.opts.Navbar
		}
		if nb == "visible" {
			nb = ""
		}
		if nb != sc.navbar {
			was := sc.navbar
			sc.navbar = nb
			out = append(out, Patch{Op: "navbar", S: sc.id, Type: nb})
			if a.safeArea(was) != a.safeArea(nb) {
				// env(safe-area-inset-*) changes.
				sc.live = a.newLive(sc)
				sc.dirty = true
			}
		}
		h1 := heads[sc]
		if !a.isRoot(sc) || sc.navbar != "" {
			// No large title without a bar that shows it.
			h1 = nil
		}
		if h1 != sc.h1 {
			if old := sc.h1; old != nil && a.screenOf(old) == sc {
				removeAttr(old, "data-tern-title")
				a.changed(old)
			}
			if h1 != nil {
				setAttr(h1, "data-tern-title", "")
				a.changed(h1)
			}
			sc.h1 = h1
		}
		title := ""
		switch {
		case h1 != nil:
			title = strings.Join(strings.Fields(textOf(h1)), " ")
		case titles[sc] != nil:
			title = a.trimTitle(strings.Join(strings.Fields(textOf(titles[sc])), " "))
		}
		if title != sc.title {
			sc.title = title
			out = append(out, Patch{Op: "title", S: sc.id, Title: title})
		}
		if p, ok := a.searchPatch(sc, searches[sc]); ok {
			out = append(out, p)
		}
		list := bars[sc]
		if len(list) == 0 && sc.bar == "" {
			continue
		}
		sortDoc(list)
		var items []BarItem
		for _, n := range list {
			items = append(items, a.barItems(sc, n)...)
		}
		b, _ := json.Marshal(items)
		if string(b) != sc.bar {
			sc.bar, sc.items = string(b), items
			if len(items) == 0 {
				sc.bar = ""
			}
			out = append(out, Patch{Op: "bar", S: sc.id, Bar: items})
		}
	}
	return out
}

// barItems returns the bar items of an element with data-native-bar.
func (a *App) barItems(sc *screen, c *html.Node) []BarItem {
	mode, _ := attr(c, barAttr)
	lead := mode == "leading"
	var items []BarItem
	var text []string
	add := func(k *html.Node) {
		it := BarItem{Node: a.ids[k], Lead: lead, Off: hasAttr(k, "disabled"), Bad: attrOr(k, "data-native-role") == "destructive"}
		it.Icon, _ = attr(k, "data-native-icon")
		it.Text, _ = attr(k, "aria-label")
		if it.Text == "" {
			it.Text = strings.Join(strings.Fields(textOf(k)), " ")
		}
		if av, ok := attr(k, avatarAttr); ok {
			it.Avatar = strings.TrimSpace(av)
			if it.Avatar == "" {
				it.Avatar = initials(it.Text)
			}
			if img := firstImg(k); img != "" {
				it.Img = a.resolve(img)
			}
			it.AvatarBg, it.AvatarFg = a.avatarColors(sc, k)
		}
		if it.Text != "" || it.Icon != "" || it.Avatar != "" {
			items = append(items, it)
		}
	}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k.Type == html.TextNode:
				if t := strings.TrimSpace(k.Data); t != "" {
					text = append(text, t)
				}
			case k.Type != html.ElementNode || k.Data == "tern-head" || k.Data == "svg":
			case a.actionable(k):
				add(k)
			default:
				walk(k)
			}
		}
	}
	switch {
	case mode == "menu":
		items, text = a.barMenuItems(c)
	case a.actionable(c):
		// A link or button with data-native-bar is itself the item.
		add(c)
	default:
		walk(c)
	}
	if mode != "menu" || (len(items) == 1 && len(text) == 0 && len(items[0].Items) == 0) {
		return items
	}
	if len(items) == 0 {
		return nil
	}
	m := BarItem{Text: strings.Join(text, " "), Lead: false, Items: items}
	m.Icon, _ = attr(c, "data-native-icon")
	if m.Icon == "" {
		m.Icon = "ellipsis.circle"
	}
	for i := range m.Items {
		m.Items[i].Lead = false
	}
	return []BarItem{m}
}

// menuItem is the bar item of a link or button in a menu.
func (a *App) menuItem(k *html.Node) BarItem {
	it := BarItem{Node: a.ids[k], Off: hasAttr(k, "disabled") || attrOr(k, "aria-disabled") == "true", Bad: attrOr(k, "data-native-role") == "destructive"}
	it.Icon, _ = attr(k, "data-native-icon")
	it.Text, _ = attr(k, "aria-label")
	if it.Text == "" {
		it.Text = strings.Join(strings.Fields(textOf(k)), " ")
	}
	switch attrOr(k, "role") {
	case "menuitemradio":
		it.Radio = true
		fallthrough
	case "menuitemcheckbox":
		it.Check = "off"
		if attrOr(k, "aria-checked") == "true" {
			it.Check = "on"
		}
	}
	return it
}

// barMenuItems returns the items of a menu (data-native-bar="menu"): its
// links and buttons, in groups where an <hr> (or role="separator")
// parts them or a role="group" holds them, and submenus where a nested
// data-native-bar="menu" or role="menu" holds them, titled by its
// aria-label or its own text. text is the menu's other text, its title.
func (a *App) barMenuItems(c *html.Node) (items []BarItem, text []string) {
	var seg []BarItem
	var segs [][]BarItem
	split := false
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			if k.Type == html.TextNode {
				if t := strings.TrimSpace(k.Data); t != "" {
					text = append(text, t)
				}
				continue
			}
			if k.Type != html.ElementNode || k.Data == "tern-head" || k.Data == "svg" {
				continue
			}
			role := attrOr(k, "role")
			bar, _ := attr(k, barAttr)
			switch {
			case k.Data == "hr" || role == "separator":
				segs, seg, split = append(segs, seg), nil, true
			case role == "group":
				sub, _ := a.barMenuItems(k)
				if len(sub) > 0 {
					segs, seg, split = append(segs, seg), nil, true
					segs = append(segs, sub)
				}
			case bar == "menu" || role == "menu":
				sub, t := a.barMenuItems(k)
				if len(sub) > 0 {
					m := BarItem{Items: sub}
					m.Icon, _ = attr(k, "data-native-icon")
					m.Text, _ = attr(k, "aria-label")
					if m.Text == "" {
						m.Text = strings.Join(t, " ")
					}
					seg = append(seg, m)
				}
			case a.actionable(k):
				if it := a.menuItem(k); it.Text != "" || it.Icon != "" {
					seg = append(seg, it)
				}
			default:
				walk(k)
			}
		}
	}
	walk(c)
	if !split {
		return seg, text
	}
	segs = append(segs, seg)
	for _, g := range segs {
		if len(g) > 0 {
			items = append(items, BarItem{Group: true, Items: g})
		}
	}
	return items, text
}

// initials are the first letters of a label's first two words, as Tern
// UI's Avatar shows them, or "?" without any.
func initials(label string) string {
	var b strings.Builder
	for i, w := range strings.Fields(label) {
		if i == 2 {
			break
		}
		r := []rune(w)
		b.WriteString(strings.ToUpper(string(r[0])))
	}
	if b.Len() == 0 {
		return "?"
	}
	return b.String()
}

// firstImg returns the src of the first <img> in n that has one.
func firstImg(n *html.Node) string {
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if k.Type != html.ElementNode {
			continue
		}
		if k.Data == "img" {
			if src := strings.TrimSpace(attrOr(k, "src")); src != "" {
				return src
			}
		}
		if src := firstImg(k); src != "" {
			return src
		}
	}
	return ""
}

// searchInput is the <input> of an element with data-native-search: the
// element itself, else the first <input> in it.
func searchInput(n *html.Node) *html.Node {
	if n.Data == "input" {
		return n
	}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if k.Type != html.ElementNode {
			continue
		}
		if in := searchInput(k); in != nil {
			return in
		}
	}
	return nil
}

// searchPatch returns the "search" patch for a screen whose search
// field is in (nil: none), if it changed since the last one. The value
// is sent only when the app changed it: what the user types is the
// host's already (searchTyped).
func (a *App) searchPatch(sc *screen, in *html.Node) (Patch, bool) {
	var s *Search
	if in != nil {
		s = &Search{Node: a.ids[in], Placeholder: attrOr(in, "placeholder"), Label: attrOr(in, "aria-label"), Value: attrOr(in, "value")}
		if s.Label == "" {
			s.Label = s.Placeholder
		}
		s.KeepBar = slices.Contains(a.modals, sc.tab)
		switch searchBar(in) {
		case "visible":
			s.KeepBar = true
		case "hidden":
			s.KeepBar = false
		}
	}
	var key string
	if s != nil {
		b, _ := json.Marshal(s)
		key = string(b)
	}
	if key == sc.search {
		return Patch{}, false
	}
	sc.search = key
	if s == nil {
		return Patch{Op: "search", S: sc.id}, true
	}
	p := Patch{Op: "search", S: sc.id, N: s.Node, Title: s.Placeholder, Type: s.Label, Arg: s.Value}
	if s.KeepBar {
		p.Key = "bar"
	}
	return p, true
}

// searchBar is the data-native-search-bar of a search field: on the
// input, or on an element around it up to the one with data-native-search.
func searchBar(in *html.Node) string {
	for n := in; n != nil && n.Type == html.ElementNode; n = n.Parent {
		if v, ok := attr(n, searchBarAttr); ok {
			return strings.ToLower(strings.TrimSpace(v))
		}
		if hasAttr(n, searchAttr) {
			break
		}
	}
	return ""
}

// searchTyped notes that the user typed value into node id: when it is a
// screen's search field, the host has it already and needs no patch.
func (a *App) searchTyped(id int, value string) {
	for _, sc := range a.screens {
		if sc.search == "" {
			continue
		}
		var s Search
		if json.Unmarshal([]byte(sc.search), &s) == nil && s.Node == id {
			s.Value = value
			b, _ := json.Marshal(s)
			sc.search = string(b)
		}
	}
}

// actionable reports whether a tap on n does something: a link, a
// button, or an element that listens to click.
func (a *App) actionable(n *html.Node) bool {
	switch n.Data {
	case "a":
		if _, ok := attr(n, "href"); ok {
			return true
		}
	case "button":
		return true
	case "input":
		typ, _ := attr(n, "type")
		if typ == "submit" || typ == "button" || typ == "reset" {
			return true
		}
	}
	if attrOr(n, "role") == "button" {
		return true
	}
	return a.listens[a.ids[n]]["click"]
}

// inside reports whether n has an ancestor named tag.
func inside(n *html.Node, tag string) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && p.Data == tag {
			return true
		}
	}
	return false
}

// before reports whether x comes before y in document order (both in
// one tree).
func before(x, y *html.Node) bool {
	if x == y {
		return false
	}
	path := func(n *html.Node) []*html.Node {
		var p []*html.Node
		for ; n != nil; n = n.Parent {
			p = append(p, n)
		}
		return p
	}
	px, py := path(x), path(y)
	i, j := len(px)-1, len(py)-1
	for i >= 0 && j >= 0 && px[i] == py[j] {
		i, j = i-1, j-1
	}
	switch {
	case i < 0:
		return true // x is an ancestor of y
	case j < 0:
		return false
	}
	for s := px[i].NextSibling; s != nil; s = s.NextSibling {
		if s == py[j] {
			return true
		}
	}
	return false
}

// sortDoc sorts nodes of one tree in document order.
func sortDoc(ns []*html.Node) {
	for i := 1; i < len(ns); i++ {
		for j := i; j > 0 && before(ns[j], ns[j-1]); j-- {
			ns[j], ns[j-1] = ns[j-1], ns[j]
		}
	}
}

// avatarColors returns the colors of an avatar bar item k's initials:
// with data-native-color, that color on a soft tint of it; else the
// background and text color of the first element at or in k with a
// background, such as Avatar's circle (--tern-accent-soft and
// --tern-accent); else k's own text color on a soft tint of it.
// Natively the bar's elements aren't drawn (display: none), so their
// styles are computed for this.
func (a *App) avatarColors(sc *screen, k *html.Node) (bg, fg *[4]float64) {
	soft := func(c [4]float64) (*[4]float64, *[4]float64) {
		c = col(c)
		b := c
		b[3] = round(c[3] * 0.16)
		return &b, &c
	}
	if s := attrOr(k, "data-native-color"); s != "" {
		if c, ok := layout.ParseColor(s); ok {
			return soft(c)
		}
	}
	if sc == nil || sc.live == nil {
		return nil, nil
	}
	var walk func(n *html.Node) bool
	walk = func(n *html.Node) bool {
		if n.Type != html.ElementNode || n.Data == "svg" || n.Data == "img" {
			return false
		}
		if b, f, ok := sc.live.Colors(n); ok && b.A > 0 {
			cb, cf := col([4]float64{b.R, b.G, b.B, b.A}), col([4]float64{f.R, f.G, f.B, f.A})
			bg, fg = &cb, &cf
			return true
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if walk(c) {
				return true
			}
		}
		return false
	}
	if walk(k) {
		return bg, fg
	}
	if _, f, ok := sc.live.Colors(k); ok && f.A > 0 {
		return soft([4]float64{f.R, f.G, f.B, f.A})
	}
	return nil, nil
}
