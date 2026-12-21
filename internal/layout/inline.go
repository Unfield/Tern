package layout

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type pieceKind uint8

const (
	pText pieceKind = iota
	pSpace
	pAtomic // an image or inline block
	pBreak  // <br> or a preserved newline
	pOpen   // the start of an inline element
	pClose  // its end
)

// piece is a unit of inline content: a word, a space, an atomic box, or
// the edge of an inline element.
type piece struct {
	kind pieceKind
	text string
	st   *style
	w    float64
	h    float64 // pAtomic: the margin-box height
	box  *box
	href string
	brk  bool // a line may break after it
	shy  bool // breaking after it shows a hyphen
	hide bool // a space trimmed at the end of a line
	// base is a pAtomic's baseline from its margin box's top, if hasBase
	// (live layout: an inline block's last line, an inline flex's first).
	base    float64
	hasBase bool
}

// collector turns inline boxes into pieces.
type collector struct {
	l     *layouter
	cw    float64
	out   []piece
	space bool // the last piece was collapsible white space
	href  string
	col   int // column, for tabs in preformatted text
	// sizes skips measuring atomic boxes, for intrinsic widths.
	sizes bool
}

func (c *collector) children(b *box) {
	for _, ch := range b.children {
		c.node(ch)
	}
}

func (c *collector) node(b *box) {
	switch b.kind {
	case kText:
		c.text(b.text, b.st)
	case kCounter:
		v := ""
		switch {
		case b.text == "page" && c.l.page > 0:
			v = strconv.Itoa(c.l.page)
		case b.text == "pages" && c.l.pages > 0:
			v = strconv.Itoa(c.l.pages)
		}
		c.text(v, b.st)
	case kBreak:
		c.out = append(c.out, piece{kind: pBreak, st: b.st})
		c.space, c.col = true, 0
	case kInline:
		saved := c.href
		if b.href != "" {
			c.href = b.href
		}
		m, bd, pd := b.st.marginsOf(c.cw), b.st.borders(), b.st.paddingsOf(c.cw)
		c.out = append(c.out, piece{kind: pOpen, st: b.st, box: b, href: c.href, w: m[Left] + bd[Left] + pd[Left]})
		c.children(b)
		c.out = append(c.out, piece{kind: pClose, st: b.st, box: b, href: c.href, w: m[Right] + bd[Right] + pd[Right]})
		c.href = saved
	default:
		var w, h, base float64
		hasBase := false
		if !c.sizes {
			w, h, base, hasBase = c.l.atomicSize(b, c.cw)
		}
		href := c.href
		if b.href != "" {
			href = b.href
		}
		c.out = append(c.out, piece{kind: pAtomic, st: b.st, box: b, w: w, h: h, href: href, base: base, hasBase: hasBase})
		c.space = false
	}
}

func collapsible(st *style) bool {
	return st.whiteSpace == "normal" || st.whiteSpace == "nowrap" || st.whiteSpace == "pre-line"
}

func wraps(st *style) bool {
	return st.whiteSpace != "nowrap" && st.whiteSpace != "pre"
}

func (c *collector) text(s string, st *style) {
	f := c.l.face(st)
	fonts := c.l.d.Fonts
	width := func(t string) float64 {
		return fonts.width(f, st.fontSize, t) + st.letterSpacing*float64(utf8.RuneCountInString(t))
	}
	space := func(t string) {
		c.out = append(c.out, piece{kind: pSpace, text: t, st: st, w: width(t), href: c.href})
	}
	keepNewlines := st.whiteSpace == "pre" || st.whiteSpace == "pre-wrap" || st.whiteSpace == "pre-line"
	keepSpaces := !collapsible(st)
	var word strings.Builder
	flushWord := func() {
		if word.Len() == 0 {
			return
		}
		c.word(word.String(), st, width)
		word.Reset()
		c.space = false
	}
	for _, r := range s {
		switch {
		case r == '\n' && keepNewlines:
			flushWord()
			c.out = append(c.out, piece{kind: pBreak, st: st})
			c.space, c.col = true, 0
		case r == '\r' && keepNewlines:
		case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f':
			flushWord()
			if keepSpaces {
				t := " "
				if r == '\t' {
					t = strings.Repeat(" ", 8-c.col%8)
				}
				c.col += len(t)
				space(t)
				continue
			}
			if !c.space {
				space(" ")
				c.space = true
			}
		default:
			word.WriteRune(r)
			c.col++
		}
	}
	flushWord()
}

// word adds a word, split where a line may break inside it: after a
// hyphen between letters, at a soft hyphen or a zero-width space.
func (c *collector) word(w string, st *style, width func(string) float64) {
	start := 0
	var prev rune
	add := func(end int, shy bool, skip int) {
		if t := w[start:end]; t != "" || shy {
			c.out = append(c.out, piece{kind: pText, text: t, st: st, w: width(t), href: c.href, brk: true, shy: shy})
		}
		start = end + skip
	}
	for i, r := range w {
		switch {
		case r == '­':
			add(i, true, utf8.RuneLen(r))
		case r == '​':
			add(i, false, utf8.RuneLen(r))
		case (r == '-' || r == '‐') && unicode.IsLetter(prev):
			if next, _ := utf8.DecodeRuneInString(w[i+utf8.RuneLen(r):]); unicode.IsLetter(next) {
				add(i+utf8.RuneLen(r), false, 0)
			}
		}
		prev = r
	}
	if t := w[start:]; t != "" {
		c.out = append(c.out, piece{kind: pText, text: t, st: st, w: width(t), href: c.href})
	}
}

// atomicSize returns the margin-box size of an image or inline block.
func (l *layouter) atomicSize(b *box, cw float64) (w, h, base float64, hasBase bool) {
	m := b.st.marginsOf(cw)
	bw := l.shrinkWidth(b, cw)
	var rec baselines
	h = l.measure(func() float64 {
		l.bl = &rec
		return l.block(b, 0, 0, cw, blockOpts{width: bw, noCollapse: true})
	})
	// CSS: an inline flex's baseline is its first line's, an inline
	// block's its last line's, unless it clips; else the bottom margin
	// edge. Pages keep the bottom edge, as they always have.
	if l.live != nil && rec.set && b.kind != kImage && !b.st.clips() {
		base, hasBase = rec.last+m[Top], true
		if b.st.isFlex() || b.st.isGrid() {
			base = rec.first + m[Top]
		}
	}
	return bw + m[Left] + m[Right], h + m[Top] + m[Bottom], base, hasBase
}

// baselines records the first and last baseline of lines drawn while it
// is the layouter's (layouter.bl).
type baselines struct {
	first, last float64
	set         bool
}

func (r *baselines) see(y float64) {
	if !r.set {
		r.first, r.set = y, true
	}
	r.last = y
}

// shrinkWidth is the border-box width of a box sized to its content, as
// inline blocks and floats are.
func (l *layouter) shrinkWidth(b *box, cw float64) float64 {
	st := b.st
	if b.kind == kImage {
		w, _ := l.usedWidth(b, cw)
		return w
	}
	m := st.marginsOf(cw)
	if w, ok := st.specWidth(cw); ok {
		return math.Max(st.clampWidth(w, cw), st.frameX(cw))
	}
	minW, maxW := l.intrinsic(b)
	avail := cw - m[Left] - m[Right]
	w := math.Min(math.Max(minW, avail), maxW) - m[Left] - m[Right]
	return math.Max(st.clampWidth(w, cw), st.frameX(cw))
}

type line struct {
	pieces       []piece
	forced       bool // ended by a line break or the end of the text
	above, below float64
	width        float64
}

// lines breaks pieces into lines avail wide, the first indent narrower.
func (l *layouter) lines(ps []piece, avail, indent float64) []line {
	var out []line
	var cur line
	content := false
	total := 0.0
	finish := func(forced bool) {
		// Trailing spaces hang: they aren't drawn or counted.
		for i := len(cur.pieces) - 1; i >= 0; i-- {
			p := &cur.pieces[i]
			if p.kind == pClose {
				continue
			}
			if p.kind != pSpace {
				break
			}
			p.hide = true
		}
		if n := len(cur.pieces); n > 0 && !forced {
			if p := &cur.pieces[n-1]; p.shy {
				p.text += "-"
				p.w += l.d.Fonts.width(l.face(p.st), p.st.fontSize, "-")
			}
		}
		cur.forced = forced
		for _, p := range cur.pieces {
			if !p.hide {
				cur.width += p.w
			}
		}
		out = append(out, cur)
		cur, content, total = line{}, false, 0
	}
	room := func() float64 {
		if len(out) == 0 {
			return avail - indent
		}
		return avail
	}
	for i := 0; i < len(ps); {
		p := ps[i]
		if p.kind == pBreak {
			cur.pieces = append(cur.pieces, p)
			finish(true)
			i++
			continue
		}
		if !content && p.kind == pSpace && collapsible(p.st) {
			i++
			continue
		}
		j := i + 1
		for j < len(ps) && !canBreak(ps, j) {
			j++
		}
		w, trail := 0.0, 0.0
		for _, q := range ps[i:j] {
			w += q.w
			if q.kind == pSpace {
				trail += q.w
			} else if q.kind != pClose {
				trail = 0
			}
		}
		if !content || total+w-trail <= room()+eps {
			if content || w-trail <= room()+eps || !wraps(p.st) {
				cur.pieces = append(cur.pieces, ps[i:j]...)
				for _, q := range ps[i:j] {
					total += q.w
					if q.kind != pSpace {
						content = true
					}
				}
				i = j
				continue
			}
			// A word wider than the line: break it between letters.
			i = l.splitOverflow(ps, i, j, room(), &cur, &total)
			content = true
		}
		finish(false)
	}
	if content {
		finish(true)
	} else if len(out) > 0 {
		out[len(out)-1].forced = true
	}
	return out
}

// canBreak reports whether a line may break before ps[j].
func canBreak(ps []piece, j int) bool {
	p, q := ps[j-1], ps[j]
	switch {
	case q.kind == pBreak:
		return true
	case p.kind == pSpace || p.brk:
		return wraps(p.st)
	case p.kind == pAtomic || q.kind == pAtomic:
		return wraps(q.st) && wraps(p.st)
	}
	return false
}

// splitOverflow puts as much of ps[i:j] on the empty line cur as fits,
// splitting a text piece between letters, and returns the index to
// continue from; ps[k] is replaced with what is left of a split piece.
func (l *layouter) splitOverflow(ps []piece, i, j int, room float64, cur *line, total *float64) int {
	for k := i; k < j; k++ {
		q := ps[k]
		if *total+q.w <= room+eps || q.kind != pText {
			if *total+q.w > room+eps && *total > 0 && q.kind == pAtomic {
				return k
			}
			cur.pieces = append(cur.pieces, q)
			*total += q.w
			continue
		}
		f := l.face(q.st)
		fit, w := 0, 0.0
		for rest := q.text; rest != ""; {
			g := cluster(rest)
			rw := l.d.Fonts.width(f, q.st.fontSize, g) + q.st.letterSpacing*float64(utf8.RuneCountInString(g))
			if *total+w+rw > room+eps && (fit > 0 || *total > 0) {
				break
			}
			w += rw
			fit += len(g)
			rest = rest[len(g):]
		}
		if fit == 0 {
			return k
		}
		head, tail := q, q
		head.text, head.w, head.brk, head.shy = q.text[:fit], w, true, false
		tail.text, tail.w = q.text[fit:], q.w-w
		cur.pieces = append(cur.pieces, head)
		*total += w
		if tail.text == "" {
			return k + 1
		}
		tail.w = l.d.Fonts.width(f, q.st.fontSize, tail.text) + q.st.letterSpacing*float64(utf8.RuneCountInString(tail.text))
		ps[k] = tail
		return k
	}
	return j
}

// metrics returns how far a piece reaches above and below the baseline.
func (l *layouter) metrics(p piece) (above, below float64) {
	if p.kind == pAtomic {
		if p.hasBase && p.box.st.valign != "middle" {
			return p.base, p.h - p.base
		}
		if p.box.st.valign == "middle" {
			x := l.face(p.st).Ascent * p.st.fontSize * 0.25
			return p.h/2 + x, p.h/2 - x
		}
		return p.h, 0
	}
	return l.strut(p.st)
}

// strut returns the space a style's line takes above and below the
// baseline: the font's ascent and descent plus half the leading each.
func (l *layouter) strut(st *style) (above, below float64) {
	f := l.face(st)
	a, d := f.Ascent*st.fontSize, f.Descent*st.fontSize
	half := (st.lineHeightPt(f) - a - d) / 2
	return a + half, d + half
}

// inline lays out the inline content of a block container and returns
// its height.
func (l *layouter) inline(b *box, x, y, w float64) float64 {
	c := &collector{l: l, cw: w, space: true}
	marker := l.marker
	if marker != nil && marker.st.listInside {
		l.marker = nil
		c.text(marker.text+" ", marker.st)
		marker = nil
	}
	c.children(b)
	if len(c.out) == 0 {
		return 0
	}
	st := b.st
	indent := st.textIndent.of(w)
	lines := l.lines(c.out, w, indent)
	// line-clamp: the lines after the last shown are gone, and the last
	// ends with an ellipsis. text-overflow: ellipsis shortens each line
	// that overflows a box that clips.
	if n := st.lineClamp; n > 0 && len(lines) > n {
		lines = lines[:n]
		l.ellipsize(&lines[n-1], w-lineIndent(n-1, indent), true)
	}
	if st.ellipsis && st.overflowX != "visible" {
		for i := range lines {
			l.ellipsize(&lines[i], w-lineIndent(i, indent), false)
		}
	}
	sa, sb := l.strut(st)
	for i := range lines {
		ln := &lines[i]
		ln.above, ln.below = sa, sb
		for _, p := range ln.pieces {
			a, d := l.metrics(p)
			ln.above, ln.below = math.Max(ln.above, a), math.Max(ln.below, d)
		}
	}
	cy := y
	var open []*box // inline elements open across lines
	for i, ln := range lines {
		h := ln.above + ln.below
		if l.c.band > 0 {
			need := h
			switch {
			case i == 0 && len(lines) >= 2:
				need += lines[1].above + lines[1].below // no orphan
			case i == len(lines)-2 && len(lines) >= 4:
				need += lines[i+1].above + lines[i+1].below // no widow
			}
			if need > l.c.band {
				need = h
			}
			cy = l.fit(cy, need)
		}
		lx := x
		if i == 0 {
			lx += indent
		}
		open = l.drawLine(ln, lx, cy, w-(lx-x), st, open, marker != nil && i == 0, x)
		cy += h
	}
	return cy - y
}

func lineIndent(i int, indent float64) float64 {
	if i == 0 {
		return indent
	}
	return 0
}

// ellipsis is what ends a shortened line.
const ellipsis = "…"

// textWidth is the width of t in st's font.
func (l *layouter) textWidth(st *style, t string) float64 {
	return l.d.Fonts.width(l.face(st), st.fontSize, t) + st.letterSpacing*float64(utf8.RuneCountInString(t))
}

// ellipsize ends ln with an ellipsis where it fits in avail: when the
// line is wider, or, with more, always (the text goes on after it).
func (l *layouter) ellipsize(ln *line, avail float64, more bool) {
	if !more && ln.width <= avail+eps {
		return
	}
	var est *style
	for _, p := range ln.pieces {
		if p.kind == pText && !p.hide {
			est = p.st
		}
	}
	if est == nil {
		return // no text: an image or an inline block overflows
	}
	room := avail - l.textWidth(est, ellipsis)
	var out []piece
	used := 0.0
	cut := false
	for _, p := range ln.pieces {
		if cut {
			// Inline elements still close, for their backgrounds.
			if p.kind == pClose {
				out = append(out, p)
			}
			continue
		}
		if p.hide || p.kind == pBreak {
			continue
		}
		if used+p.w <= room+eps {
			out = append(out, p)
			used += p.w
			continue
		}
		cut = true
		if p.kind != pText {
			continue
		}
		// The longest start of the word that fits.
		keep, kw := "", 0.0
		for i := range p.text {
			if i == 0 {
				continue
			}
			t := p.text[:i]
			w := l.textWidth(p.st, t)
			if used+w > room+eps {
				break
			}
			keep, kw = t, w
		}
		if keep != "" {
			q := p
			q.text, q.w, q.shy, q.brk = keep, kw, false, false
			out = append(out, q)
			used += kw
		}
	}
	// No space before the ellipsis.
	for i := len(out) - 1; i >= 0; i-- {
		if out[i].kind == pClose {
			continue
		}
		if out[i].kind == pSpace {
			out = append(out[:i], out[i+1:]...)
			continue
		}
		break
	}
	// The ellipsis takes the style of the text before it, which it joins.
	at := len(out)
	for at > 0 && out[at-1].kind == pClose {
		at--
	}
	if at > 0 && out[at-1].kind == pText {
		est = out[at-1].st
	}
	e := piece{kind: pText, text: ellipsis, st: est, w: l.textWidth(est, ellipsis)}
	if at > 0 {
		e.href = out[at-1].href
	}
	out = append(out[:at], append([]piece{e}, out[at:]...)...)
	ln.pieces = out
	ln.width = 0
	for _, p := range out {
		ln.width += p.w
	}
}

// drawLine draws a line whose top is at y.
func (l *layouter) drawLine(ln line, x, y, avail float64, st *style, open []*box, marker bool, markerX float64) []*box {
	baseline := y + ln.above
	if l.bl != nil {
		l.bl.see(baseline)
		// Inline blocks on the line have their own baselines.
		saved := l.bl
		l.bl = nil
		defer func() { l.bl = saved }()
	}
	// A right-to-left line is laid out left to right and mirrored in
	// [x, x+avail]: runs keep their text in logical order, which the
	// host's text engine orders (rtl.go).
	rtl := st.rtl
	x0 := x
	mir := func(X, W float64) float64 {
		if !rtl {
			return X
		}
		return 2*x0 + avail - X - W
	}
	if marker {
		if rtl {
			l.drawMarkerEnd(x0+avail, baseline)
		} else {
			l.drawMarker(markerX, baseline)
		}
	}
	free := avail - ln.width
	gaps := 0
	justify := st.textAlign == "justify" && !ln.forced && free > 0
	if justify {
		for _, p := range ln.pieces {
			if p.kind == pSpace && !p.hide {
				gaps++
			}
		}
		if gaps == 0 {
			justify = false
		}
	}
	align := st.textAlign
	if rtl {
		// Laid out mirrored: left and right swap, start and end don't.
		switch align {
		case "left":
			align = "end"
		case "right":
			align = "start"
		}
	}
	switch {
	case justify:
	case align == "right" || align == "end":
		x += math.Max(0, free)
	case align == "center":
		x += math.Max(0, free/2)
	}
	extra := 0.0
	if justify {
		extra = free / float64(gaps)
	}
	// Left-to-right words in a right-to-left line (a name, code) keep
	// their order: each stretch of them moves as one block (rtl.go).
	var segs []ltrSeg
	var segOf []int
	if rtl {
		segs, segOf = ltrSegments(ln.pieces, x, justify, extra)
	}
	place := func(X, W float64) float64 {
		if !rtl {
			return X
		}
		for _, sg := range segs {
			if X >= sg.x0-0.01 && X+W <= sg.x1+0.01 {
				return 2*x0 + avail - sg.x1 + (X - sg.x0)
			}
		}
		return mir(X, W)
	}
	pieceSeg := func(i int) int {
		if segOf == nil {
			return -1
		}
		return segOf[i]
	}

	var deco []Item
	// fg reuses the layouter's slice: a layout draws many lines. A line
	// with an inline block lays it out, which may draw lines of its own:
	// those find no slice to reuse and make one.
	fg := l.fgBuf[:0]
	l.fgBuf = nil
	starts := map[*box]float64{}
	for _, b := range open {
		starts[b] = x
	}
	// spanDeco draws the background and border of an inline element
	// from x0 to x1.
	spanDeco := func(b *box, x0, x1 float64) {
		bst := b.st
		f := l.face(bst)
		bd, pd := bst.borders(), bst.paddingsOf(avail)
		t := baseline - f.Ascent*bst.fontSize - pd[Top] - bd[Top]
		bot := baseline + f.Descent*bst.fontSize + pd[Bottom] + bd[Bottom]
		if rtl {
			w := x1 - x0
			x0 = place(x0, w)
			x1 = x0 + w
		}
		if it := boxItem(bst, x0, t, x1-x0, bot-t); it.Kind != INone {
			deco = append(deco, it)
		}
	}
	px := x
	var run Item // the text run being drawn, if hasRun
	hasRun := false
	runHref := ""
	runSeg := -1
	flush := func() {
		if !hasRun {
			return
		}
		run.X = place(run.X, run.W)
		fg = append(fg, run)
		if runHref != "" {
			fg = append(fg, Item{Kind: ILink, X: run.X, Y: y, W: run.W, H: ln.above + ln.below, Href: runHref})
		}
		hasRun = false
	}
	for i, p := range ln.pieces {
		switch p.kind {
		case pOpen:
			flush()
			m := p.st.marginsOf(avail)
			starts[p.box] = px + m[Left]
			open = append(open, p.box)
			px += p.w
		case pClose:
			flush()
			m := p.st.marginsOf(avail)
			if s, ok := starts[p.box]; ok {
				spanDeco(p.box, s, px+p.w-m[Right])
				delete(starts, p.box)
			}
			for k := len(open) - 1; k >= 0; k-- {
				if open[k] == p.box {
					open = append(open[:k], open[k+1:]...)
					break
				}
			}
			px += p.w
		case pText, pSpace:
			if p.hide {
				continue
			}
			if p.st.hidden {
				flush()
				px += p.w
				continue
			}
			f := l.face(p.st)
			if hasRun && (pieceSeg(i) != runSeg || run.Face != f || run.Size != p.st.fontSize || run.Color != p.st.color || run.Spacing != p.st.letterSpacing || runHref != p.href || run.Deco != p.st.decoration) {
				flush()
			}
			if !hasRun {
				run = Item{Kind: IText, X: px, Y: baseline, Face: f, Size: p.st.fontSize, Color: p.st.color, Spacing: p.st.letterSpacing, Deco: p.st.decoration}
				hasRun = true
				runHref = p.href
				runSeg = pieceSeg(i)
			}
			run.Text += p.text
			run.W += p.w
			px += p.w
			if p.kind == pSpace && justify {
				flush()
				px += extra
			}
		case pAtomic:
			flush()
			ab := p.box
			m := ab.st.marginsOf(avail)
			bw := p.w - m[Left] - m[Right]
			above, _ := l.metrics(p)
			ty := baseline - above + m[Top]
			saved := l.c.band
			l.c.band = 0
			ax := px + m[Left]
			if rtl {
				ax = place(px+m[Right], bw)
			}
			l.block(ab, ax, ty, avail, blockOpts{width: bw, noCollapse: true})
			l.c.band = saved
			if p.href != "" {
				fg = append(fg, Item{Kind: ILink, X: ax, Y: ty, W: bw, H: p.h - m[Top] - m[Bottom], Href: p.href})
			}
			px += p.w
		}
	}
	flush()
	for _, b := range open {
		spanDeco(b, starts[b], px)
	}
	for _, it := range deco {
		l.emit(it)
	}
	for _, it := range fg {
		l.emit(it)
		if it.Kind == IText && it.Deco != "" {
			l.emit(decorationLine(it))
		}
	}
	clear(fg)
	l.fgBuf = fg[:0]
	return open
}

// decorationLine is the underline or line-through of a text run.
func decorationLine(t Item) Item {
	f := t.Face
	thick := math.Max(0.5, t.Size*f.underlineThickness)
	y := t.Y + t.Size*f.underlinePosition
	if t.Deco == "line-through" {
		y = t.Y - t.Size*f.CapHeight*0.45 - thick/2
	}
	return Item{Kind: IRect, X: t.X, Y: y, W: t.W, H: thick, Color: t.Color}
}

// cluster returns the first grapheme cluster of s, near enough for
// breaking a word between letters: a character with the combining marks,
// variation selectors, skin tones and zero-width-joined characters that
// follow it (an accent, a flag, a family emoji stay whole).
func cluster(s string) string {
	_, n := utf8.DecodeRuneInString(s)
	for n < len(s) {
		r, size := utf8.DecodeRuneInString(s[n:])
		prev, _ := utf8.DecodeLastRuneInString(s[:n])
		switch {
		case prev == 0x200D, // after a zero-width joiner
			r == 0x200D, unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r), unicode.Is(unicode.Mc, r),
			r >= 0xFE00 && r <= 0xFE0F, r >= 0x1F3FB && r <= 0x1F3FF, r >= 0xE0020 && r <= 0xE007F,
			r >= 0x1F1E6 && r <= 0x1F1FF && prev >= 0x1F1E6 && prev <= 0x1F1FF && utf8.RuneCountInString(s[:n])%2 == 1:
			n += size
		default:
			return s[:n]
		}
	}
	return s
}
