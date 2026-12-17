package mobile

import (
	"encoding/json"
	"math"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Scrolling and measuring from Go's layout: where an element is on
// screen, and scrolling its scroll views and the page so that it shows
// (scrollIntoView, the keyboard).

// pathTo returns the screen n is on and the frames from that screen's
// root down to n's, or nil when n has no frame (it isn't laid out, or
// it is inline).
func (a *App) pathTo(n *html.Node) (*screen, []*layout.Frame) {
	sc := a.screenOf(n)
	if sc == nil || sc.frame == nil || n == nil {
		return nil, nil
	}
	up := map[*html.Node]bool{}
	for p := n; p != nil; p = p.Parent {
		up[p] = true
	}
	var path []*layout.Frame
	var walk func(f *layout.Frame) bool
	walk = func(f *layout.Frame) bool {
		path = append(path, f)
		if f.Node == n {
			return true
		}
		for _, k := range f.Kids {
			if k.Frame != nil && (k.Frame.Node == nil || up[k.Frame.Node]) && walk(k.Frame) {
				return true
			}
		}
		path = path[:len(path)-1]
		return false
	}
	if !walk(sc.frame) {
		return sc, nil
	}
	return sc, path
}

// framed returns n's element, or the nearest ancestor that has a frame
// (an inline element has none), and its path.
func (a *App) framed(n *html.Node) (*screen, []*layout.Frame) {
	for ; n != nil; n = n.Parent {
		if n.Type != html.ElementNode {
			continue
		}
		if sc, path := a.pathTo(n); path != nil {
			return sc, path
		}
	}
	return nil, nil
}

// scrolls reports whether a frame is a scroll view.
func scrolls(f *layout.Frame) bool { return f.Look != nil && (f.ScrollX || f.ScrollY) }

// clientRect is where n's border box is on screen, in CSS pixels from
// the top left of the page's visible area (under the navigation bar),
// after the page and its scroll views scrolled: what
// getBoundingClientRect returns. ok is false when n isn't laid out.
func (a *App) clientRect(n *html.Node) (r rect, ok bool) {
	sc, path := a.framed(n)
	if path == nil {
		return rect{}, false
	}
	vs := sc.views
	x, y := 0.0, 0.0
	pinned := false // in a layer or fixed: the page's scroll doesn't move it
	for i, f := range path {
		x, y = x+f.X, y+f.Y
		if id := a.ids[f.Node]; id != 0 {
			if l := vs.layers[id]; l != nil {
				// Where the layer is: a popover's place on screen; a
				// sheet's content from the sheet's top left.
				x, y, pinned = 0, 0, true
				if l.p.Title == "popover" || l.p.Title == "fixed" {
					x, y = l.p.DX, l.p.DY
				}
			} else if f.Fixed {
				pinned = true
			}
		}
		if i < len(path)-1 && scrolls(f) {
			off := vs.scrolls[a.ids[f.Node]]
			x, y = x-off[0], y-off[1]
		}
	}
	if !pinned {
		off := vs.scrolls[0]
		x, y = x-off[0], y-off[1]
	}
	f := path[len(path)-1]
	return rect{x, y, x + f.W, y + f.H}, true
}

// scrollReq is a request to scroll, resolved after the next layout:
// scrollIntoView (Into) or the keyboard's (Into with Pad), or
// scrollTo/scrollBy (Node's own scroll view, or the page for Node 0).
type scrollReq struct {
	Node int `json:"-"`
	// Kind is "to", "by" or "into".
	Kind string `json:"k"`
	// X and Y are where to scroll ("to") or how far ("by"); nil keeps
	// that axis.
	X, Y *float64
	// Block and Inline align an element that scrolls into view: start,
	// center, end or nearest.
	Block  string `json:"block"`
	Inline string `json:"inline"`
	Smooth bool   `json:"smooth"`
	// Pad is room left around the element (the keyboard's).
	Pad float64 `json:"-"`
}

// scrollTarget is a scroll view's new offset.
type scrollTarget struct {
	sc     *screen
	id     int // 0: the page
	x, y   float64
	smooth bool
}

// resolveScrolls turns the requests since the last update into offsets,
// which the screens' views take before they sync (views come into view),
// and returns the offset patches for the host, which go after the sync.
func (a *App) resolveScrolls() []Patch {
	if len(a.scrollReqs) == 0 {
		return nil
	}
	reqs := a.scrollReqs
	a.scrollReqs = nil
	var out []Patch
	for _, r := range reqs {
		var ts []scrollTarget
		if r.Kind == "into" {
			ts = a.reveal(a.nodes[r.Node], r)
		} else {
			ts = a.scrollOwn(r)
		}
		for _, t := range ts {
			t.sc.views.scrolled(t.id, t.x, t.y)
			// As in a browser, a scroll from script is a scroll too.
			a.scrollEvent(t.id)
			p := Patch{Op: "offset", S: t.sc.id, DX: round(t.x), DY: round(t.y)}
			if t.id != 0 {
				p.Key = elemKey(t.id)
			}
			if t.smooth {
				p.Type = "smooth"
			}
			out = append(out, p)
		}
	}
	return out
}

// scrollOwn resolves scrollTo and scrollBy on an element's own scroll
// view, or the page's (node 0, or the document's elements).
func (a *App) scrollOwn(r scrollReq) []scrollTarget {
	var sc *screen
	var f *layout.Frame
	id := r.Node
	if n := a.nodes[id]; n != nil && n.Data != "html" && n.Data != "body" {
		var path []*layout.Frame
		sc, path = a.pathTo(n)
		if path == nil || !scrolls(path[len(path)-1]) {
			return nil
		}
		f = path[len(path)-1]
	} else if n != nil && n != a.docEl {
		sc, id = a.screenOf(n), 0
	} else {
		sc, id = a.top(), 0
	}
	if sc == nil || sc.frame == nil {
		return nil
	}
	off := sc.views.scrolls[id]
	maxX, maxY := a.maxScroll(sc, f)
	x, y := off[0], off[1]
	if r.X != nil {
		x = *r.X
		if r.Kind == "by" {
			x += off[0]
		}
	}
	if r.Y != nil {
		y = *r.Y
		if r.Kind == "by" {
			y += off[1]
		}
	}
	x, y = clampTo(x, maxX), clampTo(y, maxY)
	if x == off[0] && y == off[1] {
		return nil
	}
	return []scrollTarget{{sc: sc, id: id, x: x, y: y, smooth: r.Smooth}}
}

// maxScroll is how far a scroll view (nil: the page) scrolls.
func (a *App) maxScroll(sc *screen, f *layout.Frame) (float64, float64) {
	if f == nil {
		root := sc.frame
		w := math.Max(a.width, root.X+root.Extent[2])
		h := root.Y + root.Extent[3]
		return math.Max(0, w-a.width), math.Max(0, h-a.viewH())
	}
	x, y := 0.0, 0.0
	if f.ScrollX {
		x = math.Max(0, f.ContentW-f.W)
	}
	if f.ScrollY {
		y = math.Max(0, f.ContentH-f.H)
	}
	return x, y
}

func clampTo(v, hi float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Max(0, math.Min(v, hi))
}

// reveal scrolls n's scroll views, innermost first, and then the page,
// so that n shows, as scrollIntoView does.
func (a *App) reveal(n *html.Node, r scrollReq) []scrollTarget {
	sc, path := a.framed(n)
	if path == nil {
		return nil
	}
	vs := sc.views
	t := path[len(path)-1]
	box := rect{-r.Pad, -r.Pad, t.W + r.Pad, t.H + r.Pad}
	var out []scrollTarget
	for i := len(path) - 1; i > 0; i-- {
		child, parent := path[i], path[i-1]
		box = box.move(child.X, child.Y)
		if id := a.ids[child.Node]; id != 0 && vs.layers[id] != nil {
			// In a popover, a sheet or a fixed element: the page doesn't
			// move it.
			return out
		}
		if child.Fixed {
			return out
		}
		if !scrolls(parent) {
			continue
		}
		pid := a.ids[parent.Node]
		off := vs.scrolls[pid]
		maxX, maxY := a.maxScroll(sc, parent)
		x, y := off[0], off[1]
		if parent.ScrollX {
			x = clampTo(align(box[0], box[2], off[0], parent.W, r.Inline), maxX)
		}
		if parent.ScrollY {
			y = clampTo(align(box[1], box[3], off[1], parent.H, r.Block), maxY)
		}
		if x != off[0] || y != off[1] {
			out = append(out, scrollTarget{sc: sc, id: pid, x: x, y: y, smooth: r.Smooth})
		}
		box = box.move(-x, -y)
	}
	box = box.move(path[0].X, path[0].Y)
	off := vs.scrolls[0]
	maxX, maxY := a.maxScroll(sc, nil)
	x := clampTo(align(box[0], box[2], off[0], a.width, r.Inline), maxX)
	y := clampTo(align(box[1], box[3], off[1], a.viewH(), r.Block), maxY)
	if x != off[0] || y != off[1] {
		out = append(out, scrollTarget{sc: sc, id: 0, x: x, y: y, smooth: r.Smooth})
	}
	return out
}

// align is the offset that shows lo to hi in a view size long, now at
// off, as scrollIntoView's block and inline: start, center, end or
// nearest (the least scrolling).
func align(lo, hi, off, size float64, how string) float64 {
	switch how {
	case "start":
		return lo
	case "end":
		return hi - size
	case "center":
		return (lo+hi)/2 - size/2
	}
	switch {
	case lo >= off && hi <= off+size:
		return off
	case lo < off || hi-lo > size:
		return lo
	}
	return hi - size
}

// viewH is the height layout gives the page: the viewport's, less the
// keyboard's.
func (a *App) viewH() float64 { return math.Max(1, a.height-a.keyboard) }

// Keyboard tells the app that the keyboard covers the bottom h points of
// the top screen's page (0: it closed), and returns the patches. The
// page is laid out in what is left, as a browser that resizes its
// content for the keyboard does: a layout as tall as the viewport (a
// chat's composer at the bottom) ends above the keyboard. The element
// that has focus scrolls into view.
func (a *App) Keyboard(h float64) []Patch {
	h = math.Max(0, math.Round(h*100)/100)
	a.Last = Timing{}
	a.out = a.out[:0]
	if h == a.keyboard {
		return nil
	}
	a.keyboard = h
	for _, sc := range a.screens {
		sc.dirty = true
	}
	if h > 0 {
		a.revealFocus()
	}
	return a.update()
}

// keyboardPad is the room left between a field and the keyboard.
const keyboardPad = 8

// revealFocus asks the next update to scroll the element that has focus
// into view, above the keyboard.
func (a *App) revealFocus() {
	if a.focus != 0 && a.nodes[a.focus] != nil {
		a.scrollReqs = append(a.scrollReqs, scrollReq{Node: a.focus, Kind: "into", Block: "nearest", Inline: "nearest", Smooth: true, Pad: keyboardPad})
	}
}

// scrollOp is the renderer's scroll operation (22): spec is JSON.
func (a *App) scrollOp(id int, spec string) {
	var r scrollReq
	if json.Unmarshal([]byte(spec), &r) != nil {
		return
	}
	r.Node = id
	switch r.Block {
	case "start", "center", "end", "nearest":
	default:
		r.Block = "start"
	}
	switch r.Inline {
	case "start", "center", "end", "nearest":
	default:
		r.Inline = "nearest"
	}
	if a.opts.ReducedMotion {
		r.Smooth = false
	}
	a.scrollReqs = append(a.scrollReqs, r)
}

// boxMetrics is what the renderer's measure returns: an element's border
// box on screen (X, Y, W, H), its scroll offset, the size of its
// content, the inside of its border, and where it is in the scroll view
// or the page it is in.
type boxMetrics struct {
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	W  float64 `json:"w"`
	H  float64 `json:"h"`
	SL float64 `json:"sl"`
	ST float64 `json:"st"`
	SW float64 `json:"sw"`
	SH float64 `json:"sh"`
	CW float64 `json:"cw"`
	CH float64 `json:"ch"`
	OL float64 `json:"ol"`
	OT float64 `json:"ot"`
}

// measure is the host function's "measure": the operations the app
// recorded since its last call are applied and laid out, then element
// id (0: the top screen's page) is measured. It returns "" when the
// element isn't laid out (not on a screen, display: none).
func (a *App) measure(id int, ops string) (string, error) {
	if ops != "" && ops != "[]" {
		o, err := parseOps(ops)
		if err != nil {
			return "", err
		}
		if err := a.apply(o); err != nil {
			return "", err
		}
	}
	a.fieldTexts()
	a.layoutScreens()
	// Scrolls asked for before: what the app reads now is where they go.
	a.scrollOut = append(a.scrollOut, a.resolveScrolls()...)
	m, ok := a.metrics(a.nodes[id])
	if !ok {
		return "", nil
	}
	b, err := json.Marshal(m)
	return string(b), err
}

// metrics measures n; nil, <html> and <body> are the page.
func (a *App) metrics(n *html.Node) (boxMetrics, bool) {
	if n == nil || n == a.docEl || n.Data == "html" || n.Data == "body" && n.Parent != nil && n.Parent.Parent == nil {
		sc := a.top()
		if n != nil && n != a.docEl {
			sc = a.screenOf(n)
		}
		if sc == nil || sc.frame == nil {
			return boxMetrics{}, false
		}
		off := sc.views.scrolls[0]
		root := sc.frame
		w := math.Max(a.width, root.X+root.Extent[2])
		h := math.Max(a.viewH(), root.Y+root.Extent[3])
		return boxMetrics{X: -off[0], Y: -off[1], W: a.width, H: h, SL: off[0], ST: off[1], SW: w, SH: h, CW: a.width, CH: a.viewH()}, true
	}
	r, ok := a.clientRect(n)
	if !ok {
		return boxMetrics{}, false
	}
	sc, path := a.framed(n)
	f := path[len(path)-1]
	m := boxMetrics{X: round(r[0]), Y: round(r[1]), W: round(r[2] - r[0]), H: round(r[3] - r[1])}
	if f.Look != nil {
		m.CW = math.Max(0, f.W-f.Border[1].Width-f.Border[3].Width)
		m.CH = math.Max(0, f.H-f.Border[0].Width-f.Border[2].Width)
	} else {
		m.CW, m.CH = f.W, f.H
	}
	m.SW, m.SH = m.CW, m.CH
	if scrolls(f) {
		off := sc.views.scrolls[a.ids[f.Node]]
		m.SL, m.ST = off[0], off[1]
		m.SW, m.SH = math.Max(m.CW, f.ContentW), math.Max(m.CH, f.ContentH)
	}
	// offsetLeft and offsetTop: from the scroll view or the page it is in.
	x, y := 0.0, 0.0
	for i := len(path) - 1; i > 0; i-- {
		x, y = x+path[i].X, y+path[i].Y
		if scrolls(path[i-1]) {
			break
		}
	}
	m.OL, m.OT = round(x), round(y)
	m.CW, m.CH, m.SW, m.SH = round(m.CW), round(m.CH), round(m.SW), round(m.SH)
	return m, true
}

// scrollEvent tells the app that the host scrolled node id's scroll
// view (0: the page), when it listens to scroll there.
func (a *App) scrollEvent(id int) {
	listens := a.listens[id]
	if id == 0 && a.docEl != nil {
		listens = a.listens[a.ids[a.docEl]]
	}
	if listens["scroll"] {
		a.rt.push(hostEvent{Kind: "scroll", ID: id})
	}
}
