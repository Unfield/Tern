package layout

import (
	"strings"
	"unicode"
)

// Right-to-left layout. direction: rtl (or the dir attribute) is
// inherited; a right-to-left box lays out its lines, flex rows and grid
// columns as a left-to-right one would with its children's left and
// right margins swapped, and mirrors the result in its content box
// (inline.go, flex.go, grid.go). Text in a run keeps its logical order:
// the host's text engine orders the characters of each run (bidi), and
// the layout orders the runs of a line. Logical properties (margin-
// inline-start and the like) become physical ones for the element's
// direction here, before the cascade applies them.

// hasLogical reports whether ds has a logical property.
func hasLogical(ds []decl) bool {
	for _, d := range ds {
		if strings.Contains(d.name, "-inline") || strings.Contains(d.name, "-block") || strings.HasPrefix(d.name, "inline-size") ||
			strings.HasPrefix(d.name, "block-size") || strings.Contains(d.name, "-start-") || strings.Contains(d.name, "-end-") {
			return true
		}
	}
	return false
}

// physical turns logical properties into physical ones for a horizontal
// writing mode, left to right or (rtl) right to left; others are kept.
func physical(ds []decl, rtl bool) []decl {
	start, end := "left", "right"
	if rtl {
		start, end = end, start
	}
	out := make([]decl, 0, len(ds))
	for _, d := range ds {
		out = append(out, logicalDecl(d, start, end)...)
	}
	return out
}

// logicalDecl is d with its logical name made physical.
func logicalDecl(d decl, start, end string) []decl {
	one := func(name, v string) decl { return decl{name: name, value: v, important: d.important} }
	pair := func(a, b string) []decl {
		vs := fields(d.value)
		if len(vs) == 0 || len(vs) > 2 {
			return nil
		}
		second := vs[0]
		if len(vs) == 2 {
			second = vs[1]
		}
		return expandAll([]decl{one(a, vs[0]), one(b, second)})
	}
	name := d.name
	switch name {
	case "inline-size", "min-inline-size", "max-inline-size":
		return []decl{one(strings.Replace(name, "inline-size", "width", 1), d.value)}
	case "block-size", "min-block-size", "max-block-size":
		return []decl{one(strings.Replace(name, "block-size", "height", 1), d.value)}
	case "margin-inline", "padding-inline":
		p := strings.TrimSuffix(name, "inline")
		return pair(p+start, p+end)
	case "margin-block", "padding-block":
		p := strings.TrimSuffix(name, "block")
		return pair(p+"top", p+"bottom")
	case "inset-inline":
		return pair(start, end)
	case "inset-block":
		return pair("top", "bottom")
	case "inset-inline-start":
		return []decl{one(start, d.value)}
	case "inset-inline-end":
		return []decl{one(end, d.value)}
	case "inset-block-start":
		return []decl{one("top", d.value)}
	case "inset-block-end":
		return []decl{one("bottom", d.value)}
	case "border-inline", "border-block":
		a, b := "border-"+start, "border-"+end
		if name == "border-block" {
			a, b = "border-top", "border-bottom"
		}
		return expandAll([]decl{one(a, d.value), one(b, d.value)})
	case "border-inline-width", "border-inline-style", "border-inline-color":
		part := strings.TrimPrefix(name, "border-inline")
		return pair("border-"+start+part, "border-"+end+part)
	case "border-block-width", "border-block-style", "border-block-color":
		part := strings.TrimPrefix(name, "border-block")
		return pair("border-top"+part, "border-bottom"+part)
	case "border-start-start-radius":
		return []decl{one("border-top-"+start+"-radius", d.value)}
	case "border-start-end-radius":
		return []decl{one("border-top-"+end+"-radius", d.value)}
	case "border-end-start-radius":
		return []decl{one("border-bottom-"+start+"-radius", d.value)}
	case "border-end-end-radius":
		return []decl{one("border-bottom-"+end+"-radius", d.value)}
	}
	// margin-inline-start, padding-block-end, border-inline-start(-width)
	// and the like.
	for _, axis := range []string{"-inline-", "-block-"} {
		// A name that ends in the axis, such as scroll-padding-block or
		// overscroll-behavior-inline, has no edge: it is kept as it is.
		padded := name + "-"
		i := strings.Index(padded, axis)
		if i < 0 {
			continue
		}
		head, tail := name[:i], padded[i+len(axis):]
		edge, rest, _ := strings.Cut(tail, "-")
		var side string
		switch {
		case axis == "-inline-" && edge == "start":
			side = start
		case axis == "-inline-" && edge == "end":
			side = end
		case axis == "-block-" && edge == "start":
			side = "top"
		case axis == "-block-" && edge == "end":
			side = "bottom"
		default:
			return []decl{d}
		}
		n := head + "-" + side
		if rest != "" {
			n += "-" + rest
		}
		return expandAll([]decl{one(n, d.value)})
	}
	return []decl{d}
}

// expandAll expands the shorthands in ds (border-left and the like).
func expandAll(ds []decl) []decl {
	var out []decl
	for _, d := range ds {
		for _, e := range expand(d.name, d.value) {
			e.important = d.important
			out = append(out, e)
		}
	}
	return out
}

// ltrSeg is a stretch of a right-to-left line, from x0 to x1 as laid out
// left to right, that holds left-to-right text and stays in that order.
type ltrSeg struct{ x0, x1 float64 }

// ltrSegments finds a line's left-to-right stretches: from a piece of
// left-to-right text to the last one before right-to-left text, with
// what is neutral between them (spaces, punctuation, inline boxes). It
// returns the stretches and, for each piece, its stretch or -1. This is
// the part of the Unicode bidirectional algorithm a line needs when its
// runs are drawn one by one; the order within a run is the host's.
func ltrSegments(ps []piece, x float64, justify bool, extra float64) ([]ltrSeg, []int) {
	of := make([]int, len(ps))
	for i := range of {
		of[i] = -1
	}
	var segs []ltrSeg
	first, last := -1, -1 // the open stretch's pieces
	var start, end float64
	closeSeg := func() {
		if first < 0 {
			return
		}
		for k := first; k <= last; k++ {
			of[k] = len(segs)
		}
		segs = append(segs, ltrSeg{start, end})
		first, last = -1, -1
	}
	px := x
	for i, p := range ps {
		w := p.w
		if (p.kind == pText || p.kind == pSpace) && p.hide {
			w = 0
		}
		d := 0
		if p.kind == pText && !p.hide {
			d = strongDir(p.text)
		}
		switch d {
		case 1:
			if first < 0 {
				first, start = i, px
			}
			last, end = i, px+w
		case -1:
			closeSeg()
		}
		px += w
		if p.kind == pSpace && justify && !p.hide {
			px += extra
		}
	}
	closeSeg()
	if len(segs) == 0 {
		return nil, nil
	}
	return segs, of
}

// strongDir is 1 when text's first strong character is written left to
// right, -1 when right to left, 0 when it has none. Digits count as left
// to right here.
func strongDir(text string) int {
	for _, r := range text {
		switch {
		case unicode.In(r, unicode.Hebrew, unicode.Arabic, unicode.Syriac, unicode.Thaana, unicode.Nko):
			return -1
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return 1
		}
	}
	return 0
}
