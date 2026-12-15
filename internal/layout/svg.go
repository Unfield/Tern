package layout

import (
	"math"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// Inline SVG, for live layout: an <svg> is a replaced box, as an image
// is, and its shapes are drawn as outlines a native view fills and
// strokes (DShape). Supported: path, circle, ellipse, rect (with rx,
// ry), line, polyline, polygon and g; viewBox with preserveAspectRatio's
// default (xMidYMid meet) or none; transform; fill, stroke,
// stroke-width, stroke-linecap, stroke-linejoin, fill-rule, fill-opacity,
// stroke-opacity, opacity on shapes, and currentColor, as attributes or
// CSS. Not supported: text, use, gradients and patterns, clip paths,
// masks, markers, dashes.

// Shape is an SVG shape to draw: its outline in absolute M, L, C and Z
// commands, in CSS pixels from the drawing's top left, and its paint.
type Shape struct {
	Path        string
	Fill        [4]float64 // alpha 0: no fill
	Stroke      [4]float64 // alpha 0: no stroke
	StrokeWidth float64
	Cap, Join   string // "" is butt and miter
	EvenOdd     bool
}

var svgTags = map[string]bool{"svg": true, "g": true, "path": true, "circle": true, "ellipse": true, "rect": true,
	"line": true, "polyline": true, "polygon": true}

// svgDoc is an <svg>'s content, in its user units.
type svgDoc struct {
	vb     [4]float64 // viewBox: x, y, width, height; width 0 if none
	none   bool       // preserveAspectRatio="none"
	shapes []svgShape
}

type svgShape struct {
	path    []float64 // commands: 'M' x y, 'L' x y, 'C' x1 y1 x2 y2 x y, 'Z'
	st      *style
	scale   float64 // the transform's scale, for the stroke width
	opacity float64
}

// svgSize is an <svg>'s size from its width and height attributes, or
// its viewBox, in CSS pixels; 0 if unknown.
func svgSize(n *html.Node) (w, h int) {
	w, h = attrPixels(n, "width"), attrPixels(n, "height")
	vb, ok := parseViewBox(attr(n, "viewBox"))
	switch {
	case !ok:
	case w == 0 && h == 0:
		w, h = int(math.Round(vb[2])), int(math.Round(vb[3]))
	case w == 0:
		w = int(math.Round(float64(h) * vb[2] / vb[3]))
	case h == 0:
		h = int(math.Round(float64(w) * vb[3] / vb[2]))
	}
	if w == 0 && h == 0 {
		w, h = 300, 150 // CSS's default size of a replaced element
	}
	return w, h
}

func parseViewBox(v string) ([4]float64, bool) {
	f := numbers(v)
	if len(f) != 4 || f[2] <= 0 || f[3] <= 0 {
		return [4]float64{}, false
	}
	return [4]float64{f[0], f[1], f[2], f[3]}, true
}

// svg reads an <svg> element's shapes, with st its computed style.
func (b *builder) svg(n *html.Node, st *style) *svgDoc {
	d := &svgDoc{}
	if vb, ok := parseViewBox(attr(n, "viewBox")); ok {
		d.vb = vb
	}
	d.none = strings.HasPrefix(strings.TrimSpace(attr(n, "preserveAspectRatio")), "none")
	b.svgKids(d, n, st, identity, 1)
	return d
}

type matrix [6]float64 // a b c d e f: x' = a x + c y + e, y' = b x + d y + f

var identity = matrix{1, 0, 0, 1, 0, 0}

func (m matrix) mul(n matrix) matrix {
	return matrix{
		m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1],
		m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5],
	}
}

func (m matrix) apply(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

func (b *builder) svgKids(d *svgDoc, n *html.Node, parent *style, m matrix, opacity float64) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || !svgTags[c.Data] || c.Data == "svg" {
			continue
		}
		st := b.st.compute(c, parent)
		if st.display == dNone {
			continue
		}
		cm := m
		if t := attr(c, "transform"); t != "" {
			cm = m.mul(parseTransform(t))
		}
		op := opacity * st.opacity
		if c.Data == "g" {
			b.svgKids(d, c, st, cm, op)
			continue
		}
		p := shapePath(c)
		if len(p) == 0 || st.hidden {
			continue
		}
		transformPath(p, cm)
		d.shapes = append(d.shapes, svgShape{path: p, st: st, scale: math.Sqrt(math.Abs(cm[0]*cm[3] - cm[1]*cm[2])), opacity: op})
	}
}

// draw returns the doc's shapes for a box of w by h points.
func (d *svgDoc) draw(w, h float64) []*Shape {
	pw, ph := w*ptToPx, h*ptToPx
	sx, sy, tx, ty := 1.0, 1.0, 0.0, 0.0
	if vb := d.vb; vb[2] > 0 {
		sx, sy = pw/vb[2], ph/vb[3]
		if !d.none {
			s := math.Min(sx, sy)
			sx, sy = s, s
		}
		tx = (pw-vb[2]*sx)/2 - vb[0]*sx
		ty = (ph-vb[3]*sy)/2 - vb[1]*sy
	}
	out := make([]*Shape, 0, len(d.shapes))
	for _, s := range d.shapes {
		p := s.st.svg
		sh := &Shape{Cap: p.cap, Join: p.join, EvenOdd: p.evenOdd}
		if c, ok := p.fill.resolve(s.st.color); ok {
			c.A *= p.fillOpacity * s.opacity
			sh.Fill = [4]float64{c.R, c.G, c.B, c.A}
		}
		if c, ok := p.stroke.resolve(s.st.color); ok && p.strokeWidth > 0 {
			c.A *= p.strokeOp * s.opacity
			sh.Stroke = [4]float64{c.R, c.G, c.B, c.A}
			sh.StrokeWidth = p.strokeWidth * s.scale * math.Sqrt(sx*sy)
		}
		if sh.Fill[3] == 0 && sh.Stroke[3] == 0 {
			continue
		}
		sh.Path = formatPath(s.path, sx, sy, tx, ty)
		out = append(out, sh)
	}
	return out
}

func (p paint) resolve(current Rgba) (Rgba, bool) {
	switch p.kind {
	case paintColor:
		return p.c, true
	case paintCurrent:
		return current, true
	}
	return Rgba{}, false
}

// Path commands in svgShape.path.
const (
	cmdM = -1
	cmdL = -2
	cmdC = -3
	cmdZ = -4
)

func transformPath(p []float64, m matrix) {
	if m == identity {
		return
	}
	for i := 0; i < len(p); {
		n := 0
		switch p[i] {
		case cmdM, cmdL:
			n = 1
		case cmdC:
			n = 3
		}
		for k := range n {
			j := i + 1 + 2*k
			p[j], p[j+1] = m.apply(p[j], p[j+1])
		}
		i += 1 + 2*n
	}
}

func formatPath(p []float64, sx, sy, tx, ty float64) string {
	var b strings.Builder
	num := func(v float64) {
		b.WriteString(strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64))
	}
	for i := 0; i < len(p); {
		n := 0
		switch p[i] {
		case cmdM:
			b.WriteString("M")
			n = 1
		case cmdL:
			b.WriteString("L")
			n = 1
		case cmdC:
			b.WriteString("C")
			n = 3
		case cmdZ:
			b.WriteString("Z")
		}
		for k := range n {
			j := i + 1 + 2*k
			b.WriteByte(' ')
			num(p[j]*sx + tx)
			b.WriteByte(' ')
			num(p[j+1]*sy + ty)
		}
		i += 1 + 2*n
		if i < len(p) {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// shapePath is an element's outline in its user units.
func shapePath(n *html.Node) []float64 {
	num := func(name string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(attr(n, name)), "px"), 64)
		return v
	}
	var p pathBuilder
	switch n.Data {
	case "path":
		return parsePathData(attr(n, "d"))
	case "line":
		p.move(num("x1"), num("y1"))
		p.line(num("x2"), num("y2"))
	case "polyline", "polygon":
		f := numbers(attr(n, "points"))
		if len(f) < 4 {
			return nil
		}
		p.move(f[0], f[1])
		for i := 2; i+1 < len(f); i += 2 {
			p.line(f[i], f[i+1])
		}
		if n.Data == "polygon" {
			p.close()
		}
	case "circle", "ellipse":
		cx, cy := num("cx"), num("cy")
		rx, ry := num("r"), num("r")
		if n.Data == "ellipse" {
			rx, ry = num("rx"), num("ry")
		}
		if rx <= 0 || ry <= 0 {
			return nil
		}
		p.ellipse(cx, cy, rx, ry)
	case "rect":
		x, y, w, h := num("x"), num("y"), num("width"), num("height")
		if w <= 0 || h <= 0 {
			return nil
		}
		_, hasRx := attrOK(n, "rx")
		_, hasRy := attrOK(n, "ry")
		rx, ry := num("rx"), num("ry")
		if !hasRx {
			rx = ry
		}
		if !hasRy {
			ry = rx
		}
		rx, ry = math.Min(math.Max(rx, 0), w/2), math.Min(math.Max(ry, 0), h/2)
		if rx == 0 || ry == 0 {
			p.move(x, y)
			p.line(x+w, y)
			p.line(x+w, y+h)
			p.line(x, y+h)
			p.close()
			break
		}
		p.move(x+rx, y)
		p.line(x+w-rx, y)
		p.arc(x+w-rx, y+ry, rx, ry, -math.Pi/2, 0)
		p.line(x+w, y+h-ry)
		p.arc(x+w-rx, y+h-ry, rx, ry, 0, math.Pi/2)
		p.line(x+rx, y+h)
		p.arc(x+rx, y+h-ry, rx, ry, math.Pi/2, math.Pi)
		p.line(x, y+ry)
		p.arc(x+rx, y+ry, rx, ry, math.Pi, 3*math.Pi/2)
		p.close()
	}
	return p.p
}

type pathBuilder struct {
	p              []float64
	x, y, sx, sy   float64 // the current point and the subpath's start
	cx, cy         float64 // the last control point, for S and T
	quad, smoothOK bool
}

func (b *pathBuilder) move(x, y float64) {
	b.p = append(b.p, cmdM, x, y)
	b.x, b.y, b.sx, b.sy = x, y, x, y
	b.smoothOK = false
}

func (b *pathBuilder) line(x, y float64) {
	if len(b.p) == 0 {
		b.move(b.x, b.y)
	}
	b.p = append(b.p, cmdL, x, y)
	b.x, b.y = x, y
	b.smoothOK = false
}

func (b *pathBuilder) cubic(x1, y1, x2, y2, x, y float64) {
	if len(b.p) == 0 {
		b.move(b.x, b.y)
	}
	b.p = append(b.p, cmdC, x1, y1, x2, y2, x, y)
	b.x, b.y = x, y
	b.cx, b.cy, b.quad, b.smoothOK = x2, y2, false, true
}

func (b *pathBuilder) quadratic(qx, qy, x, y float64) {
	x0, y0 := b.x, b.y
	b.cubic(x0+2.0/3*(qx-x0), y0+2.0/3*(qy-y0), x+2.0/3*(qx-x), y+2.0/3*(qy-y), x, y)
	b.cx, b.cy, b.quad = qx, qy, true
}

func (b *pathBuilder) close() {
	if len(b.p) == 0 {
		return
	}
	b.p = append(b.p, cmdZ)
	b.x, b.y = b.sx, b.sy
	b.smoothOK = false
}

// arc adds an elliptical arc around cx, cy from angle a0 to a1 as cubic
// Béziers of at most a quarter turn each.
func (b *pathBuilder) arc(cx, cy, rx, ry, a0, a1 float64) {
	b.arcRot(cx, cy, rx, ry, 0, a0, a1)
}

func (b *pathBuilder) arcRot(cx, cy, rx, ry, phi, a0, a1 float64) {
	cos, sin := math.Cos(phi), math.Sin(phi)
	pt := func(a float64) (float64, float64) {
		x, y := rx*math.Cos(a), ry*math.Sin(a)
		return cx + x*cos - y*sin, cy + x*sin + y*cos
	}
	der := func(a float64) (float64, float64) {
		x, y := -rx*math.Sin(a), ry*math.Cos(a)
		return x*cos - y*sin, x*sin + y*cos
	}
	n := int(math.Ceil(math.Abs(a1-a0)/(math.Pi/2) - 1e-9))
	if n < 1 {
		n = 1
	}
	step := (a1 - a0) / float64(n)
	k := 4.0 / 3 * math.Tan(step/4)
	a := a0
	for range n {
		x0, y0 := pt(a)
		dx0, dy0 := der(a)
		x1, y1 := pt(a + step)
		dx1, dy1 := der(a + step)
		b.cubic(x0+k*dx0, y0+k*dy0, x1-k*dx1, y1-k*dy1, x1, y1)
		a += step
	}
}

func (b *pathBuilder) ellipse(cx, cy, rx, ry float64) {
	b.move(cx+rx, cy)
	b.arc(cx, cy, rx, ry, 0, 2*math.Pi)
	b.close()
}

// svgArc adds the arc of an A command from the current point to x, y
// (SVG 2, appendix B.2.4).
func (b *pathBuilder) svgArc(rx, ry, rot float64, large, sweep bool, x, y float64) {
	x0, y0 := b.x, b.y
	if x0 == x && y0 == y {
		return
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	if rx == 0 || ry == 0 {
		b.line(x, y)
		return
	}
	phi := rot * math.Pi / 180
	cos, sin := math.Cos(phi), math.Sin(phi)
	dx, dy := (x0-x)/2, (y0-y)/2
	x1 := cos*dx + sin*dy
	y1 := -sin*dx + cos*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		s := math.Sqrt(l)
		rx, ry = rx*s, ry*s
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	co := math.Sqrt(math.Max(0, num/den))
	if large == sweep {
		co = -co
	}
	cx1, cy1 := co*rx*y1/ry, -co*ry*x1/rx
	cx := cos*cx1 - sin*cy1 + (x0+x)/2
	cy := sin*cx1 + cos*cy1 + (y0+y)/2
	angle := func(ux, uy, vx, vy float64) float64 {
		a := math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
		return a
	}
	t1 := angle(1, 0, (x1-cx1)/rx, (y1-cy1)/ry)
	dt := angle((x1-cx1)/rx, (y1-cy1)/ry, (-x1-cx1)/rx, (-y1-cy1)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	b.arcRot(cx, cy, rx, ry, phi, t1, t1+dt)
	// End exactly where the command says.
	b.p[len(b.p)-2], b.p[len(b.p)-1] = x, y
	b.x, b.y = x, y
}

// parsePathData parses SVG path data into absolute commands. It stops at
// the first error, keeping what came before, as SVG asks.
func parsePathData(d string) []float64 {
	var b pathBuilder
	s := pathScanner{s: d}
	var cmd byte
	for {
		c, ok := s.command()
		switch {
		case ok:
			cmd = c
		case cmd == 0 || s.done():
			return b.p
		case cmd == 'M':
			cmd = 'L' // numbers after a moveto are linetos
		case cmd == 'm':
			cmd = 'l'
		}
		rel := cmd >= 'a'
		ox, oy := 0.0, 0.0
		if rel {
			ox, oy = b.x, b.y
		}
		args := map[byte]int{'m': 2, 'l': 2, 'h': 1, 'v': 1, 'c': 6, 's': 4, 'q': 4, 't': 2, 'a': 7, 'z': 0}[cmd|0x20]
		var a [7]float64
		for i := range args {
			if cmd|0x20 == 'a' && (i == 3 || i == 4) {
				f, ok := s.flag()
				if !ok {
					return b.p
				}
				a[i] = f
				continue
			}
			v, ok := s.number()
			if !ok {
				return b.p
			}
			a[i] = v
		}
		switch cmd | 0x20 {
		case 'm':
			b.move(ox+a[0], oy+a[1])
		case 'l':
			b.line(ox+a[0], oy+a[1])
		case 'h':
			b.line(ox+a[0], b.y)
		case 'v':
			if rel {
				b.line(b.x, b.y+a[0])
			} else {
				b.line(b.x, a[0])
			}
		case 'c':
			b.cubic(ox+a[0], oy+a[1], ox+a[2], oy+a[3], ox+a[4], oy+a[5])
		case 's':
			x1, y1 := b.x, b.y
			if b.smoothOK && !b.quad {
				x1, y1 = 2*b.x-b.cx, 2*b.y-b.cy
			}
			b.cubic(x1, y1, ox+a[0], oy+a[1], ox+a[2], oy+a[3])
		case 'q':
			b.quadratic(ox+a[0], oy+a[1], ox+a[2], oy+a[3])
		case 't':
			qx, qy := b.x, b.y
			if b.smoothOK && b.quad {
				qx, qy = 2*b.x-b.cx, 2*b.y-b.cy
			}
			b.quadratic(qx, qy, ox+a[0], oy+a[1])
		case 'a':
			b.svgArc(a[0], a[1], a[2], a[3] != 0, a[4] != 0, ox+a[5], oy+a[6])
		case 'z':
			b.close()
		}
		if cmd|0x20 == 'z' {
			cmd = 0
			if !s.peekCommand() {
				break
			}
		}
	}
	return b.p
}

type pathScanner struct {
	s string
	i int
}

func (p *pathScanner) skip() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == ',' || p.s[p.i] == '\t' || p.s[p.i] == '\n' || p.s[p.i] == '\r') {
		p.i++
	}
}

func (p *pathScanner) done() bool { p.skip(); return p.i >= len(p.s) }

func (p *pathScanner) peekCommand() bool {
	p.skip()
	return p.i < len(p.s) && strings.IndexByte("MmLlHhVvCcSsQqTtAaZz", p.s[p.i]) >= 0
}

func (p *pathScanner) command() (byte, bool) {
	if !p.peekCommand() {
		return 0, false
	}
	c := p.s[p.i]
	p.i++
	return c, true
}

func (p *pathScanner) flag() (float64, bool) {
	p.skip()
	if p.i < len(p.s) && (p.s[p.i] == '0' || p.s[p.i] == '1') {
		p.i++
		return float64(p.s[p.i-1] - '0'), true
	}
	return 0, false
}

// number scans a number: 1.5.5 is two, 1-2 is two, 1e3 is one.
func (p *pathScanner) number() (float64, bool) {
	p.skip()
	start := p.i
	i := p.i
	if i < len(p.s) && (p.s[i] == '-' || p.s[i] == '+') {
		i++
	}
	digits, dot := false, false
	for i < len(p.s) {
		c := p.s[i]
		switch {
		case c >= '0' && c <= '9':
			digits = true
		case c == '.' && !dot:
			dot = true
		default:
			goto exp
		}
		i++
	}
exp:
	if !digits {
		return 0, false
	}
	if i < len(p.s) && (p.s[i] == 'e' || p.s[i] == 'E') {
		j := i + 1
		if j < len(p.s) && (p.s[j] == '-' || p.s[j] == '+') {
			j++
		}
		if j < len(p.s) && p.s[j] >= '0' && p.s[j] <= '9' {
			for j < len(p.s) && p.s[j] >= '0' && p.s[j] <= '9' {
				j++
			}
			i = j
		}
	}
	v, err := strconv.ParseFloat(p.s[start:i], 64)
	if err != nil {
		return 0, false
	}
	p.i = i
	return v, true
}

// numbers parses a list of numbers separated by spaces or commas.
func numbers(s string) []float64 {
	p := pathScanner{s: s}
	var out []float64
	for !p.done() {
		v, ok := p.number()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// parseTransform parses an SVG transform list.
func parseTransform(t string) matrix {
	m := identity
	for {
		t = strings.TrimLeft(t, " ,\t\n")
		open := strings.IndexByte(t, '(')
		end := strings.IndexByte(t, ')')
		if open < 0 || end < open {
			return m
		}
		name := strings.TrimSpace(t[:open])
		a := numbers(t[open+1 : end])
		t = t[end+1:]
		var n matrix
		switch {
		case name == "matrix" && len(a) == 6:
			n = matrix{a[0], a[1], a[2], a[3], a[4], a[5]}
		case name == "translate" && len(a) >= 1:
			n = identity
			n[4] = a[0]
			if len(a) > 1 {
				n[5] = a[1]
			}
		case name == "scale" && len(a) >= 1:
			sy := a[0]
			if len(a) > 1 {
				sy = a[1]
			}
			n = matrix{a[0], 0, 0, sy, 0, 0}
		case name == "rotate" && len(a) >= 1:
			r := a[0] * math.Pi / 180
			n = matrix{math.Cos(r), math.Sin(r), -math.Sin(r), math.Cos(r), 0, 0}
			if len(a) == 3 {
				n = matrix{1, 0, 0, 1, a[1], a[2]}.mul(n).mul(matrix{1, 0, 0, 1, -a[1], -a[2]})
			}
		case name == "skewX" && len(a) == 1:
			n = matrix{1, 0, math.Tan(a[0] * math.Pi / 180), 1, 0, 0}
		case name == "skewY" && len(a) == 1:
			n = matrix{1, math.Tan(a[0] * math.Pi / 180), 0, 1, 0, 0}
		default:
			continue
		}
		m = m.mul(n)
	}
}
