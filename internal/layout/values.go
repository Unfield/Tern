package layout

import (
	"math"
	"strconv"
	"strings"
)

// expand turns a shorthand declaration into longhands. Other declarations
// are returned as they are.
func expand(name, value string) []decl {
	one := func(n, v string) decl { return decl{name: n, value: v} }
	sides := func(prefix, suffix string, vals []string) []decl {
		if len(vals) == 0 || len(vals) > 4 {
			return nil
		}
		t, r, b, l := boxValues(vals)
		return []decl{one(prefix+"top"+suffix, t), one(prefix+"right"+suffix, r), one(prefix+"bottom"+suffix, b), one(prefix+"left"+suffix, l)}
	}
	if out, ok := expandGrid(name, value); ok {
		return out
	}
	lower := strings.ToLower(value)
	switch name {
	case "margin", "padding":
		return sides(name+"-", "", fields(value))
	case "inset":
		return sides("", "", fields(value))
	case "border-width", "border-style", "border-color":
		part := strings.TrimPrefix(name, "border")
		return sides("border-", part, fields(value))
	case "border", "border-top", "border-right", "border-bottom", "border-left":
		w, s, c := "medium", "none", "currentcolor"
		for _, f := range fields(value) {
			fl := strings.ToLower(f)
			switch {
			case borderStyles[fl]:
				s = fl
			case fl == "thin" || fl == "medium" || fl == "thick" || isLength(fl):
				w = f
			default:
				c = f
			}
		}
		var names []string
		if name == "border" {
			names = []string{"border-top", "border-right", "border-bottom", "border-left"}
		} else {
			names = []string{name}
		}
		var out []decl
		for _, n := range names {
			out = append(out, one(n+"-width", w), one(n+"-style", s), one(n+"-color", c))
		}
		return out
	case "border-radius":
		// The horizontal radii, before a "/" that isn't inside calc() and
		// the like: calc(var(--h) / 2) is one radius.
		v := value
		if i := slashOutsideParens(value); i >= 0 {
			v = value[:i]
		}
		vals := fields(v)
		if len(vals) == 0 || len(vals) > 4 {
			return nil
		}
		tl, tr, br, bl := radiusValues(vals)
		return []decl{one("border-top-left-radius", tl), one("border-top-right-radius", tr), one("border-bottom-right-radius", br), one("border-bottom-left-radius", bl)}
	case "background":
		// Only the color: the last token that parses as one.
		col := "transparent"
		for _, f := range fields(value) {
			if _, ok := parseColor(f, Rgba{}); ok {
				col = f
			}
		}
		g := gradientColor(value)
		img := "none"
		switch {
		case g == "":
			g = "transparent"
		case strings.Contains(stripParens(value), "/"):
			img = "" // a background-size: a pattern, which isn't drawn
		default:
			img = firstGradient(value)
		}
		out := []decl{one("background-color", col), one("-tern-gradient", g)}
		if img != "" {
			out = append(out, one("-tern-gradient-image", img))
		}
		return out
	case "background-image":
		if g := gradientColor(value); g != "" {
			return []decl{one("-tern-gradient", g), one("-tern-gradient-image", firstGradient(value))}
		}
		return []decl{one("-tern-gradient-image", "none")}
	case "outline":
		w, s, c := "medium", "none", "currentcolor"
		for _, f := range fields(value) {
			fl := strings.ToLower(f)
			switch {
			case borderStyles[fl] || fl == "auto":
				s = fl
			case fl == "thin" || fl == "medium" || fl == "thick" || isLength(fl):
				w = f
			default:
				c = f
			}
		}
		return []decl{one("outline-width", w), one("outline-style", s), one("outline-color", c)}
	case "font":
		return expandFont(value)
	case "flex":
		switch lower {
		case "none":
			return []decl{one("flex-grow", "0"), one("flex-shrink", "0"), one("flex-basis", "auto")}
		case "auto":
			return []decl{one("flex-grow", "1"), one("flex-shrink", "1"), one("flex-basis", "auto")}
		case "initial":
			return []decl{one("flex-grow", "0"), one("flex-shrink", "1"), one("flex-basis", "auto")}
		}
		grow, shrink, basis := "1", "1", "0"
		var nums []string
		for _, f := range fields(value) {
			if _, err := strconv.ParseFloat(f, 64); err == nil {
				nums = append(nums, f)
			} else {
				basis = f
			}
		}
		if len(nums) > 0 {
			grow = nums[0]
		}
		if len(nums) > 1 {
			shrink = nums[1]
		}
		return []decl{one("flex-grow", grow), one("flex-shrink", shrink), one("flex-basis", basis)}
	case "flex-flow":
		var out []decl
		for _, f := range fields(lower) {
			if strings.Contains(f, "wrap") {
				out = append(out, one("flex-wrap", f))
			} else {
				out = append(out, one("flex-direction", f))
			}
		}
		return out
	case "gap", "grid-gap":
		vals := fields(value)
		if len(vals) == 1 {
			vals = append(vals, vals[0])
		}
		if len(vals) != 2 {
			return nil
		}
		return []decl{one("row-gap", vals[0]), one("column-gap", vals[1])}
	case "list-style":
		var out []decl
		for _, f := range fields(lower) {
			switch f {
			case "inside", "outside":
				out = append(out, one("list-style-position", f))
			default:
				if listStyles[f] {
					out = append(out, one("list-style-type", f))
				}
			}
		}
		return out
	case "text-decoration", "text-decoration-line":
		line := "none"
		for _, f := range fields(lower) {
			if f == "underline" || f == "line-through" {
				line = f
			}
		}
		return []decl{one("text-decoration-line", line)}
	case "page-break-before", "page-break-after", "page-break-inside":
		v := lower
		if v == "always" || v == "left" || v == "right" {
			v = "page"
		}
		return []decl{one(strings.TrimPrefix(name, "page-"), v)}
	case "white-space-collapse":
		return nil
	}
	return []decl{one(name, value)}
}

var borderStyles = map[string]bool{"none": true, "hidden": true, "solid": true, "dashed": true, "dotted": true, "double": true, "groove": true, "ridge": true, "inset": true, "outset": true}

var listStyles = map[string]bool{"none": true, "disc": true, "circle": true, "square": true, "decimal": true, "decimal-leading-zero": true,
	"lower-alpha": true, "upper-alpha": true, "lower-latin": true, "upper-latin": true, "lower-roman": true, "upper-roman": true}

func expandFont(value string) []decl {
	f := fields(value)
	var out []decl
	i := 0
	// Style, variant and weight come before the size.
	for ; i < len(f); i++ {
		v := strings.ToLower(f[i])
		switch {
		case v == "italic" || v == "oblique":
			out = append(out, decl{name: "font-style", value: v})
			continue
		case v == "bold" || v == "bolder" || v == "lighter" || isNumber(v):
			out = append(out, decl{name: "font-weight", value: v})
			continue
		case v == "normal" || v == "small-caps":
			continue
		}
		break
	}
	if i == len(f) {
		return nil // no size: not a valid font shorthand
	}
	size := f[i]
	if s, lh, ok := strings.Cut(size, "/"); ok {
		size = s
		if lh != "" {
			out = append(out, decl{name: "line-height", value: lh})
		}
	} else if i+1 < len(f) && strings.HasPrefix(f[i+1], "/") {
		i++
		lh := strings.TrimPrefix(f[i], "/")
		if lh == "" && i+1 < len(f) {
			i++
			lh = f[i]
		}
		out = append(out, decl{name: "line-height", value: lh})
	}
	out = append(out, decl{name: "font-size", value: size})
	if i+1 < len(f) {
		out = append(out, decl{name: "font-family", value: strings.Join(f[i+1:], " ")})
	}
	return out
}

func boxValues(v []string) (t, r, b, l string) {
	switch len(v) {
	case 1:
		return v[0], v[0], v[0], v[0]
	case 2:
		return v[0], v[1], v[0], v[1]
	case 3:
		return v[0], v[1], v[2], v[1]
	}
	return v[0], v[1], v[2], v[3]
}

func radiusValues(v []string) (tl, tr, br, bl string) {
	switch len(v) {
	case 1:
		return v[0], v[0], v[0], v[0]
	case 2:
		return v[0], v[1], v[0], v[1]
	case 3:
		return v[0], v[1], v[2], v[1]
	}
	return v[0], v[1], v[2], v[3]
}

// fields splits a value at spaces outside parentheses.
func fields(s string) []string {
	var out []string
	depth := 0
	start := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		}
		if isSpace(c) && depth <= 0 {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// Lengths.

type unit uint8

const (
	uAuto unit = iota
	uPt
	uPct
)

// length is a resolved CSS length: points, a percentage, or auto. A
// percentage can have points added (calc(100% - 2rem)).
type length struct {
	v   float64
	u   unit
	add float64 // points added to a percentage
}

var auto = length{}

func pt(v float64) length { return length{v: v, u: uPt} }

func (l length) isAuto() bool { return l.u == uAuto }

// of resolves l against base, the size percentages refer to; auto is 0.
func (l length) of(base float64) float64 {
	switch l.u {
	case uPt:
		return l.v
	case uPct:
		return l.v/100*base + l.add
	}
	return 0
}

// fixed reports whether l doesn't depend on the containing block.
func (l length) fixed() bool { return l.u == uPt }

const pxToPt = 0.75

// parseLength parses a CSS length. em is the font size for em units, rem
// the root font size. Unitless 0 is accepted.
func parseLength(s string, em, rem float64) (length, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "auto" {
		return auto, true
	}
	if s == "0" {
		return pt(0), true
	}
	for _, fn := range [...]string{"calc(", "min(", "max(", "clamp("} {
		if strings.HasPrefix(s, fn) {
			return calcLength(s, em, rem)
		}
	}
	num, u := splitUnit(s)
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return length{}, false
	}
	switch u {
	case "px":
		return pt(v * pxToPt), true
	case "pt":
		return pt(v), true
	case "pc":
		return pt(v * 12), true
	case "mm":
		return pt(v * Millimeter), true
	case "cm":
		return pt(v * 10 * Millimeter), true
	case "in":
		return pt(v * Inch), true
	case "q":
		return pt(v * Millimeter / 4), true
	case "em":
		return pt(v * em), true
	case "rem":
		return pt(v * rem), true
	case "ex", "ch":
		return pt(v * em / 2), true
	case "%":
		return length{v: v, u: uPct}, true
	}
	return length{}, false
}

// calcLength parses calc(), min(), max() and clamp() (s, lower case and
// trimmed) as a length: points, a percentage, or a percentage plus
// points (calc(100% - 2rem)).
func calcLength(s string, em, rem float64) (length, bool) {
	v, ok := evalCalc(s, em, rem)
	switch {
	case !ok:
		return length{}, false
	case v.num:
		if v.n != 0 {
			return length{}, false
		}
		return pt(0), true
	case v.pct == 0:
		return pt(v.n), true
	}
	return length{v: v.pct, u: uPct, add: v.n}, true
}

// calcVal is a value inside calc(): a number, or a length of points plus
// a percentage.
type calcVal struct {
	num bool
	n   float64 // the number, or the points
	pct float64
}

// evalCalc evaluates a math function (calc(), min(), max(), clamp()):
// any number of terms added, subtracted, multiplied and divided, nested
// parentheses and functions. Lengths resolve to points; percentages stay
// apart, so they resolve against the containing block later. min(),
// max() and clamp() need arguments that compare without it.
func evalCalc(s string, em, rem float64) (calcVal, bool) {
	p := calcParser{s: s, em: em, rem: rem}
	v, ok := p.term()
	p.space()
	if !ok || p.i != len(p.s) || math.IsNaN(v.n) || math.IsInf(v.n, 0) || math.IsNaN(v.pct) || math.IsInf(v.pct, 0) {
		return calcVal{}, false
	}
	return v, true
}

type calcParser struct {
	s       string
	i       int
	em, rem float64
}

func (p *calcParser) space() {
	for p.i < len(p.s) && isSpace(p.s[p.i]) {
		p.i++
	}
}

// sum parses terms added and subtracted. + and - need white space
// around them, as in CSS.
func (p *calcParser) sum() (calcVal, bool) {
	a, ok := p.product()
	for ok {
		p.space()
		if p.i+1 >= len(p.s) || (p.s[p.i] != '+' && p.s[p.i] != '-') || !isSpace(p.s[p.i+1]) {
			return a, true
		}
		op := p.s[p.i]
		p.i++
		var b calcVal
		if b, ok = p.product(); !ok || a.num != b.num {
			return calcVal{}, false
		}
		if op == '-' {
			b.n, b.pct = -b.n, -b.pct
		}
		a.n += b.n
		a.pct += b.pct
	}
	return calcVal{}, false
}

// product parses factors multiplied and divided: one side of * and the
// right side of / are numbers.
func (p *calcParser) product() (calcVal, bool) {
	a, ok := p.term()
	for ok {
		p.space()
		if p.i >= len(p.s) || (p.s[p.i] != '*' && p.s[p.i] != '/') {
			return a, true
		}
		op := p.s[p.i]
		p.i++
		var b calcVal
		if b, ok = p.term(); !ok {
			break
		}
		switch {
		case op == '/' && (!b.num || b.n == 0):
			return calcVal{}, false
		case op == '/':
			a.n, a.pct = a.n/b.n, a.pct/b.n
		case b.num:
			a.n, a.pct = a.n*b.n, a.pct*b.n
		case a.num:
			a = calcVal{n: b.n * a.n, pct: b.pct * a.n}
		default:
			return calcVal{}, false
		}
	}
	return calcVal{}, false
}

// term parses a number, a length, a percentage, a parenthesized sum, or
// calc(), min(), max() or clamp().
func (p *calcParser) term() (calcVal, bool) {
	p.space()
	if p.i >= len(p.s) {
		return calcVal{}, false
	}
	if p.s[p.i] == '(' {
		p.i++
		return p.close(p.sum())
	}
	for _, fn := range [...]string{"calc(", "min(", "max(", "clamp("} {
		if !strings.HasPrefix(p.s[p.i:], fn) {
			continue
		}
		p.i += len(fn)
		if fn == "calc(" {
			return p.close(p.sum())
		}
		var args []calcVal
		for {
			v, ok := p.sum()
			if !ok {
				return calcVal{}, false
			}
			args = append(args, v)
			p.space()
			if p.i < len(p.s) && p.s[p.i] == ',' {
				p.i++
				continue
			}
			break
		}
		if v, ok := p.close(calcVal{}, true); !ok {
			return v, false
		}
		return compare(fn[:len(fn)-1], args)
	}
	j := p.i
	for j < len(p.s) {
		c := p.s[j]
		if isSpace(c) || c == '(' || c == ')' || c == ',' || c == '*' || c == '/' || ((c == '+' || c == '-') && j > p.i && p.s[j-1] != 'e') {
			break
		}
		j++
	}
	tok := p.s[p.i:j]
	p.i = j
	if tok == "" {
		return calcVal{}, false
	}
	if n, err := strconv.ParseFloat(tok, 64); err == nil {
		return calcVal{num: true, n: n}, true
	}
	l, ok := parseLength(tok, p.em, p.rem)
	switch {
	case !ok || l.isAuto():
		return calcVal{}, false
	case l.u == uPct:
		return calcVal{n: l.add, pct: l.v}, true
	}
	return calcVal{n: l.v}, true
}

// close expects the ) that ends a function or parentheses.
func (p *calcParser) close(v calcVal, ok bool) (calcVal, bool) {
	p.space()
	if !ok || p.i >= len(p.s) || p.s[p.i] != ')' {
		return calcVal{}, false
	}
	p.i++
	return v, true
}

// compare evaluates min(), max() and clamp() of numbers, of lengths in
// points, or of percentages.
func compare(fn string, args []calcVal) (calcVal, bool) {
	if len(args) == 0 || fn == "clamp" && len(args) != 3 {
		return calcVal{}, false
	}
	// Numbers compare as numbers; lengths compare when all are points or
	// all are percentages.
	points, pcts := true, true
	for _, a := range args {
		if a.num != args[0].num {
			return calcVal{}, false
		}
		points = points && a.pct == 0
		pcts = pcts && a.n == 0
	}
	if !args[0].num && !points && !pcts {
		return calcVal{}, false
	}
	key := func(v calcVal) float64 { return v.n }
	if !points && !args[0].num {
		key = func(v calcVal) float64 { return v.pct }
	}
	out := args[0]
	switch fn {
	case "min":
		for _, a := range args[1:] {
			if key(a) < key(out) {
				out = a
			}
		}
	case "max":
		for _, a := range args[1:] {
			if key(a) > key(out) {
				out = a
			}
		}
	default:
		out = args[1]
		if key(out) > key(args[2]) {
			out = args[2]
		}
		if key(args[0]) > key(out) {
			out = args[0]
		}
	}
	return out, true
}

func splitUnit(s string) (num, unit string) {
	i := len(s)
	for i > 0 {
		c := s[i-1]
		if (c >= 'a' && c <= 'z') || c == '%' {
			i--
			continue
		}
		break
	}
	return s[:i], s[i:]
}

func isLength(s string) bool {
	if s == "auto" {
		return false
	}
	_, ok := parseLength(s, 16, 16)
	return ok
}

// Colors.

// Rgba is a color.
type Rgba struct {
	R, G, B, A float64 // 0..1
}

var transparent = Rgba{}

// Visible reports whether the color is not transparent.
func (c Rgba) Visible() bool { return c.A > 0 }

// parseColor parses a CSS color; current is currentcolor.
func parseColor(s string, current Rgba) (Rgba, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "transparent":
		return transparent, true
	case "currentcolor":
		return current, true
	}
	if strings.HasPrefix(s, "#") {
		return parseHex(s[1:])
	}
	if strings.HasPrefix(s, "color-mix(") && strings.HasSuffix(s, ")") {
		return parseColorMix(s[len("color-mix("):len(s)-1], current)
	}
	if open := strings.IndexByte(s, '('); open > 0 && strings.HasSuffix(s, ")") {
		fn := s[:open]
		args := strings.FieldsFunc(s[open+1:len(s)-1], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
		if len(args) < 3 || len(args) > 4 {
			return Rgba{}, false
		}
		alpha := 1.0
		if len(args) == 4 {
			a, ok := parseAlpha(args[3])
			if !ok {
				return Rgba{}, false
			}
			alpha = a
		}
		switch fn {
		case "rgb", "rgba":
			var c [3]float64
			for i := range 3 {
				v, ok := parseChannel(args[i])
				if !ok {
					return Rgba{}, false
				}
				c[i] = v
			}
			return Rgba{c[0], c[1], c[2], alpha}, true
		case "hsl", "hsla":
			h, err := strconv.ParseFloat(strings.TrimSuffix(args[0], "deg"), 64)
			sat, ok1 := parsePercent(args[1])
			lig, ok2 := parsePercent(args[2])
			if err != nil || !ok1 || !ok2 {
				return Rgba{}, false
			}
			r, g, b := hslToRGB(h, sat, lig)
			return Rgba{r, g, b, alpha}, true
		case "oklch", "oklab":
			l, ok := parseUnitOrPercent(args[0], 1)
			if !ok {
				return Rgba{}, false
			}
			var a, b float64
			if fn == "oklch" {
				c, ok1 := parseUnitOrPercent(args[1], 0.4)
				h, err := strconv.ParseFloat(strings.TrimSuffix(args[2], "deg"), 64)
				if args[2] == "none" {
					h, err = 0, nil
				}
				if !ok1 || err != nil {
					return Rgba{}, false
				}
				a, b = c*math.Cos(h*math.Pi/180), c*math.Sin(h*math.Pi/180)
			} else {
				var ok1, ok2 bool
				a, ok1 = parseUnitOrPercent(args[1], 0.4)
				b, ok2 = parseUnitOrPercent(args[2], 0.4)
				if !ok1 || !ok2 {
					return Rgba{}, false
				}
			}
			r, g, bb := oklabToSRGB(l, a, b)
			return Rgba{r, g, bb, alpha}, true
		}
		return Rgba{}, false
	}
	if c, ok := namedColors[s]; ok {
		return Rgba{float64(c>>16&0xff) / 255, float64(c>>8&0xff) / 255, float64(c&0xff) / 255, 1}, true
	}
	return Rgba{}, false
}

func parseHex(h string) (Rgba, bool) {
	v, err := strconv.ParseUint(h, 16, 64)
	if err != nil {
		return Rgba{}, false
	}
	nib := func(shift uint) float64 { return float64(v>>shift&0xf) * 17 / 255 }
	byt := func(shift uint) float64 { return float64(v>>shift&0xff) / 255 }
	switch len(h) {
	case 3:
		return Rgba{nib(8), nib(4), nib(0), 1}, true
	case 4:
		return Rgba{nib(12), nib(8), nib(4), nib(0)}, true
	case 6:
		return Rgba{byt(16), byt(8), byt(0), 1}, true
	case 8:
		return Rgba{byt(24), byt(16), byt(8), byt(0)}, true
	}
	return Rgba{}, false
}

func parseChannel(s string) (float64, bool) {
	if p, ok := strings.CutSuffix(s, "%"); ok {
		v, err := strconv.ParseFloat(p, 64)
		return clamp01(v / 100), err == nil
	}
	v, err := strconv.ParseFloat(s, 64)
	return clamp01(v / 255), err == nil
}

func parseAlpha(s string) (float64, bool) {
	if p, ok := strings.CutSuffix(s, "%"); ok {
		v, err := strconv.ParseFloat(p, 64)
		return clamp01(v / 100), err == nil
	}
	v, err := strconv.ParseFloat(s, 64)
	return clamp01(v), err == nil
}

func parsePercent(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	return clamp01(v / 100), err == nil
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Max(0, math.Min(1, v))
}

func hslToRGB(h, s, l float64) (float64, float64, float64) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	return r + m, g + m, b + m
}

// namedColors are the CSS named colors.
var namedColors = map[string]uint32{
	"aliceblue": 0xf0f8ff, "antiquewhite": 0xfaebd7, "aqua": 0x00ffff, "aquamarine": 0x7fffd4, "azure": 0xf0ffff,
	"beige": 0xf5f5dc, "bisque": 0xffe4c4, "black": 0x000000, "blanchedalmond": 0xffebcd, "blue": 0x0000ff,
	"blueviolet": 0x8a2be2, "brown": 0xa52a2a, "burlywood": 0xdeb887, "cadetblue": 0x5f9ea0, "chartreuse": 0x7fff00,
	"chocolate": 0xd2691e, "coral": 0xff7f50, "cornflowerblue": 0x6495ed, "cornsilk": 0xfff8dc, "crimson": 0xdc143c,
	"cyan": 0x00ffff, "darkblue": 0x00008b, "darkcyan": 0x008b8b, "darkgoldenrod": 0xb8860b, "darkgray": 0xa9a9a9,
	"darkgreen": 0x006400, "darkgrey": 0xa9a9a9, "darkkhaki": 0xbdb76b, "darkmagenta": 0x8b008b, "darkolivegreen": 0x556b2f,
	"darkorange": 0xff8c00, "darkorchid": 0x9932cc, "darkred": 0x8b0000, "darksalmon": 0xe9967a, "darkseagreen": 0x8fbc8f,
	"darkslateblue": 0x483d8b, "darkslategray": 0x2f4f4f, "darkslategrey": 0x2f4f4f, "darkturquoise": 0x00ced1, "darkviolet": 0x9400d3,
	"deeppink": 0xff1493, "deepskyblue": 0x00bfff, "dimgray": 0x696969, "dimgrey": 0x696969, "dodgerblue": 0x1e90ff,
	"firebrick": 0xb22222, "floralwhite": 0xfffaf0, "forestgreen": 0x228b22, "fuchsia": 0xff00ff, "gainsboro": 0xdcdcdc,
	"ghostwhite": 0xf8f8ff, "gold": 0xffd700, "goldenrod": 0xdaa520, "gray": 0x808080, "green": 0x008000,
	"greenyellow": 0xadff2f, "grey": 0x808080, "honeydew": 0xf0fff0, "hotpink": 0xff69b4, "indianred": 0xcd5c5c,
	"indigo": 0x4b0082, "ivory": 0xfffff0, "khaki": 0xf0e68c, "lavender": 0xe6e6fa, "lavenderblush": 0xfff0f5,
	"lawngreen": 0x7cfc00, "lemonchiffon": 0xfffacd, "lightblue": 0xadd8e6, "lightcoral": 0xf08080, "lightcyan": 0xe0ffff,
	"lightgoldenrodyellow": 0xfafad2, "lightgray": 0xd3d3d3, "lightgreen": 0x90ee90, "lightgrey": 0xd3d3d3, "lightpink": 0xffb6c1,
	"lightsalmon": 0xffa07a, "lightseagreen": 0x20b2aa, "lightskyblue": 0x87cefa, "lightslategray": 0x778899, "lightslategrey": 0x778899,
	"lightsteelblue": 0xb0c4de, "lightyellow": 0xffffe0, "lime": 0x00ff00, "limegreen": 0x32cd32, "linen": 0xfaf0e6,
	"magenta": 0xff00ff, "maroon": 0x800000, "mediumaquamarine": 0x66cdaa, "mediumblue": 0x0000cd, "mediumorchid": 0xba55d3,
	"mediumpurple": 0x9370db, "mediumseagreen": 0x3cb371, "mediumslateblue": 0x7b68ee, "mediumspringgreen": 0x00fa9a, "mediumturquoise": 0x48d1cc,
	"mediumvioletred": 0xc71585, "midnightblue": 0x191970, "mintcream": 0xf5fffa, "mistyrose": 0xffe4e1, "moccasin": 0xffe4b5,
	"navajowhite": 0xffdead, "navy": 0x000080, "oldlace": 0xfdf5e6, "olive": 0x808000, "olivedrab": 0x6b8e23,
	"orange": 0xffa500, "orangered": 0xff4500, "orchid": 0xda70d6, "palegoldenrod": 0xeee8aa, "palegreen": 0x98fb98,
	"paleturquoise": 0xafeeee, "palevioletred": 0xdb7093, "papayawhip": 0xffefd5, "peachpuff": 0xffdab9, "peru": 0xcd853f,
	"pink": 0xffc0cb, "plum": 0xdda0dd, "powderblue": 0xb0e0e6, "purple": 0x800080, "rebeccapurple": 0x663399,
	"red": 0xff0000, "rosybrown": 0xbc8f8f, "royalblue": 0x4169e1, "saddlebrown": 0x8b4513, "salmon": 0xfa8072,
	"sandybrown": 0xf4a460, "seagreen": 0x2e8b57, "seashell": 0xfff5ee, "sienna": 0xa0522d, "silver": 0xc0c0c0,
	"skyblue": 0x87ceeb, "slateblue": 0x6a5acd, "slategray": 0x708090, "slategrey": 0x708090, "snow": 0xfffafa,
	"springgreen": 0x00ff7f, "steelblue": 0x4682b4, "tan": 0xd2b48c, "teal": 0x008080, "thistle": 0xd8bfd8,
	"tomato": 0xff6347, "turquoise": 0x40e0d0, "violet": 0xee82ee, "wheat": 0xf5deb3, "white": 0xffffff,
	"whitesmoke": 0xf5f5f5, "yellow": 0xffff00, "yellowgreen": 0x9acd32,
}

// parseUnitOrPercent reads a number, or a percentage of full.
func parseUnitOrPercent(s string, full float64) (float64, bool) {
	if s == "none" {
		return 0, true
	}
	if p, ok := strings.CutSuffix(s, "%"); ok {
		v, err := strconv.ParseFloat(p, 64)
		return v / 100 * full, err == nil
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

// oklabToSRGB converts OKLab to sRGB, clamped to the gamut.
func oklabToSRGB(lightness, a, b float64) (float64, float64, float64) {
	l := lightness + 0.3963377774*a + 0.2158037573*b
	m := lightness - 0.1055613458*a - 0.0638541728*b
	s := lightness - 0.0894841775*a - 1.2914855480*b
	l, m, s = l*l*l, m*m*m, s*s*s
	r := 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	bl := -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return clamp01(gammaEncode(r)), clamp01(gammaEncode(g)), clamp01(gammaEncode(bl))
}

// srgbToOklab converts sRGB to OKLab.
func srgbToOklab(r, g, b float64) (float64, float64, float64) {
	r, g, b = gammaDecode(r), gammaDecode(g), gammaDecode(b)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s
}

func gammaEncode(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func gammaDecode(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// parseColorMix parses color-mix()'s arguments: "in space, a [p%], b [p%]".
// Colors mix with premultiplied alpha, in OKLab for the OK spaces and in
// sRGB otherwise.
func parseColorMix(args string, current Rgba) (Rgba, bool) {
	parts := splitOutside(args, ',')
	if len(parts) != 3 {
		return Rgba{}, false
	}
	space := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(parts[0]), "in "))
	type stop struct {
		c   Rgba
		p   float64
		has bool
	}
	read := func(s string) (stop, bool) {
		s = strings.TrimSpace(s)
		var st stop
		if i := strings.LastIndexByte(s, ' '); i > 0 && strings.HasSuffix(s, "%") && !strings.HasSuffix(s, ")") {
			v, err := strconv.ParseFloat(strings.TrimSuffix(s[i+1:], "%"), 64)
			if err != nil {
				return st, false
			}
			st.p, st.has = clamp01(v/100), true
			s = strings.TrimSpace(s[:i])
		}
		c, ok := parseColor(s, current)
		st.c = c
		return st, ok
	}
	x, ok1 := read(parts[1])
	y, ok2 := read(parts[2])
	if !ok1 || !ok2 {
		return Rgba{}, false
	}
	switch {
	case x.has && !y.has:
		y.p = 1 - x.p
	case y.has && !x.has:
		x.p = 1 - y.p
	case !x.has && !y.has:
		x.p, y.p = 0.5, 0.5
	}
	sum := x.p + y.p
	if sum <= 0 {
		return Rgba{}, false
	}
	alphaScale := math.Min(1, sum)
	px, py := x.p/sum, y.p/sum
	alpha := x.c.A*px + y.c.A*py
	if alpha <= 0 {
		return Rgba{0, 0, 0, 0}, true
	}
	var r, g, b float64
	if strings.HasPrefix(space, "ok") {
		l1, a1, b1 := srgbToOklab(x.c.R, x.c.G, x.c.B)
		l2, a2, b2 := srgbToOklab(y.c.R, y.c.G, y.c.B)
		w1, w2 := x.c.A*px/alpha, y.c.A*py/alpha
		r, g, b = oklabToSRGB(l1*w1+l2*w2, a1*w1+a2*w2, b1*w1+b2*w2)
	} else {
		w1, w2 := x.c.A*px/alpha, y.c.A*py/alpha
		r, g, b = x.c.R*w1+y.c.R*w2, x.c.G*w1+y.c.G*w2, x.c.B*w1+y.c.B*w2
	}
	return Rgba{r, g, b, alpha * alphaScale}, true
}

// gradientColor returns the first color of a gradient in a background,
// which live layout paints instead of the gradient; "" if there is none.
// A hairline pattern, a color ending within 2px and then transparent
// (TraceWaterfall's grid lines), paints nothing: filling the box with
// the line's color would hide what is on it.
func gradientColor(v string) string {
	for _, f := range fields(v) {
		name, args, ok := strings.Cut(f, "(")
		if !ok || !strings.HasSuffix(strings.ToLower(name), "gradient") {
			continue
		}
		parts := splitOutside(strings.TrimSuffix(args, ")"), ',')
		for i, part := range parts {
			for j, w := range fields(part) {
				if _, ok := parseColor(w, Rgba{}); !ok {
					continue
				}
				if hairline(fields(part)[j+1:], parts[i+1:]) {
					return ""
				}
				return w
			}
		}
	}
	return ""
}

// stripParens drops what is inside parentheses.
// slashOutsideParens is the index of the first "/" in v that isn't inside
// parentheses, or -1.
func slashOutsideParens(v string) int {
	depth := 0
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case '(':
			depth++
		case ')':
			depth--
		case '/':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func stripParens(v string) string {
	var b strings.Builder
	depth := 0
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case '(':
			depth++
		case ')':
			depth--
		default:
			if depth == 0 {
				b.WriteByte(v[i])
			}
		}
	}
	return b.String()
}

// hairline reports whether a color stop ends within 2px (stop) and the
// stops after it are transparent.
func hairline(stop, rest []string) bool {
	if len(stop) == 0 || len(rest) == 0 {
		return false
	}
	l, ok := parseLength(stop[len(stop)-1], 16, 16)
	if !ok || !l.fixed() || l.v > 2*pxToPt {
		return false
	}
	for _, r := range rest {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(r)), "transparent") {
			return false
		}
	}
	return true
}
