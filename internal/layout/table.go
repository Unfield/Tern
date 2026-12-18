package layout

import "math"

type tcell struct {
	b         *box
	col, span int
}

type trow struct {
	b     *box
	group *box // the row group, for its background
	cells []tcell
}

// tgrid is a table's structure: captions, then header, body and footer
// rows, in the order they are drawn.
type tgrid struct {
	before []*box // captions and other blocks drawn above the rows
	head   []trow
	body   []trow
	foot   []trow
	ncols  int
}

func (g *tgrid) rows() []trow {
	out := make([]trow, 0, len(g.head)+len(g.body)+len(g.foot))
	out = append(out, g.head...)
	out = append(out, g.body...)
	return append(out, g.foot...)
}

func (l *layouter) grid(b *box) *tgrid {
	if b.grid != nil {
		return b.grid
	}
	g := &tgrid{}
	row := func(r *box, group *box) trow {
		tr := trow{b: r, group: group}
		col := 0
		for _, c := range r.children {
			span := max(1, c.colspan)
			tr.cells = append(tr.cells, tcell{b: c, col: col, span: span})
			col += span
		}
		g.ncols = max(g.ncols, col)
		return tr
	}
	for _, c := range b.children {
		switch c.st.display {
		case dTableHeaderGroup, dTableRowGroup, dTableFooterGroup:
			for _, r := range c.children {
				tr := row(r, c)
				switch c.st.display {
				case dTableHeaderGroup:
					g.head = append(g.head, tr)
				case dTableFooterGroup:
					g.foot = append(g.foot, tr)
				default:
					g.body = append(g.body, tr)
				}
			}
		case dTableRow:
			g.body = append(g.body, row(c, nil))
		default:
			g.before = append(g.before, c)
		}
	}
	if b.st.collapse {
		collapseBorders(g)
	}
	b.grid = g
	return g
}

// collapseBorders drops a cell's left border when the cell before it has
// a right one, and its top border when the cell above has a bottom one,
// so that collapsed borders are drawn once.
func collapseBorders(g *tgrid) {
	var above map[int]*style // by column, the cell above's style
	for _, r := range g.rows() {
		next := map[int]*style{}
		var prev *style
		for _, c := range r.cells {
			st := *c.b.st
			if prev != nil && prev.border[Right].Visible() {
				st.border[Left] = BorderSide{}
			}
			if a := above[c.col]; a != nil && a.border[Bottom].Visible() {
				st.border[Top] = BorderSide{}
			}
			c.b.st = &st
			prev = &st
			for k := c.col; k < c.col+c.span; k++ {
				next[k] = &st
			}
		}
		above = next
	}
}

type colSizes struct {
	min, max []float64
	pct      []float64 // percent widths, or 0
	fixed    []float64 // widths set on cells, or 0
}

func (l *layouter) colSizes(g *tgrid) colSizes {
	n := g.ncols
	cs := colSizes{min: make([]float64, n), max: make([]float64, n), pct: make([]float64, n), fixed: make([]float64, n)}
	var spans []tcell
	for _, r := range g.rows() {
		for _, c := range r.cells {
			if c.span > 1 {
				spans = append(spans, c)
				continue
			}
			mn, mx := l.intrinsic(c.b)
			st := c.b.st
			if st.width.u == uPct && st.width.add != 0 {
				// calc() of a percentage and a length: auto.
			} else if st.width.u == uPct {
				cs.pct[c.col] = math.Max(cs.pct[c.col], st.width.v)
			} else if w, ok := st.specWidth(0); ok {
				cs.fixed[c.col] = math.Max(cs.fixed[c.col], w)
				mx = math.Max(mx, w)
			}
			cs.min[c.col] = math.Max(cs.min[c.col], mn)
			cs.max[c.col] = math.Max(cs.max[c.col], mx)
		}
	}
	// Spanning cells widen the columns they span when they need more.
	for _, c := range spans {
		mn, mx := l.intrinsic(c.b)
		end := min(c.col+c.span, n)
		var haveMin, haveMax float64
		for k := c.col; k < end; k++ {
			haveMin += cs.min[k]
			haveMax += cs.max[k]
		}
		k := float64(end - c.col)
		for i := c.col; i < end; i++ {
			if mn > haveMin {
				cs.min[i] += (mn - haveMin) / k
			}
			if mx > haveMax {
				cs.max[i] += (mx - haveMax) / k
			}
		}
	}
	for i := range n {
		if cs.fixed[i] > 0 {
			cs.min[i] = math.Max(cs.min[i], cs.fixed[i])
			cs.max[i] = cs.min[i]
		}
		cs.max[i] = math.Max(cs.max[i], cs.min[i])
	}
	return cs
}

func tableSpacing(st *style) float64 {
	if st.collapse {
		return 0
	}
	return st.spacing
}

// tableWidth returns the border-box width of a table without a width,
// in avail.
func (l *layouter) tableWidth(b *box, avail float64) float64 {
	g := l.grid(b)
	cs := l.colSizes(g)
	frame := b.st.frameX(avail) + tableSpacing(b.st)*float64(g.ncols+1)
	var sumMin, sumMax float64
	for i := range g.ncols {
		sumMin += cs.min[i]
		sumMax += cs.max[i]
	}
	return math.Max(math.Min(avail, sumMax+frame), sumMin+frame)
}

// widths divides a table's inner width among its columns.
func widths(cs colSizes, inner float64) []float64 {
	n := len(cs.min)
	w := make([]float64, n)
	remaining := inner
	var sumMin, sumMax, autoMax float64
	autos := 0
	for i := range n {
		if cs.pct[i] > 0 {
			w[i] = math.Max(cs.min[i], cs.pct[i]/100*inner)
			remaining -= w[i]
			continue
		}
		sumMin += cs.min[i]
		sumMax += cs.max[i]
		if cs.fixed[i] == 0 {
			autoMax += cs.max[i]
			autos++
		}
	}
	switch {
	case remaining >= sumMax:
		extra := remaining - sumMax
		for i := range n {
			if cs.pct[i] > 0 {
				continue
			}
			w[i] = cs.max[i]
			switch {
			case autos > 0 && autoMax > 0:
				if cs.fixed[i] == 0 {
					w[i] += extra * cs.max[i] / autoMax
				}
			case autos > 0:
				if cs.fixed[i] == 0 {
					w[i] += extra / float64(autos)
				}
			case sumMax > 0:
				w[i] += extra * cs.max[i] / sumMax
			}
		}
	case remaining >= sumMin && sumMax > sumMin:
		f := (remaining - sumMin) / (sumMax - sumMin)
		for i := range n {
			if cs.pct[i] == 0 {
				w[i] = cs.min[i] + f*(cs.max[i]-cs.min[i])
			}
		}
	default:
		for i := range n {
			if cs.pct[i] == 0 {
				w[i] = cs.min[i]
			}
		}
	}
	return w
}

// table lays out a table's rows in its content box and returns their
// height. Rows aren't split across pages unless they are taller than a
// page, and the header rows repeat at the top of each page.
func (l *layouter) table(b *box, x, y, w float64) float64 {
	g := l.grid(b)
	st := b.st
	sp := tableSpacing(st)
	cur := y
	for _, c := range g.before {
		cur += l.block(c, x, cur, w, blockOpts{noCollapse: true})
	}
	if g.ncols == 0 {
		return cur - y
	}
	cols := widths(l.colSizes(g), w-sp*float64(g.ncols+1))
	colX := make([]float64, g.ncols+1)
	colX[0] = x + sp
	for i, cw := range cols {
		colX[i+1] = colX[i] + cw + sp
	}
	cellWidth := func(c tcell) float64 {
		end := min(c.col+c.span, g.ncols)
		return colX[end] - colX[c.col] - sp
	}
	measure := func(r trow) float64 {
		h := 0.0
		if sh, ok := r.b.st.specHeight(w); ok {
			h = sh
		}
		for _, c := range r.cells {
			cw := cellWidth(c)
			h = math.Max(h, l.measure(func() float64 {
				return l.block(c.b, 0, 0, cw, blockOpts{width: cw, noCollapse: true})
			}))
		}
		return h
	}
	draw := func(r trow, y, h float64) float64 {
		if r.group != nil {
			l.emit(rowItem(r.group.st, colX[0], y, colX[g.ncols]-sp-colX[0], h))
		}
		l.emit(rowItem(r.b.st, colX[0], y, colX[g.ncols]-sp-colX[0], h))
		actual := h
		for _, c := range r.cells {
			cw := cellWidth(c)
			shift := 0.0
			if va := c.b.st.valign; va == "middle" || va == "bottom" {
				ch := l.measure(func() float64 {
					return l.block(c.b, 0, 0, cw, blockOpts{width: cw, noCollapse: true})
				})
				shift = h - ch
				if va == "middle" {
					shift /= 2
				}
			}
			actual = math.Max(actual, l.block(c.b, colX[c.col], y, cw, blockOpts{width: cw, minH: h, shift: shift, noCollapse: true}))
		}
		return actual
	}
	heads := make([]float64, len(g.head))
	headH := 0.0
	for i, r := range g.head {
		heads[i] = measure(r)
		headH += heads[i] + sp
	}
	drawHead := func() {
		for i, r := range g.head {
			cur += draw(r, cur, heads[i]) + sp
		}
	}
	cur += sp
	body := append(append([]trow{}, g.body...), g.foot...)
	first := 0.0
	if len(body) > 0 {
		first = measure(body[0])
	}
	if len(g.head) > 0 {
		cur = l.fit(cur, headH+first)
		drawHead()
	}
	for i, r := range body {
		h := first
		if i > 0 {
			h = measure(r)
		}
		if ny := l.fit(cur, h); ny != cur {
			cur = ny
			if headH+h <= l.c.band {
				drawHead()
			}
		}
		cur += draw(r, cur, h) + sp
	}
	return cur - y
}

// rowItem is the background of a row or row group.
func rowItem(st *style, x, y, w, h float64) Item {
	if !st.bg.Visible() || st.hidden {
		return Item{}
	}
	return Item{Kind: IBox, X: x, Y: y, W: w, H: h, Color: st.bg}
}
