package layout

import "math"

type flexItem struct {
	b            *box
	m            edges
	autoL, autoR bool    // auto margins on the main axis
	base, hyp    float64 // the flex base size, and it clamped
	minMain      float64
	maxMain      float64
	main         float64 // the border-box main size
	cross        float64 // the measured border-box cross size
	frozen       bool
	grow, shrink float64
}

// flex lays out a flex container's items in a content box w wide and
// returns the content height. cb is the container's containing block
// width, for its own height.
//
// minH is the least content height its parent gives it (a flex item's
// flexed size, a stretched item's cross size): in a column, its items
// grow and justify within it, as within a min-height.
func (l *layouter) flex(b *box, x, y, w, cb, minH float64) float64 {
	if b.st.direction == "column" {
		return l.flexColumn(b, x, y, w, cb, minH)
	}
	return l.flexRow(b, x, y, w, cb)
}

// innerHeight returns a box's definite content height, if it has one.
func innerHeight(st *style, cb float64) (float64, bool) {
	h, ok := st.specHeight(cb)
	if !ok {
		return 0, false
	}
	return math.Max(0, h-st.frameY(cb)), true
}

// innerHeightOf is innerHeight, or the height aspect-ratio gives b.
func (l *layouter) innerHeightOf(b *box, cb float64) (float64, bool) {
	if h, ok := l.ratioH[b]; ok {
		return math.Max(0, h-b.st.frameY(cb)), true
	}
	return innerHeight(b.st, cb)
}

// innerMinHeight is the content-box height min-height asks for: 0 for
// none, and for a percentage of an unknown height.
func innerMinHeight(st *style, cb float64) float64 {
	if st.minHeight.isAuto() || (st.minHeight.u == uPct && cb <= 0) {
		return 0
	}
	h := st.minHeight.of(cb)
	if st.borderBox {
		h -= st.frameY(cb)
	}
	return math.Max(0, h)
}

func alignOf(item, container *style) string {
	a := item.alignSelf
	if a == "" || a == "auto" {
		a = container.alignItems
	}
	switch a {
	case "center":
		return "center"
	case "flex-end", "end", "self-end":
		return "end"
	case "stretch", "normal":
		return "stretch"
	case "baseline", "first baseline", "last baseline":
		return "baseline"
	}
	return "start"
}

func (l *layouter) flexItems(b *box, w float64) []*flexItem {
	// One allocation for the items: a layout makes many short-lived ones.
	buf := make([]flexItem, len(b.children))
	items := make([]*flexItem, 0, len(b.children))
	for i, c := range b.children {
		st := c.st
		it := &buf[i]
		*it = flexItem{b: c, m: st.marginsOf(w), grow: st.grow, shrink: st.shrink,
			autoL: st.margin[Left].isAuto(), autoR: st.margin[Right].isAuto()}
		if b.st.rtl {
			// Laid out left to right with the sides swapped, then
			// mirrored (flexRow).
			it.m[Left], it.m[Right] = it.m[Right], it.m[Left]
			it.autoL, it.autoR = it.autoR, it.autoL
		}
		mn, mx := l.intrinsic(c)
		outer := it.m[Left] + it.m[Right]
		switch {
		case !st.basis.isAuto():
			it.base = st.basis.of(w)
			if !st.borderBox {
				it.base += st.frameX(w)
			}
		case c.kind == kImage:
			it.base, _ = l.usedWidth(c, w)
		default:
			if sw, ok := st.specWidth(w); ok {
				it.base = sw
			} else {
				it.base = mx - outer
			}
		}
		// The automatic minimum size is the min-content width.
		it.minMain = st.frameX(w)
		if !st.minWidth.isAuto() {
			it.minMain = st.clampWidth(0, w)
		} else if c.kind != kImage {
			auto := mn - outer
			if sw, ok := st.specWidth(w); ok {
				auto = math.Min(auto, sw)
			}
			it.minMain = math.Max(it.minMain, auto)
		}
		it.maxMain = math.Inf(1)
		if _, ok := st.maxW(); ok {
			it.maxMain = st.clampWidth(math.Inf(1), w)
		}
		it.hyp = math.Max(it.minMain, math.Min(it.base, it.maxMain))
		items = append(items, it)
	}
	return items
}

// resolve sizes a line of items to fill space, growing or shrinking them
// as their flex factors say (CSS Flexbox 9.7), and returns the space left
// over.
func resolve(items []*flexItem, space float64) float64 {
	used := 0.0
	for _, it := range items {
		used += it.hyp
	}
	growing := used < space
	// Items that can't flex keep their hypothetical size.
	for _, it := range items {
		it.main, it.frozen = it.hyp, false
		switch {
		case growing && (it.grow == 0 || it.base > it.hyp),
			!growing && (it.shrink == 0 || it.base < it.hyp):
			it.frozen = true
		}
	}
	for range len(items) + 1 {
		remaining := space
		var factors float64
		for _, it := range items {
			if it.frozen {
				remaining -= it.main
				continue
			}
			remaining -= it.base
			if growing {
				factors += it.grow
			} else {
				factors += it.shrink * it.base
			}
		}
		if factors == 0 {
			break
		}
		if growing && factors < 1 {
			remaining *= factors
		}
		violation := 0.0
		for _, it := range items {
			if it.frozen {
				continue
			}
			var target float64
			if growing {
				target = it.base + remaining*it.grow/factors
			} else {
				target = it.base + remaining*it.shrink*it.base/factors
			}
			it.main = math.Max(it.minMain, math.Min(target, it.maxMain))
			violation += it.main - target
		}
		// Freeze the items that hit a limit, and distribute again.
		done := true
		for _, it := range items {
			if it.frozen {
				continue
			}
			if math.Abs(violation) < eps || (violation > 0 && it.main <= it.minMain+eps) || (violation < 0 && it.main >= it.maxMain-eps) {
				it.frozen = true
			} else {
				done = false
			}
		}
		if done {
			break
		}
	}
	left := space
	for _, it := range items {
		left -= it.main
	}
	return left
}

func (l *layouter) flexRow(b *box, x, y, w, cb float64) float64 {
	st := b.st
	gap, rowGap := st.colGap.of(w), st.rowGap.of(w)
	items := l.flexItems(b, w)
	if len(items) == 0 {
		h, _ := l.innerHeightOf(b, cb)
		return h
	}
	// Break the items into lines.
	var lines [][]*flexItem
	var cur []*flexItem
	used := 0.0
	for _, it := range items {
		outer := it.hyp + it.m[Left] + it.m[Right]
		if st.wrap && len(cur) > 0 && used+gap+outer > w+eps {
			lines = append(lines, cur)
			cur, used = nil, 0
		}
		if len(cur) > 0 {
			used += gap
		}
		used += outer
		cur = append(cur, it)
	}
	lines = append(lines, cur)
	innerH, definite := l.innerHeightOf(b, cb)

	ly := y
	for li, ln := range lines {
		space := w - gap*float64(len(ln)-1)
		for _, it := range ln {
			space -= it.m[Left] + it.m[Right]
		}
		free := resolve(ln, space)
		// Auto margins take the free space, then justify-content.
		autos := 0
		for _, it := range ln {
			if it.autoL {
				autos++
			}
			if it.autoR {
				autos++
			}
		}
		start, between := 0.0, 0.0
		if free > 0 && autos > 0 {
			share := free / float64(autos)
			for _, it := range ln {
				if it.autoL {
					it.m[Left] += share
				}
				if it.autoR {
					it.m[Right] += share
				}
			}
		} else if free > 0 {
			start, between = justify(st.justify, free, len(ln))
		}
		// Cross sizes. Items aligned on the baseline (live layout only:
		// pages place them at the start, as they always have) line up
		// their first baselines, from their margin edge's top; an item
		// without one uses its bottom margin edge.
		lineCross := 0.0
		bases := make([]float64, 0, len(ln))
		maxBase, maxBelow := 0.0, 0.0
		// The first item's baseline, from its margin edge's top: the
		// container's own when no item aligns on the baseline (CSS
		// Flexbox 8.5), which places an inline flex box in its line.
		firstBase := -1.0
		for i, it := range ln {
			var rec baselines
			it.cross = l.measure(func() float64 {
				l.bl = &rec
				return l.block(it.b, 0, 0, w, blockOpts{width: it.main, noCollapse: true})
			})
			outer := it.cross + it.m[Top] + it.m[Bottom]
			lineCross = math.Max(lineCross, outer)
			if i == 0 {
				// Without lines of its own, the border box's bottom.
				firstBase = outer - it.m[Bottom]
				if rec.set && it.b.kind != kImage && !it.b.st.clips() {
					firstBase = rec.first + it.m[Top]
				}
			}
			base := -1.0
			if l.live != nil && alignOf(it.b.st, st) == "baseline" {
				base = outer - it.m[Bottom]
				if rec.set && it.b.kind != kImage {
					base = rec.first + it.m[Top]
				}
				maxBase = math.Max(maxBase, base)
				maxBelow = math.Max(maxBelow, outer-base)
			}
			bases = append(bases, base)
		}
		lineCross = math.Max(lineCross, maxBase+maxBelow)
		if definite && len(lines) == 1 {
			lineCross = math.Max(lineCross, innerH)
		} else if len(lines) == 1 {
			// A single line fills a min-height too (CSS Flexbox 9.4).
			lineCross = math.Max(lineCross, innerMinHeight(st, cb))
		}
		ly = l.fit(ly, lineCross)
		ix := x + start
		advance := lineCross
		for i, it := range ln {
			o := blockOpts{width: it.main, noCollapse: true}
			off := 0.0
			_, specH := it.b.st.specHeight(w)
			switch alignOf(it.b.st, st) {
			case "baseline":
				if b := bases[i]; b >= 0 {
					off = maxBase - b
				}
			case "stretch":
				if !specH {
					o.minH = lineCross - it.m[Top] - it.m[Bottom]
				}
			case "center":
				off = (lineCross - it.cross - it.m[Top] - it.m[Bottom]) / 2
			case "end":
				off = lineCross - it.cross - it.m[Top] - it.m[Bottom]
			}
			if li == 0 && l.live != nil && l.bl != nil {
				// The container's first baseline, seen before its
				// items' lines.
				if maxBase > 0 && i == 0 {
					l.bl.see(ly + maxBase)
				} else if maxBase == 0 && i == 0 && firstBase >= 0 {
					l.bl.see(ly + off + firstBase)
				}
			}
			ex := ix + it.m[Left]
			if st.rtl {
				ex = 2*x + w - ex - it.main
			}
			h := l.block(it.b, ex, ly+it.m[Top]+off, w, o)
			advance = math.Max(advance, off+h+it.m[Top]+it.m[Bottom])
			ix += it.m[Left] + it.main + it.m[Right] + gap + between
		}
		ly += advance
		if li < len(lines)-1 {
			ly += rowGap
		}
	}
	h := ly - y
	if definite {
		h = math.Max(h, innerH)
	}
	return h
}

// justify returns the offset of the first item and the extra space
// between items for justify-content.
func justify(mode string, free float64, n int) (start, between float64) {
	switch mode {
	case "flex-end", "end", "right":
		return free, 0
	case "center":
		return free / 2, 0
	case "space-between":
		if n > 1 {
			return 0, free / float64(n-1)
		}
	case "space-around":
		return free / float64(n) / 2, free / float64(n)
	case "space-evenly":
		return free / float64(n+1), free / float64(n+1)
	}
	return 0, 0
}

func (l *layouter) flexColumn(b *box, x, y, w, cb, minH float64) float64 {
	st := b.st
	gap := st.rowGap.of(w)
	innerH, definite := l.innerHeightOf(b, cb)
	// Without a height, the container is as tall as its items, but at
	// least its min-height (or what its parent gives it): the space its
	// items leave goes to flex-grow and justify-content (CSS Flexbox
	// 9.2, 9.5), as in a container that height. Its items don't shrink
	// below their content: the container grows instead.
	atLeast := false
	if !definite {
		if mh := math.Max(innerMinHeight(st, cb), minH); mh > 0 {
			innerH, atLeast = mh, true
		}
	}
	type colItem struct {
		b     *box
		m     edges
		width float64
		off   float64
		h     float64
		minH  float64
		// fixed is a live scroll container's height: its content
		// doesn't size it, and it shrinks to fit (live.go).
		fixed bool
	}
	var items []colItem
	for _, c := range b.children {
		m := c.st.marginsOf(w)
		if st.rtl {
			m[Left], m[Right] = m[Right], m[Left]
		}
		var bw float64
		align := alignOf(c.st, st)
		if align == "stretch" && c.st.width.isAuto() && c.kind != kImage {
			bw, _ = l.usedWidth(c, w)
		} else {
			bw = l.shrinkWidth(c, w)
		}
		off := 0.0
		switch align {
		case "center":
			off = (w - bw - m[Left] - m[Right]) / 2
		case "end":
			off = w - bw - m[Left] - m[Right]
		}
		if c.st.margin[Left].isAuto() && c.st.margin[Right].isAuto() {
			off = (w - bw - m[Left] - m[Right]) / 2
		}
		items = append(items, colItem{b: c, m: m, width: bw, off: off})
	}
	start, between := 0.0, 0.0
	if definite || atLeast {
		// Grow, shrink and justify within the container's height.
		used := gap * float64(max(0, len(items)-1))
		grow := 0.0
		for i := range items {
			it := &items[i]
			it.h = l.measure(func() float64 {
				return l.block(it.b, 0, 0, w, blockOpts{width: it.width, noCollapse: true})
			})
			if bs := it.b.st.basis; bs.fixed() {
				it.h = math.Max(it.h, bs.v)
			}
			if _, sized := it.b.st.specHeight(w); l.live != nil && definite && it.b.st.clips() && !sized {
				// A scroll container's minimum height is 0, not its
				// content's.
				it.fixed = true
				it.h = 0
				if bs := it.b.st.basis; bs.fixed() {
					it.h = bs.v
				}
			}
			used += it.h + it.m[Top] + it.m[Bottom]
			grow += it.b.st.grow
		}
		free := innerH - used
		if free < 0 {
			// Shrink what can shrink: scroll containers.
			total := 0.0
			for _, it := range items {
				if it.fixed {
					total += it.h * it.b.st.shrink
				}
			}
			for i := range items {
				if it := &items[i]; it.fixed && total > 0 {
					it.h = math.Max(0, it.h+free*it.h*it.b.st.shrink/total)
				}
			}
		}
		if free > 0 && grow > 0 {
			for i := range items {
				it := &items[i]
				it.minH = it.h + free*it.b.st.grow/math.Max(grow, 1)
			}
		} else if free > 0 {
			start, between = justify(st.justify, free, len(items))
		}
	}
	cur := y + start
	for i, it := range items {
		cur += it.m[Top]
		o := blockOpts{width: it.width, minH: it.minH, noCollapse: true}
		if it.fixed {
			o.height, o.minH = math.Max(math.Max(it.h, it.minH), eps/10), 0
		}
		ex := x + it.off + it.m[Left]
		if st.rtl {
			ex = 2*x + w - ex - it.width
		}
		h := l.block(it.b, ex, cur, w, o)
		cur += h + it.m[Bottom]
		if i < len(items)-1 {
			cur += gap + between
		}
	}
	h := cur - y
	if definite {
		h = math.Max(h, innerH)
	}
	return h
}
