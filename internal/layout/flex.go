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
		if b.st.mirrored() {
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
			mode := st.justify
			if st.reverse {
				// Laid out mirrored: start and end are the other way.
				switch mode {
				case "start", "left":
					mode = "flex-end"
				case "end", "right":
					mode = "flex-start"
				}
			}
			start, between = justify(mode, free, len(ln))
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
					// In a single line of a definite height, the
					// stretched size is definite (CSS Flexbox 9.8).
					o.definite = definite && len(lines) == 1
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
			if st.mirrored() {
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

// mirrored reports whether a flex row is laid out left to right and then
// mirrored: its main axis runs from the right (direction: rtl, or
// row-reverse, but not both).
func (s *style) mirrored() bool { return s.rtl != s.reverse }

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
		// h is the flexed border-box height; 0 lays the item out at its
		// own height.
		h float64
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
	if st.reverse {
		// column-reverse: the first item at the bottom.
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}
	}
	start, between := 0.0, 0.0
	if definite || atLeast {
		// Grow, shrink and justify within the container's height (CSS
		// Flexbox 9.7), as flexRow does across its width.
		space := innerH - gap*float64(max(0, len(items)-1))
		fl := make([]flexItem, len(items))
		line := make([]*flexItem, len(items))
		for i := range items {
			it := &items[i]
			space -= it.m[Top] + it.m[Bottom]
			fl[i] = l.columnItem(it.b, it.width, w, innerH, definite)
			line[i] = &fl[i]
		}
		used := 0.0
		for _, f := range line {
			used += f.hyp
		}
		free := space - used
		if definite || free > 0 {
			free = resolve(line, space)
		} else {
			// Only at least a height: the container grows instead of
			// its items shrinking.
			for _, f := range line {
				f.main = f.hyp
			}
		}
		for i := range items {
			items[i].h = math.Max(line[i].main, eps/10)
		}
		// Auto margins take the free space, then justify-content, as
		// across a row: margin-top: auto puts an item at the bottom.
		autos := 0
		for _, it := range items {
			if it.b.st.margin[Top].isAuto() {
				autos++
			}
			if it.b.st.margin[Bottom].isAuto() {
				autos++
			}
		}
		if free > 0 && autos > 0 {
			share := free / float64(autos)
			for i := range items {
				if items[i].b.st.margin[Top].isAuto() {
					items[i].m[Top] += share
				}
				if items[i].b.st.margin[Bottom].isAuto() {
					items[i].m[Bottom] += share
				}
			}
		} else if free > 0 {
			mode := st.justify
			if st.reverse {
				// Stacked from the top in reverse: the main axis's start
				// is the bottom.
				switch mode {
				case "flex-end":
					mode = "flex-start"
				case "start", "end", "center", "space-between", "space-around", "space-evenly":
				default:
					mode = "flex-end"
				}
			}
			start, between = justify(mode, free, len(items))
		}
	}
	cur := y + start
	for i, it := range items {
		cur += it.m[Top]
		o := blockOpts{width: it.width, height: it.h, noCollapse: true}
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

// columnItem measures an item of a flex column for resolve: its flex
// base size, its hypothetical main size and its limits, as border-box
// heights. width is its border-box width, w the column's content width
// and innerH its content height (definite: a height, else a min-height).
func (l *layouter) columnItem(c *box, width, w, innerH float64, definite bool) flexItem {
	st := c.st
	natural := l.measure(func() float64 {
		return l.block(c, 0, 0, w, blockOpts{width: width, noCollapse: true})
	})
	sh, sized := st.specHeight(w)
	// A live scroll container: its content doesn't size it, and its
	// minimum height is 0 (live.go clips and scrolls it).
	scroller := l.live != nil && st.clips()
	it := flexItem{b: c, grow: st.grow, shrink: st.shrink}
	frame := st.frameY(w)
	switch {
	case !st.basis.isAuto() && (st.basis.u != uPct || definite):
		it.base = st.basis.of(innerH)
		if !st.borderBox {
			it.base += frame
		}
	case scroller && definite && !sized:
		it.base = 0
	case sized:
		it.base = st.clampHeight(sh, w)
	default:
		it.base = natural
	}
	switch {
	case !st.minHeight.isAuto():
		it.minMain = math.Max(frame, st.clampHeight(0, w))
	case scroller:
		it.minMain = frame
	case sized:
		// The automatic minimum size: the content's height, but no more
		// than the item's height.
		it.minMain = math.Min(natural, l.contentHeight(c, width, w))
	default:
		it.minMain = natural
	}
	it.maxMain = math.Inf(1)
	if mh, ok := st.maxH(); ok && mh.fixed() {
		it.maxMain = math.Max(it.minMain, st.clampHeight(math.Inf(1), w))
	}
	it.hyp = math.Max(it.minMain, math.Min(it.base, it.maxMain))
	return it
}

// contentHeight is the border-box height a box's content gives it, as if
// its height were auto.
func (l *layouter) contentHeight(c *box, width, w float64) float64 {
	unsized := func(st *style) *style {
		cp := *st
		cp.height = auto
		return &cp
	}
	var a *style
	if l.live != nil {
		// One copy per style across layouts, so the measured heights are
		// kept.
		a = l.live.lv.derived(&l.live.lv.autoH, c.st, unsized)
	} else {
		if l.autoH == nil {
			l.autoH = map[*style]*style{}
		}
		if a = l.autoH[c.st]; a == nil {
			a = unsized(c.st)
			l.autoH[c.st] = a
		}
	}
	st := c.st
	c.st = a
	defer func() { c.st = st }()
	return l.measure(func() float64 {
		return l.block(c, 0, 0, w, blockOpts{width: width, noCollapse: true})
	})
}
