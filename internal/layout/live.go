package layout

import (
	"math"
	"strings"

	"golang.org/x/net/html"
)

// Live layout is for a tree that changes, such as the elements of a
// native app (package mobile): it lays the tree out at a viewport's size,
// in one tall page, and returns a tree of frames, one per element, each
// relative to its parent. Between layouts it keeps the box tree and what
// each box laid out, so that the next layout redoes only what changed:
// an element whose attributes or children changed is rebuilt, its
// ancestors are laid out again, and every other subtree is reused as it
// was, moved if it has to be. Reused frames are the same *Frame as
// before, which lets a host skip them when it compares.

// Frame is an element's box after layout: what a native host shows as one
// view. Lengths are CSS pixels; X and Y are the border box's top left
// corner from its parent frame's.
type Frame struct {
	Node       *html.Node
	X, Y, W, H float64
	// Look is how the frame looks: elements styled alike share one.
	*Look
	// ContentW by ContentH is the size of the content from the border
	// box's top left, for a frame that scrolls (Look.ScrollX, ScrollY):
	// it may be larger than the frame.
	ContentW, ContentH float64
	// Kids are the frame's children and drawing in paint order.
	Kids []Kid
	// Extent is what the frame and its subtree cover, as left, top, right
	// and bottom relative to its top left: the frame's box unless
	// something overflows it.
	Extent [4]float64

	pass  int32
	z     int16 // z-index, or the highest inside (position.go)
	layer int8  // paint layer among siblings (position.go)
}

// Look is the style of a frame: its box's paint and the font of the
// controls that draw their own text. A list's rows share theirs, which
// keeps frames small: a live layout keeps one for every element.
type Look struct {
	Background [4]float64 // red, green, blue, alpha from 0 to 1
	Radius     [4]float64 // top left, top right, bottom right, bottom left
	Border     [4]Border  // top, right, bottom, left
	Padding    [4]float64 // top, right, bottom, left
	Opacity    float64
	// Fit is an image's object-fit ("" is fill).
	Fit string
	// Hidden is visibility: hidden: the frame and its own drawing aren't
	// shown, though children may be.
	Hidden bool
	// Clip is overflow other than visible: children are cut at the
	// border box (UIKit clips at the bounds, not at the padding box).
	Clip bool
	// ScrollX and ScrollY are overflow: auto or scroll on that axis.
	ScrollX, ScrollY bool
	// ClipY is overflow-y: hidden or clip: on <html> or <body>, the page
	// doesn't scroll, as in a browser.
	ClipY bool
	// Overscroll is overscroll-behavior on the block axis: "" (auto),
	// contain or none.
	Overscroll string
	// NoHit is pointer-events: none: touches go to what is below.
	NoHit bool
	// Plain is appearance: none: a control draws no arrow of its own.
	Plain bool
	// Cursor is the cursor keyword (pointer, text, not-allowed, …), ""
	// for auto: where a mouse shows one (a Mac).
	Cursor string
	// The element's font, for controls that draw their own text.
	Font     string
	FontSize float64
	// LineHeight is the used line height, for a text field's lines.
	LineHeight float64
	// TextAlign is where a text field's text goes: "" for the start
	// edge (left in left-to-right text), or "left", "right" or "center".
	TextAlign string
	Color     [4]float64
	// Fixed is position: fixed: the frame stays on screen, above the
	// page, where its layout put it against the viewport.
	Fixed bool
	// Spin is the seconds a turn takes when the element runs an infinite
	// animation whose keyframes rotate it (a spinner); 0 otherwise.
	Spin float64
	// Animation is the element's other CSS animation (@keyframes that
	// fade, move, scale or turn it), nil if none; Animation.Spec says
	// what a host plays.
	Animation *Animation
	// Shadows are box-shadow's outer shadows, first on top: "x y blur
	// spread r g b a" each, in pixels and colors from 0 to 1, separated
	// by ";" ("" none).
	Shadows string
	// Transform is the box's transform other than its translation (see
	// Transform), formatted; "" none. Translate is the translation, in
	// pixels, which X and Y include.
	Transform string
	Translate [2]float64
	// Gradient is the background's gradient (see gradientSpec); "" none.
	Gradient string
	// Outline is "width offset r g b a" in pixels; "" none.
	Outline string
	// Transition is the CSS transitions a host runs (see
	// transitionSpec); "" none.
	Transition string
	// Sticky is position: sticky with top: the frame stays StickyTop
	// pixels below the top of its scroll container's visible area while
	// its parent is in view (StickyRoom).
	Sticky    bool
	StickyTop float64
}

// plainLook is the look of a frame without style.
var plainLook = &Look{Opacity: 1}

// Border is one side of a frame's border.
type Border struct {
	Width float64
	Color [4]float64
}

// Kid is a child frame or something the frame draws itself: one of the
// two is set.
type Kid struct {
	Frame *Frame
	Draw  *Draw
}

// DrawKind is what a Draw is.
type DrawKind uint8

const (
	// DText is a run of text on a baseline, in one font, size and color.
	DText DrawKind = iota + 1
	// DRect is a filled rectangle: an underline, a line-through.
	DRect
	// DBox is a background and border that is not an element's frame:
	// an inline element's (a span with a background), a table row's.
	DBox
	// DShape is a shape of an inline SVG: Shape, drawn in X, Y, W, H.
	DShape
)

// Draw is something a frame draws, relative to the frame.
type Draw struct {
	Kind       DrawKind
	X, Y, W, H float64 // DText: Y and H are the line's ascent and descent around Baseline
	Baseline   float64
	Color      [4]float64 // DText: the text; DRect and DBox: the fill
	Radius     [4]float64
	Border     [4]Border
	Text       string
	Font       string // the face's Key
	Size       float64
	// Spacing is DText's letter-spacing, after each character: W
	// includes it.
	Spacing float64
	Shape   *Shape // DShape
	// Transform turns DText from SVG (see Transform): "" none.
	Transform string
}

// Live lays out a changing element tree. It is not safe for concurrent
// use.
type Live struct {
	fonts *FontSet
	ua    stylesheet
	css   stylesheet
	opts  Options
	root  *style
	// styles keep computed styles between layouts unless a selector
	// depends on siblings (structural).
	styles     map[*html.Node]cachedStyle
	shared     map[sharedKey]*style
	structural bool
	faces      map[*style]*Face
	// blocked and anon share the styles derived from a computed style:
	// blockified (flex items) and anonymous blocks'; autoH, a style with
	// height: auto (contentHeight).
	blocked, anon, autoH map[*style]*style
	pcts                 map[pctKey]*style
	pseudo               map[pseudoKey]pseudoStyle
	looks                map[Look]*Look

	boxes map[*html.Node]*box
	dirty map[*html.Node]uint8
	// natural is the size of the picture each <img> loaded (Natural).
	natural map[*html.Node]naturalSize
	pass    int
	vp      Size // points

	// Full turns reuse off: every layout builds and lays out the whole
	// tree (computed styles are still kept). It is for tests, which
	// compare the two, and for measuring.
	Full bool
}

const (
	dirtySelf uint8 = 1 << iota // rebuild the element and its subtree
	dirtyKids                   // rebuild the element's box from its children's
)

// NewLive parses css, the app's stylesheet, with ua as the user agent's
// sheet before it (after layout's own defaults for documents). Media
// queries match print, as for pages.
func NewLive(css, ua string, fonts *FontSet) *Live {
	return NewLiveMedia(css, ua, fonts, Media{})
}

// Media is what media queries match. The zero Media is print (pages);
// one with a Width is a screen of that size in CSS pixels, with touch
// input and no hover, as a phone, in light mode or, with Dark, in dark
// mode (prefers-color-scheme), and with ReducedMotion for a user who
// asked for less motion (prefers-reduced-motion: reduce).
type Media struct {
	Width, Height float64
	Dark          bool
	ReducedMotion bool
	// MoreContrast is a user who asked for more contrast
	// (prefers-contrast: more).
	MoreContrast bool
	// TextScale is the phone's text size setting as a factor of the
	// default (0 is 1): the initial font size (16px) is scaled,
	// and with it rem, em and percentages, as a browser does for a page
	// that follows the system's text size. Fonts in px stay as they are.
	TextScale float64
	// SafeArea is what env(safe-area-inset-top), -right, -bottom and
	// -left are, in CSS pixels: the parts of the viewport that bars or
	// the screen's edges cover. Zero is none, as in most browsers.
	SafeArea [4]float64
	// Pointer is a mouse or trackpad, which hovers (a Mac): hover:
	// hover and pointer: fine match, rather than a touch screen's none
	// and coarse.
	Pointer bool
}

// MatchMedia reports whether a media query list, such as
// "(prefers-color-scheme: dark)", matches the screen m, as
// window.matchMedia does.
func MatchMedia(q string, m Media) bool { return screenMediaApplies(q, m) }

// liveUA is what live layout draws that pages don't: inline SVG.
const liveUA = `
svg { display: inline; overflow: hidden }
`

// NewLiveMedia is NewLive for a screen: media queries match m.
func NewLiveMedia(css, ua string, fonts *FontSet, m Media) *Live {
	lv := &Live{fonts: fonts, boxes: map[*html.Node]*box{}, dirty: map[*html.Node]uint8{}, natural: map[*html.Node]naturalSize{}, faces: map[*style]*Face{}}
	lv.ua.media, lv.css.media = m, m
	lv.ua.parse(uaCSS + liveUA + ua)
	lv.css.parse(css)
	for i := range lv.css.rules {
		lv.css.rules[i].order = i
	}
	lv.root = initialStyle()
	lv.root.display = dBlock
	if m.TextScale > 0 {
		lv.root.fontSize *= m.TextScale
	}
	lv.structural = structural(lv.ua.rules) || structural(lv.css.rules)
	if !lv.structural {
		lv.styles = map[*html.Node]cachedStyle{}
		lv.shared = map[sharedKey]*style{}
	}
	return lv
}

// Fonts returns the font set text is measured with.
func (lv *Live) Fonts() *FontSet { return lv.fonts }

// Changed marks an element whose attributes or text content changed, or
// a text node whose text changed: it is rebuilt with its subtree.
func (lv *Live) Changed(n *html.Node) {
	if n.Type == html.TextNode {
		n = n.Parent
	}
	if n == nil {
		return
	}
	lv.dirty[n] |= dirtySelf
	lv.ancestors(n)
}

// naturalSize is the picture an <img> loaded: its src then, and its size
// in CSS pixels.
type naturalSize struct {
	src  string
	w, h int
}

// Natural sets the natural size, in CSS pixels, of the picture an <img>
// with src loaded: the host loads it, and reports its size once it has
// it. Until then the image's size is its width and height attributes',
// or none; after, an image without a CSS width or height takes the
// picture's, or its ratio, as in a browser. It reports whether that
// changed the size, which marks n for the next layout.
func (lv *Live) Natural(n *html.Node, src string, w, h int) bool {
	if n == nil || w <= 0 || h <= 0 {
		return false
	}
	ns := naturalSize{src, w, h}
	if lv.natural[n] == ns {
		return false
	}
	lv.natural[n] = ns
	lv.Changed(n)
	return true
}

// ChildrenChanged marks an element that gained or lost children.
func (lv *Live) ChildrenChanged(n *html.Node) {
	if n == nil {
		return
	}
	lv.dirty[n] |= dirtyKids
	// A child's style or list number can depend on its siblings.
	if lv.structural || n.Data == "ol" {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode {
				lv.dirty[c] |= dirtySelf
			}
		}
	}
	lv.ancestors(n)
}

func (lv *Live) ancestors(n *html.Node) {
	for p := n.Parent; p != nil; p = p.Parent {
		if lv.dirty[p]&dirtyKids != 0 {
			return
		}
		lv.dirty[p] |= dirtyKids
	}
}

// Removed forgets an element and its subtree, which left the tree for
// good.
func (lv *Live) Removed(n *html.Node) {
	delete(lv.boxes, n)
	delete(lv.dirty, n)
	delete(lv.natural, n)
	if lv.styles != nil {
		delete(lv.styles, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		lv.Removed(c)
	}
}

// Lay lays out the tree under root, an <html> element, in a viewport
// width by height CSS pixels, and returns root's frame. The page is as
// tall as its content; vh units and a root with height: 100vh use height.
func (lv *Live) Lay(root *html.Node, width, height float64) *Frame {
	vp := Size{width * pxToPt, height * pxToPt}
	if vp != lv.vp {
		// Styles with vw and vh units are stale: start over.
		lv.vp = vp
		lv.boxes = map[*html.Node]*box{}
		if lv.styles != nil {
			lv.styles = map[*html.Node]cachedStyle{}
			lv.shared = map[sharedKey]*style{}
		}
		clear(lv.faces)
		lv.blocked, lv.anon, lv.pcts, lv.pseudo = nil, nil, nil, nil
	}
	if len(lv.faces) > 1<<14 {
		clear(lv.faces)
	}
	lv.pass++
	d := &Document{Opts: &lv.opts, Fonts: lv.fonts, images: map[string]*Bitmap{}}
	if lv.pseudo == nil && len(lv.css.pseudo) > 0 {
		lv.pseudo = map[pseudoKey]pseudoStyle{}
	}
	st := &styler{ua: lv.ua, author: lv.css, cache: lv.styles, shared: lv.shared, pseudo: lv.pseudo, viewport: vp, safeArea: lv.css.media.SafeArea, svg: true}
	b := &builder{d: d, st: st, live: lv}
	rb := b.element(root, lv.root)
	clear(lv.dirty)
	if rb == nil {
		return &Frame{Node: root, W: width, Look: plainLook}
	}
	ctx := &liveCtx{lv: lv, pass: int32(lv.pass)}
	ctx.cbs = []contBlock{{w: vp.Width, h: vp.Height, sized: true}}
	l := &layouter{d: d, faces: lv.faces, c: &canvas{}, live: ctx}
	cw := vp.Width
	rm := rb.st.marginsOf(cw)
	l.block(rb, 0, rm[Top], cw, blockOpts{noCollapse: true})
	if ctx.root == nil {
		return &Frame{Node: root, W: width, Look: plainLook}
	}
	f := ctx.root
	// The page: the root's margin box.
	f.Extent[3] = math.Max(f.Extent[3], f.H+rm[Bottom]*ptToPx)
	return f
}

// look returns the shared copy of lk.
func (lv *Live) look(lk Look) *Look {
	if p, ok := lv.looks[lk]; ok {
		return p
	}
	if lv.looks == nil || len(lv.looks) > 1<<12 {
		lv.looks = map[Look]*Look{}
	}
	p := &lk
	lv.looks[lk] = p
	return p
}

// derived returns fn(st), made once per style and kept in *m. Without
// the style cache (structural selectors) styles are made anew at each
// build, so the map is emptied when it grows large.
func (lv *Live) derived(m *map[*style]*style, st *style, fn func(*style) *style) *style {
	if d, ok := (*m)[st]; ok {
		return d
	}
	if *m == nil || len(*m) > 1<<12 {
		*m = map[*style]*style{}
	}
	d := fn(st)
	(*m)[st] = d
	return d
}

// pctHeight is st with its percentage height resolved against h, the
// parent's definite content height: one copy per style and height.
// Pages count a percentage height as auto, as before.
func (lv *Live) pctHeight(st *style, h float64) *style {
	key := pctKey{st, h}
	if d, ok := lv.pcts[key]; ok {
		return d
	}
	if lv.pcts == nil || len(lv.pcts) > 1<<12 {
		lv.pcts = map[pctKey]*style{}
	}
	d := *st
	d.height = pt(math.Max(0, st.height.of(h)))
	lv.pcts[key] = &d
	return &d
}

type pctKey struct {
	st *style
	h  float64
}

// reuse is what the builder asks before it builds an element: the box
// from the last layout, if nothing under it changed.
func (lv *Live) reuse(n *html.Node, parent *style) (*box, bool) {
	if lv.Full || lv.dirty[n] != 0 {
		return nil, false
	}
	bx, ok := lv.boxes[n]
	if !ok || (bx != nil && bx.parentStyle != parent) {
		return nil, false
	}
	return bx, true
}

// rebuildAll reports whether an element's whole subtree is rebuilt.
func (lv *Live) rebuildAll(n *html.Node) bool { return lv.dirty[n]&dirtySelf != 0 }

// liveCtx is one live layout pass.
type liveCtx struct {
	lv    *Live
	pass  int32
	stack []openFrame
	root  *Frame
	// cbs are the containing blocks for absolute boxes: the viewport,
	// then the positioned boxes being laid out (position.go).
	cbs []contBlock
}

type openFrame struct {
	f    *Frame
	b    *box
	x, y float64 // the border box's top left, in points from the page's
	ext  [4]float64
}

// liveMemo is what a box laid out last time with some constraints.
type liveMemo struct {
	key   heightKey
	frame *Frame
	dx    float64 // the border box's left from the containing block's x
	ret   float64 // what block returned
}

const ptToPx = 1 / pxToPt

func (c *liveCtx) top() *openFrame { return &c.stack[len(c.stack)-1] }

// reuse places a box's frame from the last layout when the box is the
// same and laid out with the same constraints.
func (c *liveCtx) reuse(b *box, x, y, cw float64, o blockOpts, marker bool) (float64, bool) {
	if marker || len(c.stack) == 0 || b.outer {
		return 0, false
	}
	m := b.memo(heightKey{cw, o, b.st})
	if m == nil || m.frame.pass == c.pass {
		return 0, false
	}
	f := m.frame
	f.pass = c.pass
	p := c.top()
	dx, dy := relShift(b.st, cw)
	f.X, f.Y = (x+m.dx+dx-p.x)*ptToPx, (y+dy-p.y)*ptToPx
	p.f.Kids = append(p.f.Kids, Kid{Frame: f})
	p.add(f.X+f.Extent[0], f.Y+f.Extent[1], f.X+f.Extent[2], f.Y+f.Extent[3])
	return m.ret, true
}

func (o *openFrame) add(x0, y0, x1, y1 float64) {
	o.ext[0], o.ext[1] = math.Min(o.ext[0], x0), math.Min(o.ext[1], y0)
	o.ext[2], o.ext[3] = math.Max(o.ext[2], x1), math.Max(o.ext[3], y1)
}

// open starts an element's frame at bx, by (points, on the page).
func (c *liveCtx) open(b *box, bx, by float64) *Frame {
	f := &Frame{Node: b.src, pass: c.pass, Kids: make([]Kid, 0, len(b.children))}
	if len(c.stack) == 0 {
		c.root = f
	} else {
		p := c.top()
		f.X, f.Y = (bx-p.x)*ptToPx, (by-p.y)*ptToPx
		p.f.Kids = append(p.f.Kids, Kid{Frame: f})
	}
	c.stack = append(c.stack, openFrame{f: f, b: b, x: bx, y: by})
	return f
}

// frameBox is what blockAt knows of a box when it closes its frame.
type frameBox struct {
	x, y, bx, by, w, h, ch, cw float64
	o                          blockOpts
	bd, pd                     edges
}

// close finishes the frame open on top with the box's size and style,
// and remembers it for the next layout.
func (c *liveCtx) close(f *Frame, b *box, fb frameBox, face *Face) {
	o := c.top()
	c.stack = c.stack[:len(c.stack)-1]
	st := b.st
	f.W, f.H = fb.w*ptToPx, fb.h*ptToPx
	col := func(c Rgba) [4]float64 { return [4]float64{c.R, c.G, c.B, c.A} }
	lk := Look{Background: col(st.bg), Opacity: st.opacity, Hidden: st.hidden, Fit: st.objectFit}
	if st.bg.A == 0 && st.gradientBg.A > 0 {
		lk.Background = col(st.gradientBg)
	}
	lk.Fixed = st.position == pFixed
	if st.position == pSticky && st.inset[Top].set {
		lk.Sticky, lk.StickyTop = true, st.inset[Top].abs*ptToPx
	}
	if len(st.shadows) > 0 {
		lk.Shadows = shadowSpec(st.shadows)
	}
	wpx, hpx := fb.w*ptToPx, fb.h*ptToPx
	if st.gradient != "" && !st.bgSized {
		lk.Gradient = gradientSpec(st.gradient, st.color, st.fontSize, st.fontSize, wpx, hpx)
		if lk.Gradient != "" && st.bg.A == 0 {
			lk.Background = [4]float64{}
		}
	}
	if st.outlineStyle != "" && st.outlineW > 0 {
		oc := st.color
		if st.outlineColorSet {
			oc = st.outlineColor
		}
		if oc.A > 0 {
			lk.Outline = shadowSpec([]boxShadow{{x: st.outlineW, y: st.outlineOff, c: oc}})
			lk.Outline = strings.Replace(lk.Outline, " 0 0 ", " ", 1)
		}
	}
	if len(st.transitions) > 0 {
		lk.Transition = transitionSpec(st.transitions)
	}
	if st.animName != "" && st.animDur > 0 && c.lv.spins(st.animName) && math.IsInf(st.anim.count, 1) && st.anim.direction == "" {
		lk.Spin = st.animDur
	} else {
		lk.Animation = c.lv.animation(st)
	}
	for i := range 4 {
		lk.Radius[i] = st.radius[i] * ptToPx
		if p := st.radiusPct[i]; p > 0 {
			lk.Radius[i] = math.Min(p, 50) / 100 * math.Min(fb.w, fb.h) * ptToPx
		}
		lk.Padding[i] = fb.pd[i] * ptToPx
		if s := st.border[i]; s.Visible() {
			lk.Border[i] = Border{Width: s.Width * ptToPx, Color: col(s.used(st.color))}
		}
	}
	lk.Font, lk.FontSize, lk.Color = face.Key(), st.fontSize*ptToPx, col(st.color)
	lk.LineHeight = st.lineHeightPt(face) * ptToPx
	switch a := st.textAlign; {
	case a == "center" || a == "left" || a == "right":
		lk.TextAlign = a
	case a == "end" && st.rtl, a == "start" && st.rtl:
		if a == "end" {
			lk.TextAlign = "left"
		} else {
			lk.TextAlign = "right"
		}
	case a == "end":
		lk.TextAlign = "right"
	}
	lk.Clip = st.clips()
	lk.ScrollX, lk.ScrollY = st.scrollsX(), st.scrollsY()
	lk.ClipY = st.overflowY == "hidden" || st.overflowY == "clip"
	if st.overscrollY != "auto" {
		lk.Overscroll = st.overscrollY
	}
	lk.NoHit = st.noHit
	lk.Plain = st.plain
	lk.Cursor = st.cursor
	if dx, dy := relShift(st, fb.cw); dx != 0 || dy != 0 {
		f.X, f.Y = f.X+dx*ptToPx, f.Y+dy*ptToPx
	}
	var turn matrix // the linear part, about the origin, for the extent
	if t := st.translate; t[0].set || t[1].set || st.tf != nil || st.rotate != 0 || st.scaleSet {
		m := st.boxMatrix(wpx, hpx)
		f.X, f.Y = f.X+m[4], f.Y+m[5]
		if m[4] != 0 || m[5] != 0 {
			lk.Translate = [2]float64{math.Round(m[4]*100) / 100, math.Round(m[5]*100) / 100}
		}
		if st.hasTransform() {
			tr := decompose(m, st.turned())
			ox, oy := wpx/2, hpx/2
			if st.origin[0].set {
				ox = st.origin[0].of(fb.w) * ptToPx
			}
			if st.origin[1].set {
				oy = st.origin[1].of(fb.h) * ptToPx
			}
			tr.OX, tr.OY = math.Round(ox*100)/100, math.Round(oy*100)/100
			if tr != (Transform{SX: 1, SY: 1, OX: tr.OX, OY: tr.OY}) {
				lk.Transform = tr.String()
				turn = matrix{m[0], m[1], m[2], m[3], ox - m[0]*ox - m[2]*oy, oy - m[1]*ox - m[3]*oy}
			}
		}
	}
	f.Look = c.lv.look(lk)
	stack(f, st)

	ext := o.ext
	if len(f.Kids) == 0 {
		ext = [4]float64{}
	}
	f.ContentW = math.Max(f.W, ext[2]+f.Padding[1]+f.Border[1].Width)
	f.ContentH = math.Max(f.H, math.Max(ext[3], (fb.bd[Top]+fb.pd[Top]+fb.ch)*ptToPx)+f.Padding[2]+f.Border[2].Width)
	f.Extent = [4]float64{0, 0, f.W, f.H}
	// A text field's text is drawn by the native field, which scrolls it
	// within its box: a long value doesn't widen the page.
	if !f.Clip && len(f.Kids) > 0 && (b.src == nil || b.src.Data != "input") {
		f.Extent = [4]float64{math.Min(0, ext[0]), math.Min(0, ext[1]), math.Max(f.W, ext[2]), math.Max(f.H, ext[3])}
	}
	if turn != (matrix{}) {
		// What a turned or scaled box covers: its extent's corners,
		// transformed.
		e := f.Extent
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, p := range [][2]float64{{e[0], e[1]}, {e[2], e[1]}, {e[0], e[3]}, {e[2], e[3]}} {
			x, y := turn.apply(p[0], p[1])
			x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
		}
		f.Extent = [4]float64{x0, y0, x1, y1}
	}
	if len(c.stack) > 0 {
		c.top().add(f.X+f.Extent[0], f.Y+f.Extent[1], f.X+f.Extent[2], f.Y+f.Extent[3])
	}
	b.remember(liveMemo{key: heightKey{fb.cw, fb.o, b.st}, frame: f, dx: fb.bx - fb.x, ret: fb.by - fb.y + fb.h})
}

// maxMemos is how many layouts a box remembers, for different
// constraints: almost always one.
const maxMemos = 2

// memo returns what the box laid out last with key, or nil.
func (b *box) memo(key heightKey) *liveMemo {
	for i := range b.live {
		if b.live[i].key == key {
			return &b.live[i]
		}
	}
	return nil
}

// remember keeps a layout of the box, in place of the one with the same
// constraints or, if it has maxMemos, of the oldest.
func (b *box) remember(m liveMemo) {
	if old := b.memo(m.key); old != nil {
		*old = m
		return
	}
	if len(b.live) == maxMemos {
		copy(b.live, b.live[1:])
		b.live = b.live[:maxMemos-1]
	}
	b.live = append(b.live, m)
}

// draw adds an item to the frame open on top.
func (c *liveCtx) draw(it Item) {
	if len(c.stack) == 0 {
		return
	}
	o := c.top()
	col := func(c Rgba) [4]float64 { return [4]float64{c.R, c.G, c.B, c.A} }
	d := Draw{X: (it.X - o.x) * ptToPx, Y: (it.Y - o.y) * ptToPx, W: it.W * ptToPx, H: it.H * ptToPx, Color: col(it.Color)}
	switch it.Kind {
	case IText:
		f := it.Face
		d.Kind = DText
		d.Text, d.Font, d.Size, d.Spacing = it.Text, f.Key(), it.Size*ptToPx, it.Spacing*ptToPx
		d.Baseline = d.Y
		d.Y = (it.Y - f.Ascent*it.Size - o.y) * ptToPx
		d.H = (f.Ascent + f.Descent) * it.Size * ptToPx
	case IRect:
		d.Kind = DRect
	case IShape:
		if s := it.Shape; s.Text != "" {
			// A run of SVG text: a text view where the drawing puts it.
			d.Kind = DText
			d.X, d.Y, d.W, d.H = d.X+s.X, d.Y+s.Y, s.W, s.H
			d.Baseline = d.Y + s.Base
			d.Text, d.Font, d.Size, d.Color, d.Transform = s.Text, s.Font, s.Size, s.Fill, s.Transform
			break
		}
		d.Kind, d.Shape = DShape, it.Shape
	case IBox:
		d.Kind = DBox
		for i := range 4 {
			d.Radius[i] = it.Radius[i] * ptToPx
			if s := it.Border[i]; s.Visible() {
				d.Border[i] = Border{Width: s.Width * ptToPx, Color: col(s.Color)}
			}
		}
	default:
		return
	}
	o.f.Kids = append(o.f.Kids, Kid{Draw: &d})
	o.add(d.X, d.Y, d.X+d.W, d.Y+d.H)
}

// structural reports whether a rule's selector depends on an element's
// siblings, such as :first-child or a + b.
func structural(rules []rule) bool {
	var sel func(c complexSelector) bool
	sel = func(c complexSelector) bool {
		for _, cb := range c.combs {
			if cb == '+' || cb == '~' {
				return true
			}
		}
		for _, p := range c.parts {
			for _, ps := range p.pseudos {
				switch ps.name {
				case "is", "where", "not":
					for _, a := range ps.args {
						if sel(a) {
							return true
						}
					}
				case "root":
				// What depends on the element alone (its attributes, which
				// the shared styles' key holds) or never matches here.
				case "hover", "focus", "active", "visited", "focus-visible", "focus-within",
					"link", "any-link", "checked", "disabled", "user-invalid":
				default:
					return true
				}
			}
		}
		return false
	}
	for _, r := range rules {
		if sel(r.sel) {
			return true
		}
	}
	return false
}

// Rendered reports whether element n was laid out as a box the last
// time: not display: none, nor inside such an element.
func (lv *Live) Rendered(n *html.Node) bool {
	b, ok := lv.boxes[n]
	return ok && b != nil
}

// Scrolls reports whether element n, as last laid out, scrolls: overflow
// auto or scroll on either axis. An element that wasn't laid out (not
// shown, or not yet) doesn't.
func (lv *Live) Scrolls(n *html.Node) bool {
	b := lv.boxes[n]
	return b != nil && b.st != nil && (b.st.scrollsX() || b.st.scrollsY())
}

// ParseColor parses a CSS color, as a style would: red, green, blue and
// alpha from 0 to 1. currentcolor is black.
func ParseColor(s string) ([4]float64, bool) {
	c, ok := parseColor(s, Rgba{A: 1})
	return [4]float64{c.R, c.G, c.B, c.A}, ok
}

// spins reports whether the keyframes named name rotate the element.
func (lv *Live) spins(name string) bool { return lv.css.spins[name] || lv.ua.spins[name] }

// StickyRoom is how far sticky frame f, a child of parent, may move down
// before parent's content box ends, in pixels.
func StickyRoom(parent, f *Frame) float64 {
	return math.Max(0, math.Round((parent.H-parent.Padding[2]-parent.Border[2].Width-f.Y-f.H)*100)/100)
}

// Colors returns n's background and text colors as the cascade computes
// them now, also for an element that isn't rendered (display: none),
// such as one the native navigation bar stands for. Before the first
// layout, viewport units count a viewport of 0.
func (lv *Live) Colors(n *html.Node) (bg, fg Rgba, ok bool) {
	if lv.root == nil || n == nil || n.Type != html.ElementNode {
		return bg, fg, false
	}
	var chain []*html.Node
	for p := n; p != nil && p.Type == html.ElementNode; p = p.Parent {
		chain = append(chain, p)
	}
	st := &styler{ua: lv.ua, author: lv.css, viewport: lv.vp, safeArea: lv.css.media.SafeArea, svg: true}
	s := lv.root
	for i := len(chain) - 1; i >= 0; i-- {
		s = st.compute(chain[i], s)
	}
	return s.bg, s.color, true
}
