package layout

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

type boxKind uint8

const (
	kBlock    boxKind = iota // a block-level or atomic inline box: flow, flex, table parts
	kInline                  // an inline element: span, a, strong
	kText                    // text, styled by its parent
	kBreak                   // <br>
	kImage                   // <img>
	kCounter                 // data-pdf="page" or "pages"
	kContents                // display: contents: its children take its place
)

type box struct {
	kind     boxKind
	st       *style
	tag      string
	children []*box
	text     string // kText; kCounter: "page" or "pages"
	img      *Bitmap
	href     string // a link: on the <a> box
	id       string
	colspan  int
	marker   string     // a list item's marker
	src      *html.Node // the element, for LayoutTree
	// blockKids is set on block containers whose children are blocks;
	// otherwise the children are inline content.
	blockKids bool

	// Caches.
	intrinsicDone bool
	minW, maxW    float64
	grid          *tgrid
	gplan         *gridPlan // a grid container's (grid.go)
	// heights caches measured heights, which nested flex items and table
	// cells would otherwise measure again at every level.
	heights []heightMemo

	// Live layout (live.go): the parent style the box was built with,
	// and its frames by constraints.
	parentStyle *style
	live        []liveMemo
	// abs are the absolutely positioned boxes the box lays out after its
	// content (position.go); outer marks a box whose layout depends on
	// an ancestor's height through them, which is never reused.
	abs   []*box
	outer bool
	svg   *svgDoc // an inline <svg> (kImage; svg.go)
	// noRatio: a replaced box without an intrinsic ratio (an <iframe>):
	// a CSS width or height leaves the other size as it is.
	noRatio bool
	// hintW and hintH are a native <img>'s width and height attributes
	// in pixels (0: none), which size it where CSS doesn't, as in a
	// browser, once the picture's own size is known.
	hintW, hintH int
	// pctSt is the style of a box with a percentage height, as the
	// builder made it: live layout resolves it against the parent's
	// definite height each time the parent lays the box out
	// (resolvePct), and st is the result.
	pctSt *style
}

type heightKey struct {
	cw float64
	o  blockOpts
	// st is the box's style: a percentage height resolved against a
	// flexed or stretched parent (pctSt) gives the box another one.
	st *style
}

// heightMemo is a measured height and the constraints it was measured
// with. Boxes keep a few in a slice: maps cost more memory than the
// lookups save.
type heightMemo struct {
	key heightKey
	h   float64
	bl  baselines // relative to the box's top
}

// Document is a parsed HTML Document ready for layout.
type Document struct {
	Opts   *Options
	Fonts  *FontSet
	root   *box
	header *box
	footer *box
	Title  string
	Lang   string
	Size   Size
	margin Margins
	PageBG Rgba
	images map[string]*Bitmap
	err    error
}

// ParseDocument parses an HTML document and its CSS and builds its box
// tree, ready to lay out.
func ParseDocument(src string, opts *Options, fonts *FontSet) (*Document, error) {
	n, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return nil, err
	}
	d := &Document{Opts: opts, Fonts: fonts, images: map[string]*Bitmap{}}
	st := &styler{}
	st.ua.parse(uaCSS)
	var htmlEl *html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "html":
				htmlEl = n
				d.Lang = attr(n, "lang")
			case "style":
				if m := attr(n, "media"); m == "" || mediaApplies(m) {
					st.author.parse(textContent(n))
				}
			case "title":
				if d.Title == "" {
					d.Title = strings.Join(strings.Fields(textContent(n)), " ")
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	// Rule order across sheets is document order.
	for i := range st.author.rules {
		st.author.rules[i].order = i
	}

	d.Size = A4
	if opts.PageSize.Width > 0 && opts.PageSize.Height > 0 {
		d.Size = opts.PageSize
	}
	m := 20 * Millimeter
	d.margin = Margins{m, m, m, m}
	if opts.Margins != nil {
		d.margin = *opts.Margins
	}
	d.pageRule(st.author.page)

	if htmlEl == nil {
		return nil, errNoHTML
	}
	b := &builder{d: d, st: st}
	rootStyle := initialStyle()
	rootStyle.display = dBlock
	d.root = b.element(htmlEl, rootStyle)
	if d.err != nil {
		return nil, d.err
	}
	if d.root == nil {
		d.root = &box{kind: kBlock, st: rootStyle, blockKids: true}
	}
	// The root's and body's backgrounds paint the whole page.
	d.PageBG = d.root.st.bg
	d.root.st.bg = transparent
	for _, c := range d.root.children {
		if c.tag == "body" && !d.PageBG.Visible() {
			d.PageBG = c.st.bg
			c.st.bg = transparent
		}
	}
	return d, nil
}

type pdfError string

func (e pdfError) Error() string { return string(e) }

const errNoHTML = pdfError("pdf: the document has no html element")

// pageRule applies @page size and margin.
func (d *Document) pageRule(decls []decl) {
	for _, dc := range decls {
		v := strings.ToLower(dc.value)
		switch {
		case dc.name == "size":
			d.pageSize(v)
		case strings.HasPrefix(dc.name, "margin-"):
			l, ok := parseLength(v, 12, 12)
			if !ok || l.isAuto() {
				continue
			}
			switch dc.name {
			case "margin-top":
				d.margin.Top = l.of(d.Size.Height)
			case "margin-right":
				d.margin.Right = l.of(d.Size.Width)
			case "margin-bottom":
				d.margin.Bottom = l.of(d.Size.Height)
			case "margin-left":
				d.margin.Left = l.of(d.Size.Width)
			}
		}
	}
}

func (d *Document) pageSize(v string) {
	f := strings.Fields(v)
	landscape := false
	var named *Size
	var dims []float64
	for _, w := range f {
		switch w {
		case "landscape":
			landscape = true
		case "portrait":
		case "a3":
			named = &A3
		case "a4":
			named = &A4
		case "a5":
			named = &A5
		case "letter":
			named = &Letter
		case "legal":
			named = &Legal
		default:
			if l, ok := parseLength(w, 12, 12); ok && l.fixed() && l.v > 0 {
				dims = append(dims, l.v)
			}
		}
	}
	switch {
	case named != nil:
		d.Size = *named
	case len(dims) == 1:
		d.Size = Size{dims[0], dims[0]}
	case len(dims) == 2:
		d.Size = Size{dims[0], dims[1]}
	}
	if landscape {
		d.Size = d.Size.Landscape()
	}
}

func textContent(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

type builder struct {
	d  *Document
	st *styler
	// live, if not nil, keeps boxes between builds; force counts the
	// elements being rebuilt with their whole subtree.
	live  *Live
	force int
}

// element builds the box of an element and its content, or returns nil
// for an element that isn't rendered.
func (b *builder) element(n *html.Node, parent *style) *box {
	lv := b.live
	if lv == nil {
		return b.build(n, parent)
	}
	if b.force == 0 {
		if bx, ok := lv.reuse(n, parent); ok {
			return bx
		}
	}
	all := lv.rebuildAll(n)
	if all {
		b.force++
	}
	bx := b.build(n, parent)
	if all {
		b.force--
	}
	if bx != nil {
		bx.parentStyle = parent
	}
	lv.boxes[n] = bx
	return bx
}

func (b *builder) build(n *html.Node, parent *style) *box {
	st := b.st.compute(n, parent)
	if st.display == dNone {
		return nil
	}

	if b.live != nil && st.outOfFlow() && st.isInlineLevel() {
		st = b.blockified(st) // absolute boxes are blocks
	}
	bx := &box{st: st, tag: n.Data, id: attr(n, "id"), src: n}
	switch role := attr(n, "data-pdf"); role {
	case "header", "footer":
		if parentElement(n) != nil && !b.inRunning(n) {
			if st.isInlineLevel() {
				st = b.blockified(st)
				bx.st = st
			}
			bx.kind = kBlock
			b.children(bx, n)
			if role == "header" && b.d.header == nil {
				b.d.header = bx
			} else if role == "footer" && b.d.footer == nil {
				b.d.footer = bx
			}
			return nil
		}
	case "page", "pages":
		return &box{kind: kCounter, st: st, text: role}
	}
	switch n.Data {
	case "br":
		return &box{kind: kBreak, st: st}
	case "svg":
		if b.live != nil {
			// A replaced box, as an image: its shapes are drawn in it.
			w, h := svgSize(n)
			bx.kind = kImage
			bx.img = &Bitmap{W: w, H: h}
			bx.svg = b.svg(n, st)
			return bx
		}
	case "iframe":
		if b.live != nil {
			// A native web view (Tern Native): a replaced box of 300 by
			// 150 pixels unless its attributes or CSS say otherwise, with
			// no ratio of its own, as in browsers.
			w, h := attrPixels(n, "width"), attrPixels(n, "height")
			if w == 0 {
				w = 300
			}
			if h == 0 {
				h = 150
			}
			bx.kind = kImage
			bx.img = &Bitmap{W: w, H: h}
			bx.noRatio = true
			return bx
		}
	case "img":
		if b.live != nil {
			// A native view loads the image itself: until it reports the
			// picture's size (Live.Natural), the width and height
			// attributes are its size, or CSS gives one.
			bx.kind = kImage
			bx.hintW, bx.hintH = attrPixels(n, "width"), attrPixels(n, "height")
			bx.img = &Bitmap{W: bx.hintW, H: bx.hintH}
			if ns, ok := b.live.natural[n]; ok && ns.src == attr(n, "src") {
				bx.img = &Bitmap{W: ns.w, H: ns.h}
			}
			return bx
		}
		src := attr(n, "src")
		img, err := b.d.image(src)
		if err != nil {
			if b.d.err == nil {
				b.d.err = err
			}
			return nil
		}
		bx.kind = kImage
		bx.img = img
		return bx
	case "a":
		bx.href = attr(n, "href")
	case "td", "th":
		bx.colspan = 1
		if v, err := strconv.Atoi(attr(n, "colspan")); err == nil && v > 1 {
			bx.colspan = min(v, 1000)
		}
	}
	if st.display == dContents && parentElement(n) != nil {
		// No box of its own: the parent takes its children (children).
		bx.kind = kContents
		b.children(bx, n)
		return bx
	}
	if st.display == dInline {
		bx.kind = kInline
	} else {
		bx.kind = kBlock
	}
	b.children(bx, n)
	if bx.kind == kInline {
		// An inline element holding blocks is laid out as a block.
		for _, c := range bx.children {
			if isBlockLevel(c) {
				bx.kind = kBlock
				// A copy: computed styles are shared (live layout).
				cp := *st
				cp.display = dBlock
				st = &cp
				bx.st = st
				b.normalize(bx)
				break
			}
		}
	}
	if st.display == dListItem {
		bx.marker = listMarker(n, st)
	}
	return bx
}

// inRunning reports whether n is inside a header or footer.
func (b *builder) inRunning(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if r := attr(p, "data-pdf"); r == "header" || r == "footer" {
			return true
		}
	}
	return false
}

func isBlockLevel(c *box) bool {
	return (c.kind == kBlock || c.kind == kImage) && !c.st.isInlineLevel()
}

func (b *builder) children(bx *box, n *html.Node) {
	pseudo := b.live != nil && len(b.st.author.pseudo) > 0
	if pseudo {
		b.generated(bx, n, "before")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.ElementNode:
			if cb := b.element(c, bx.st); cb != nil {
				if cb.kind == kContents {
					bx.children = append(bx.children, cb.children...)
					bx.abs = append(bx.abs, cb.abs...)
					continue
				}
				if b.live != nil && cb.st.outOfFlow() && cb.kind != kText {
					bx.abs = append(bx.abs, cb)
					continue
				}
				bx.children = append(bx.children, cb)
			}
		case html.TextNode:
			if c.Data != "" {
				bx.children = append(bx.children, &box{kind: kText, st: bx.st, text: transform(c.Data, bx.st.transform)})
			}
		}
	}
	if pseudo {
		b.generated(bx, n, "after")
	}
	if bx.kind == kBlock {
		b.normalize(bx)
	}
	if b.live != nil {
		hoist(bx, bx.children)
	}
}

// hoist gives bx the absolute boxes of its inline content: inline
// elements have no frame to lay them out in.
func hoist(bx *box, kids []*box) {
	for _, c := range kids {
		switch {
		case c.kind == kInline:
			bx.abs = append(bx.abs, c.abs...)
		case c.kind == kBlock && c.src == nil:
			hoist(bx, c.children) // an anonymous block
		}
	}
}

// normalize makes a block container's children all blocks or all inline
// content, wrapping runs of inline content in anonymous blocks. Flex
// and grid items and table parts are blocks.
func (b *builder) normalize(bx *box) {
	st := bx.st
	inTable := st.display == dTable || st.display == dTableRowGroup || st.display == dTableHeaderGroup ||
		st.display == dTableFooterGroup || st.display == dTableRow
	needBlocks := st.isFlex() || st.isGrid() || inTable
	if !needBlocks {
		for _, c := range bx.children {
			if isBlockLevel(c) {
				needBlocks = true
				break
			}
		}
	}
	if !needBlocks {
		bx.blockKids = false
		return
	}
	bx.blockKids = true
	var out, run []*box
	flush := func() {
		if len(run) == 0 {
			return
		}
		if !inTable && !allSpace(run) {
			anon := &box{kind: kBlock, st: b.anonStyle(st), tag: ""}
			anon.children = run
			out = append(out, anon)
		}
		run = nil
	}
	for _, c := range bx.children {
		if (st.isFlex() || st.isGrid()) && c.kind != kText && c.kind != kBreak {
			// Flex and grid items are blocks, whatever their display.
			flush()
			if c.kind == kInline || c.st.isInlineLevel() {
				c.st = b.blockified(c.st)
				if c.kind == kInline {
					c.kind = kBlock
					b.normalize(c)
				}
			}
			out = append(out, c)
			continue
		}
		if isBlockLevel(c) {
			flush()
			out = append(out, c)
			continue
		}
		run = append(run, c)
	}
	flush()
	bx.children = out
}

// blockified is st as a block: a flex item's. Live layout shares one copy
// per style: styles are large, and a list's items have the same.
func (b *builder) blockified(st *style) *style {
	if b.live == nil {
		return blockified(st)
	}
	return b.live.derived(&b.live.blocked, st, blockified)
}

// anonStyle is anonStyle, shared per parent style in live layout.
func (b *builder) anonStyle(parent *style) *style {
	if b.live == nil {
		return anonStyle(parent)
	}
	return b.live.derived(&b.live.anon, parent, anonStyle)
}

func blockified(st *style) *style {
	c := *st
	switch st.display {
	case dInlineFlex:
		c.display = dFlex
	case dInlineGrid:
		c.display = dGrid
	case dGrid:
	default:
		c.display = dBlock
	}
	return &c
}

// anonStyle is the style of an anonymous block: inherited properties only.
func anonStyle(parent *style) *style {
	s := inherit(parent)
	s.display = dBlock
	return s
}

func allSpace(run []*box) bool {
	for _, c := range run {
		if c.kind != kText || strings.TrimLeft(c.text, " \t\n\r\f") != "" {
			return false
		}
	}
	return true
}

func transform(s, t string) string {
	switch t {
	case "uppercase":
		return strings.ToUpper(s)
	case "lowercase":
		return strings.ToLower(s)
	case "capitalize":
		var b strings.Builder
		start := true
		for _, r := range s {
			if start && unicode.IsLetter(r) {
				r = unicode.ToTitle(r)
			}
			start = unicode.IsSpace(r)
			b.WriteRune(r)
		}
		return b.String()
	}
	return s
}

// listMarker returns the marker of a list item: its number in an <ol>, a
// bullet in a <ul>.
func listMarker(n *html.Node, st *style) string {
	if st.listType == "none" {
		return ""
	}
	i := 1
	if p := parentElement(n); p != nil && p.Data == "ol" {
		if v, err := strconv.Atoi(attr(p, "start")); err == nil {
			i = v
		}
	}
	for s := prevElement(n); s != nil; s = prevElement(s) {
		if s.Data == "li" {
			i++
		}
	}
	if v, err := strconv.Atoi(attr(n, "value")); err == nil {
		i = v
	}
	switch st.listType {
	case "disc":
		return "•"
	case "circle":
		return "◦"
	case "square":
		return "▪"
	case "decimal":
		return strconv.Itoa(i) + "."
	case "decimal-leading-zero":
		if i >= 0 && i < 10 {
			return "0" + strconv.Itoa(i) + "."
		}
		return strconv.Itoa(i) + "."
	case "lower-alpha", "lower-latin":
		return alpha(i, 'a') + "."
	case "upper-alpha", "upper-latin":
		return alpha(i, 'A') + "."
	case "lower-roman":
		return strings.ToLower(roman(i)) + "."
	case "upper-roman":
		return roman(i) + "."
	}
	return "•"
}

func alpha(i int, base rune) string {
	if i <= 0 {
		return strconv.Itoa(i)
	}
	var out []rune
	for i > 0 {
		i--
		out = append([]rune{base + rune(i%26)}, out...)
		i /= 26
	}
	return string(out)
}

func roman(i int) string {
	if i <= 0 || i >= 4000 {
		return strconv.Itoa(i)
	}
	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for k, v := range vals {
		for i >= v {
			b.WriteString(syms[k])
			i -= v
		}
	}
	return b.String()
}

// attrPixels reads a width or height attribute, in pixels; 0 if absent.
func attrPixels(n *html.Node, name string) int {
	v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(attr(n, name)), "px"), 64)
	if err != nil || v < 0 || v > 1e6 {
		return 0
	}
	return int(math.Round(v))
}

// generated adds n's ::before or ::after (el) to bx, in live layout: a
// box without an element, so its background and text are drawn in its
// element's view (a tab's underline, a check mark).
func (b *builder) generated(bx *box, n *html.Node, el string) {
	if n.Type != html.ElementNode || n.Data == "input" || n.Data == "select" || n.Data == "textarea" || n.Data == "img" || n.Data == "iframe" {
		return
	}
	st, text, ok := b.st.computePseudo(n, bx.st, el)
	if !ok {
		return
	}
	if st.outOfFlow() && st.isInlineLevel() {
		st = b.blockified(st)
	}
	g := &box{st: st, kind: kInline}
	if st.display != dInline {
		g.kind = kBlock
	}
	if text != "" {
		g.children = []*box{{kind: kText, st: st, text: transform(text, st.transform)}}
	}
	if g.kind == kBlock {
		b.normalize(g)
	}
	if st.outOfFlow() {
		bx.abs = append(bx.abs, g)
		return
	}
	bx.children = append(bx.children, g)
}
