package mobile

import (
	"encoding/json"
	"strings"

	"golang.org/x/net/html"
)

// The menu bar's commands, on a Mac. An element with data-native-menu
// puts its links and buttons into the menu bar's menu of that name, as
// items that click them:
//
//	<div data-native-menu="File">
//	  <button data-native-shortcut="mod+n" onclick={add}>New Todo</button>
//	</div>
//
// A menu named as one of the Mac's (File, Edit, View, Window, Help) gets
// the items at its top; another name adds a menu after View. An item's
// text is its aria-label, else its text; data-native-shortcut is its
// keyboard shortcut, as hotkey() writes one (mod is ⌘); a disabled
// button is a disabled item. The menus are the top screen's: they change
// as the user moves between screens. The element isn't drawn natively; in
// a browser it is ordinary markup (hide it there with CSS if need be).
// iPhones and Android show nothing for it.
const (
	menuBarAttr  = "data-native-menu"
	shortcutAttr = "data-native-shortcut"
)

// Menu is a menu of the menu bar (a menu patch's arg, as JSON).
type Menu struct {
	Title string     `json:"t"`
	Items []MenuItem `json:"items"`
}

// MenuItem is a command in a Menu: it clicks Node.
type MenuItem struct {
	Node int    `json:"n"`
	Text string `json:"s"`
	// Key is the shortcut, such as mod+shift+n; "" none.
	Key  string `json:"k,omitempty"`
	Icon string `json:"i,omitempty"`
	Off  bool   `json:"off,omitempty"`
}

// menuPatches returns a menu patch when the top screen's menus changed.
func (a *App) menuPatches() []Patch {
	if len(a.menus) == 0 && a.menuSent == "" {
		return nil
	}
	top := a.top()
	var els []*html.Node
	for n := range a.menus {
		if sc := a.screenOf(n); sc != nil && sc == top {
			els = append(els, n)
		}
	}
	sortDoc(els)
	var menus []Menu
	for _, n := range els {
		title, _ := attr(n, menuBarAttr)
		title = clean(strings.TrimSpace(title))
		if title == "" {
			continue
		}
		i := -1
		for j := range menus {
			if menus[j].Title == title {
				i = j
			}
		}
		if i < 0 {
			menus = append(menus, Menu{Title: title})
			i = len(menus) - 1
		}
		menus[i].Items = append(menus[i].Items, a.menuItems(n)...)
	}
	b, _ := json.Marshal(menus)
	s := string(b)
	if len(menus) == 0 {
		s = ""
	}
	if s == a.menuSent {
		return nil
	}
	a.menuSent = s
	if s == "" {
		s = "[]"
	}
	return []Patch{{Op: "menu", Arg: s}}
}

// menuItems returns the links and buttons under c as menu items.
func (a *App) menuItems(c *html.Node) []MenuItem {
	var items []MenuItem
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k.Type != html.ElementNode || k.Data == "svg":
			case a.actionable(k):
				it := MenuItem{Node: a.ids[k], Off: hasAttr(k, "disabled")}
				it.Icon, _ = attr(k, "data-native-icon")
				it.Key, _ = attr(k, shortcutAttr)
				it.Text, _ = attr(k, "aria-label")
				if it.Text == "" {
					it.Text = strings.Join(strings.Fields(textOf(k)), " ")
				}
				it.Text = clean(it.Text)
				if it.Text != "" {
					items = append(items, it)
				}
			default:
				walk(k)
			}
		}
	}
	walk(c)
	return items
}
