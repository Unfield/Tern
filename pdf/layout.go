package pdf

import (
	"math"

	"golang.org/x/net/html"
)

// Layout places boxes in one tall column, the body's pages stacked: page
// i is the band [i*band, (i+1)*band). Content that must not be split, such
// as a line of text, an image or a table row, moves to the next band when
// it would cross a boundary. Boxes that span pages are drawn on each,
// clipped to the band.

type itemKind uint8

const (
	iNone   itemKind = iota // a reserved slot that stayed empty
	iBox                    // background and borders
	iText                   // a run of text on a baseline
	iRect                   // a filled rectangle: underlines, rules
	iImage                  //
	iLink                   // a link annotation
	iAnchor                 // a link target, from an id
)

type item struct {
	kind       itemKind
	x, y, w, h float64 // y is the top; for text, the baseline
	color      rgba
	radius     [4]float64
	border     [4]borderSide
	text       string
	face       *face
	size       float64
	spacing    float64 // letter spacing
	deco       string  // text: underline or line-through
	img        *bitmap
	href       string     // iLink; iAnchor: the id
	node       *html.Node // the element whose layout drew the item, for LayoutTree
	pad        edges      // iBox: the element's padding, for LayoutTree
}

// canvas collects what layout draws.
type canvas struct {
	items []item
	// band is the height of a page's body; 0 turns pagination off.
	band    float64
	discard bool
}

type layouter struct {
	d      *document
	c      *canvas
	faces  map[*style]*face
	marker *pendingMarker
	// page and pages are what counters show in headers and footers.
	page, pages int
	// owner is the element being laid out; keepBoxes emits a box item
	// for every element, painted or not (LayoutTree).
	owner     *html.Node
	keepBoxes bool
}

type pendingMarker struct {
	text string
	st   *style
}

const eps = 0.01

func (l *layouter) emit(it item) {
	if !l.c.discard && it.kind != iNone {
		if it.node == nil {
			it.node = l.owner
		}
		l.c.items = append(l.c.items, it)
	}
}

// reserve keeps a slot for an item drawn below what comes next.
func (l *layouter) reserve() int {
	if l.c.discard {
		return -1
	}
	l.c.items = append(l.c.items, item{})
	return len(l.c.items) - 1
}

func (l *layouter) fill(i int, it item) {
	if i >= 0 {
		l.c.items[i] = it
	}
}

// fit returns where something h tall placed at y goes: y, or the top of
// the next page when it would cross the end of this one. Content taller
// than a page stays where it is.
func (l *layouter) fit(y, h float64) float64 {
	band := l.c.band
	if band <= 0 || h > band+eps {
		return y
	}
	end := (math.Floor((y+eps)/band) + 1) * band
	if y+h > end+eps {
		return end
	}
	return y
}

// nextPage returns the top of the next page, or y when y is a page's top.
func (l *layouter) nextPage(y float64) float64 {
	band := l.c.band
	if band <= 0 {
		return y
	}
	p := math.Floor((y + eps) / band)
	if y-p*band < eps {
		return y
	}
	return (p + 1) * band
}

// measure runs f without drawing or paginating and returns its result.
func (l *layouter) measure(f func() float64) float64 {
	saved, marker := l.c, l.marker
	l.c = &canvas{discard: true}
	h := f()
	l.c, l.marker = saved, marker
	return h
}

func (l *layouter) face(st *style) *face {
	if f, ok := l.faces[st]; ok {
		return f
	}
	f := l.d.fonts.pick(st.families, st.weight, st.italic)
	l.faces[st] = f
	return f
}

// Edges.

type edges [4]float64

func (st *style) marginsOf(cw float64) edges {
	var e edges
	for i, m := range st.margin {
		e[i] = m.of(cw)
	}
	return e
}

func (st *style) paddingsOf(cw float64) edges {
	var e edges
	for i, p := range st.padding {
		e[i] = p.of(cw)
	}
	return e
}

func (st *style) borders() edges {
	var e edges
	for i, b := range st.border {
		if b.visible() {
			e[i] = b.width
		}
	}
	return e
}

// frame is the horizontal border and padding of a box.
func (st *style) frameX(cw float64) float64 {
	b, p := st.borders(), st.paddingsOf(cw)
	return b[left] + b[right] + p[left] + p[right]
}

func (st *style) frameY(cw float64) float64 {
	b, p := st.borders(), st.paddingsOf(cw)
	return b[top] + b[bottom] + p[top] + p[bottom]
}

// clampWidth applies min-width and max-width to a border-box width.
func (st *style) clampWidth(w, cw float64) float64 {
	frame := 0.0
	if !st.borderBox {
		frame = st.frameX(cw)
	}
	if mw, ok := st.maxW(); ok {
		w = math.Min(w, mw.of(cw)+frame)
	}
	if !st.minWidth.isAuto() {
		w = math.Max(w, st.minWidth.of(cw)+frame)
	}
	return w
}

// specWidth returns the border-box width set by width, if any.
func (st *style) specWidth(cw float64) (float64, bool) {
	if st.width.isAuto() {
		return 0, false
	}
	w := st.width.of(cw)
	if !st.borderBox {
		w += st.frameX(cw)
	}
	return w, true
}

// specHeight returns the border-box height set by height, if any. A
// percentage height has no definite base here, so it counts as auto.
func (st *style) specHeight(cw float64) (float64, bool) {
	if !st.height.fixed() {
		return 0, false
	}
	h := st.height.v
	if !st.borderBox {
		h += st.frameY(cw)
	}
	return h, true
}

func (st *style) clampHeight(h, cw float64) float64 {
	frame := 0.0
	if !st.borderBox {
		frame = st.frameY(cw)
	}
	if mh, ok := st.maxH(); ok && mh.fixed() {
		h = math.Min(h, mh.v+frame)
	}
	if st.minHeight.fixed() {
		h = math.Max(h, st.minHeight.v+frame)
	}
	return h
}

// Blocks.

type blockOpts struct {
	// width is the border-box width the parent chose (flex items, table
	// cells, inline blocks); 0 computes it from the style.
	width float64
	// minH stretches the border box (flex items, table cells).
	minH float64
	// shift moves the content down (vertical-align in table cells).
	shift float64
	// noCollapse keeps the margins of the first and last child inside:
	// the box is the root of its own layout, such as a flex item.
	noCollapse bool
}

// usedWidth returns a block's border-box width and its left margin.
func (l *layouter) usedWidth(b *box, cw float64) (w, ml float64) {
	st := b.st
	m := st.marginsOf(cw)
	autoL, autoR := st.margin[left].isAuto(), st.margin[right].isAuto()
	sized := true
	switch {
	case b.kind == kImage:
		iw, _ := l.imageSize(b, cw)
		w = iw + st.frameX(cw)
	case st.display == dTable && st.width.isAuto():
		w = l.tableWidth(b, cw-m[left]-m[right])
	default:
		if sw, ok := st.specWidth(cw); ok {
			w = sw
		} else {
			w = cw - m[left] - m[right]
			sized = false
		}
	}
	w = math.Max(st.clampWidth(w, cw), st.frameX(cw))
	if sized || w < cw-m[left]-m[right]-eps {
		free := cw - w - m[left] - m[right]
		switch {
		case autoL && autoR:
			m[left] += free / 2
		case autoL:
			m[left] += free
		}
	}
	return w, m[left]
}

// block lays out a block-level box whose border box starts at y, in a
// containing block at x that is cw wide. It returns the border-box height
// plus the space skipped when the box moved to the next page.
func (l *layouter) block(b *box, x, y, cw float64, o blockOpts) float64 {
	if !l.c.discard {
		return l.blockAt(b, x, y, cw, o)
	}
	// Measuring doesn't depend on where the box is.
	key := heightKey{cw, o}
	if h, ok := b.heights[key]; ok {
		return h
	}
	h := l.blockAt(b, x, y, cw, o)
	if b.heights == nil {
		b.heights = map[heightKey]float64{}
	}
	b.heights[key] = h
	return h
}

func (l *layouter) blockAt(b *box, x, y, cw float64, o blockOpts) float64 {
	st := b.st
	var w, ml float64
	if o.width > 0 {
		w = o.width
	} else {
		w, ml = l.usedWidth(b, cw)
	}
	bd, pd := st.borders(), st.paddingsOf(cw)
	bx := x + ml
	by := y
	if l.c.band > 0 {
		if st.avoidBreakInside || b.kind == kImage {
			h := l.measure(func() float64 { return l.block(b, x, 0, cw, o) })
			by = l.fit(by, h)
		} else if bd[top]+pd[top] > 0 || st.bg.visible() {
			// Don't leave the top of a box alone at the bottom of a page.
			by = l.fit(by, bd[top]+pd[top]+st.fontSize*1.2)
		}
	}
	deco := l.reserve()
	if b.src != nil {
		saved := l.owner
		l.owner = b.src
		defer func() { l.owner = saved }()
	}
	if b.id != "" {
		l.emit(item{kind: iAnchor, y: by, href: b.id})
	}
	cx := bx + bd[left] + pd[left]
	cw2 := math.Max(0, w-bd[left]-bd[right]-pd[left]-pd[right])
	cy := by + bd[top] + pd[top] + o.shift
	if b.marker != "" && st.display == dListItem {
		l.marker = &pendingMarker{text: b.marker, st: st}
	}
	mine := l.marker
	var ch float64
	switch {
	case b.kind == kImage:
		iw, ih := l.imageSize(b, cw)
		if !st.hidden {
			l.emit(item{kind: iImage, x: cx, y: cy, w: iw, h: ih, img: b.img})
		}
		ch = ih
	case st.isFlex():
		ch = l.flex(b, cx, cy, cw2, cw)
	case st.display == dTable:
		ch = l.table(b, cx, cy, cw2)
	case b.blockKids:
		ch = l.flow(b, cx, cy, cw2, o.noCollapse || st.display == dTableCell || st.isInlineLevel())
	default:
		ch = l.inline(b, cx, cy, cw2)
	}
	if mine != nil && l.marker == mine {
		// A list item without text: its marker goes on its first line.
		l.drawMarker(cx, cy+l.face(st).ascent*st.fontSize)
	}
	ch += o.shift
	h := bd[top] + pd[top] + ch + pd[bottom] + bd[bottom]
	if sh, ok := st.specHeight(cw); ok && b.kind != kImage {
		h = sh
	}
	h = math.Max(st.clampHeight(h, cw), o.minH)
	if b.href != "" && !l.c.discard {
		l.emit(item{kind: iLink, x: bx, y: by, w: w, h: h, href: b.href})
	}
	it := boxItem(st, bx, by, w, h)
	if it.kind == iNone && l.keepBoxes && b.src != nil && !st.hidden {
		it = item{kind: iBox, x: bx, y: by, w: w, h: h}
	}
	it.node, it.pad = b.src, pd
	l.fill(deco, it)
	return by - y + h
}

// boxItem is the background and border of a box, or an empty slot.
func boxItem(st *style, x, y, w, h float64) item {
	it := item{kind: iBox, x: x, y: y, w: w, h: h, color: st.bg, radius: st.radius}
	any := st.bg.visible()
	for i, b := range st.border {
		if b.visible() {
			it.border[i] = borderSide{width: b.width, style: b.style, color: b.used(st.color), colorSet: true}
			any = true
		}
	}
	if !any || st.hidden {
		return item{}
	}
	return it
}

// collapse combines two adjoining vertical margins.
func collapse(a, b float64) float64 {
	switch {
	case a >= 0 && b >= 0:
		return math.Max(a, b)
	case a < 0 && b < 0:
		return math.Min(a, b)
	}
	return a + b
}

// collapsesTop reports whether a box's top margin collapses with its
// first child's.
func collapsesTop(b *box) bool {
	st := b.st
	return b.kind == kBlock && b.blockKids && len(b.children) > 0 && (st.display == dBlock || st.display == dListItem) &&
		st.borders()[top] == 0 && st.padding[top].v == 0
}

func collapsesBottom(b *box) bool {
	st := b.st
	return b.kind == kBlock && b.blockKids && len(b.children) > 0 && (st.display == dBlock || st.display == dListItem) &&
		st.borders()[bottom] == 0 && st.padding[bottom].v == 0 && st.height.isAuto() && st.minHeight.isAuto()
}

// marginTop is a box's top margin with the margins it collapses with.
func marginTop(b *box, cw float64) float64 {
	m := b.st.margin[top].of(cw)
	if collapsesTop(b) {
		m = collapse(m, marginTop(b.children[0], cw))
	}
	return m
}

func marginBottom(b *box, cw float64) float64 {
	m := b.st.margin[bottom].of(cw)
	if collapsesBottom(b) {
		m = collapse(m, marginBottom(b.children[len(b.children)-1], cw))
	}
	return m
}

// flow lays out block children one below the other and returns their
// height. bfc keeps the children's outer margins inside the box.
func (l *layouter) flow(b *box, x, y, w float64, bfc bool) float64 {
	cur := y
	pending := 0.0
	for i, c := range b.children {
		mt := marginTop(c, w)
		if i == 0 && !bfc && collapsesTop(b) {
			mt = 0 // the parent's margin took it
		}
		gap := collapse(pending, mt)
		if breaksBefore(c) && l.c.band > 0 {
			if next := l.nextPage(cur); next != cur || cur == 0 {
				cur, gap = next, 0
			}
		}
		ty := cur + gap
		cur = ty + l.block(c, x, ty, w, blockOpts{})
		pending = marginBottom(c, w)
		if breaksAfter(c) && l.c.band > 0 && i < len(b.children)-1 {
			cur, pending = l.nextPage(cur+pending), 0
		}
	}
	if bfc || !collapsesBottom(b) {
		cur += pending
	}
	return cur - y
}

// breaksBefore reports whether a page break comes before a box: its own
// break-before, or its first child's.
func breaksBefore(b *box) bool {
	for ; b != nil; b = firstChild(b) {
		if b.st.breakBefore {
			return true
		}
	}
	return false
}

func breaksAfter(b *box) bool {
	for ; b != nil; b = lastChild(b) {
		if b.st.breakAfter {
			return true
		}
	}
	return false
}

func firstChild(b *box) *box {
	if b.kind != kBlock || !b.blockKids || len(b.children) == 0 || b.st.isFlex() {
		return nil
	}
	return b.children[0]
}

func lastChild(b *box) *box {
	if b.kind != kBlock || !b.blockKids || len(b.children) == 0 || b.st.isFlex() {
		return nil
	}
	return b.children[len(b.children)-1]
}

// imageSize returns the content size of an image box.
func (l *layouter) imageSize(b *box, cw float64) (w, h float64) {
	st := b.st
	nw, nh := float64(b.img.w)*pxToPt, float64(b.img.h)*pxToPt
	frame := 0.0
	if st.borderBox {
		frame = st.frameX(cw)
	}
	sw, hasW := 0.0, !st.width.isAuto()
	if hasW {
		sw = st.width.of(cw) - frame
	}
	sh, hasH := 0.0, st.height.fixed()
	if hasH {
		sh = st.height.v - frame
	}
	switch {
	case hasW && hasH:
		w, h = sw, sh
	case hasW:
		w, h = sw, sw*nh/nw
	case hasH:
		w, h = sh*nw/nh, sh
	default:
		w, h = nw, nh
	}
	if mw, ok := st.maxW(); ok {
		if m := mw.of(cw) - frame; w > m {
			if !hasH {
				h *= m / w
			}
			w = m
		}
	}
	if mh, ok := st.maxH(); ok && mh.fixed() {
		if m := mh.v - frame; h > m {
			if !hasW {
				w *= m / h
			}
			h = m
		}
	}
	return math.Max(0, w), math.Max(0, h)
}

// drawMarker draws the pending list marker left of x, on baseline y.
func (l *layouter) drawMarker(x, baseline float64) {
	m := l.marker
	l.marker = nil
	if m == nil || m.st.hidden {
		return
	}
	f := l.face(m.st)
	w := l.d.fonts.measure(f, m.text) * m.st.fontSize
	l.emit(item{kind: iText, x: x - w - m.st.fontSize*0.5, y: baseline, text: m.text, face: f, size: m.st.fontSize, color: m.st.color})
}
