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
	dGrid
	dInlineGrid
	dContents
	dNone
)

var displays = map[string]display{
	"block": dBlock, "inline": dInline, "inline-block": dInlineBlock, "flex": dFlex, "inline-flex": dInlineFlex,
	"list-item": dListItem, "table": dTable, "inline-table": dTable, "table-row-group": dTableRowGroup,
	"table-header-group": dTableHeaderGroup, "table-footer-group": dTableFooterGroup, "table-row": dTableRow,
	"table-cell": dTableCell, "table-caption": dTableCaption, "none": dNone,
	"grid": dGrid, "inline-grid": dInlineGrid, "contents": dContents,
	// Not laid out as such; their children flow as blocks.
	"flow-root": dBlock,
	// The old flexbox, which line clamping asks for: its lines stack.
	"-webkit-box": dBlock, "-webkit-inline-box": dInlineBlock,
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
	families   []string
	fontSize   float64
	weight     int
	italic     bool
	color      Rgba
	lineHeight lineHeight
	textAlign  string // start, end, left, right, center, justify
	// rtl is direction: rtl (the dir attribute or CSS): inline content,
	// flex rows and grid columns run from the right, and start and end
	// are right and left. Inherited.
	rtl        bool
	whiteSpace string // normal, nowrap, pre, pre-wrap, pre-line
	// anywhere is overflow-wrap: anywhere, and breakAll word-break:
	// break-all or break-word: a word may break between any two letters
	// to fit, so it adds nothing wider than a letter to the min-content
	// width (CSS Text 5.2, 5.5). overflow-wrap: break-word breaks a word
	// that overflows too, but keeps its width there. Both inherited.
	anywhere, breakAll bool
	// ellipsis is text-overflow: ellipsis; lineClamp is line-clamp
	// (-webkit-line-clamp), 0 for none. Neither is inherited.
	ellipsis      bool
	lineClamp     int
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
	reverse                                  bool   // row-reverse, column-reverse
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
	// overscrollY is overscroll-behavior on the block axis: auto, contain
	// or none.
	overscrollY string
	opacity     float64
	// objectFit is an image's object-fit; native views use it.
	objectFit string
	// position and its offsets (top, right, bottom, left), z-index and
	// pointer-events: none. Live layout positions boxes (position.go);
	// pages lay every box out as static, as they always have.
	position position
	inset    [4]offset
	z        int
	zSet     bool // z-index isn't auto
	noHit    bool
	// cursor, inherited: "" (auto) or the keyword, such as pointer.
	cursor string
	// appearance: none: a form control without its platform look
	// (a select's arrow).
	plain bool
	// SVG painting (svg.go), inherited.
	svg *svgPaint
	// justifyItems is justify-items, for grid items; gp the other grid
	// properties (gridcss.go), nil when none is set.
	justifyItems string
	gp           *gridProps

	// Live layout only (pages ignore these, so PDFs don't change):
	// border-radius percentages (of the box's smaller side), translate
	// (transform: translate() or the translate property, percentages of
	// the box), the color a gradient background starts with, and the
	// animation's name and duration in seconds (live.go spins a box
	// whose keyframes rotate it).
	radiusPct  [4]float64
	translate  [2]offset
	gradientBg Rgba
	animName   string
	animDur    float64
	anim       animProps
	// box-shadow's outer shadows (look.go).
	shadows []boxShadow
	// The other transforms (look.go): the transform list, the rotate
	// and scale properties, and transform-origin (unset: the center).
	tf       []tfFn
	rotate   float64
	scale    [2]float64
	scaleSet bool
	origin   [2]offset
	// gradient is the background's first gradient, as written; bgSized
	// a background-size, which live layout doesn't draw (a pattern).
	gradient string
	bgSized  bool
	// outline: width and offset in points, color (currentcolor unless
	// set), drawn when the style isn't none.
	outlineW, outlineOff float64
	outlineStyle         string
	outlineColor         Rgba
	outlineColorSet      bool
	// transitions are the transition property's (look.go).
	transitions []transition
	// aspect is aspect-ratio, width over height; 0 is auto.
	aspect float64
}

// svgPaint is how SVG shapes are painted. Styles share the initial one
// until a property sets another, which keeps HTML elements' styles as
// small as they were.
type svgPaint struct {
	fill, stroke          paint
	strokeWidth           float64 // user units
	cap, join             string  // "" is butt and miter
	evenOdd               bool
	fillOpacity, strokeOp float64
	// fillURL is the id of the gradient a fill: url(#id) names.
	fillURL string
	// Text: text-anchor and dominant-baseline.
	anchor, baseline uint8
}

var initialPaint = &svgPaint{fill: paint{kind: paintColor, c: Rgba{0, 0, 0, 1}}, strokeWidth: 1, fillOpacity: 1, strokeOp: 1}

// paint is a fill or stroke: none, a color, currentColor, or a
// gradient (url(#id), with c the fallback color).
type paint struct {
	kind uint8
	c    Rgba
}

const (
	paintNone uint8 = iota
	paintColor
	paintCurrent
	paintURL
)

// text-anchor and dominant-baseline.
const (
	anchorStart uint8 = iota
	anchorMiddle
	anchorEnd
)

const (
	baselineAuto uint8 = iota
	baselineMiddle
	baselineHanging
	baselineBottom
)

// position is a box's CSS position.
type position uint8

const (
	pStatic position = iota
	pRelative
	pAbsolute
	pFixed
	pSticky
)

// offset is one of top, right, bottom and left: auto, or a percentage of
// the containing block plus points, as calc(100% + 6px) gives.
type offset struct {
	set      bool
	pct, abs float64
}

func (o offset) of(base float64) float64 { return o.pct/100*base + o.abs }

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
		textAlign:  "start",
		whiteSpace: "normal",
		listType:   "disc",
		display:    dInline,
		maxWidth:   length{v: -1},
		maxHeight:  length{v: -1},
		direction:  "row",
		justify:    "normal",
		alignItems: "normal",
		alignSelf:  "auto",
		shrink:     1,
		valign:     "baseline",
		overflowX:  "visible",
		overflowY:  "visible",
		opacity:    1,
		svg:        initialPaint,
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
	s.anywhere, s.breakAll = parent.anywhere, parent.breakAll
	// pointer-events is inherited: a child of a pointer-events: none
	// wrapper lets touches through unless it says auto.
	s.noHit = parent.noHit
	s.rtl = parent.rtl
	s.transform, s.listType, s.listInside = parent.transform, parent.listType, parent.listInside
	s.collapse, s.spacing, s.letterSpacing, s.vars, s.hidden = parent.collapse, parent.spacing, parent.letterSpacing, parent.vars, parent.hidden
	// Decorations aren't inherited, but they are drawn under the text of
	// descendants, which comes to the same here.
	s.decoration = parent.decoration
	s.svg = parent.svg
	s.cursor = parent.cursor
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
	return s.display == dInline || s.display == dInlineBlock || s.display == dInlineFlex || s.display == dInlineGrid
}

func (s *style) isFlex() bool { return s.display == dFlex || s.display == dInlineFlex }
func (s *style) isGrid() bool { return s.display == dGrid || s.display == dInlineGrid }

// The cascade.

type styler struct {
	ua, author stylesheet
	rootFont   float64
	// viewport, in points, resolves vw and vh; zero leaves them unknown.
	viewport Size
	// safeArea is env(safe-area-inset-*): top, right, bottom, left, in
	// CSS pixels (Media.SafeArea).
	safeArea [4]float64
	// cache, if not nil, keeps computed styles between layouts of a live
	// tree (LayoutTree): an element whose parent style and attributes are
	// the same gets the same style.
	cache map[*html.Node]cachedStyle
	// svg takes SVG's presentation attributes (fill="none") and an
	// <svg>'s width and height as hints: live layout draws inline SVG.
	svg bool
	// shared, if not nil, shares computed styles between elements with
	// the same parent style and attributes that pass the same sibling
	// tests: they match the same rules (their ancestors' styles are
	// shared too, so all of that is the same for them).
	shared   map[sharedKey]*style
	siblings *siblingTests
	// pseudo are the styles of ::before and ::after (live layout), by
	// their element's style.
	pseudo map[pseudoKey]pseudoStyle
}

type sharedKey struct {
	parent *style
	attrs  string
}

type cachedStyle struct {
	parent *style
	attrs  string
	st     *style
	// siblings is what siblingTests.passed was for the element.
	siblings string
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
	siblings := st.siblings.passed(n)
	if siblings != "" {
		sig.WriteString("\x00\x00") // no attribute's name is empty
		sig.WriteString(siblings)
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
			st.cache[n] = cachedStyle{parent, key, s, siblings}
			return s
		}
	}
	s := st.computeStyle(n, parent)
	st.cache[n] = cachedStyle{parent, key, s, siblings}
	if st.shared != nil {
		if len(st.shared) > 1<<14 {
			clear(st.shared)
		}
		st.shared[sharedKey{parent, key}] = s
	}
	return s
}

func (st *styler) computeStyle(n *html.Node, parent *style) *style {
	s, _ := st.computeFor(n, parent, "")
	return s
}

// computePseudo computes the style of n's ::before or ::after (el), whose
// parent style is n's, and its content: ok is false when no content
// makes the box.
func (st *styler) computePseudo(n *html.Node, parent *style, el string) (s *style, content string, ok bool) {
	key := pseudoKey{parent, el}
	if c, hit := st.pseudo[key]; hit {
		return c.st, c.content, c.st != nil
	}
	s, content = st.computeFor(n, parent, el)
	ok = content != "" && content != "none" && content != "normal"
	text := ""
	if ok {
		text, ok = contentText(content)
	}
	if !ok || s.display == dNone {
		s, ok = nil, false
	}
	if st.pseudo != nil {
		if len(st.pseudo) > 1<<12 {
			clear(st.pseudo)
		}
		st.pseudo[key] = pseudoStyle{s, text}
	}
	return s, text, ok
}

type pseudoKey struct {
	parent *style
	el     string
}

type pseudoStyle struct {
	st      *style
	content string
}

// contentText is the text of a content value of strings; false for
// what it can't show, such as counter() or attr().
func contentText(v string) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(v); {
		c := v[i]
		switch {
		case isSpace(c):
			i++
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(v) && v[j] != c {
				if v[j] == '\\' && j+1 < len(v) {
					j++
				}
				j++
			}
			if j >= len(v) {
				return "", false
			}
			b.WriteString(unescapeContent(v[i+1 : j]))
			i = j + 1
		default:
			return "", false
		}
	}
	return b.String(), true
}

// unescapeContent resolves a CSS string's escapes: \"x" and hex code
// points such as \2713.
func unescapeContent(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		j := i + 1
		for j < len(s) && j < i+7 && strings.IndexByte("0123456789abcdefABCDEF", s[j]) >= 0 {
			j++
		}
		if j == i+1 {
			b.WriteByte(s[j])
			i = j
			continue
		}
		r, _ := strconv.ParseUint(s[i+1:j], 16, 32)
		b.WriteRune(rune(r))
		if j < len(s) && s[j] == ' ' {
			j++
		}
		i = j - 1
	}
	return b.String()
}

// computeFor computes n's style, or with el its ::before or ::after's,
// and returns the content property's value.
func (st *styler) computeFor(n *html.Node, parent *style, el string) (*style, string) {
	s := inherit(parent)
	var ds []matched
	add := func(prio int, sheet *stylesheet) {
		rules := sheet.rules
		if el != "" {
			rules = sheet.pseudo
		}
		for _, r := range rules {
			if r.sel.el != el || !r.sel.matches(n) {
				continue
			}
			for _, d := range r.decls {
				p := prio
				switch {
				case d.important && prio > 0:
					p += 10
				case d.important:
					// The user agent's !important wins over everything
					// (Tern Native's hides what it shows natively).
					p = 20
				}
				ds = append(ds, matched{p, r.spec, r.order, d})
			}
		}
	}
	if el == "" {
		add(0, &st.ua)
		for _, d := range hints(n, st.svg) {
			ds = append(ds, matched{prio: 1, d: d})
		}
	}
	add(2, &st.author)
	if v, ok := attrOK(n, "style"); ok && el == "" {
		for i, d := range parseDecls(v) {
			p := 3
			if d.important {
				p = 13
			}
			ds = append(ds, matched{p, 0, i, d})
		}
	}
	// Tern Native's: a popover as wide as its anchor at least (float()'s
	// matchWidth, which sets the inline min-width and border-box sizing
	// in a browser).
	if v, ok := attrOK(n, "tern-min-width"); ok && el == "" {
		ds = append(ds, matched{3, 0, 1 << 30, decl{name: "box-sizing", value: "border-box"}}, matched{3, 0, 1<<30 + 1, decl{name: "min-width", value: v}})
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
		if strings.Contains(d.value, "var(") || strings.Contains(d.value, "env(") {
			v, ok := resolveVars(d.value, s.vars, 0)
			if !ok {
				continue
			}
			if v, ok = resolveEnv(v, st.safeArea); !ok {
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
	if n.Data == "html" && el == "" {
		st.rootFont = s.fontSize
	}
	for _, d := range rest {
		if d.name == "direction" {
			s.apply(d.name, d.value, parent, st.rootFont)
		}
	}
	if hasLogical(rest) {
		rest = physical(rest, s.rtl)
	}
	content := ""
	for _, d := range rest {
		if d.name == "content" {
			content = strings.TrimSpace(d.value)
			continue
		}
		if d.name != "font-size" {
			if st.viewport.Width > 0 {
				d.value = viewportUnits(d.value, st.viewport)
			}
			s.apply(d.name, d.value, parent, st.rootFont)
		}
	}
	return s, content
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

// envInsets are env()'s safe-area-inset names, in SafeArea's order.
var envInsets = []string{"safe-area-inset-top", "safe-area-inset-right", "safe-area-inset-bottom", "safe-area-inset-left"}

// resolveEnv substitutes env(name, fallback): the safe area's insets
// (top, right, bottom, left, in CSS pixels; 0 where there are none, as
// in a browser), else the fallback.
func resolveEnv(v string, safe [4]float64) (string, bool) {
	for {
		i := strings.Index(v, "env(")
		if i < 0 {
			return v, true
		}
		end := matchParen(v, i+3)
		if end < 0 {
			return "", false
		}
		name, fallback, hasFallback := strings.Cut(v[i+4:end], ",")
		name = strings.ToLower(strings.TrimSpace(name))
		var val string
		if k := slices.Index(envInsets, name); k >= 0 {
			val = strconv.FormatFloat(safe[k], 'f', -1, 64) + "px"
		} else if hasFallback {
			val = strings.TrimSpace(fallback)
		} else {
			return "", false
		}
		v = v[:i] + val + v[end+1:]
	}
}

// hints turns presentational attributes into declarations.
func hints(n *html.Node, svg bool) []decl {
	var out []decl
	if svg && svgTags[n.Data] {
		for _, a := range n.Attr {
			switch a.Key {
			case "fill", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin", "fill-rule", "fill-opacity", "stroke-opacity", "opacity", "display", "color",
				"text-anchor", "dominant-baseline", "font-family", "font-weight", "font-style", "visibility":
				out = append(out, decl{name: a.Key, value: a.Val})
			case "font-size":
				v := a.Val
				if isNumber(v) {
					v += "px"
				}
				out = append(out, decl{name: a.Key, value: v})
			case "width", "height":
				if n.Data == "svg" && a.Val != "" {
					v := a.Val
					if isNumber(v) {
						v += "px"
					}
					out = append(out, decl{name: a.Key, value: v})
				}
			}
		}
	}
	switch n.Data {
	case "img", "iframe", "table", "td", "th", "col":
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
	switch strings.ToLower(attr(n, "dir")) {
	case "rtl":
		out = append(out, decl{name: "direction", value: "rtl"})
	case "ltr":
		out = append(out, decl{name: "direction", value: "ltr"})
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
		// Corner order: top-left, top-right, bottom-right, bottom-left.
		corner := map[string]int{"border-top-left-radius": 0, "border-top-right-radius": 1, "border-bottom-right-radius": 2, "border-bottom-left-radius": 3}[name]
		if l, ok := lengthOf(firstField(v)); ok && l.fixed() && l.v >= 0 {
			s.radius[corner], s.radiusPct[corner] = l.v, 0
		} else if ok && l.u == uPct && l.v >= 0 {
			s.radiusPct[corner] = l.v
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
	if strings.HasPrefix(name, "grid-") || name == "align-content" || name == "justify-self" {
		s.applyGrid(name, v, lower, em, rem)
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
	case "direction":
		switch lower {
		case "rtl":
			s.rtl = true
		case "ltr":
			s.rtl = false
		}
	case "text-align":
		switch lower {
		case "left", "-webkit-left":
			s.textAlign = "left"
		case "right", "-webkit-right":
			s.textAlign = "right"
		case "start", "end":
			s.textAlign = lower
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
	case "text-overflow":
		s.ellipsis = lower == "ellipsis"
	case "-webkit-line-clamp", "line-clamp":
		if n, err := strconv.Atoi(lower); err == nil && n > 0 {
			s.lineClamp = n
		} else {
			s.lineClamp = 0
		}
	case "overflow-wrap", "word-wrap":
		switch lower {
		case "normal", "break-word":
			s.anywhere = false
		case "anywhere":
			s.anywhere = true
		}
	case "word-break":
		switch lower {
		case "normal", "keep-all":
			s.breakAll = false
		case "break-all", "break-word":
			s.breakAll = true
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
		if l, ok := lengthOf(firstField(v)); ok && l.fixed() {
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
		s.reverse = strings.HasSuffix(lower, "-reverse")
	case "flex-wrap":
		s.wrap = strings.HasPrefix(lower, "wrap")
	case "justify-content":
		s.justify = strings.TrimPrefix(strings.TrimPrefix(lower, "safe "), "unsafe ")
	case "align-items":
		s.alignItems = alignValue(lower)
	case "align-self":
		s.alignSelf = alignValue(lower)
	case "justify-items":
		s.justifyItems = alignValue(lower)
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
	case "overscroll-behavior", "overscroll-behavior-y":
		f := strings.Fields(lower)
		if len(f) == 2 && name == "overscroll-behavior" {
			f = f[1:]
		}
		if len(f) == 1 && (f[0] == "auto" || f[0] == "contain" || f[0] == "none") {
			s.overscrollY = f[0]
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
	case "position":
		switch lower {
		case "static":
			s.position = pStatic
		case "relative":
			s.position = pRelative
		case "absolute":
			s.position = pAbsolute
		case "fixed":
			s.position = pFixed
		case "sticky", "-webkit-sticky":
			s.position = pSticky
		}
	case "top", "right", "bottom", "left":
		if o, ok := parseOffset(v, em, rem); ok {
			s.inset[map[string]int{"top": Top, "right": Right, "bottom": Bottom, "left": Left}[name]] = o
		}
	case "z-index":
		if lower == "auto" {
			s.z, s.zSet = 0, false
		} else if z, err := strconv.Atoi(lower); err == nil {
			s.z, s.zSet = z, true
		}
	case "appearance", "-webkit-appearance":
		s.plain = lower == "none"
	case "pointer-events":
		s.noHit = lower == "none"
	case "cursor":
		// The keyword; a url() list's fallback is its last item.
		c := lower
		if i := strings.LastIndex(c, ","); i >= 0 {
			c = strings.TrimSpace(c[i+1:])
		}
		if c == "auto" {
			c = ""
		}
		s.cursor = c
	case "translate":
		s.translate = parseTranslate(lower, em, rem)
	case "transform":
		if fns, ok := parseTransformList(lower, em, rem); ok {
			s.tf = fns
		}
	case "rotate":
		if a, ok := parseRotateProp(lower); ok {
			s.rotate = a
		}
	case "scale":
		if sc, ok := parseScaleProp(lower); ok {
			s.scale, s.scaleSet = sc, sc != [2]float64{1, 1}
		}
	case "transform-origin":
		if o, ok := parseOrigin(lower, em, rem); ok {
			s.origin = o
		}
	case "-tern-gradient":
		if c, ok := parseColor(v, s.color); ok {
			s.gradientBg = c
		}
	case "-tern-gradient-image":
		s.gradient = ""
		if lower != "none" {
			s.gradient = v
		}
	case "background-size":
		s.bgSized = lower != "auto" && lower != "auto auto" && lower != "100%" && lower != "100% 100%" && lower != "cover"
	case "outline-width":
		switch lower {
		case "thin":
			s.outlineW = 0.75
		case "medium":
			s.outlineW = 2.25
		case "thick":
			s.outlineW = 3.75
		default:
			if l, ok := parseLength(lower, em, rem); ok && l.fixed() && l.v >= 0 {
				s.outlineW = l.v
			}
		}
	case "outline-style":
		s.outlineStyle = ""
		if lower != "none" && lower != "hidden" && borderStyles[lower] || lower == "auto" {
			s.outlineStyle = "solid"
		}
	case "outline-color":
		if lower == "currentcolor" || lower == "auto" || lower == "invert" {
			s.outlineColorSet = false
		} else if c, ok := parseColor(v, s.color); ok {
			s.outlineColor, s.outlineColorSet = c, true
		}
	case "outline-offset":
		if l, ok := parseLength(lower, em, rem); ok && l.fixed() {
			s.outlineOff = l.v
		}
	case "transition":
		s.transitions = parseTransitions(lower)
	case "transition-property", "transition-duration", "transition-delay", "transition-timing-function":
		s.setTransitionList(name, lower)
	case "aspect-ratio":
		s.aspect = parseAspect(lower)
	case "animation-name":
		s.animName = lower
	case "animation-duration":
		if d, ok := parseDuration(lower); ok {
			s.animDur = d
		}
	case "animation":
		s.animName, s.animDur, s.anim = parseAnimationFull(lower)
	case "animation-delay", "animation-timing-function", "animation-iteration-count", "animation-direction", "animation-fill-mode":
		s.anim.set(name, lower)
	case "box-shadow":
		s.shadows = parseShadows(v, s.color, em, rem)
	case "fill", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin", "fill-rule", "fill-opacity", "stroke-opacity",
		"text-anchor", "dominant-baseline":
		if name == "fill" && strings.HasPrefix(lower, "url(") {
			s.applySVG(name, v)
			break
		}
		s.applySVG(name, lower)
	}
}

// applySVG sets an SVG painting property, on a copy of the paint.
func (s *style) applySVG(name, v string) {
	p := *s.svg
	switch name {
	case "fill", "stroke":
		var pt paint
		if name == "fill" {
			p.fillURL = ""
		}
		if strings.HasPrefix(strings.ToLower(v), "url(") {
			// url(#id) [fallback]: a gradient fill; a stroke draws its fallback.
			end := strings.IndexByte(v, ')')
			if end < 0 {
				return
			}
			id := strings.Trim(strings.TrimSpace(v[4:end]), `"'`)
			if fb := strings.TrimSpace(v[end+1:]); fb != "" {
				if c, ok := parseColor(strings.ToLower(fb), s.color); ok {
					pt = paint{kind: paintColor, c: c}
				}
			}
			if name == "fill" {
				if id, ok := strings.CutPrefix(id, "#"); ok {
					p.fillURL = id
					pt.kind = paintURL
				}
				p.fill = pt
			} else {
				p.stroke = pt
			}
			s.svg = &p
			return
		}
		switch v {
		case "none", "transparent":
		case "currentcolor":
			pt.kind = paintCurrent
		default:
			c, ok := parseColor(v, s.color)
			if !ok {
				return
			}
			pt = paint{kind: paintColor, c: c}
		}
		if name == "fill" {
			p.fill = pt
		} else {
			p.stroke = pt
		}
	case "stroke-width":
		w, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		if err != nil || w < 0 {
			return
		}
		p.strokeWidth = w
	case "stroke-linecap":
		switch v {
		case "butt":
			p.cap = ""
		case "round", "square":
			p.cap = v
		}
	case "stroke-linejoin":
		switch v {
		case "miter", "miter-clip", "arcs":
			p.join = ""
		case "round", "bevel":
			p.join = v
		}
	case "fill-rule":
		p.evenOdd = v == "evenodd"
	case "text-anchor":
		switch v {
		case "middle":
			p.anchor = anchorMiddle
		case "end":
			p.anchor = anchorEnd
		case "start":
			p.anchor = anchorStart
		}
	case "dominant-baseline":
		switch v {
		case "middle", "central":
			p.baseline = baselineMiddle
		case "hanging", "text-before-edge", "text-top":
			p.baseline = baselineHanging
		case "text-after-edge", "text-bottom", "ideographic":
			p.baseline = baselineBottom
		default:
			p.baseline = baselineAuto
		}
	case "fill-opacity", "stroke-opacity":
		o, ok := parseAlpha(v)
		if !ok {
			return
		}
		if name == "fill-opacity" {
			p.fillOpacity = o
		} else {
			p.strokeOp = o
		}
	}
	s.svg = &p
}

// parseOffset parses top, right, bottom or left: auto, a length, a
// percentage, or calc() of percentages and lengths.
func parseOffset(v string, em, rem float64) (offset, bool) {
	l, ok := parseLength(v, em, rem)
	switch {
	case !ok:
		return offset{}, false
	case l.u == uPt:
		return offset{set: true, abs: l.v}, true
	case l.u == uPct:
		return offset{set: true, pct: l.v, abs: l.add}, true
	}
	return offset{}, true
}

// positioned reports whether a box is a containing block for absolutely
// positioned descendants, and paints above its static siblings.
func (s *style) positioned() bool { return s.position != pStatic }

// outOfFlow reports whether a box is taken out of the flow: absolute and
// fixed.
func (s *style) outOfFlow() bool { return s.position == pAbsolute || s.position == pFixed }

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
	"text-align": true, "white-space": true, "overflow-wrap": true, "word-wrap": true, "word-break": true, "text-transform": true, "list-style-type": true, "list-style-position": true,
	"border-collapse": true, "border-spacing": true, "letter-spacing": true, "visibility": true, "direction": true, "pointer-events": true,
	"cursor": true,
}

// copyProp copies one property from src, for inherit and initial.
func (s *style) copyProp(name string, src *style) {
	switch name {
	case "direction":
		s.rtl = src.rtl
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
	case "overflow-wrap", "word-wrap":
		s.anywhere = src.anywhere
	case "word-break":
		s.breakAll = src.breakAll
	case "pointer-events":
		s.noHit = src.noHit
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
	case "cursor":
		s.cursor = src.cursor
	case "vertical-align":
		s.valign = src.valign
	default:
		s.copyGrid(name, src)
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
dd { margin-inline-start: 40px }
h1 { font-size: 2em; margin: .67em 0; font-weight: bold }
h2 { font-size: 1.5em; margin: .83em 0; font-weight: bold }
h3 { font-size: 1.17em; margin: 1em 0; font-weight: bold }
h4 { margin: 1.33em 0; font-weight: bold }
h5 { font-size: .83em; margin: 1.67em 0; font-weight: bold }
h6 { font-size: .67em; margin: 2.33em 0; font-weight: bold }
ul, ol { margin: 1em 0; padding-inline-start: 40px }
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

// parseTranslate parses the translate property: one or two lengths or
// percentages (of the box's own size); none is no translation.
func parseTranslate(v string, em, rem float64) [2]offset {
	var out [2]offset
	f := fields(v)
	if len(f) == 0 || len(f) > 3 || f[0] == "none" {
		return out
	}
	for i := 0; i < len(f) && i < 2; i++ {
		o, ok := parseOffset(f[i], em, rem)
		if !ok {
			return [2]offset{}
		}
		out[i] = o
	}
	return out
}

// parseDuration parses a CSS time, such as 0.75s or 200ms, in seconds.
func parseDuration(v string) (float64, bool) {
	scale := 1.0
	var num string
	switch {
	case strings.HasSuffix(v, "ms"):
		scale, num = 0.001, strings.TrimSuffix(v, "ms")
	case strings.HasSuffix(v, "s"):
		num = strings.TrimSuffix(v, "s")
	default:
		return 0, false
	}
	d, err := strconv.ParseFloat(num, 64)
	if err != nil || d < 0 {
		return 0, false
	}
	return d * scale, true
}

// animationWords are the animation shorthand's keywords, which aren't
// its name.
var animationWords = map[string]bool{
	"linear": true, "ease": true, "ease-in": true, "ease-out": true, "ease-in-out": true, "step-start": true, "step-end": true,
	"infinite": true, "normal": true, "reverse": true, "alternate": true, "alternate-reverse": true,
	"none": true, "forwards": true, "backwards": true, "both": true, "running": true, "paused": true,
}

// splitComma splits a value at commas outside parentheses.
func splitComma(s string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// firstField is a value's first space-separated part outside
// parentheses: a corner's horizontal radius, calc() whole.
func firstField(v string) string {
	if f := fields(v); len(f) > 0 {
		return f[0]
	}
	return ""
}
