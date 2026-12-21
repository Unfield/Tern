package layout

import (
	"math"
	"unicode/utf8"
)

// intrinsic returns a box's min-content and max-content widths: the
// narrowest it can be without overflowing, and its width without line
// breaks. Both are margin-box widths; percentages count as zero.
func (l *layouter) intrinsic(b *box) (minW, maxW float64) {
	if b.intrinsicDone {
		return b.minW, b.maxW
	}
	st := b.st
	m := st.marginsOf(0)
	outer := m[Left] + m[Right]
	switch {
	case b.kind == kImage:
		w := float64(b.img.W) * pxToPt
		if st.width.fixed() {
			w = st.width.v
		} else if st.height.fixed() && b.img.H > 0 {
			w = st.height.v * float64(b.img.W) / float64(b.img.H)
		}
		minW = w + st.frameX(0)
		maxW = minW
	case st.width.fixed():
		w, _ := st.specWidth(0)
		minW, maxW = w, w
	case st.aspect > 0 && st.height.fixed():
		w := st.ratioWidth(0)
		minW, maxW = w, w
	default:
		var mn, mx float64
		switch {
		case st.display == dTable:
			g := l.grid(b)
			cs := l.colSizes(g)
			sp := tableSpacing(st) * float64(g.ncols+1)
			mn, mx = sp, sp
			for i := range g.ncols {
				mn += cs.min[i]
				mx += cs.max[i]
			}
		case st.isGrid():
			mn, mx = l.gridIntrinsic(b)
		case st.isFlex() && st.direction == "row":
			gap := st.colGap.of(0) * float64(max(0, len(b.children)-1))
			for _, c := range b.children {
				cmn, cmx := l.intrinsic(c)
				if st.wrap {
					mn = math.Max(mn, cmn)
				} else {
					mn += cmn
				}
				mx += cmx
			}
			mx += gap
			if !st.wrap {
				mn += gap
			}
		case b.blockKids:
			for _, c := range b.children {
				cmn, cmx := l.intrinsic(c)
				mn, mx = math.Max(mn, cmn), math.Max(mx, cmx)
			}
		default:
			mn, mx = l.inlineIntrinsic(b)
		}
		frame := st.frameX(0)
		minW, maxW = st.clampIntrinsic(mn+frame), st.clampIntrinsic(mx+frame)
	}
	minW, maxW = minW+outer, math.Max(maxW, minW)+outer
	b.minW, b.maxW, b.intrinsicDone = minW, maxW, true
	return minW, maxW
}

// inlineIntrinsic returns the widest unbreakable run of inline content
// and the widest line it makes without wrapping.
func (l *layouter) inlineIntrinsic(b *box) (minW, maxW float64) {
	c := &collector{l: l, space: true, sizes: true}
	c.children(b)
	ps := c.out
	var lineW, chunk, trail float64
	start := true
	for j, p := range ps {
		if j > 0 && canBreak(ps, j) {
			minW = math.Max(minW, chunk-trail)
			chunk, trail = 0, 0
		}
		if p.kind == pBreak {
			maxW = math.Max(maxW, lineW-trail)
			lineW, start = 0, true
			continue
		}
		w := p.w
		if p.kind == pAtomic {
			mn, mx := l.intrinsic(p.box)
			w = mx
			chunk += mn
		} else {
			if p.kind == pSpace && start && collapsible(p.st) {
				continue
			}
			if p.kind == pText && (p.st.anywhere || p.st.breakAll) && wraps(p.st) {
				// It may break after every letter: only the widest one
				// (with what comes before it) can't be narrower.
				minW = math.Max(minW, chunk-trail+l.widestLetter(p))
				chunk, trail = 0, 0
				lineW += w
				start = false
				continue
			}
			chunk += w
		}
		if p.kind == pSpace {
			trail += w
		} else if p.kind != pClose {
			trail, start = 0, false
		}
		lineW += w
	}
	minW = math.Max(minW, chunk-trail)
	maxW = math.Max(maxW, lineW-trail)
	return minW, maxW
}

// clampIntrinsic applies min-width and max-width to an intrinsic width:
// percentages of the unknown containing block don't count (CSS Sizing:
// a percentage max-width behaves as none there).
func (st *style) clampIntrinsic(w float64) float64 {
	frame := 0.0
	if !st.borderBox {
		frame = st.frameX(0)
	}
	if mw, ok := st.maxW(); ok && mw.u != uPct {
		w = math.Min(w, mw.of(0)+frame)
	}
	if !st.minWidth.isAuto() && st.minWidth.u != uPct {
		w = math.Max(w, st.minWidth.of(0)+frame)
	}
	return w
}

// widestLetter returns the width of p's widest letter.
func (l *layouter) widestLetter(p piece) float64 {
	f := l.face(p.st)
	var w float64
	for rest := p.text; rest != ""; {
		g := cluster(rest)
		w = math.Max(w, l.d.Fonts.width(f, p.st.fontSize, g)+p.st.letterSpacing*float64(utf8.RuneCountInString(g)))
		rest = rest[len(g):]
	}
	return w
}
