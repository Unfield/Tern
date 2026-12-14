package pdf

import "math"

// page is what one page shows, in page coordinates (points from the top
// left).
//
// Pages are where layout ends and output begins: parseDocument and layout
// (box.go, style.go, layout.go, inline.go, flex.go, table.go, pages.go)
// turn HTML and CSS into pages of items, and know nothing of PDF.
// write and paint (writer.go, paint.go, subset.go) turn the items into a
// PDF file. Another target, such as a native view, would draw the same
// items.
type page struct {
	running []item // header and footer
	body    []item
	// The body is clipped to the band from clipTop to clipBottom.
	clipTop, clipBottom float64
}

// layout lays the document out into pages.
func (d *document) layout() []page {
	l := &layouter{d: d, faces: map[*style]*face{}, c: &canvas{discard: true}}
	m := d.margin
	cw := math.Max(1, d.size.Width-m.Left-m.Right)

	// Headers and footers take their height from the top and bottom of
	// the body; they are measured as they look on the first page.
	l.page, l.pages = 1, 1
	runningHeight := func(b *box) float64 {
		if b == nil {
			return 0
		}
		mg := b.st.marginsOf(cw)
		return mg[top] + l.measure(func() float64 { return l.block(b, m.Left, 0, cw, blockOpts{noCollapse: true}) }) + mg[bottom]
	}
	headH, footH := runningHeight(d.header), runningHeight(d.footer)
	band := math.Max(d.size.Height-m.Top-m.Bottom-headH-footH, 36)
	bandTop := m.Top + headH

	l.c = &canvas{band: band}
	l.page, l.pages = 0, 0
	rm := d.root.st.marginsOf(cw)
	total := rm[top] + l.block(d.root, m.Left, rm[top], cw, blockOpts{noCollapse: true}) + rm[bottom]
	body := l.c.items

	pageOf := func(y float64) int { return max(0, int(math.Floor((y+eps)/band))) }
	n := pageOf(total - 2*eps)
	for _, it := range body {
		switch it.kind {
		case iText, iAnchor:
			n = max(n, pageOf(it.y))
		default:
			n = max(n, pageOf(it.y+it.h-2*eps))
		}
	}
	n++
	pages := make([]page, n)
	for i := range pages {
		pages[i].clipTop, pages[i].clipBottom = bandTop, bandTop+band
	}
	for _, it := range body {
		first, last := pageOf(it.y), pageOf(it.y)
		switch it.kind {
		case iBox, iLink:
			last = pageOf(it.y + it.h - 2*eps)
		}
		for p := first; p <= last && p < n; p++ {
			local := it
			local.y = it.y - float64(p)*band + bandTop
			if it.kind == iLink {
				// Clip a link to the band, so it doesn't reach the footer.
				t, b := math.Max(local.y, bandTop), math.Min(local.y+local.h, bandTop+band)
				local.y, local.h = t, b-t
			}
			pages[p].body = append(pages[p].body, local)
		}
	}

	l.pages = n
	for i := range pages {
		l.page = i + 1
		l.c = &canvas{}
		if b := d.header; b != nil {
			l.block(b, m.Left, m.Top+b.st.marginsOf(cw)[top], cw, blockOpts{noCollapse: true})
		}
		if b := d.footer; b != nil {
			l.block(b, m.Left, d.size.Height-m.Bottom-footH+b.st.marginsOf(cw)[top], cw, blockOpts{noCollapse: true})
		}
		pages[i].running = l.c.items
	}
	return pages
}
