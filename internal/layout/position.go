package layout

import (
	"math"
	"sort"
)

// Positioning, for live layout only: pages lay every box out as static,
// as they always have, which keeps their output as it was.
//
// A relative box is laid out in the flow and its frame moved by its
// offsets. An absolute box is out of the flow: the builder keeps it in
// box.abs of its parent (of the nearest block, for one in an inline
// element), and blockAt lays it out after the parent's content, against
// its containing block: the padding box of the nearest positioned
// ancestor, or the viewport. Its frame is a child of its parent's, as in
// the DOM. A fixed box is absolute against the viewport, at the top of
// the page: it scrolls with the page. A sticky box is relative without
// offsets: it stays in the flow, and its frame says how it sticks (its
// top, and how far it may go within its parent), which the host applies
// as it scrolls.
//
// Painting follows z-index within a frame's children: positioned boxes
// with a negative z-index, then the flow, then positioned boxes with z-index auto
// or 0, then positive ones in order. A frame that isn't a stacking
// context takes the highest positive z-index inside it, so that a
// dropdown with z-index: 50 shows above the siblings of its parent.

// contBlock is a containing block for absolute boxes: a padding box in
// points from the page's top left.
type contBlock struct {
	b          *box
	x, y, w, h float64
	// sized is set once h is known: the box has a height, or it was
	// laid out.
	sized bool
	depth int // len(liveCtx.stack) when it was pushed
}

// absolute lays out an absolutely positioned box a, whose parent p has
// its content box at cx, cy, cw by ch.
func (l *layouter) absolute(a, p *box, cx, cy, cw, ch float64) {
	c := l.live
	st := a.st
	cb := c.cbs[0] // the viewport
	if st.position != pFixed {
		cb = c.cbs[len(c.cbs)-1]
	}
	if cb.b != p && !cb.sized {
		// The containing block is an ancestor whose height isn't known
		// yet: offsets from its bottom use 0, and the boxes between
		// it and here are laid out again every time, as it may change.
		for i := cb.depth; i < len(c.stack); i++ {
			if b := c.stack[i].b; b != nil {
				b.outer = true
			}
		}
	}
	in := st.inset
	m := st.marginsOf(cb.w)
	left, right := in[Left].of(cb.w), in[Right].of(cb.w)
	top, bottom := in[Top].of(cb.h), in[Bottom].of(cb.h)

	var w float64
	if sw, ok := st.specWidth(cb.w); ok {
		w = sw
	} else if in[Left].set && in[Right].set {
		w = cb.w - left - right - m[Left] - m[Right]
	} else {
		// Shrink to fit.
		mn, mx := l.intrinsic(a)
		w = math.Min(math.Max(mn, cb.w-left-right), mx) - m[Left] - m[Right]
	}
	w = math.Max(st.clampWidth(w, cb.w), st.frameX(cb.w))
	if w <= 0 {
		w = 1e-9 // blockOpts' 0 is "from the style"
	}
	o := blockOpts{width: w, noCollapse: true}
	if _, ok := st.specHeight(cb.w); !ok && in[Top].set && in[Bottom].set {
		o.height = math.Max(1e-9, st.clampHeight(cb.h-top-bottom-m[Top]-m[Bottom], cb.w))
	}
	h := 0.0
	if !in[Top].set || p.st.isFlex() || p.st.isGrid() {
		h = l.measure(func() float64 { return l.block(a, 0, 0, cb.w, o) })
	}

	// The static position: where the box would be as its parent's only
	// content. A flex container aligns it as its only item, a grid
	// container as the only item of an area that is its content box.
	sx, sy := cx, cy
	if ps := p.st; ps.isGrid() {
		for i, al := range [2]string{
			selfAlign(st.gridProp().justifySelf, ps.justifyItems, a.kind == kImage),
			selfAlign(st.alignSelf, ps.alignItems, a.kind == kImage),
		} {
			free := cw - w - m[Left] - m[Right]
			if i == 1 {
				free = ch - h - m[Top] - m[Bottom]
			}
			d := 0.0
			switch al {
			case "center":
				d = free / 2
			case "end":
				d = free
			}
			if i == 0 {
				sx += d
			} else {
				sy += d
			}
		}
	} else if ps.isFlex() {
		mainFree, crossFree := cw-w-m[Left]-m[Right], ch-h-m[Top]-m[Bottom]
		if ps.direction == "column" {
			mainFree, crossFree = crossFree, mainFree
		}
		main, _ := justify(ps.justify, mainFree, 1)
		if ps.justify == "space-around" || ps.justify == "space-evenly" {
			main = mainFree / 2
		}
		cross := 0.0
		switch alignOf(st, ps) {
		case "center":
			cross = crossFree / 2
		case "end":
			cross = crossFree
		}
		if ps.direction == "column" {
			sx, sy = cx+cross, cy+main
		} else {
			sx, sy = cx+main, cy+cross
		}
	}

	var x, y float64
	switch {
	case in[Left].set:
		x = cb.x + left + m[Left]
	case in[Right].set:
		x = cb.x + cb.w - right - m[Right] - w
	default:
		x = sx + m[Left]
	}
	switch {
	case in[Top].set:
		y = cb.y + top + m[Top]
	case in[Bottom].set:
		y = cb.y + cb.h - bottom - m[Bottom] - h
	default:
		y = sy + m[Top]
	}
	l.block(a, x, y, cb.w, o)
}

// relShift is how far a relative box moves, in points.
func relShift(st *style, cw float64) (dx, dy float64) {
	if st.position != pRelative {
		return 0, 0
	}
	in := st.inset
	switch {
	case in[Left].set:
		dx = in[Left].of(cw)
	case in[Right].set:
		dx = -in[Right].of(cw)
	}
	// A percentage of the containing block's height counts as 0: it is
	// rarely known here.
	switch {
	case in[Top].set:
		dy = in[Top].abs
	case in[Bottom].set:
		dy = -in[Bottom].abs
	}
	return dx, dy
}

// Paint layers of a frame among its siblings.
const (
	layerBelow  int8 = -1 // positioned, negative z-index
	layerFlow   int8 = 0
	layerAuto   int8 = 1 // positioned, z-index auto or 0
	layerRaised int8 = 2 // positive z-index
)

// stack sets a frame's paint layer and sorts its children by theirs.
func stack(f *Frame, st *style) {
	sorted := true
	var prev [2]int
	top := 0
	for i, k := range f.Kids {
		var key [2]int
		if k.Frame != nil {
			key = [2]int{int(k.Frame.layer), int(k.Frame.z)}
			if k.Frame.layer == layerRaised {
				top = max(top, int(k.Frame.z))
			}
		}
		if i > 0 && (key[0] < prev[0] || (key[0] == prev[0] && key[1] < prev[1])) {
			sorted = false
		}
		prev = key
	}
	if !sorted {
		sort.SliceStable(f.Kids, func(i, j int) bool {
			a, b := f.Kids[i].Frame, f.Kids[j].Frame
			var la, lb int8
			var za, zb int16
			if a != nil {
				la, za = a.layer, a.z
			}
			if b != nil {
				lb, zb = b.layer, b.z
			}
			if la != lb {
				return la < lb
			}
			return za < zb
		})
	}
	z := int16(max(math.MinInt16, min(math.MaxInt16, st.z)))
	switch {
	case st.positioned() && st.zSet && st.z < 0:
		f.layer, f.z = layerBelow, z
	case st.positioned() && st.zSet && st.z > 0:
		f.layer, f.z = layerRaised, z
	case st.positioned() && st.zSet:
		f.layer, f.z = layerAuto, 0
	case top > 0:
		// Not a stacking context: what is raised inside raises it.
		f.layer, f.z = layerRaised, int16(min(top, math.MaxInt16))
	case st.positioned():
		f.layer, f.z = layerAuto, 0
	default:
		f.layer, f.z = layerFlow, 0
	}
}
