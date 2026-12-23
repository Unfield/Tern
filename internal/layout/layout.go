package layout

import (
	"math"
)

// Layout places boxes in one tall column, the body's pages stacked: page
// i is the band [i*band, (i+1)*band). Content that must not be split, such
// as a line of text, an image or a table row, moves to the next band when
// it would cross a boundary. Boxes that span pages are drawn on each,
// clipped to the band.

// ItemKind is what an Item draws.
type ItemKind uint8

// The kinds of items.
const (
	INone   ItemKind = iota // a reserved slot that stayed empty
	IBox                    // background and borders
	IText                   // a run of text on a baseline
	IRect                   // a filled rectangle: underlines, rules
	IImage                  //
	ILink                   // a link annotation
	IAnchor                 // a link target, from an id
	IShape                  // an SVG shape (live layout only)
)

// Item is one thing to draw on a page, in points.
type Item struct {
	Kind       ItemKind
	X, Y, W, H float64 // y is the top; for text, the baseline
	Color      Rgba
	Radius     [4]float64
	Border     [4]BorderSide
	Text       string
	Face       *Face
	Size       float64
	Spacing    float64 // letter spacing
	Deco       string  // text: underline or line-through
	Img        *Bitmap
	Href       string // iLink; iAnchor: the id
	Shape      *Shape // IShape
}

// canvas collects what layout draws.
type canvas struct {
	items []Item
	// band is the height of a page's body; 0 turns pagination off.
	band    float64
	discard bool
}

type layouter struct {
	// ratioH are the heights aspect-ratio gives the flex and grid boxes
	// being laid out, which their content aligns in.
	ratioH map[*box]float64
	// autoH are styles with height: auto, for flex items' automatic
	// minimum sizes (contentHeight).
	autoH  map[*style]*style
	d      *Document
	c      *canvas
	faces  map[*style]*Face
	marker *pendingMarker
	// page and pages are what counters show in headers and footers.
	page, pages int
	// live, if not nil, collects frames for a live tree (live.go)
	// instead of items on the canvas.
	live *liveCtx
	// fgBuf is drawLine's slice, reused from line to line.
	fgBuf []Item
	// bl, if not nil, records the baselines of the lines drawn.
	bl *baselines
}

type pendingMarker struct {
	text string
	st   *style
}

const eps = 0.01

func (l *layouter) emit(it Item) {
	if !l.c.discard && it.Kind != INone {
		if l.live != nil {
			l.live.draw(it)
			return
		}
		l.c.items = append(l.c.items, it)
	}
}

// reserve keeps a slot for an item drawn below what comes next.
func (l *layouter) reserve() int {
	if l.c.discard || l.live != nil {
		return -1
	}
	l.c.items = append(l.c.items, Item{})
	return len(l.c.items) - 1
}

func (l *layouter) fill(i int, it Item) {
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
	saved, marker, bl := l.c, l.marker, l.bl
	l.c = &canvas{discard: true}
	l.bl = nil // what is measured isn't where it will be
	h := f()
	l.c, l.marker, l.bl = saved, marker, bl
	return h
}

func (l *layouter) face(st *style) *Face {
	if f, ok := l.faces[st]; ok {
		return f
	}
	f := l.d.Fonts.Pick(st.families, st.weight, st.italic)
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
		if b.Visible() {
			e[i] = b.Width
		}
	}
	return e
}

// frame is the horizontal border and padding of a box.
func (st *style) frameX(cw float64) float64 {
	b, p := st.borders(), st.paddingsOf(cw)
	return b[Left] + b[Right] + p[Left] + p[Right]
}

func (st *style) frameY(cw float64) float64 {
	b, p := st.borders(), st.paddingsOf(cw)
	return b[Top] + b[Bottom] + p[Top] + p[Bottom]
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

// ratioWidth is the border-box width aspect-ratio gives a box whose
// height is set.
func (st *style) ratioWidth(cw float64) float64 {
	sh, _ := st.specHeight(cw)
	if st.borderBox {
		return sh * st.aspect
	}
	return (sh-st.frameY(cw))*st.aspect + st.frameX(cw)
}

// ratioHeight is the border-box height aspect-ratio gives a box w wide
// (0: none).
func (st *style) ratioHeight(w, cw float64) float64 {
	if st.aspect <= 0 {
		return 0
	}
	if st.borderBox {
		return w / st.aspect
	}
	return (w-st.frameX(cw))/st.aspect + st.frameY(cw)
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
	// height is the border-box height the parent chose (a flex item's
	// flexed size in a column); 0 computes it.
	height float64
	// definite: minH is the box's height, definite for percentages and
	// its own flex items (a stretched flex item, CSS Flexbox 9.8).
	definite bool
}

// usedWidth returns a block's border-box width and its left margin.
func (l *layouter) usedWidth(b *box, cw float64) (w, ml float64) {
	st := b.st
	m := st.marginsOf(cw)
	autoL, autoR := st.margin[Left].isAuto(), st.margin[Right].isAuto()
	sized := true
	switch {
	case b.kind == kImage:
		iw, _ := l.imageSize(b, cw)
		w = iw + st.frameX(cw)
	case st.display == dTable && st.width.isAuto():
		w = l.tableWidth(b, cw-m[Left]-m[Right])
	default:
		if sw, ok := st.specWidth(cw); ok {
			w = sw
		} else if st.aspect > 0 && st.height.fixed() {
			w = st.ratioWidth(cw)
		} else {
			w = cw - m[Left] - m[Right]
			sized = false
		}
	}
	w = math.Max(st.clampWidth(w, cw), st.frameX(cw))
	if sized || w < cw-m[Left]-m[Right]-eps {
		free := cw - w - m[Left] - m[Right]
		switch {
		case autoL && autoR:
			m[Left] += free / 2
		case autoL:
			m[Left] += free
		case !autoR && st.rtl:
			// Over-constrained in a right-to-left block: the left margin
			// gives way.
			m[Left] += free
		}
	}
	return w, m[Left]
}

// block lays out a block-level box whose border box starts at y, in a
// containing block at x that is cw wide. It returns the border-box height
// plus the space skipped when the box moved to the next page.
func (l *layouter) block(b *box, x, y, cw float64, o blockOpts) float64 {
	if !l.c.discard {
		if l.live != nil && b.src != nil {
			if h, ok := l.live.reuse(b, x, y, cw, o, l.marker != nil); ok {
				return h
			}
		}
		return l.blockAt(b, x, y, cw, o)
	}
	// Measuring doesn't depend on where the box is.
	key := heightKey{cw, o, b.st}
	for _, m := range b.heights {
		if m.key == key {
			if l.bl != nil && m.bl.set {
				l.bl.see(y + m.bl.first)
				l.bl.see(y + m.bl.last)
			}
			return m.h
		}
	}
	// The box's baselines, relative to y, are kept with its height.
	saved := l.bl
	var rec baselines
	l.bl = &rec
	h := l.blockAt(b, x, y, cw, o)
	l.bl = saved
	if rec.set {
		rec.first, rec.last = rec.first-y, rec.last-y
		if saved != nil {
			saved.see(y + rec.first)
			saved.see(y + rec.last)
		}
	}
	if len(b.heights) == 16 {
		b.heights = b.heights[:copy(b.heights, b.heights[1:])]
	}
	b.heights = append(b.heights, heightMemo{key, h, rec})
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
		} else if bd[Top]+pd[Top] > 0 || st.bg.Visible() {
			// Don't leave the top of a box alone at the bottom of a page.
			by = l.fit(by, bd[Top]+pd[Top]+st.fontSize*1.2)
		}
	}
	deco := l.reserve()
	var fr *Frame
	pushed := false
	if l.live != nil && b.src != nil && !l.c.discard {
		fr = l.live.open(b, bx, by)
		if st.positioned() {
			c := l.live
			cb := contBlock{b: b, x: bx + bd[Left], y: by + bd[Top], w: w - bd[Left] - bd[Right], depth: len(c.stack)}
			if sh, ok := st.specHeight(cw); ok {
				cb.h, cb.sized = sh-bd[Top]-bd[Bottom], true
			}
			c.cbs = append(c.cbs, cb)
			pushed = true
		}
	}
	if b.id != "" {
		l.emit(Item{Kind: IAnchor, Y: by, Href: b.id})
	}
	cx := bx + bd[Left] + pd[Left]
	cw2 := math.Max(0, w-bd[Left]-bd[Right]-pd[Left]-pd[Right])
	cy := by + bd[Top] + pd[Top] + o.shift
	if b.marker != "" && st.display == dListItem {
		l.marker = &pendingMarker{text: b.marker, st: st}
	}
	mine := l.marker
	var ch float64
	// The height the parent gave the box (flexed or stretched) is
	// definite: percentages of its children's heights resolve against
	// it, and its own flex items flex in it rather than in its height.
	given := o.height
	if given == 0 && o.definite {
		given = o.minH
	}
	if l.live != nil {
		if given > 0 {
			l.resolvePct(b, math.Max(0, given-st.frameY(cw)), true)
		} else if sh, ok := st.specHeight(cw); ok {
			l.resolvePct(b, math.Max(0, st.clampHeight(sh, cw)-st.frameY(cw)), true)
		} else {
			l.resolvePct(b, 0, false)
		}
	}
	if given > 0 && st.isFlex() {
		if l.ratioH == nil {
			l.ratioH = map[*box]float64{}
		}
		l.ratioH[b] = given
		defer delete(l.ratioH, b)
	} else if ah := st.ratioHeight(w, cw); ah > 0 && b.kind != kImage && o.height == 0 && (st.isFlex() || st.isGrid()) {
		// Within min-height and max-height: a tall ratio that max-height
		// caps gives its content the capped height.
		ah = st.clampHeight(ah, cw)
		if _, ok := st.specHeight(cw); !ok {
			if st.isGrid() {
				o.height = ah
			} else {
				if l.ratioH == nil {
					l.ratioH = map[*box]float64{}
				}
				l.ratioH[b] = ah
				defer delete(l.ratioH, b)
			}
		}
	}
	if shift := l.buttonShift(b, cx, cw2, cw, bd, pd, o); shift > 0 {
		cy += shift
		o.shift += shift
	}
	switch {
	case b.kind == kImage:
		iw, ih := l.imageSize(b, cw)
		switch {
		case st.hidden:
		case b.svg != nil:
			if !l.c.discard {
				for _, s := range b.svg.draw(iw, ih, l.d.Fonts) {
					l.emit(Item{Kind: IShape, X: cx, Y: cy, W: iw, H: ih, Shape: s})
				}
			}
		default:
			l.emit(Item{Kind: IImage, X: cx, Y: cy, W: iw, H: ih, Img: b.img})
		}
		ch = ih
	case st.isFlex():
		ch = l.flex(b, cx, cy, cw2, cw, math.Max(0, o.minH-bd[Top]-bd[Bottom]-pd[Top]-pd[Bottom]-o.shift))
	case st.isGrid():
		ch = l.gridLayout(b, cx, cy, cw2, cw, o)
	case st.display == dTable:
		ch = l.table(b, cx, cy, cw2)
	case b.blockKids:
		ch = l.flow(b, cx, cy, cw2, o.noCollapse || st.display == dTableCell || st.isInlineLevel())
	default:
		ch = l.inline(b, cx, cy, cw2)
	}
	if mine != nil && l.marker == mine {
		// A list item without text: its marker goes on its first line.
		l.drawMarker(cx, cy+l.face(st).Ascent*st.fontSize)
	}
	ch += o.shift
	h := bd[Top] + pd[Top] + ch + pd[Bottom] + bd[Bottom]
	if sh, ok := st.specHeight(cw); ok && b.kind != kImage {
		h = sh
	} else if st.aspect > 0 && b.kind != kImage && o.height == 0 {
		// aspect-ratio: the height from the width, or taller if the
		// content needs it and isn't clipped.
		if ah := st.ratioHeight(w, cw); st.clips() || ah > h {
			h = ah
		}
	}
	h = math.Max(st.clampHeight(h, cw), o.minH)
	if o.height > 0 {
		h = o.height
	}
	if b.href != "" && !l.c.discard {
		l.emit(Item{Kind: ILink, X: bx, Y: by, W: w, H: h, Href: b.href})
	}
	if pushed {
		c := l.live
		cb := &c.cbs[len(c.cbs)-1]
		cb.h, cb.sized = h-bd[Top]-bd[Bottom], true
	}
	if fr != nil {
		for _, a := range b.abs {
			l.absolute(a, b, cx, cy, cw2, h-bd[Top]-bd[Bottom]-pd[Top]-pd[Bottom])
		}
	}
	if pushed {
		l.live.cbs = l.live.cbs[:len(l.live.cbs)-1]
	}
	switch {
	case fr != nil:
		l.live.close(fr, b, frameBox{x: x, y: y, bx: bx, by: by, w: w, h: h, ch: ch, cw: cw, o: o, bd: bd, pd: pd}, l.face(st))
	case l.live != nil && !l.c.discard:
		l.emit(boxItem(st, bx, by, w, h))
	default:
		l.fill(deco, boxItem(st, bx, by, w, h))
	}
	return by - y + h
}

// resolvePct gives b's children with a percentage height their style
// for b's definite content height h, or (ok false) their style as built,
// whose percentage height counts as auto.
func (l *layouter) resolvePct(b *box, h float64, ok bool) {
	for _, c := range b.children {
		if c.pctSt == nil {
			if c.st.height.u != uPct || c.st.outOfFlow() {
				continue
			}
			c.pctSt = c.st
		}
		if ok {
			c.st = l.live.lv.pctHeight(c.pctSt, h)
		} else {
			c.st = c.pctSt
		}
	}
}

// buttonShift is how far a <button> taller than its content (a height,
// a min-height, or stretched) moves its content down: browsers center a
// button's content vertically, unless it is a flex or grid container,
// whose own alignment places it.
func (l *layouter) buttonShift(b *box, cx, cw2, cw float64, bd, pd [4]float64, o blockOpts) float64 {
	st := b.st
	if b.tag != "button" || b.kind == kImage || st.isFlex() || st.isGrid() || st.display == dTable {
		return 0
	}
	if st.height.isAuto() && st.minHeight.isAuto() && o.height == 0 && o.minH == 0 {
		return 0
	}
	ch := l.measure(func() float64 {
		if b.blockKids {
			return l.flow(b, cx, 0, cw2, o.noCollapse || st.isInlineLevel())
		}
		return l.inline(b, cx, 0, cw2)
	}) + o.shift
	natural := bd[Top] + pd[Top] + ch + pd[Bottom] + bd[Bottom]
	h := natural
	if sh, ok := st.specHeight(cw); ok {
		h = sh
	}
	h = math.Max(st.clampHeight(h, cw), o.minH)
	if o.height > 0 {
		h = o.height
	}
	return math.Max(0, (h-natural)/2)
}

// boxItem is the background and border of a box, or an empty slot.
func boxItem(st *style, x, y, w, h float64) Item {
	it := Item{Kind: IBox, X: x, Y: y, W: w, H: h, Color: st.bg, Radius: st.radius}
	any := st.bg.Visible()
	for i, b := range st.border {
		if b.Visible() {
			it.Border[i] = BorderSide{Width: b.Width, Style: b.Style, Color: b.used(st.color), colorSet: true}
			any = true
		}
	}
	if !any || st.hidden {
		return Item{}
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
		st.borders()[Top] == 0 && st.padding[Top].v == 0
}

func collapsesBottom(b *box) bool {
	st := b.st
	return b.kind == kBlock && b.blockKids && len(b.children) > 0 && (st.display == dBlock || st.display == dListItem) &&
		st.borders()[Bottom] == 0 && st.padding[Bottom].v == 0 && st.height.isAuto() && st.minHeight.isAuto()
}

// marginTop is a box's top margin with the margins it collapses with.
func marginTop(b *box, cw float64) float64 {
	m := b.st.margin[Top].of(cw)
	if collapsesTop(b) {
		m = collapse(m, marginTop(b.children[0], cw))
	}
	return m
}

func marginBottom(b *box, cw float64) float64 {
	m := b.st.margin[Bottom].of(cw)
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
	if b.kind != kBlock || !b.blockKids || len(b.children) == 0 || b.st.isFlex() || b.st.isGrid() {
		return nil
	}
	return b.children[0]
}

func lastChild(b *box) *box {
	if b.kind != kBlock || !b.blockKids || len(b.children) == 0 || b.st.isFlex() || b.st.isGrid() {
		return nil
	}
	return b.children[len(b.children)-1]
}

// imageSize returns the content size of an image box.
func (l *layouter) imageSize(b *box, cw float64) (w, h float64) {
	st := b.st
	nw, nh := float64(b.img.W)*pxToPt, float64(b.img.H)*pxToPt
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
	// A native <img>'s width and height attributes, where CSS gives no
	// size: both are its size; one alone sizes that side, the picture's
	// ratio the other. (Before the picture loads they are its size.)
	switch hw, hh := float64(b.hintW)*pxToPt, float64(b.hintH)*pxToPt; {
	case hw > 0 && hh > 0 && st.width.isAuto() && st.height.isAuto():
		nw, nh = hw, hh
	case hw > 0 && hh == 0 && st.width.isAuto():
		sw, hasW = hw, true
	case hh > 0 && hw == 0 && st.height.isAuto():
		sh, hasH = hh, true
	}
	// free: no ratio ties the sizes (an iframe without aspect-ratio).
	free := b.noRatio && st.aspect == 0
	if st.aspect > 0 {
		// aspect-ratio wins over the image's own ratio.
		switch {
		case nw > 0:
			nh = nw / st.aspect
		case hasW || hasH:
			nw, nh = st.aspect, 1 // only the ratio counts
		}
	}
	switch {
	case hasW && hasH:
		w, h = sw, sh
	case nw == 0 || nh == 0:
		// No intrinsic size (a native image without width and height
		// attributes): what CSS gives, else nothing.
		w, h = sw, sh
	case hasW && free:
		w, h = sw, nh
	case hasH && free:
		w, h = nw, sh
	case hasW:
		w, h = sw, sw*nh/nw
	case hasH:
		w, h = sh*nw/nh, sh
	default:
		w, h = nw, nh
	}
	if mw, ok := st.maxW(); ok {
		if m := mw.of(cw) - frame; w > m {
			if !hasH && !free {
				h *= m / w
			}
			w = m
		}
	}
	if mh, ok := st.maxH(); ok && mh.fixed() {
		if m := mh.v - frame; h > m {
			if !hasW && !free {
				w *= m / h
			}
			h = m
		}
	}
	return math.Max(0, w), math.Max(0, h)
}

// drawMarker draws the pending list marker left of x, on baseline y.
// drawMarkerEnd draws a right-to-left list item's marker, right of x.
func (l *layouter) drawMarkerEnd(x, baseline float64) {
	m := l.marker
	l.marker = nil
	if m == nil || m.st.hidden {
		return
	}
	f := l.face(m.st)
	l.emit(Item{Kind: IText, X: x + m.st.fontSize*0.5, Y: baseline, Text: m.text, Face: f, Size: m.st.fontSize, Color: m.st.color})
}

func (l *layouter) drawMarker(x, baseline float64) {
	m := l.marker
	l.marker = nil
	if m == nil || m.st.hidden {
		return
	}
	f := l.face(m.st)
	w := l.d.Fonts.width(f, m.st.fontSize, m.text)
	l.emit(Item{Kind: IText, X: x - w - m.st.fontSize*0.5, Y: baseline, Text: m.text, Face: f, Size: m.st.fontSize, Color: m.st.color})
}
