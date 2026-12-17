package layout

import (
	"math"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// SVG gradients: a fill of url(#id) that names a <linearGradient> or
// <radialGradient> (x1, y1, x2, y2; cx, cy, r; gradientUnits; stops
// with offset, stop-color and stop-opacity, also inherited through
// href). The host fills the shape with it. gradientTransform, fx, fy and
// spreadMethod are ignored.

type svgGradient struct {
	radial    bool
	userSpace bool       // gradientUnits="userSpaceOnUse"
	geo       [4]float64 // x1 y1 x2 y2, or cx cy r r
	pct       [4]bool    // which of geo are percentages
	pos       []float64
	cols      []Rgba
	m         matrix // the shape's transform, for userSpaceOnUse
	vb        [2]float64
}

// svgGradientOf returns the gradient n's fill names, or nil.
func (b *builder) svgGradientOf(n *html.Node, st *style) *svgGradient {
	if st.svg.fill.kind != paintURL || st.svg.fillURL == "" {
		return nil
	}
	g := svgByID(n, st.svg.fillURL)
	if g == nil || !strings.EqualFold(g.Data, "linearGradient") && !strings.EqualFold(g.Data, "radialGradient") {
		return nil
	}
	gr := &svgGradient{radial: strings.EqualFold(g.Data, "radialGradient")}
	gr.userSpace = attr(g, "gradientUnits") == "userSpaceOnUse"
	def := [4]string{"0%", "0%", "100%", "0%"}
	names := [4]string{"x1", "y1", "x2", "y2"}
	if gr.radial {
		def = [4]string{"50%", "50%", "50%", "50%"}
		names = [4]string{"cx", "cy", "r", "r"}
	}
	for i, name := range names {
		v := strings.TrimSpace(attr(g, name))
		if v == "" {
			v = def[i]
		}
		if p, ok := strings.CutSuffix(v, "%"); ok {
			f, _ := strconv.ParseFloat(p, 64)
			gr.geo[i], gr.pct[i] = f/100, true
			continue
		}
		f, _ := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		gr.geo[i] = f
	}
	// The stops: the gradient's, or those of the one it references.
	src := g
	for range 4 {
		if hasStops(src) {
			break
		}
		href := attr(src, "href")
		if href == "" {
			href = attr(src, "xlink:href")
		}
		id, ok := strings.CutPrefix(href, "#")
		if !ok {
			break
		}
		next := svgByID(src, id)
		if next == nil {
			break
		}
		src = next
	}
	gst := b.st.compute(src, st)
	for c := src.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || c.Data != "stop" {
			continue
		}
		off := strings.TrimSpace(attr(c, "offset"))
		var p float64
		if v, ok := strings.CutSuffix(off, "%"); ok {
			p, _ = strconv.ParseFloat(v, 64)
			p /= 100
		} else {
			p, _ = strconv.ParseFloat(off, 64)
		}
		color, opacity := attr(c, "stop-color"), attr(c, "stop-opacity")
		for _, d := range parseDecls(attr(c, "style")) {
			switch d.name {
			case "stop-color":
				color = d.value
			case "stop-opacity":
				opacity = d.value
			}
		}
		col := Rgba{0, 0, 0, 1}
		if color != "" {
			if cc, ok := parseColor(strings.ToLower(strings.TrimSpace(color)), gst.color); ok {
				col = cc
			}
		}
		if o, ok := parseAlpha(strings.TrimSpace(opacity)); ok && opacity != "" {
			col.A *= o
		}
		p = math.Min(math.Max(p, 0), 1)
		if n := len(gr.pos); n > 0 {
			p = math.Max(p, gr.pos[n-1])
		}
		gr.pos = append(gr.pos, p)
		gr.cols = append(gr.cols, col)
	}
	if len(gr.pos) == 0 {
		return nil
	}
	return gr
}

func hasStops(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "stop" {
			return true
		}
	}
	return false
}

// spec formats the gradient for a shape whose path (in the drawing's
// user units) view maps to a box of pw by ph pixels.
func (g *svgGradient) spec(path []float64, view matrix, pw, ph, opacity float64) string {
	if pw <= 0 || ph <= 0 {
		return ""
	}
	// Where the gradient's points are, in the drawing's user units.
	var pt func(x, y float64, px, py bool) (float64, float64)
	if g.userSpace {
		m := g.m
		pt = func(x, y float64, px, py bool) (float64, float64) {
			if px {
				x *= g.vb[0]
			}
			if py {
				y *= g.vb[1]
			}
			return m.apply(x, y)
		}
	} else {
		x0, y0, x1, y1 := pathBox(path)
		if x1 <= x0 || y1 <= y0 {
			return ""
		}
		pt = func(x, y float64, _, _ bool) (float64, float64) {
			return x0 + x*(x1-x0), y0 + y*(y1-y0)
		}
	}
	var geo [4]float64
	kind := byte('L')
	if g.radial {
		kind = 'R'
		cx, cy := pt(g.geo[0], g.geo[1], g.pct[0], g.pct[1])
		ex, _ := pt(g.geo[0]+g.geo[2], g.geo[1], g.pct[0], g.pct[1])
		_, ey := pt(g.geo[0], g.geo[1]+g.geo[2], g.pct[0], g.pct[1])
		cx, cy = view.apply(cx, cy)
		ex, ey = view.apply(ex, ey)
		geo = [4]float64{cx / pw, cy / ph, math.Abs(ex-cx) / pw, math.Abs(ey-cy) / ph}
		if geo[2] == 0 || geo[3] == 0 {
			return ""
		}
	} else {
		x0, y0 := view.apply(pt(g.geo[0], g.geo[1], g.pct[0], g.pct[1]))
		x1, y1 := view.apply(pt(g.geo[2], g.geo[3], g.pct[2], g.pct[3]))
		geo = [4]float64{x0 / pw, y0 / ph, x1 / pw, y1 / ph}
	}
	cols := make([]Rgba, len(g.cols))
	for i, c := range g.cols {
		c.A *= opacity
		cols[i] = c
	}
	return formatGradient(kind, geo, g.pos, cols)
}

// pathBox is the bounds of a path's points.
func pathBox(p []float64) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := 0; i < len(p); {
		n := 0
		switch p[i] {
		case cmdM, cmdL:
			n = 1
		case cmdC:
			n = 3
		}
		for k := range n {
			x, y := p[i+1+2*k], p[i+2+2*k]
			x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
		}
		i += 1 + 2*n
	}
	return
}
