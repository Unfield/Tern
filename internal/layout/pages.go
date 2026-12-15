package layout

import "math"

// Page is what one Page shows, in Page coordinates (points from the top
// left).
//
// Pages are where layout ends and output begins: parseDocument and layout
// (box.go, style.go, layout.go, inline.go, flex.go, table.go, pages.go)
// turn HTML and CSS into pages of items, and know nothing of PDF.
// write and paint (writer.go, paint.go, subset.go) turn the items into a
// PDF file. Another target, such as a native view, would draw the same
// items.
type Page struct {
	Running []Item // header and footer
	Body    []Item
	// The body is clipped to the band from ClipTop to ClipBottom.
	ClipTop, ClipBottom float64
}

// Paginate lays the document out into pages.
func (d *Document) Paginate() []Page {
	l := &layouter{d: d, faces: map[*style]*Face{}, c: &canvas{discard: true}}
	m := d.margin
	cw := math.Max(1, d.Size.Width-m.Left-m.Right)

	// Headers and footers take their height from the top and bottom of
	// the body; they are measured as they look on the first page.
	l.page, l.pages = 1, 1
	runningHeight := func(b *box) float64 {
		if b == nil {
			return 0
		}
		mg := b.st.marginsOf(cw)
		return mg[Top] + l.measure(func() float64 { return l.block(b, m.Left, 0, cw, blockOpts{noCollapse: true}) }) + mg[Bottom]
	}
	headH, footH := runningHeight(d.header), runningHeight(d.footer)
	band := math.Max(d.Size.Height-m.Top-m.Bottom-headH-footH, 36)
	bandTop := m.Top + headH

	l.c = &canvas{band: band}
	l.page, l.pages = 0, 0
	rm := d.root.st.marginsOf(cw)
	total := rm[Top] + l.block(d.root, m.Left, rm[Top], cw, blockOpts{noCollapse: true}) + rm[Bottom]
	body := l.c.items

	pageOf := func(y float64) int { return max(0, int(math.Floor((y+eps)/band))) }
	n := pageOf(total - 2*eps)
	for _, it := range body {
		switch it.Kind {
		case IText, IAnchor:
			n = max(n, pageOf(it.Y))
		default:
			n = max(n, pageOf(it.Y+it.H-2*eps))
		}
	}
	n++
	pages := make([]Page, n)
	for i := range pages {
		pages[i].ClipTop, pages[i].ClipBottom = bandTop, bandTop+band
	}
	for _, it := range body {
		first, last := pageOf(it.Y), pageOf(it.Y)
		switch it.Kind {
		case IBox, ILink:
			last = pageOf(it.Y + it.H - 2*eps)
		}
		for p := first; p <= last && p < n; p++ {
			local := it
			local.Y = it.Y - float64(p)*band + bandTop
			if it.Kind == ILink {
				// Clip a link to the band, so it doesn't reach the footer.
				t, b := math.Max(local.Y, bandTop), math.Min(local.Y+local.H, bandTop+band)
				local.Y, local.H = t, b-t
			}
			pages[p].Body = append(pages[p].Body, local)
		}
	}

	l.pages = n
	for i := range pages {
		l.page = i + 1
		l.c = &canvas{}
		if b := d.header; b != nil {
			l.block(b, m.Left, m.Top+b.st.marginsOf(cw)[Top], cw, blockOpts{noCollapse: true})
		}
		if b := d.footer; b != nil {
			l.block(b, m.Left, d.Size.Height-m.Bottom-footH+b.st.marginsOf(cw)[Top], cw, blockOpts{noCollapse: true})
		}
		pages[i].Running = l.c.items
	}
	return pages
}
