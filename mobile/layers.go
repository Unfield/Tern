package mobile

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// The top layer: what a browser shows above the page, which the host
// presents natively. The renderer marks it with attributes:
//
//	tern-modal         a <dialog> opened with showModal()
//	tern-popover-open  an element shown with showPopover()
//	tern-anchor        what a popover floats next to ("id side align
//	                   offset match", or "@x,y side align offset match"
//	                   for a point), from @ternkit/tern/ui's float()
//
// Each element in it becomes a layer, which the layer patch makes and
// unlayer removes:
//
//	sheet    a modal dialog: a sheet that slides up (UISheetPresentation-
//	         Controller, a dialog at the bottom on Android); its views are
//	         laid out at the screen's width
//	alert    a modal dialog with role=alertdialog and no fields: the
//	         system's alert (UIAlertController, AlertDialog), Arg its title,
//	         message and actions as JSON; no views
//	popover  an open popover, above the page where Go placed it (DX, DY in
//	         the screen's visible area, W by H): next to its anchor, or
//	         where its position: fixed puts it. Type is "dismiss" when a
//	         tap outside it closes it, "pass" when it takes no taps itself
//	         (pointer-events: none, a tooltip), "outside" when a tap
//	         outside it goes on to what it lands on and the host tells
//	         the popover with the event outside (a combobox's list, which
//	         closes on a press elsewhere as in a browser)
//	fixed    an element with position: fixed (a toaster), as a popover
//	         that stays open: it stays on screen while the page scrolls
//
// The host sends the event dismiss to the layer's node (N) when it closes
// a layer itself: a sheet swiped down, a tap outside a popover.
const (
	modalAttr   = "tern-modal"
	popoverAttr = "tern-popover-open"
	anchorAttr  = "tern-anchor"
)

// layerUA hides what isn't open and takes the top layer out of the page.
const layerUA = `
dialog { position: absolute; left: 0; right: 0; margin: auto; border: solid; padding: 1em; background-color: white; color: black }
dialog[open] { display: block }
dialog:not([open]) { display: none }
dialog[tern-modal] { position: fixed; top: 0; left: 0; right: 0; max-width: none; max-height: none; margin: 0 }
[popover] { position: fixed; margin: 0; padding: 0.25em; border: solid; background-color: white; color: black }
[popover]:not([tern-popover-open]) { display: none }
`

// layerAlert is an alert's content, the layer patch's Arg.
type layerAlert struct {
	Title   string        `json:"title,omitempty"`
	Message string        `json:"message,omitempty"`
	Actions []alertAction `json:"actions"`
}

// alertAction is a button of an alert: the host clicks node N.
type alertAction struct {
	Label string `json:"s"`
	N     int    `json:"n"`
	// Role is cancel or destructive (from data-native-role, or a
	// button with class danger or destructive), "" for the default.
	Role string `json:"role,omitempty"`
	Off  bool   `json:"off,omitempty"`
}

// layer is a layer as the host has it.
type layer struct {
	p    Patch
	root string // the key of its element's view
	// trigger is the node the user tapped to open it: closing it gives
	// the trigger accessibility focus again, as a browser gives a closed
	// dialog's opener focus.
	trigger int
}

// layerKey is the key of the layer of element id.
func layerKey(id int) string { return "L" + strconv.Itoa(id) }

// inLayer reports whether n is an element of the top layer.
func inLayer(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	return hasAttr(n, modalAttr) || hasAttr(n, popoverAttr)
}

// placed is a frame and where it is on the page.
type placed struct {
	f    *layout.Frame
	x, y float64 // in the page, scrolled as the user scrolled
	// in is the layer the frame is in (then x, y are in the layer), or nil.
	in *html.Node
}

// syncLayers syncs the layers of the screen whose layout is root: the
// layers that opened, moved or closed, and their views.
func (vs *views) syncLayers(root *layout.Frame) {
	a := vs.a
	if len(a.layered) == 0 && len(vs.layers) == 0 && len(vs.fixed) == 0 {
		vs.syncFill(nil, root)
		return
	}
	// Nothing to do when neither the layout nor a scroll offset changed.
	if root == vs.layered && vs.scrollN == vs.layeredN {
		return
	}
	vs.layered, vs.layeredN = root, vs.scrollN
	// Find the layers' frames, and their anchors'.
	want := map[*html.Node]bool{}
	anchors := map[int]bool{}
	for n := range a.layered {
		if topOf(n) != topOf(root.Node) {
			continue
		}
		want[n] = true
		if id, ok := anchorID(n); ok {
			anchors[id] = true
		}
	}
	for n := range vs.fixed {
		want[n] = true
	}
	found := map[*html.Node]placed{}
	if len(want) > 0 {
		vs.place(root, 0, 0, nil, want, anchors, found)
	}
	// An element that is no longer fixed, or gone, isn't a layer.
	for n := range vs.fixed {
		if pl, ok := found[n]; !ok || !pl.f.Fixed || a.layered[n] {
			delete(vs.fixed, n)
			if !a.layered[n] {
				delete(want, n)
				delete(found, n)
			}
		}
	}
	// Close what closed.
	back, backFrom := 0, 0
	for id, l := range vs.layers {
		n := a.nodes[id]
		if n != nil && want[n] {
			if _, ok := found[n]; ok {
				continue
			}
		}
		vs.out = append(vs.out, Patch{Op: "unlayer", Key: layerKey(id), N: id})
		vs.forget(l.root)
		delete(vs.shown, layerKey(id))
		delete(vs.layers, id)
		if l.trigger != 0 && (backFrom == 0 || id < backFrom) {
			back, backFrom = l.trigger, id
		}
	}
	if t := a.nodes[back]; t != nil && !a.focusing && a.screenOf(t) == vs.sc {
		vs.out = append(vs.out, Patch{Op: "focus", Key: elemKey(back), Type: "a11y"})
	}
	// Open or move the rest, bottom first: fixed elements, then the top
	// layer in the order it opened.
	order := make([]*html.Node, 0, len(vs.fixed)+len(a.layerOrder))
	for n := range vs.fixed {
		order = append(order, n)
	}
	if len(vs.fixed) > 1 {
		slices.SortFunc(order, func(x, y *html.Node) int { return a.ids[x] - a.ids[y] })
	}
	order = append(order, a.layerOrder...)
	for _, n := range order {
		pl, ok := found[n]
		if !ok {
			continue
		}
		id := a.ids[n]
		key := layerKey(id)
		p := vs.layerPatch(n, pl, found)
		l := vs.layers[id]
		opened := false
		if l == nil || !sameLayer(l.p, p) {
			if l == nil {
				l = &layer{root: elemKey(id)}
				vs.layers[id] = l
				vs.shown[key] = &shown{}
				opened = true
				if t := a.nodes[a.lastTap]; t != nil && p.Title != "fixed" && !isAncestor(n, t) {
					l.trigger = a.lastTap
				}
			}
			l.p = p
			vs.out = append(vs.out, p)
		}
		if p.Title == "alert" {
			continue
		}
		// The element's views, at the layer's top left.
		f := *pl.f
		f.X, f.Y = 0, 0
		vs.kids(key, []layout.Kid{{Frame: &f}}, nil, rect{0, 0, math.Inf(1), math.Inf(1)})
		if opened && p.Title == "popover" && p.Type != "pass" && !a.focusing {
			// A popover or dialog that opens takes accessibility focus,
			// as a sheet does (the platform moves it into a presented
			// sheet itself); a tooltip doesn't.
			vs.out = append(vs.out, Patch{Op: "focus", Key: elemKey(id), Type: "a11y"})
		}
	}
	vs.syncFill(found, root)
}

// syncFill sends the color of what an element at the bottom of the
// viewport shows at its bottom edge (a chat's composer, a toolbar), as a
// "fill" patch: the host paints the screen below the viewport (the home
// indicator's area) with it, as a native toolbar reaches down to the
// screen's edge. The element is fixed at the bottom, or it is the last
// one of a page no taller than the viewport, such as a composer at the
// end of a column as tall as the screen (a page that scrolls runs under
// the home indicator itself). Without one, or with data-native-fill=
// "none" on the page's <html> or <body>, a fill patch with no color.
func (vs *views) syncFill(found map[*html.Node]placed, root *layout.Frame) {
	var fill [4]float64
	best := -1
	w, h := vs.a.width, vs.a.viewH()
	if root != nil && fillOff(root) {
		vs.sendFill(fill)
		vs.sendTopFill(fill)
		return
	}
	if root != nil {
		// Above the page (behind the navigation bar, and what a pull past
		// the top shows): what the page paints along its top edge.
		top, _ := acrossAt(root, w, 0.5-root.Y)
		vs.sendTopFill(top)
	}
	for n := range vs.fixed {
		pl, ok := found[n]
		id := vs.a.ids[n]
		if !ok || id < best || pl.y+pl.f.H < h-1 || pl.x > w/2 || pl.x+pl.f.W < w/2 {
			continue
		}
		if c, ok := colorAt(pl.f, w/2-pl.x, h-0.5-pl.y); ok {
			fill, best = c, id
		}
	}
	if best < 0 && root != nil && root.Y+root.Extent[3] <= h+0.5 {
		// The page fits: what it paints at the viewport's bottom.
		if c, ok := acrossAt(root, w, h-0.5-root.Y); ok {
			fill = c
		}
	}
	vs.sendFill(fill)
}

// sendTopFill sends a fill patch of type top when the color changed.
func (vs *views) sendTopFill(c [4]float64) {
	if c == vs.topFill {
		return
	}
	vs.topFill = c
	p := Patch{Op: "fill", Type: "top"}
	if c[3] > 0 {
		p.BG = &c
	}
	vs.out = append(vs.out, p)
}

// acrossAt returns the color the page paints at y from its left edge to
// its right edge (w wide), when it is one color there: an element that
// spans the width, such as a list's or a composer's background.
func acrossAt(root *layout.Frame, w, y float64) ([4]float64, bool) {
	var c [4]float64
	for i, x := range []float64{1, w / 2, w - 1} {
		k, ok := pageColorAt(root, x-root.X, y)
		if !ok || k[3] < 1 || i > 0 && k != c {
			return [4]float64{}, false
		}
		c = k
	}
	return c, true
}

// sendFill sends a fill patch when the color changed.
func (vs *views) sendFill(fill [4]float64) {
	if fill != vs.fill {
		vs.fill = fill
		p := Patch{Op: "fill"}
		if fill[3] > 0 {
			p.BG = &fill
		}
		vs.out = append(vs.out, p)
	}
}

// colorAt returns the background f's subtree paints at x, y (from f's
// top left): the last painted frame's there that has one.
func colorAt(f *layout.Frame, x, y float64) ([4]float64, bool) {
	if x < 0 || y < 0 || x > f.W || y > f.H || f.Look != nil && f.Hidden {
		return [4]float64{}, false
	}
	var c [4]float64
	found := false
	if f.Look != nil && f.Background[3] > 0 {
		c, found = f.Background, true
	}
	for _, k := range f.Kids {
		if k.Frame != nil {
			if kc, ok := colorAt(k.Frame, x-k.Frame.X, y-k.Frame.Y); ok {
				c, found = kc, true
			}
		}
	}
	return c, found
}

// fillOff reports whether the page opts out of the fill:
// data-native-fill="none" on its <html> or <body>.
func fillOff(root *layout.Frame) bool {
	off := func(f *layout.Frame) bool {
		v, _ := attr(f.Node, "data-native-fill")
		return f.Node != nil && v == "none"
	}
	if off(root) {
		return true
	}
	return len(root.Kids) > 0 && root.Kids[0].Frame != nil && off(root.Kids[0].Frame)
}

// pageColorAt is colorAt for the page: a box that scrolls counts with
// its own background, not with what scrolls inside it, and fixed boxes
// (layers of their own) don't count.
func pageColorAt(f *layout.Frame, x, y float64) ([4]float64, bool) {
	if f.Fixed || f.Look != nil && f.Hidden {
		return [4]float64{}, false
	}
	// A box's children may paint outside it (overflow: visible, such as
	// a child with negative margins) unless it clips them.
	in := x >= 0 && y >= 0 && x <= f.W && y <= f.H
	if !in && (f.Look == nil || f.Clip || f.ScrollX || f.ScrollY) {
		return [4]float64{}, false
	}
	var c [4]float64
	found := false
	if in && f.Look != nil && f.Background[3] > 0 {
		c, found = f.Background, true
	}
	if f.ScrollX || f.ScrollY {
		return c, found
	}
	for _, k := range f.Kids {
		if k.Frame != nil {
			if kc, ok := pageColorAt(k.Frame, x-k.Frame.X, y-k.Frame.Y); ok {
				c, found = kc, true
			}
		}
	}
	return c, found
}

// place finds the frames of want and of the anchors' nodes under f, at
// x, y on the page.
func (vs *views) place(f *layout.Frame, x, y float64, in *html.Node, want map[*html.Node]bool, anchors map[int]bool, found map[*html.Node]placed) {
	x, y = x+f.X, y+f.Y
	if want[f.Node] || anchors[vs.a.ids[f.Node]] {
		found[f.Node] = placed{f, x, y, in}
	}
	if want[f.Node] && hasAttr(f.Node, modalAttr) {
		// What is in a sheet is placed in the sheet.
		in, x, y = f.Node, 0, 0
	}
	if f.ScrollX || f.ScrollY {
		off := vs.scrolls[vs.a.ids[f.Node]]
		x, y = x-off[0], y-off[1]
	}
	for _, k := range f.Kids {
		if k.Frame != nil {
			vs.place(k.Frame, x, y, in, want, anchors, found)
		}
	}
}

// anchorID returns the id of the element a popover floats next to.
func anchorID(n *html.Node) (int, bool) {
	v, _ := attr(n, anchorAttr)
	f := strings.Fields(v)
	if len(f) == 0 || strings.HasPrefix(f[0], "@") {
		return 0, false
	}
	id, err := strconv.Atoi(f[0])
	return id, err == nil
}

// layerPatch is the layer patch of n, placed at pl.
func (vs *views) layerPatch(n *html.Node, pl placed, found map[*html.Node]placed) Patch {
	a := vs.a
	id := a.ids[n]
	p := Patch{Op: "layer", Key: layerKey(id), N: id, W: round(pl.f.W), H: round(pl.f.H)}
	if hasAttr(n, modalAttr) {
		if r, _ := attr(n, "role"); r == "alertdialog" {
			if al, ok := alertOf(a, n); ok {
				b, _ := json.Marshal(al)
				p.Title, p.Arg, p.W, p.H = "alert", string(b), 0, 0
				return p
			}
		}
		p.Title = "sheet"
		// The sheet's color: the dialog's, or its panel's.
		for f, i := pl.f, 0; f != nil && i < 4; i++ {
			if f.Look != nil && f.Background[3] > 0 {
				bg := f.Background
				p.BG = &bg
				break
			}
			var next *layout.Frame
			for _, k := range f.Kids {
				if k.Frame != nil {
					next = k.Frame
					break
				}
			}
			f = next
		}
		return p
	}
	p.Title = "popover"
	if !hasAttr(n, popoverAttr) {
		p.Title = "fixed"
	}
	if pl.f.Look != nil && pl.f.NoHit {
		p.Type = "pass"
	}
	// Fixed: where its layout put it, against the screen.
	x, y := pl.x, pl.y
	if v, ok := attr(n, anchorAttr); ok {
		var in *html.Node
		x, y, in = vs.float(v, pl.f.W, pl.f.H, found)
		if in != nil {
			// Its anchor is in a sheet: it shows there.
			p.P = layerKey(a.ids[in])
		}
		if r, _ := attr(n, "role"); r == "listbox" {
			// A field's list: a tap outside it reaches what is there,
			// such as a dialog's close button, and is a press outside
			// the list, which the field's own code closes it on.
			p.Type = "outside"
		} else if r != "tooltip" {
			p.Type = "dismiss"
			if a.keptOpen[id] {
				// A tap outside didn't close it: later taps go to what
				// they land on, as in a browser, not to closing it.
				p.Type = ""
			}
		} else {
			p.Type = "pass"
		}
	}
	p.DX, p.DY = round(x), round(y)
	return p
}

// float places a w by h popover next to its anchor (spec is its
// tern-anchor), as @ternkit/tern/ui's float() does in a browser: on its
// side, flipped when it doesn't fit, shifted to stay on screen.
func (vs *views) float(spec string, w, h float64, found map[*html.Node]placed) (x, y float64, in *html.Node) {
	f := strings.Fields(spec)
	for len(f) < 5 {
		f = append(f, "")
	}
	side, align := f[1], f[2]
	offset, err := strconv.ParseFloat(f[3], 64)
	if err != nil {
		offset = 6
	}
	var ax, ay, aw, ah float64
	if strings.HasPrefix(f[0], "@") {
		// A point on the screen, as a context menu's.
		px, py, _ := strings.Cut(f[0][1:], ",")
		ax, _ = strconv.ParseFloat(px, 64)
		ay, _ = strconv.ParseFloat(py, 64)
	} else if id, err := strconv.Atoi(f[0]); err == nil {
		if pl, ok := found[vs.a.nodes[id]]; ok {
			ax, ay, aw, ah, in = pl.x, pl.y, pl.f.W, pl.f.H, pl.in
			if in == nil {
				off := vs.scrolls[0]
				ax, ay = ax-off[0], ay-off[1]
			}
		}
	}
	vw, vh := vs.a.width, vs.a.viewH()
	const pad = 8.0
	at := func(s string) (float64, float64) {
		var x, y float64
		if s == "top" || s == "bottom" || s == "" {
			if s == "top" {
				y = ay - h - offset
			} else {
				y = ay + ah + offset
			}
			switch align {
			case "end":
				x = ax + aw - w
			case "center":
				x = ax + (aw-w)/2
			default:
				x = ax
			}
		} else {
			if s == "left" {
				x = ax - w - offset
			} else {
				x = ax + aw + offset
			}
			switch align {
			case "end":
				y = ay + ah - h
			case "center":
				y = ay + (ah-h)/2
			default:
				y = ay
			}
		}
		return x, y
	}
	fits := func(s string, x, y float64) bool {
		switch s {
		case "top":
			return y >= pad
		case "left":
			return x >= pad
		case "right":
			return x+w <= vw-pad
		}
		return y+h <= vh-pad
	}
	opposite := map[string]string{"top": "bottom", "bottom": "top", "left": "right", "right": "left", "": "top"}
	x, y = at(side)
	if !fits(side, x, y) {
		if qx, qy := at(opposite[side]); fits(opposite[side], qx, qy) {
			x, y = qx, qy
		}
	}
	clamp := func(v, lo, hi float64) float64 { return math.Max(lo, math.Min(v, math.Max(lo, hi))) }
	return clamp(x, pad, vw-w-pad), clamp(y, pad, vh-h-pad), in
}

// alertOf is the alert of a modal alertdialog n: its title (the text of
// what aria-labelledby names), message (aria-describedby) and buttons.
// It is false when the dialog has fields, which an alert can't show.
func alertOf(a *App, n *html.Node) (layerAlert, bool) {
	al := layerAlert{Actions: []alertAction{}}
	byID := func(ids string) string {
		var parts []string
		for _, id := range strings.Fields(ids) {
			if e := findID(n, id); e != nil {
				parts = append(parts, strings.Join(strings.Fields(textOf(e)), " "))
			}
		}
		return strings.Join(parts, " ")
	}
	if v, ok := attr(n, "aria-labelledby"); ok {
		al.Title = byID(v)
	}
	if v, ok := attr(n, "aria-describedby"); ok {
		al.Message = byID(v)
	}
	fields := false
	var walk func(e *html.Node)
	walk = func(e *html.Node) {
		for c := e.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.Data {
			case "input", "textarea", "select":
				if t, _ := attr(c, "type"); t != "hidden" {
					fields = true
				}
			case "button":
				// The close button in the corner is the alert's cancel.
				label := strings.Join(strings.Fields(textOf(c)), " ")
				if label == "" {
					continue
				}
				act := alertAction{Label: label, N: a.ids[c]}
				act.Role, _ = attr(c, "data-native-role")
				if act.Role == "" {
					if cl, _ := attr(c, "class"); hasClass(cl, "danger") || hasClass(cl, "destructive") {
						act.Role = "destructive"
					}
				}
				_, act.Off = attr(c, "disabled")
				al.Actions = append(al.Actions, act)
				continue
			}
			walk(c)
		}
	}
	walk(n)
	return al, !fields && len(al.Actions) > 0
}

func hasClass(list, c string) bool {
	for _, f := range strings.Fields(list) {
		if f == c {
			return true
		}
	}
	return false
}

// findID returns the element with id under n.
func findID(n *html.Node, id string) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		if v, _ := attr(c, "id"); v == id {
			return c
		}
		if e := findID(c, id); e != nil {
			return e
		}
	}
	return nil
}

// dropLayer forgets layer id, which the host closed itself: if its
// element is still open after the event, the next sync shows it again.
//
// Only sheets and alerts: the host closes those itself. A popover stays
// until the app closes it (an unlayer patch); one the app keeps open
// after a tap outside stops taking such taps (keptOpen).
func (vs *views) dropLayer(id int) {
	l := vs.layers[id]
	if l == nil {
		return
	}
	if l.p.Title != "sheet" && l.p.Title != "alert" {
		vs.a.dismissing[id] = true
		return
	}
	vs.layered = nil
	vs.forget(l.root)
	delete(vs.shown, layerKey(id))
	delete(vs.layers, id)
}

// dropAlertOf forgets the alert that has a button for node id, which
// the host closed as the button was tapped.
func (vs *views) dropAlertOf(id int) {
	for n, l := range vs.layers {
		if l.p.Title != "alert" {
			continue
		}
		var al layerAlert
		if json.Unmarshal([]byte(l.p.Arg), &al) != nil {
			continue
		}
		for _, act := range al.Actions {
			if act.N == id {
				vs.dropLayer(n)
				return
			}
		}
	}
}

func sameLayer(a, b Patch) bool {
	if (a.BG == nil) != (b.BG == nil) || (a.BG != nil && *a.BG != *b.BG) {
		return false
	}
	return a.Title == b.Title && a.P == b.P && a.DX == b.DX && a.DY == b.DY && a.W == b.W && a.H == b.H && a.Type == b.Type && a.Arg == b.Arg
}

// ScreenLayers returns the layer patches of screen id's layers: its
// fixed elements, then its top layer in the order it opened.
func (a *App) ScreenLayers(id int) []Patch {
	sc := a.screens[id]
	if sc == nil {
		return nil
	}
	var out []Patch
	for _, l := range sc.views.layers {
		if l.p.Title == "fixed" {
			out = append(out, l.p)
		}
	}
	slices.SortFunc(out, func(x, y Patch) int { return x.N - y.N })
	for _, n := range a.layerOrder {
		if l := sc.views.layers[a.ids[n]]; l != nil {
			out = append(out, l.p)
		}
	}
	return out
}

// matchWidth gives a popover that floats with matchWidth the width of
// its anchor as it was last laid out, as its tern-min-width (the layout
// takes it as an inline min-width): float() sets min-width in a browser.
func (a *App) matchWidth(n *html.Node) {
	spec, _ := attr(n, anchorAttr)
	f := strings.Fields(spec)
	w := 0.0
	if len(f) >= 5 && f[4] == "1" {
		if id, err := strconv.Atoi(f[0]); err == nil {
			if an := a.nodes[id]; an != nil {
				if sc := a.screenOf(an); sc != nil && sc.frame != nil {
					if fr := frameOf(sc.frame, an); fr != nil {
						w = fr.W
					}
				}
			}
		}
	}
	if w > 0 {
		setAttr(n, minWidthAttr, strconv.FormatFloat(round(w), 'f', -1, 64)+"px")
	} else if hasAttr(n, minWidthAttr) {
		removeAttr(n, minWidthAttr)
	}
}

// minWidthAttr is a popover's width from its anchor (matchWidth).
const minWidthAttr = "tern-min-width"

// frameOf finds n's frame in the tree under f.
func frameOf(f *layout.Frame, n *html.Node) *layout.Frame {
	if f.Node == n {
		return f
	}
	for _, k := range f.Kids {
		if k.Frame != nil {
			if r := frameOf(k.Frame, n); r != nil {
				return r
			}
		}
	}
	return nil
}
