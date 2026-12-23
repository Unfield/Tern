package mobile

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Accessibility: what VoiceOver and TalkBack read. Go works it out from
// the elements, as a browser builds its accessibility tree from the DOM,
// and sends it with each view; the hosts only map it to their platform's
// API (see docs/adr/0037-native-accessibility.md). Nothing here knows a
// component: it reads roles, ARIA attributes, labels and text.
//
// A view's accessibility is:
//
//	Role   the element's role: its role attribute (the first one Tern
//	       knows) or its tag's implicit role, normalized (img is image,
//	       presentation is none, meter is progressbar); "text" for a
//	       block of plain text
//	Label  its accessible name: aria-labelledby, aria-label, a field's
//	       <label>, an image's alt, the text of a button, link, heading,
//	       tab, cell or row, then title
//	AX     flags (the ax* constants): one element or a container, hidden,
//	       modal, and the states
//	Level  a heading's level, from h1-h6 or aria-level
//	Value  a slider's or progress bar's value as read (aria-valuetext,
//	       the value, or a percentage), a combobox's shown choice
//	Desc   the hint: aria-describedby's text, and aria-errormessage's
//	       when the element is invalid
//	Span   "min max now" of a slider or progress bar ("now" empty for an
//	       indeterminate one)
//	Set    "pos size" of an item among its siblings of the same role
//	       (list items, tabs, options, menu items, radios), "0 size"
//	       for a list, tab list, listbox, menu or radio group
const (
	// axElement: the view is one element. Its text and subviews are
	// read as part of it (a button's label, a row's lines), not one by
	// one.
	axElement = 1 << iota
	// axHidden: neither the view nor its subtree is read (aria-hidden,
	// inert, a decorative image, a label read as its field's name).
	axHidden
	// axModal: a modal dialog; what is outside it isn't read.
	axModal
	axChecked   // aria-checked=true, a checked checkbox or radio
	axMixed     // aria-checked=mixed, an indeterminate checkbox
	axSelected  // aria-selected=true
	axExpanded  // aria-expanded=true
	axCollapsed // aria-expanded=false
	axPressed   // aria-pressed=true (or mixed)
	axToggle    // aria-pressed is set: a toggle button
	axDisabled  // disabled, aria-disabled=true
	axInvalid   // aria-invalid other than false
	axRequired  // required, aria-required=true
	axCurrent   // aria-current other than false
	// axAdjustable: a slider. Swiping up or down (VoiceOver, TalkBack's
	// adjust) sends keydown ArrowRight or ArrowLeft, ArrowUp or
	// ArrowDown with axVertical, as a browser does for an ARIA slider.
	axAdjustable
	axVertical // aria-orientation=vertical
	// axLandmark: a landmark (banner, navigation, main, complementary,
	// contentinfo, search, and region and form when named), which
	// VoiceOver's rotor moves between; Label is its name, if it has one.
	axLandmark
)

// landmarkRoles are the landmark roles; region and form are landmarks
// only with a name, as in browsers.
var landmarkRoles = map[string]bool{"banner": true, "navigation": true, "main": true, "complementary": true,
	"contentinfo": true, "search": true, "region": true, "form": true}

// knownRoles are the roles Tern maps, as the hosts name them.
var knownRoles = map[string]string{
	"alert": "alert", "alertdialog": "alertdialog", "article": "article", "banner": "banner",
	"button": "button", "cell": "cell", "checkbox": "checkbox", "columnheader": "columnheader",
	"combobox": "combobox", "complementary": "complementary", "contentinfo": "contentinfo",
	"dialog": "dialog", "feed": "list", "figure": "figure", "form": "form", "grid": "grid",
	"gridcell": "cell", "group": "group", "heading": "heading", "img": "image", "image": "image",
	"link": "link", "list": "list", "listbox": "listbox", "listitem": "listitem", "log": "log",
	"main": "main", "marquee": "status", "math": "image", "menu": "menu", "menubar": "menubar",
	"menuitem": "menuitem", "menuitemcheckbox": "menuitemcheckbox", "menuitemradio": "menuitemradio",
	"meter": "progressbar", "navigation": "navigation", "none": "none", "note": "note",
	"option": "option", "presentation": "none", "progressbar": "progressbar", "radio": "radio",
	"radiogroup": "radiogroup", "region": "region", "row": "row", "rowheader": "rowheader",
	"scrollbar": "slider", "search": "search", "searchbox": "searchbox", "separator": "separator",
	"slider": "slider", "spinbutton": "slider", "status": "status", "switch": "switch",
	"tab": "tab", "table": "table", "tablist": "tablist", "tabpanel": "tabpanel", "term": "term",
	"textbox": "textbox", "timer": "status", "toolbar": "toolbar", "tooltip": "tooltip",
	"tree": "tree", "treegrid": "grid", "treeitem": "treeitem",
}

// roleOf returns n's role: the first role of its role attribute that
// Tern knows, else the role its tag implies ("" for none).
func roleOf(n *html.Node) string {
	if v, ok := attr(n, "role"); ok {
		for r := range strings.FieldsSeq(v) {
			if k, ok := knownRoles[strings.ToLower(r)]; ok {
				return k
			}
		}
	}
	switch n.Data {
	case "a", "area":
		if _, ok := attr(n, "href"); ok {
			return "link"
		}
	case "button", "summary":
		return "button"
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return "heading"
	case "img":
		if alt, ok := attr(n, "alt"); ok && alt == "" && !hasAttr(n, "aria-label") && !hasAttr(n, "aria-labelledby") {
			return "none" // decorative
		}
		return "image"
	case "input":
		switch t := strings.ToLower(attrOr(n, "type")); t {
		case "checkbox":
			if isSwitch(n) {
				return "switch"
			}
			return "checkbox"
		case "radio":
			return "radio"
		case "range":
			return "slider"
		case "button", "submit", "reset", "image", "file", "color":
			return "button"
		case "hidden":
			return "none"
		case "search":
			if hasAttr(n, "list") {
				return "combobox"
			}
			return "searchbox"
		case "date", "time", "datetime-local", "month", "week":
			return ""
		default:
			if hasAttr(n, "list") {
				return "combobox"
			}
			return "textbox"
		}
	case "textarea":
		return "textbox"
	case "select":
		if hasAttr(n, "multiple") {
			return "listbox"
		}
		return "combobox"
	case "ul", "ol", "menu":
		return "list"
	case "li":
		if p := n.Parent; p != nil && p.Type == html.ElementNode {
			if r := roleOf(p); r == "list" {
				return "listitem"
			}
		}
	case "dialog":
		return "dialog"
	case "progress", "meter":
		return "progressbar"
	case "nav":
		return "navigation"
	case "main":
		return "main"
	case "aside":
		return "complementary"
	case "header", "footer":
		// The page's header and footer, not an article's or a section's.
		for p := n.Parent; p != nil; p = p.Parent {
			if p.Type == html.ElementNode {
				switch p.Data {
				case "article", "aside", "main", "nav", "section":
					return ""
				}
			}
		}
		if n.Data == "header" {
			return "banner"
		}
		return "contentinfo"
	case "article":
		return "article"
	case "fieldset", "details", "optgroup":
		return "group"
	case "table":
		return "table"
	case "tr":
		return "row"
	case "td":
		return "cell"
	case "th":
		return "columnheader"
	case "output":
		return "status"
	case "hr":
		return "separator"
	case "option":
		return "option"
	case "section":
		if hasAttr(n, "aria-label") || hasAttr(n, "aria-labelledby") {
			return "region"
		}
	case "form", "search":
		if n.Data == "search" {
			return "search"
		}
		if hasAttr(n, "aria-label") || hasAttr(n, "aria-labelledby") {
			return "form"
		}
	}
	return ""
}

// leafRoles are read as one element, their content as their name.
var leafRoles = map[string]bool{
	"button": true, "link": true, "heading": true, "image": true, "checkbox": true, "radio": true,
	"switch": true, "tab": true, "menuitem": true, "menuitemcheckbox": true, "menuitemradio": true,
	"option": true, "slider": true, "progressbar": true, "textbox": true, "searchbox": true,
	"combobox": true, "separator": true, "tooltip": true,
}

// groupRoles are one element when nothing in them is interactive: a row
// of a list reads as one line, a toast as its message.
var groupRoles = map[string]bool{
	"listitem": true, "row": true, "cell": true, "columnheader": true, "rowheader": true,
	"treeitem": true, "alert": true, "status": true, "log": true, "note": true, "term": true,
	"text": true, "": true,
}

// nameFromContent are the roles whose name is their text when they have
// no label.
var nameFromContent = map[string]bool{
	"button": true, "link": true, "heading": true, "checkbox": true, "radio": true, "switch": true,
	"tab": true, "menuitem": true, "menuitemcheckbox": true, "menuitemradio": true, "option": true,
	"treeitem": true, "cell": true, "columnheader": true, "rowheader": true, "row": true,
	"tooltip": true, "listitem": true, "alert": true, "status": true, "log": true, "note": true,
	"term": true, "text": true, "": true,
}

// itemRoles are counted among their siblings (Set): the role of their
// container.
var itemRoles = map[string]string{
	"listitem": "list", "tab": "tablist", "option": "listbox", "menuitem": "menu",
	"menuitemcheckbox": "menu", "menuitemradio": "menu", "radio": "radiogroup", "treeitem": "tree",
}

// interactiveRoles make a container more than one element: they are
// read, and activated, on their own.
var interactiveRoles = map[string]bool{
	"button": true, "link": true, "checkbox": true, "radio": true, "switch": true, "tab": true,
	"menuitem": true, "menuitemcheckbox": true, "menuitemradio": true, "option": true,
	"slider": true, "textbox": true, "searchbox": true, "combobox": true, "listbox": true,
	"gridcell": true, "treeitem": true,
}

// phrasing are the tags whose boxes are part of a line of text: a block
// of text keeps them in its one element.
var phrasing = map[string]bool{
	"span": true, "b": true, "strong": true, "em": true, "i": true, "u": true, "s": true,
	"small": true, "code": true, "kbd": true, "samp": true, "var": true, "mark": true,
	"abbr": true, "time": true, "data": true, "sub": true, "sup": true, "q": true, "cite": true,
	"bdi": true, "bdo": true, "dfn": true, "ins": true, "del": true, "br": true, "wbr": true,
}

// access fills in v's accessibility from f, the frame of its element.
func (vs *views) access(v *View, f *layout.Frame) {
	n := f.Node
	if n == nil || n.Type != html.ElementNode {
		return
	}
	a := vs.a
	role := roleOf(n)
	if axHiddenNode(n) || role == "none" && (n.Data == "img" || n.Data == "svg") || role == "separator" && !focusable(n) {
		v.AX = axHidden
		return
	}
	if role == "none" {
		role = ""
	}
	// A checkbox or radio button inside its <label> is read as the
	// label: one element, the label's text and the control's state
	// (Tern UI hides the control itself and draws its own).
	if isToggle(n) && toggleLabel(a, n) != nil {
		v.AX = axHidden
		return
	}
	proxy := false
	if n.Data == "label" && role == "" {
		if c := labeledControl(a, n); c != nil {
			if !isAncestor(n, c) {
				// A <label for> is read as its field's name.
				v.AX = axHidden
				return
			}
			if isToggle(c) && toggleLabel(a, c) == n {
				proxy, role = true, roleOf(c)
			}
		}
	}
	if role == "" && namesControl(n) {
		// The text that names a control (aria-labelledby) is read
		// with it, even when a tap on it toggles the control.
		v.AX = axHidden
		return
	}
	if role == "" && v.Tap && n.Data != "label" && !vs.interactiveInside(n) {
		// A box that listens to click is something to press, unless
		// it holds buttons, links or fields of its own (a click on them
		// bubbles up to it): those are read, and pressed, each.
		role = "button"
	}
	element := false
	switch {
	case proxy:
		element = true
	case v.Kind == "web":
		// A web view is a container: the screen reader reads its page.
	case v.Kind != "box" && v.Kind != "scroll":
		element = true // a native control or an image
	case leafRoles[role]:
		element = true
	case groupRoles[role]:
		if role == "" {
			if !vs.textBlock(f) {
				break
			}
			role = "text"
		}
		element = !vs.interactiveInside(n)
	}
	if element {
		v.AX |= axElement
	}
	v.Role = role
	if role == "text" && !element {
		v.Role = ""
	}

	// The name.
	var name string
	if proxy {
		c := labeledControl(a, n)
		if name = vs.name(c, role, false); name == "" {
			name = vs.text(n)
		}
		// The rest is the control's.
		n = c
	} else {
		name = vs.name(n, role, element)
	}
	v.Label = name
	if role == "text" && name == "" {
		v.AX &^= axElement
		v.Role = ""
	}

	// States.
	switch c, _ := attr(n, "aria-checked"); c {
	case "true":
		v.AX |= axChecked
	case "mixed":
		v.AX |= axMixed
	}
	if n.Data == "input" {
		if t := attrOr(n, "type"); t == "checkbox" || t == "radio" {
			if hasAttr(n, "indeterminate") {
				v.AX |= axMixed
			} else if hasAttr(n, "checked") {
				v.AX |= axChecked
			}
		}
	}
	if attrOr(n, "aria-selected") == "true" || n.Parent != nil && n.Parent.Data == "td" && attrOr(n.Parent, "aria-selected") == "true" {
		// A grid's cell can be selected, and is read as the button in it.
		v.AX |= axSelected
	}
	switch e, _ := attr(n, "aria-expanded"); e {
	case "true":
		v.AX |= axExpanded
	case "false":
		v.AX |= axCollapsed
	}
	if p, ok := attr(n, "aria-pressed"); ok && p != "undefined" {
		v.AX |= axToggle
		if p == "true" || p == "mixed" {
			v.AX |= axPressed
		}
	}
	if attrOr(n, "aria-disabled") == "true" || disabled(n) {
		v.AX |= axDisabled
	}
	if iv, ok := attr(n, "aria-invalid"); ok && iv != "false" && iv != "" || hasAttr(n, layout.UserInvalidAttr) {
		v.AX |= axInvalid
	}
	if attrOr(n, "aria-required") == "true" || isField(n) && hasAttr(n, "required") {
		v.AX |= axRequired
	}
	if c, ok := attr(n, "aria-current"); ok && c != "false" && c != "" {
		v.AX |= axCurrent
	}
	if hasAttr(n, modalAttr) || attrOr(n, "aria-modal") == "true" {
		v.AX |= axModal
	}

	// The heading's level, the value, the range.
	switch role {
	case "heading":
		v.Level = 2
		if len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' {
			v.Level = int(n.Data[1] - '0')
		}
		if l, err := strconv.Atoi(attrOr(n, "aria-level")); err == nil && l > 0 {
			v.Level = l
		}
	case "slider", "progressbar":
		vs.rangeOf(v, n, role)
	case "combobox":
		if !isField(n) && name != "" {
			if t := vs.text(n); t != name {
				v.Value = t
				// Named by its label and itself (aria-labelledby="label
				// self"): the shown choice is its value, not its name.
				if t != "" && strings.HasSuffix(name, " "+t) {
					v.Label = strings.TrimSuffix(name, " "+t)
				}
			}
		}
	}
	if v.Value == "" && !isField(n) && role != "slider" && role != "progressbar" {
		// Named by its label and what it shows (aria-labelledby="label
		// self" or a part of itself, as a date picker's button is): what
		// it shows is its value.
		if ids, ok := attr(n, "aria-labelledby"); ok {
			var label, self []string
			for id := range strings.FieldsSeq(ids) {
				e := a.elementByID(id, n)
				if e == nil {
					continue
				}
				if t := vs.byIDs(n, id); t != "" {
					if e == n || isAncestor(n, e) {
						self = append(self, t)
					} else {
						label = append(label, t)
					}
				}
			}
			if len(label) > 0 && len(self) > 0 {
				v.Label = strings.Join(label, " ")
				v.Value = strings.Join(self, " ")
			}
		}
	}
	if landmarkRoles[role] && v.AX&axElement == 0 && (v.Label != "" || role != "region" && role != "form") {
		v.AX |= axLandmark
	}
	if role == "slider" && v.Kind == "box" && !hasAttr(n, "aria-readonly") {
		v.AX |= axAdjustable
		if attrOr(n, "aria-orientation") == "vertical" {
			v.AX |= axVertical
		}
	}
	if c := itemRoles[role]; c != "" {
		v.Set = setOf(n, role)
	} else if role == "list" || role == "tablist" || role == "listbox" || role == "menu" || role == "radiogroup" || role == "menubar" {
		if k := itemCount(n, role); k > 0 {
			v.Set = "0 " + strconv.Itoa(k)
		}
	}

	// The hint.
	var desc []string
	if ids, ok := attr(n, "aria-describedby"); ok {
		if d := vs.byIDs(n, ids); d != "" {
			desc = append(desc, d)
		}
	} else if d, ok := attr(n, "aria-description"); ok && strings.TrimSpace(d) != "" {
		desc = append(desc, strings.Join(strings.Fields(d), " "))
	}
	if v.AX&axInvalid != 0 {
		if ids, ok := attr(n, "aria-errormessage"); ok {
			if d := vs.byIDs(n, ids); d != "" && (len(desc) == 0 || !strings.Contains(desc[0], d)) {
				desc = append(desc, d)
			}
		}
	}
	for i, d := range desc {
		if i > 0 {
			if strings.ContainsAny(v.Desc[len(v.Desc)-1:], ".!?:;") {
				v.Desc += " "
			} else {
				v.Desc += ". "
			}
		}
		v.Desc += d
	}
	// A label read for its control holds the control's description too
	// (Tern UI puts it under the label): say it once, as the hint.
	if v.Desc != "" && v.Label != v.Desc && strings.HasSuffix(v.Label, " "+v.Desc) {
		v.Label = strings.TrimSuffix(v.Label, " "+v.Desc)
	}
}

// axHiddenNode reports whether an element is hidden from accessibility
// itself: aria-hidden, inert or a top layer's backdrop.
func axHiddenNode(n *html.Node) bool {
	return attrOr(n, "aria-hidden") == "true" || hasAttr(n, "inert")
}

// disabled reports whether a control is disabled, by itself or by a
// disabled <fieldset> around it.
func disabled(n *html.Node) bool {
	if hasAttr(n, "disabled") {
		return true
	}
	if !isField(n) && n.Data != "button" {
		return false
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && p.Data == "fieldset" && hasAttr(p, "disabled") {
			return true
		}
	}
	return false
}

// focusable reports whether an element takes focus on its own.
func focusable(n *html.Node) bool {
	if t, ok := attr(n, "tabindex"); ok {
		i, err := strconv.Atoi(strings.TrimSpace(t))
		return err == nil && i >= 0
	}
	return false
}

// textBlock reports whether a frame is a block of plain text: it draws
// text, and its other boxes are part of its lines (bold, code, a
// badge), with no role of their own.
func (vs *views) textBlock(f *layout.Frame) bool {
	text := false
	for _, k := range f.Kids {
		if k.Frame != nil {
			c := k.Frame.Node
			if c == nil || !phrasing[c.Data] || roleOf(c) != "" || vs.a.listens[vs.a.ids[c]]["click"] {
				return false
			}
			if !text && vs.textBlock(k.Frame) {
				text = true
			}
			continue
		}
		if k.Draw != nil && k.Draw.Kind == layout.DText && strings.TrimSpace(k.Draw.Text) != "" {
			text = true
		}
	}
	return text
}

// interactiveInside reports whether something under n is read and
// activated on its own: a control, a link, an element with an
// interactive role, one that takes focus or listens to click.
func (vs *views) interactiveInside(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		// Not what isn't shown, nor a swipe row's or a context menu's items,
		// which are the host's data: a bubble with a menu is still read
		// as one block of text.
		if axHiddenNode(c) || hasAttr(c, "hidden") || hasAttr(c, swipeAttr) || hasAttr(c, menuAttr) {
			continue
		}
		switch c.Data {
		case "input":
			if attrOr(c, "type") != "hidden" {
				return true
			}
		case "select", "textarea", "button":
			return true
		}
		if interactiveRoles[roleOf(c)] || focusable(c) || vs.a.listens[vs.a.ids[c]]["click"] {
			return true
		}
		if vs.interactiveInside(c) {
			return true
		}
	}
	return false
}

// name is n's accessible name, as a browser computes it (accname),
// simplified: aria-labelledby, aria-label, a field's labels, an image's
// alt, the content for the roles named by it, title, and for a block
// of text its text.
func (vs *views) name(n *html.Node, role string, element bool) string {
	if ids, ok := attr(n, "aria-labelledby"); ok {
		if s := vs.byIDs(n, ids); s != "" {
			return s
		}
	}
	if s := strings.TrimSpace(attrOr(n, "aria-label")); s != "" {
		return strings.Join(strings.Fields(s), " ")
	}
	switch n.Data {
	case "input", "textarea", "select":
		t := attrOr(n, "type")
		switch t {
		case "submit", "reset", "button":
			if s := strings.TrimSpace(attrOr(n, "value")); s != "" {
				return s
			}
			if t == "submit" {
				return "Submit"
			}
			if t == "reset" {
				return "Reset"
			}
		}
		if s := vs.labelText(n); s != "" {
			return s
		}
	case "img":
		if s := strings.TrimSpace(attrOr(n, "alt")); s != "" {
			return strings.Join(strings.Fields(s), " ")
		}
	case "fieldset", "figure", "table":
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && (c.Data == "legend" || c.Data == "figcaption" || c.Data == "caption") {
				return vs.text(c)
			}
		}
	}
	if nameFromContent[role] && element {
		if s := vs.text(n); s != "" {
			return s
		}
	}
	if s := strings.TrimSpace(attrOr(n, "title")); s != "" {
		return strings.Join(strings.Fields(s), " ")
	}
	return ""
}

// labelText is the text of a field's labels: the <label for> its id
// names and the <label> around it, without the field itself.
func (vs *views) labelText(n *html.Node) string {
	var parts []string
	if id := attrOr(n, "id"); id != "" {
		if l := vs.a.labelFor(id, n); l != nil && !isAncestor(l, n) {
			if s := vs.text(l); s != "" {
				parts = append(parts, s)
			}
		}
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && p.Data == "label" {
			if s := vs.text(p); s != "" {
				parts = append(parts, s)
			}
			break
		}
	}
	return strings.Join(parts, " ")
}

// byIDs is the text of the elements ids names (aria-labelledby,
// aria-describedby), in order.
func (vs *views) byIDs(from *html.Node, ids string) string {
	var parts []string
	for id := range strings.FieldsSeq(ids) {
		e := vs.a.elementByID(id, from)
		if e == nil {
			continue
		}
		s := strings.TrimSpace(attrOr(e, "aria-label"))
		if s == "" {
			// What it names is read even when it is hidden itself, as in
			// a browser (a visually hidden description).
			s = vs.textOf(e, true)
		}
		if s != "" {
			parts = append(parts, strings.Join(strings.Fields(s), " "))
		}
	}
	return strings.Join(parts, " ")
}

// text is the text n shows, for its name: what is rendered and not
// aria-hidden, with an element's aria-label or alt for its content.
func (vs *views) text(n *html.Node) string {
	return strings.Join(strings.Fields(vs.textOf(n, false)), " ")
}

func (vs *views) textOf(n *html.Node, all bool) string {
	var b strings.Builder
	vs.writeText(&b, n, all, false)
	return b.String()
}

// spoken is the text of a live region to announce: its text without its
// buttons' and links' (a toast's "Dismiss").
func (vs *views) spoken(n *html.Node) string {
	var b strings.Builder
	vs.writeText(&b, n, false, true)
	return strings.Join(strings.Fields(b.String()), " ")
}

func (vs *views) writeText(b *strings.Builder, n *html.Node, all, noControls bool) {
	var lv *layout.Live
	if vs.sc != nil && !all {
		lv = vs.sc.live
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.TextNode:
			b.WriteString(c.Data)
			continue
		case html.ElementNode:
		default:
			continue
		}
		if !all && axHiddenNode(c) || lv != nil && !lv.Rendered(c) {
			continue
		}
		if noControls && control(c) {
			continue
		}
		switch c.Data {
		case "input", "textarea", "select", "script", "style", "tern-head", "template":
			continue
		case "svg":
			if s := strings.TrimSpace(attrOr(c, "aria-label")); s != "" && roleOf(c) == "image" {
				b.WriteString(" " + s + " ")
			}
			continue
		case "img":
			if s := strings.TrimSpace(attrOr(c, "alt")); s != "" {
				b.WriteString(s)
			}
			continue
		}
		if s := strings.TrimSpace(attrOr(c, "aria-label")); s != "" && !all {
			b.WriteString(" " + s + " ")
			continue
		}
		block := !phrasing[c.Data] && c.Data != "a" && c.Data != "label"
		if block {
			b.WriteByte(' ')
		}
		vs.writeText(b, c, all, noControls)
		if block {
			b.WriteByte(' ')
		}
	}
}

// rangeOf fills in a slider's or progress bar's value and range.
func (vs *views) rangeOf(v *View, n *html.Node, role string) {
	native := n.Data == "input" || n.Data == "progress" || n.Data == "meter"
	get := func(aria, own string) (float64, bool) {
		s, ok := attr(n, aria)
		if !ok && native {
			s, ok = attr(n, own)
		}
		if !ok {
			return 0, false
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		return f, err == nil
	}
	lo, okLo := get("aria-valuemin", "min")
	hi, okHi := get("aria-valuemax", "max")
	if !okLo {
		lo = 0
	}
	if !okHi {
		hi = 100
		if n.Data == "progress" || n.Data == "meter" {
			hi = 1
		}
	}
	now, ok := get("aria-valuenow", "value")
	f := func(x float64) string { return strconv.FormatFloat(round(x), 'f', -1, 64) }
	nowS := ""
	if ok {
		nowS = f(now)
	}
	v.Span = f(lo) + " " + f(hi) + " " + nowS
	if s := strings.TrimSpace(attrOr(n, "aria-valuetext")); s != "" {
		v.Value = s
		return
	}
	if !ok {
		return
	}
	if role == "progressbar" && hi > lo {
		v.Value = strconv.Itoa(int(math.Round((now-lo)/(hi-lo)*100))) + "%"
		return
	}
	v.Value = nowS
}

// setOf is "pos size" of an item among its parent's children with its
// role (aria-posinset and aria-setsize win).
func setOf(n *html.Node, role string) string {
	pos, size := 0, 0
	if p := n.Parent; p != nil {
		for c := p.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && roleOf(c) == role {
				size++
				if c == n {
					pos = size
				}
			}
		}
	}
	if i, err := strconv.Atoi(attrOr(n, "aria-posinset")); err == nil && i > 0 {
		pos = i
	}
	if i, err := strconv.Atoi(attrOr(n, "aria-setsize")); err == nil && i > 0 {
		size = i
	}
	if pos == 0 || size == 0 {
		return ""
	}
	return strconv.Itoa(pos) + " " + strconv.Itoa(size)
}

// itemCount is how many items a list (tab list, listbox, menu, radio
// group) has: its children with its items' role, or in groups under it.
func itemCount(n *html.Node, role string) int {
	k := 0
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		r := roleOf(c)
		switch {
		case itemRoles[r] == role || role == "menubar" && itemRoles[r] == "menu":
			k++
		case r == "group" || r == "" && c.Data != "ul" && c.Data != "ol":
			k += itemCount(c, role)
		}
	}
	return k
}

// isAncestor reports whether a is n or one of its ancestors.
func isAncestor(a, n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n == a {
			return true
		}
	}
	return false
}

// labeledControl returns the control a <label> labels: its for's, or
// the first one inside it.
func labeledControl(a *App, l *html.Node) *html.Node {
	if id := attrOr(l, "for"); id != "" {
		if e := a.elementByID(id, l); e != nil && isLabelable(e) {
			return e
		}
		return nil
	}
	var find func(n *html.Node) *html.Node
	find = func(n *html.Node) *html.Node {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			if isLabelable(c) {
				return c
			}
			if e := find(c); e != nil {
				return e
			}
		}
		return nil
	}
	return find(l)
}

func isLabelable(n *html.Node) bool {
	switch n.Data {
	case "input":
		return attrOr(n, "type") != "hidden"
	case "select", "textarea", "button", "meter", "progress", "output":
		return true
	}
	return false
}

// namesControl reports whether n is the aria-labelledby of a control
// or an element with an interactive role near it (under n's
// grandparent).
func namesControl(n *html.Node) bool {
	id := attrOr(n, "id")
	if id == "" || n.Parent == nil {
		return false
	}
	top := n.Parent
	if top.Parent != nil && top.Parent.Type == html.ElementNode {
		top = top.Parent
	}
	var found bool
	var walk func(e *html.Node)
	walk = func(e *html.Node) {
		for c := e.FirstChild; c != nil && !found; c = c.NextSibling {
			if c.Type != html.ElementNode || c == n {
				continue
			}
			if ids, ok := attr(c, "aria-labelledby"); ok && slices.Contains(strings.Fields(ids), id) &&
				(interactiveRoles[roleOf(c)] || isField(c) || c.Data == "button") {
				found = true
				return
			}
			walk(c)
		}
	}
	walk(top)
	return found
}

// isToggle reports whether n is a checkbox or radio button.
func isToggle(n *html.Node) bool {
	if n.Data != "input" {
		return false
	}
	t := strings.ToLower(attrOr(n, "type"))
	return t == "checkbox" || t == "radio"
}

// toggleLabel returns the <label> around a checkbox or radio button that
// is read for it: one that holds nothing else to press.
func toggleLabel(a *App, c *html.Node) *html.Node {
	for p := c.Parent; p != nil; p = p.Parent {
		if p.Type != html.ElementNode || p.Data != "label" {
			continue
		}
		if attrOr(p, "for") != "" && attrOr(p, "for") != attrOr(c, "id") {
			return nil
		}
		if labeledControl(a, p) != c || interactiveBesides(a, p, c) {
			return nil
		}
		return p
	}
	return nil
}

// interactiveBesides reports whether something under n other than c is
// a control, a link or has an interactive role.
func interactiveBesides(a *App, n, c *html.Node) bool {
	for e := n.FirstChild; e != nil; e = e.NextSibling {
		if e.Type != html.ElementNode || e == c {
			continue
		}
		switch e.Data {
		case "input", "select", "textarea", "button", "a":
			if e.Data != "a" || hasAttr(e, "href") {
				return true
			}
		}
		if interactiveRoles[roleOf(e)] || a.listens[a.ids[e]]["click"] || interactiveBesides(a, e, c) {
			return true
		}
	}
	return false
}

// wrapsControl reports whether a <label> has its control inside: its
// text is the control's name, so its own text isn't read again.
func wrapsControl(a *App, l *html.Node) bool {
	if l == nil || l.Data != "label" {
		return false
	}
	c := labeledControl(a, l)
	return c != nil && isAncestor(l, c)
}

// The id index: aria-labelledby, aria-describedby and <label for> look
// elements up by id. The index is kept as attributes change and checked
// on use, so a stale entry costs a walk of the tree, never a wrong
// answer.

// indexID notes an element's new id attribute.
func (a *App) indexID(n *html.Node, k, v string) {
	switch k {
	case "id":
		if a.byID == nil {
			a.byID = map[string]*html.Node{}
		}
		if v != "" {
			a.byID[v] = n
		}
	case "for":
		if n.Data == "label" && v != "" {
			if a.labels == nil {
				a.labels = map[string]*html.Node{}
			}
			a.labels[v] = n
		}
	}
}

// indexRefs notes that n names elements by id (aria-labelledby,
// aria-describedby, aria-errormessage): when one of them, or what is in
// it, changes, n's view changes too (followRefs). Stale entries are
// dropped on use.
func (a *App) indexRefs(n *html.Node, ids string) {
	for id := range strings.FieldsSeq(ids) {
		if a.refs == nil {
			a.refs = map[string][]*html.Node{}
		}
		if !slices.Contains(a.refs[id], n) {
			a.refs[id] = append(a.refs[id], n)
		}
	}
}

// refersTo reports whether n still names id.
func refersTo(n *html.Node, id string) bool {
	for _, k := range [...]string{"aria-labelledby", "aria-describedby", "aria-errormessage"} {
		if v, ok := attr(n, k); ok && slices.Contains(strings.Fields(v), id) {
			return true
		}
	}
	return false
}

// followRefs marks the elements that name n or an element around it,
// whose accessible name or hint is that element's text.
func (a *App) followRefs(n *html.Node) {
	for e := n; e != nil; e = e.Parent {
		if e.Type != html.ElementNode {
			continue
		}
		id, ok := attr(e, "id")
		if !ok || id == "" {
			continue
		}
		list := a.refs[id]
		if len(list) == 0 {
			continue
		}
		keep := list[:0]
		for _, r := range list {
			if _, live := a.ids[r]; !live || !refersTo(r, id) {
				continue // removed, or names others now
			}
			keep = append(keep, r)
			if r == n {
				continue
			}
			t := topOf(r)
			if sc := a.byRoot[t]; sc != nil {
				sc.live.Changed(r)
				sc.dirty = true
			} else {
				a.loose[t] = true
			}
		}
		if len(keep) == 0 {
			delete(a.refs, id)
		} else {
			a.refs[id] = keep
		}
	}
}

// elementByID returns the element with id in the tree of from.
func (a *App) elementByID(id string, from *html.Node) *html.Node {
	top := topOf(from)
	if e := a.byID[id]; e != nil && attrOr(e, "id") == id && topOf(e) == top {
		return e
	}
	e := findID(top, id)
	if e != nil {
		if a.byID == nil {
			a.byID = map[string]*html.Node{}
		}
		a.byID[id] = e
	}
	return e
}

// labelFor returns the <label for=id> in the tree of n.
func (a *App) labelFor(id string, n *html.Node) *html.Node {
	if l := a.labels[id]; l != nil && attrOr(l, "for") == id && topOf(l) == topOf(n) {
		return l
	}
	return nil
}

// Preferences are the phone's accessibility settings that the app's CSS
// sees.
type Preferences struct {
	// TextScale is the text size setting as a factor of the default
	// (iOS's Dynamic Type, Android's font scale; 0 is 1). The initial
	// font size scales with it, and so rem, em and percentages do, as a
	// browser scales a page that follows the system's text size; px
	// stays. It is kept between MinTextScale and MaxTextScale.
	TextScale float64
	// ReducedMotion is prefers-reduced-motion: reduce.
	ReducedMotion bool
	// MoreContrast is prefers-contrast: more.
	MoreContrast bool
}

// The text scale's bounds: beyond 2, a phone's width holds a few words
// a line, and controls sized in rem outgrow the screen.
const (
	MinTextScale = 0.8
	MaxTextScale = 2
)

// clampScale keeps a text scale in its bounds (0 is 1).
func clampScale(s float64) float64 {
	if s <= 0 || math.IsNaN(s) {
		return 1
	}
	return math.Min(MaxTextScale, math.Max(MinTextScale, s))
}

// SetPreferences tells the app the phone's accessibility settings, and
// returns the patches: when one changed, every screen is laid out again
// (matchMedia's lists hear it), as for dark mode.
func (a *App) SetPreferences(p Preferences) []Patch {
	p.TextScale = clampScale(p.TextScale)
	was := Preferences{clampScale(a.opts.TextScale), a.opts.ReducedMotion, a.opts.MoreContrast}
	a.opts.TextScale, a.opts.ReducedMotion, a.opts.MoreContrast = p.TextScale, p.ReducedMotion, p.MoreContrast
	a.Last = Timing{}
	a.out = a.out[:0]
	if p != was {
		if p.ReducedMotion != was.ReducedMotion || p.MoreContrast != was.MoreContrast {
			a.rt.push(hostEvent{Kind: "media"})
		}
		for _, sc := range a.screens {
			sc.live = a.newLive(sc)
			sc.dirty = true
		}
	}
	return a.update()
}
