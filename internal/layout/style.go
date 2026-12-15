package layout

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

type display uint8

const (
	dBlock display = iota
	dInline
	dInlineBlock
	dFlex
	dInlineFlex
	dListItem
	dTable
	dTableRowGroup
	dTableHeaderGroup
	dTableFooterGroup
	dTableRow
	dTableCell
	dTableCaption
	dNone
)

var displays = map[string]display{
	"block": dBlock, "inline": dInline, "inline-block": dInlineBlock, "flex": dFlex, "inline-flex": dInlineFlex,
	"list-item": dListItem, "table": dTable, "inline-table": dTable, "table-row-group": dTableRowGroup,
	"table-header-group": dTableHeaderGroup, "table-footer-group": dTableFooterGroup, "table-row": dTableRow,
	"table-cell": dTableCell, "table-caption": dTableCaption, "none": dNone,
	// Not laid out as such; their children flow as blocks.
	"grid": dBlock, "inline-grid": dInlineBlock, "flow-root": dBlock, "contents": dBlock,
	"table-column": dNone, "table-column-group": dNone,
}

// BorderSide is one side of a border.
type BorderSide struct {
	Width    float64
	Style    string // solid, dashed, dotted, or "" for none
	Color    Rgba
	colorSet bool // false means currentcolor
}

// Visible reports whether the border is drawn.
func (b BorderSide) Visible() bool { return b.Style != "" && b.Width > 0 }

// used returns the border's color, given the element's text color.
func (b BorderSide) used(text Rgba) Rgba {
	if b.colorSet {
		return b.Color
	}
	return text
}

type lineHeight struct {
	v      float64
	factor bool // v multiplies the font size
}

// style is an element's computed style, in points.
type style struct {
	// Inherited.
	families      []string
	fontSize      float64
	weight        int
	italic        bool
	color         Rgba
	lineHeight    lineHeight
	textAlign     string // left, right, center, justify
	whiteSpace    string // normal, nowrap, pre, pre-wrap, pre-line
	transform     string // uppercase, lowercase, capitalize
	listType      string
	listInside    bool
	collapse      bool    // border-collapse
	spacing       float64 // border-spacing
	letterSpacing float64
	vars          map[string]string
	hidden        bool // visibility: hidden

	// Not inherited.
	display                                  display
	decoration                               string // underline, line-through
	margin, padding                          [4]length
	border                                   [4]BorderSide
	radius                                   [4]float64 // tl, tr, br, bl
	width, height                            length
	minWidth, maxWidth, minHeight, maxHeight length
	borderBox                                bool
	bg                                       Rgba
	direction                                string // row, column (flex)
	wrap                                     bool
	justify, alignItems, alignSelf           string
	rowGap, colGap                           length
	grow, shrink                             float64
	basis                                    length
	breakBefore, breakAfter                  bool
	avoidBreakInside                         bool
	valign                                   string
	textIndent                               length
	// overflowX and overflowY are visible, hidden, clip, auto or scroll.
	// Pages ignore them; native views clip and scroll.
	overflowX, overflowY string
	opacity              float64
	// objectFit is an image's object-fit; native views use it.
	objectFit string
}

// Sides index margin, padding and border.
const (
	Top = iota
	Right
	Bottom
	Left
)

func initialStyle() *style {
	s := &style{
		families:   []string{DefaultFamily},
		fontSize:   12,
		weight:     400,
		color:      Rgba{0, 0, 0, 1},
		lineHeight: lineHeight{v: 0}, // normal
		textAlign:  "left",
		whiteSpace: "normal",
		listType:   "disc",
		display:    dInline,
		maxWidth:   length{v: -1},
		maxHeight:  length{v: -1},
		direction:  "row",
		justify:    "flex-start",
		alignItems: "stretch",
		alignSelf:  "auto",
		shrink:     1,
		valign:     "baseline",
		overflowX:  "visible",
		overflowY:  "visible",
		opacity:    1,
	}
	for i := range s.margin {
		s.margin[i], s.padding[i] = pt(0), pt(0)
	}
	s.rowGap, s.colGap = pt(0), pt(0)
	s.minWidth, s.minHeight = auto, auto
	return s
}

// inherit returns a style with parent's inherited properties and the
// initial values of the others.
func inherit(parent *style) *style {
	s := initialStyle()
	s.families, s.fontSize, s.weight, s.italic = parent.families, parent.fontSize, parent.weight, parent.italic
	s.color, s.lineHeight, s.textAlign, s.whiteSpace = parent.color, parent.lineHeight, parent.textAlign, parent.whiteSpace
	s.transform, s.listType, s.listInside = parent.transform, parent.listType, parent.listInside
	s.collapse, s.spacing, s.letterSpacing, s.vars, s.hidden = parent.collapse, parent.spacing, parent.letterSpacing, parent.vars, parent.hidden
	// Decorations aren't inherited, but they are drawn under the text of
	// descendants, which comes to the same here.
	s.decoration = parent.decoration
	return s
}

// lineHeightPt is the used line height.
func (s *style) lineHeightPt(f *Face) float64 {
	switch {
	case s.lineHeight.factor:
		return s.lineHeight.v * s.fontSize
	case s.lineHeight.v > 0:
		return s.lineHeight.v
	}
	return (f.Ascent + f.Descent + f.lineGap) * s.fontSize
}

func (s *style) maxW() (length, bool) { return s.maxWidth, s.maxWidth.v >= 0 || s.maxWidth.u == uPct }
func (s *style) maxH() (length, bool) {
	return s.maxHeight, s.maxHeight.v >= 0 || s.maxHeight.u == uPct
}

func (s *style) isInlineLevel() bool {
	return s.display == dInline || s.display == dInlineBlock || s.display == dInlineFlex
}

func (s *style) isFlex() bool { return s.display == dFlex || s.display == dInlineFlex }

// The cascade.

type styler struct {
	ua, author stylesheet
	rootFont   float64
	// viewport, in points, resolves vw and vh; zero leaves them unknown.
	viewport Size
	// cache, if not nil, keeps computed styles between layouts of a live
	// tree (LayoutTree): an element whose parent style and attributes are
	// the same gets the same style.
	cache map[*html.Node]cachedStyle
	// shared, if not nil, shares computed styles between elements with
	// the same parent style and attributes: with no selector that looks
	// at siblings, they match the same rules (their ancestors' styles
	// are shared too, so their tags and attributes are the same).
	shared map[sharedKey]*style
}

type sharedKey struct {
	parent *style
	attrs  string
}

type cachedStyle struct {
	parent *style
	attrs  string
	st     *style
}

type matched struct {
	prio  int // 0 user agent, 1 presentational hints, 2 author, 3 inline, then important ones
	spec  int
	order int
	d     decl
}

func (st *styler) compute(n *html.Node, parent *style) *style {
	if st.cache == nil {
		return st.computeStyle(n, parent)
	}
	var sig strings.Builder
	sig.WriteString(n.Data)
	for _, a := range n.Attr {
		sig.WriteByte(0)
		sig.WriteString(a.Key)
		sig.WriteByte('=')
		sig.WriteString(a.Val)
	}
	if c, ok := st.cache[n]; ok && c.parent == parent && c.attrs == sig.String() {
		if n.Data == "html" {
			st.rootFont = c.st.fontSize
		}
		return c.st
	}
	key := sig.String()
	if st.shared != nil {
		if s, ok := st.shared[sharedKey{parent, key}]; ok {
			if n.Data == "html" {
				st.rootFont = s.fontSize
			}
			st.cache[n] = cachedStyle{parent, key, s}
			return s
		}
	}
	s := st.computeStyle(n, parent)
	st.cache[n] = cachedStyle{parent, key, s}
	if st.shared != nil {
		if len(st.shared) > 1<<14 {
			clear(st.shared)
		}
		st.shared[sharedKey{parent, key}] = s
	}
	return s
}

func (st *styler) computeStyle(n *html.Node, parent *style) *style {
	s := inherit(parent)
	var ds []matched
	add := func(prio int, sheet *stylesheet) {
		for _, r := range sheet.rules {
			if !r.sel.matches(n) {
				continue
			}
			for _, d := range r.decls {
				p := prio
				if d.important && prio > 0 {
					p += 10
				}
				ds = append(ds, matched{p, r.spec, r.order, d})
			}
		}
	}
	add(0, &st.ua)
	for _, d := range hints(n) {
		ds = append(ds, matched{prio: 1, d: d})
	}
	add(2, &st.author)
	if v, ok := attrOK(n, "style"); ok {
		for i, d := range parseDecls(v) {
			p := 3
			if d.important {
				p = 13
			}
			ds = append(ds, matched{p, 0, i, d})
		}
	}
	slices.SortStableFunc(ds, func(a, b matched) int {
		if c := cmp.Compare(a.prio, b.prio); c != 0 {
			return c
		}
		if c := cmp.Compare(a.spec, b.spec); c != 0 {
			return c
		}
		return cmp.Compare(a.order, b.order)
	})

	// Custom properties first, then var() in the rest, then the font
	// size that em units refer to, then everything else.
	var own map[string]string
	for _, m := range ds {
		if strings.HasPrefix(m.d.name, "--") {
			if own == nil {
				own = make(map[string]string, len(parent.vars)+4)
				for k, v := range parent.vars {
					own[k] = v
				}
			}
			own[m.d.name] = m.d.value
		}
	}
	if own != nil {
		s.vars = own
	}
	var rest []decl
	for _, m := range ds {
		d := m.d
		if strings.HasPrefix(d.name, "--") {
			continue
		}
		if strings.Contains(d.value, "var(") {
			v, ok := resolveVars(d.value, s.vars, 0)
			if !ok {
				continue
			}
			// A var() can hold a shorthand's value.
			rest = append(rest, expand(d.name, strings.Join(strings.Fields(v), " "))...)
			continue
		}
		rest = append(rest, d)
	}
	for _, d := range rest {
		if d.name == "font-size" {
			s.applyFontSize(d.value, parent, st.rootFont)
		}
	}
	if n.Data == "html" {
		st.rootFont = s.fontSize
	}
	for _, d := range rest {
		if d.name != "font-size" {
			if st.viewport.Width > 0 {
				d.value = viewportUnits(d.value, st.viewport)
			}
			s.apply(d.name, d.value, parent, st.rootFont)
		}
	}
	return s
}

var viewportUnit = regexp.MustCompile(`(-?\d*\.?\d+)(?:d|s|l)?(vw|vh|vmin|vmax)\b`)

// viewportUnits turns vw, vh, vmin and vmax (and their dvh, svh, lvh
// forms) into points of the viewport.
func viewportUnits(v string, vp Size) string {
	if !strings.Contains(v, "v") {
		return v
	}
	return viewportUnit.ReplaceAllStringFunc(v, func(m string) string {
		p := viewportUnit.FindStringSubmatch(m)
		n, err := strconv.ParseFloat(p[1], 64)
		if err != nil {
			return m
		}
		base := vp.Width
		switch p[2] {
		case "vh":
			base = vp.Height
		case "vmin":
			base = min(vp.Width, vp.Height)
		case "vmax":
			base = max(vp.Width, vp.Height)
		}
		return strconv.FormatFloat(n*base/100, 'f', -1, 64) + "pt"
	})
}

// resolveVars substitutes var(--name, fallback) references.
func resolveVars(v string, vars map[string]string, depth int) (string, bool) {
	if depth > 8 {
		return "", false
	}
	for {
		i := strings.Index(v, "var(")
		if i < 0 {
			return v, true
		}
		end := matchParen(v, i+3)
		if end < 0 {
			return "", false
		}
		name, fallback, hasFallback := strings.Cut(v[i+4:end], ",")
		name = strings.TrimSpace(name)
		val, ok := vars[name]
		if !ok {
			if !hasFallback {
				return "", false
			}
			val = strings.TrimSpace(fallback)
		}
		val, ok = resolveVars(val, vars, depth+1)
		if !ok {
			return "", false
		}
		v = v[:i] + val + v[end+1:]
	}
}

// hints turns presentational attributes into declarations.
func hints(n *html.Node) []decl {
	var out []decl
	switch n.Data {
	case "img", "table", "td", "th", "col":
		for _, a := range []string{"width", "height"} {
			if v, ok := attrOK(n, a); ok && v != "" {
				if isNumber(v) {
					v += "px"
				}
				out = append(out, decl{name: a, value: v})
			}
		}
	}
	switch n.Data {
	case "td", "th", "tr", "table":
		if v := attr(n, "bgcolor"); v != "" {
			out = append(out, decl{name: "background-color", value: v})
		}
		if v := attr(n, "align"); v != "" && n.Data != "table" {
			out = append(out, decl{name: "text-align", value: strings.ToLower(v)})
		}
		if v := attr(n, "valign"); v != "" {
			out = append(out, decl{name: "vertical-align", value: strings.ToLower(v)})
		}
	}
	if n.Data == "table" {
		if v := attr(n, "cellspacing"); isNumber(v) {
			out = append(out, decl{name: "border-spacing", value: v + "px"})
		}
		if v := attr(n, "border"); isNumber(v) && v != "0" {
			out = append(out, expand("border", v+"px solid gray")...)
		}
	}
	if n.Data == "td" || n.Data == "th" {
		for p := n.Parent; p != nil; p = p.Parent {
			if p.Type == html.ElementNode && p.Data == "table" {
				if v := attr(p, "cellpadding"); isNumber(v) {
					out = append(out, expand("padding", v+"px")...)
				}
				if v := attr(p, "border"); isNumber(v) && v != "0" {
					out = append(out, expand("border", "1px solid gray")...)
				}
				break
			}
		}
	}
	if n.Data == "ol" || n.Data == "ul" {
		switch attr(n, "type") {
		case "1":
			out = append(out, decl{name: "list-style-type", value: "decimal"})
		case "a":
			out = append(out, decl{name: "list-style-type", value: "lower-alpha"})
		case "A":
			out = append(out, decl{name: "list-style-type", value: "upper-alpha"})
		case "i":
			out = append(out, decl{name: "list-style-type", value: "lower-roman"})
		case "I":
			out = append(out, decl{name: "list-style-type", value: "upper-roman"})
		}
	}
	if n.Data == "font" {
		if v := attr(n, "color"); v != "" {
			out = append(out, decl{name: "color", value: v})
		}
	}
	return out
}

var fontSizes = map[string]float64{
	"xx-small": 9, "x-small": 10, "small": 13, "medium": 16, "large": 18, "x-large": 24, "xx-large": 32, "xxx-large": 48,
}

func (s *style) applyFontSize(v string, parent *style, rem float64) {
	v = strings.ToLower(v)
	switch v {
	case "inherit", "unset":
		s.fontSize = parent.fontSize
		return
	case "initial":
		s.fontSize = 12
		return
	case "smaller":
		s.fontSize = parent.fontSize / 1.2
		return
	case "larger":
		s.fontSize = parent.fontSize * 1.2
		return
	}
	if px, ok := fontSizes[v]; ok {
		s.fontSize = px * pxToPt
		return
	}
	if rem == 0 {
		rem = parent.fontSize
	}
	l, ok := parseLength(v, parent.fontSize, rem)
	if !ok || l.isAuto() {
		return
	}
	if size := l.of(parent.fontSize); size >= 0 {
		s.fontSize = size
	}
}

// apply sets one property. Values it doesn't understand are ignored, as
// browsers ignore invalid declarations.
func (s *style) apply(name, v string, parent *style, rem float64) {
	lower := strings.ToLower(v)
	if lower == "inherit" || lower == "initial" || lower == "unset" || lower == "revert" {
		src := parent
		if lower == "initial" || (lower != "inherit" && !inheritedProp[name]) {
			src = initialStyle()
		}
		s.copyProp(name, src)
		return
	}
	em := s.fontSize
	if rem == 0 {
		rem = em
	}
	lengthOf := func(v string) (length, bool) { return parseLength(v, em, rem) }
	side := -1
	for i, sd := range []string{"top", "right", "bottom", "left"} {
		if strings.HasSuffix(name, "-"+sd) || strings.Contains(name, "-"+sd+"-") {
			side = i
		}
	}
	switch {
	case strings.HasPrefix(name, "margin-") && side >= 0:
		if l, ok := lengthOf(v); ok {
			s.margin[side] = l
		}
		return
	case strings.HasPrefix(name, "padding-") && side >= 0:
		if l, ok := lengthOf(v); ok && !l.isAuto() && l.v >= 0 {
			s.padding[side] = l
		}
		return
	case strings.HasPrefix(name, "border-") && strings.HasSuffix(name, "-radius") && side >= 0:
		if l, ok := lengthOf(strings.Fields(v + " ")[0]); ok && l.fixed() && l.v >= 0 {
			// Corner order: top-left, top-right, bottom-right, bottom-left.
			corner := map[string]int{"border-top-left-radius": 0, "border-top-right-radius": 1, "border-bottom-right-radius": 2, "border-bottom-left-radius": 3}[name]
			s.radius[corner] = l.v
		}
		return
	case strings.HasPrefix(name, "border-") && side >= 0:
		b := &s.border[side]
		switch {
		case strings.HasSuffix(name, "-width"):
			switch lower {
			case "thin":
				b.Width = 0.75
			case "medium":
				b.Width = 2.25
			case "thick":
				b.Width = 3.75
			default:
				if l, ok := lengthOf(v); ok && l.fixed() && l.v >= 0 {
					b.Width = l.v
				}
			}
		case strings.HasSuffix(name, "-style"):
			switch lower {
			case "none", "hidden":
				b.Style = ""
			case "dashed", "dotted":
				b.Style = lower
			default:
				if borderStyles[lower] {
					b.Style = "solid"
				}
			}
		case strings.HasSuffix(name, "-color"):
			if lower == "currentcolor" {
				b.Color, b.colorSet = Rgba{}, false
			} else if c, ok := parseColor(v, s.color); ok {
				b.Color, b.colorSet = c, true
			}
		}
		return
	}
	switch name {
	case "display":
		if d, ok := displays[lower]; ok {
			s.display = d
		} else if strings.HasPrefix(lower, "inline") {
			s.display = dInline
		}
	case "color":
		if c, ok := parseColor(v, parent.color); ok {
			s.color = c
		}
	case "background-color":
		if c, ok := parseColor(v, s.color); ok {
			s.bg = c
		}
	case "font-family":
		var fams []string
		for _, f := range splitOutside(v, ',') {
			f = strings.Trim(strings.TrimSpace(f), `"'`)
			if f != "" {
				fams = append(fams, f)
			}
		}
		if len(fams) > 0 {
			s.families = fams
		}
	case "font-weight":
		switch lower {
		case "normal":
			s.weight = 400
		case "bold":
			s.weight = 700
		case "bolder":
			s.weight = min(900, max(700, parent.weight+300))
		case "lighter":
			s.weight = max(100, parent.weight-300)
		default:
			if w, err := strconv.Atoi(lower); err == nil && w >= 1 && w <= 1000 {
				s.weight = w
			}
		}
	case "font-style":
		s.italic = lower == "italic" || strings.HasPrefix(lower, "oblique")
	case "line-height":
		if lower == "normal" {
			s.lineHeight = lineHeight{}
		} else if f, err := strconv.ParseFloat(lower, 64); err == nil && f >= 0 {
			s.lineHeight = lineHeight{v: f, factor: true}
		} else if l, ok := lengthOf(v); ok && !l.isAuto() {
			s.lineHeight = lineHeight{v: l.of(s.fontSize)}
		}
	case "text-align":
		switch lower {
		case "left", "start", "-webkit-left":
			s.textAlign = "left"
		case "right", "end", "-webkit-right":
			s.textAlign = "right"
		case "center", "-webkit-center":
			s.textAlign = "center"
		case "justify":
			s.textAlign = "justify"
		}
	case "text-decoration-line":
		if lower == "none" {
			s.decoration = ""
		} else {
			s.decoration = lower
		}
	case "text-transform":
		if lower == "none" {
			s.transform = ""
		} else {
			s.transform = lower
		}
	case "white-space":
		switch lower {
		case "normal", "nowrap", "pre", "pre-wrap", "pre-line":
			s.whiteSpace = lower
		case "break-spaces":
			s.whiteSpace = "pre-wrap"
		}
	case "letter-spacing":
		if lower == "normal" {
			s.letterSpacing = 0
		} else if l, ok := lengthOf(v); ok && l.fixed() {
			s.letterSpacing = l.v
		}
	case "list-style-type":
		if listStyles[lower] {
			s.listType = lower
		}
	case "list-style-position":
		s.listInside = lower == "inside"
	case "border-collapse":
		s.collapse = lower == "collapse"
	case "border-spacing":
		if l, ok := lengthOf(strings.Fields(v + " ")[0]); ok && l.fixed() {
			s.spacing = l.v
		}
	case "visibility":
		s.hidden = lower == "hidden" || lower == "collapse"
	case "width":
		if l, ok := lengthOf(v); ok {
			s.width = l
		} else if lower == "fit-content" || lower == "max-content" || lower == "min-content" {
			s.width = auto
		}
	case "height":
		if l, ok := lengthOf(v); ok {
			s.height = l
		}
	case "min-width":
		if l, ok := lengthOf(v); ok {
			s.minWidth = l
		}
	case "min-height":
		if l, ok := lengthOf(v); ok {
			s.minHeight = l
		}
	case "max-width":
		if lower == "none" {
			s.maxWidth = length{v: -1}
		} else if l, ok := lengthOf(v); ok && !l.isAuto() {
			s.maxWidth = l
		}
	case "max-height":
		if lower == "none" {
			s.maxHeight = length{v: -1}
		} else if l, ok := lengthOf(v); ok && !l.isAuto() {
			s.maxHeight = l
		}
	case "box-sizing":
		s.borderBox = lower == "border-box"
	case "flex-direction":
		if strings.HasPrefix(lower, "column") {
			s.direction = "column"
		} else {
			s.direction = "row"
		}
	case "flex-wrap":
		s.wrap = strings.HasPrefix(lower, "wrap")
	case "justify-content":
		s.justify = strings.TrimPrefix(strings.TrimPrefix(lower, "safe "), "unsafe ")
	case "align-items":
		s.alignItems = lower
	case "align-self":
		s.alignSelf = lower
	case "row-gap":
		if l, ok := lengthOf(v); ok && !l.isAuto() {
			s.rowGap = l
		} else if lower == "normal" {
			s.rowGap = pt(0)
		}
	case "column-gap":
		if l, ok := lengthOf(v); ok && !l.isAuto() {
			s.colGap = l
		} else if lower == "normal" {
			s.colGap = pt(0)
		}
	case "flex-grow":
		if f, err := strconv.ParseFloat(lower, 64); err == nil && f >= 0 {
			s.grow = f
		}
	case "flex-shrink":
		if f, err := strconv.ParseFloat(lower, 64); err == nil && f >= 0 {
			s.shrink = f
		}
	case "flex-basis":
		if lower == "content" {
			s.basis = auto
		} else if l, ok := lengthOf(v); ok {
			s.basis = l
		}
	case "break-before":
		s.breakBefore = lower == "page" || lower == "always" || lower == "left" || lower == "right" || lower == "recto" || lower == "verso"
	case "break-after":
		s.breakAfter = lower == "page" || lower == "always" || lower == "left" || lower == "right" || lower == "recto" || lower == "verso"
	case "break-inside":
		s.avoidBreakInside = strings.HasPrefix(lower, "avoid")
	case "vertical-align":
		s.valign = lower
	case "text-indent":
		if l, ok := lengthOf(v); ok && !l.isAuto() {
			s.textIndent = l
		}
	case "overflow":
		f := strings.Fields(lower)
		if len(f) == 1 {
			f = append(f, f[0])
		}
		if len(f) == 2 && overflows[f[0]] && overflows[f[1]] {
			s.overflowX, s.overflowY = f[0], f[1]
		}
	case "overflow-x":
		if overflows[lower] {
			s.overflowX = lower
		}
	case "overflow-y":
		if overflows[lower] {
			s.overflowY = lower
		}
	case "opacity":
		o, ok := parseAlpha(lower)
		if ok {
			s.opacity = o
		}
	case "object-fit":
		switch lower {
		case "fill", "contain", "cover", "none", "scale-down":
			s.objectFit = lower
		}
	}
}

var overflows = map[string]bool{"visible": true, "hidden": true, "clip": true, "auto": true, "scroll": true}

// scrolls reports whether a box scrolls its content on an axis.
func (s *style) scrollsY() bool { return s.overflowY == "auto" || s.overflowY == "scroll" }
func (s *style) scrollsX() bool { return s.overflowX == "auto" || s.overflowX == "scroll" }

// clips reports whether a box clips its content.
func (s *style) clips() bool { return s.overflowX != "visible" || s.overflowY != "visible" }

// inheritedProp lists the inherited properties that unset treats as
// inherit.
var inheritedProp = map[string]bool{
	"color": true, "font-family": true, "font-size": true, "font-weight": true, "font-style": true, "line-height": true,
	"text-align": true, "white-space": true, "text-transform": true, "list-style-type": true, "list-style-position": true,
	"border-collapse": true, "border-spacing": true, "letter-spacing": true, "visibility": true,
}

// copyProp copies one property from src, for inherit and initial.
func (s *style) copyProp(name string, src *style) {
	switch name {
	case "color":
		s.color = src.color
	case "font-family":
		s.families = src.families
	case "font-weight":
		s.weight = src.weight
	case "font-style":
		s.italic = src.italic
	case "line-height":
		s.lineHeight = src.lineHeight
	case "text-align":
		s.textAlign = src.textAlign
	case "text-decoration-line":
		s.decoration = src.decoration
	case "text-transform":
		s.transform = src.transform
	case "white-space":
		s.whiteSpace = src.whiteSpace
	case "letter-spacing":
		s.letterSpacing = src.letterSpacing
	case "list-style-type":
		s.listType = src.listType
	case "border-collapse":
		s.collapse = src.collapse
	case "border-spacing":
		s.spacing = src.spacing
	case "background-color":
		s.bg = src.bg
	case "display":
		s.display = src.display
	case "width":
		s.width = src.width
	case "height":
		s.height = src.height
	case "visibility":
		s.hidden = src.hidden
	case "vertical-align":
		s.valign = src.valign
	}
	for i, sd := range []string{"top", "right", "bottom", "left"} {
		switch name {
		case "margin-" + sd:
			s.margin[i] = src.margin[i]
		case "padding-" + sd:
			s.padding[i] = src.padding[i]
		case "border-" + sd + "-width":
			s.border[i].Width = src.border[i].Width
		case "border-" + sd + "-style":
			s.border[i].Style = src.border[i].Style
		case "border-" + sd + "-color":
			s.border[i].Color, s.border[i].colorSet = src.border[i].Color, src.border[i].colorSet
		}
	}
}

// uaCSS is the default style of HTML elements, close to browsers', with
// no margin on the body: the page margins take its place.
const uaCSS = `
html, body, div, section, article, header, footer, main, nav, aside, address, figure, figcaption,
p, h1, h2, h3, h4, h5, h6, ul, ol, dl, dt, dd, blockquote, pre, hr, form, fieldset, details, summary, center, legend { display: block }
li { display: list-item }
table { display: table; border-spacing: 2px; border-collapse: separate }
thead { display: table-header-group; vertical-align: middle }
tbody { display: table-row-group; vertical-align: middle }
tfoot { display: table-footer-group; vertical-align: middle }
tr { display: table-row }
td, th { display: table-cell; padding: 1px; vertical-align: inherit }
th { font-weight: bold; text-align: center }
caption { display: table-caption; text-align: center }
col, colgroup { display: table-column }
head, style, script, title, meta, link, template, noscript, base, svg, canvas, video, audio, iframe, object, input, select, textarea, button, datalist, dialog { display: none }
img { display: inline-block }
html { font-family: Go; font-size: 12pt; line-height: normal; color: black }
p, blockquote, figure, dl, pre { margin: 1em 0 }
blockquote, figure { margin-left: 40px; margin-right: 40px }
dd { margin-left: 40px }
h1 { font-size: 2em; margin: .67em 0; font-weight: bold }
h2 { font-size: 1.5em; margin: .83em 0; font-weight: bold }
h3 { font-size: 1.17em; margin: 1em 0; font-weight: bold }
h4 { margin: 1.33em 0; font-weight: bold }
h5 { font-size: .83em; margin: 1.67em 0; font-weight: bold }
h6 { font-size: .67em; margin: 2.33em 0; font-weight: bold }
ul, ol { margin: 1em 0; padding-left: 40px }
ul ul, ol ul, ul ol, ol ol { margin-top: 0; margin-bottom: 0 }
ul { list-style-type: disc }
ul ul, ol ul { list-style-type: circle }
ul ul ul, ol ul ul, ul ol ul, ol ol ul { list-style-type: square }
ol { list-style-type: decimal }
b, strong, dt { font-weight: bold }
i, em, cite, var, dfn, address { font-style: italic }
u, ins { text-decoration: underline }
s, strike, del { text-decoration: line-through }
small { font-size: smaller }
big { font-size: larger }
sub, sup { font-size: smaller }
code, kbd, samp, pre, tt { font-family: monospace }
pre { white-space: pre }
a[href] { color: #0000ee; text-decoration: underline }
mark { background-color: yellow; color: black }
hr { margin: .5em 0; border-top: 1px solid #888 }
center { text-align: center }
`
