package pdf

import (
	"bytes"
	"fmt"
	"math"

	"github.com/Unfield/Tern/internal/layout"
)

// contentWriter writes a page's content stream. Layout coordinates have
// their origin at the top left; PDF's is at the bottom left.
type contentWriter struct {
	b     bytes.Buffer
	res   *resources
	fonts *layout.FontSet
	h     float64 // page height
}

func (c *contentWriter) printf(format string, args ...any) {
	fmt.Fprintf(&c.b, format, args...)
}

func (c *contentWriter) item(it layout.Item) {
	switch it.Kind {
	case layout.IBox:
		c.box(it)
	case layout.IRect:
		c.fillRect(it.X, it.Y, it.W, it.H, it.Color)
	case layout.IText:
		c.text(it)
	case layout.IImage:
		if it.W > 0 && it.H > 0 {
			c.printf("q %s 0 0 %s %s %s cm /%s Do Q\n", num(it.W), num(it.H), num(it.X), num(c.h-it.Y-it.H), c.res.image(it.Img))
		}
	}
}

// fill sets the fill color, in a graphics state the caller restores
// when the color is translucent.
func (c *contentWriter) fill(col layout.Rgba) {
	if col.A < 1 {
		c.printf("/%s gs ", c.res.alpha(col.A))
	}
	c.printf("%s %s %s rg\n", num3(col.R), num3(col.G), num3(col.B))
}

func (c *contentWriter) stroke(col layout.Rgba) {
	if col.A < 1 {
		c.printf("/%s gs ", c.res.alpha(col.A))
	}
	c.printf("%s %s %s RG\n", num3(col.R), num3(col.G), num3(col.B))
}

func num3(v float64) string {
	return num(math.Round(v*1000) / 1000)
}

func (c *contentWriter) fillRect(x, y, w, h float64, col layout.Rgba) {
	if !col.Visible() || w <= 0 || h <= 0 {
		return
	}
	c.printf("q ")
	c.fill(col)
	c.printf("%s %s %s %s re f Q\n", num(x), num(c.h-y-h), num(w), num(h))
}

// roundRect adds a rectangle with rounded corners (tl, tr, br, bl) to the
// path.
func (c *contentWriter) roundRect(x, y, w, h float64, r [4]float64) {
	// Radii can't be more than half the box.
	limit := math.Min(w, h) / 2
	for i := range r {
		r[i] = math.Max(0, math.Min(r[i], limit))
	}
	if r == [4]float64{} {
		c.printf("%s %s %s %s re\n", num(x), num(c.h-y-h), num(w), num(h))
		return
	}
	const k = 0.5523 // control point distance for a quarter circle
	Y := func(v float64) string { return num(c.h - v) }
	X := num
	c.printf("%s %s m\n", X(x+r[0]), Y(y))
	c.printf("%s %s l\n", X(x+w-r[1]), Y(y))
	if r[1] > 0 {
		c.printf("%s %s %s %s %s %s c\n", X(x+w-r[1]+k*r[1]), Y(y), X(x+w), Y(y+r[1]-k*r[1]), X(x+w), Y(y+r[1]))
	}
	c.printf("%s %s l\n", X(x+w), Y(y+h-r[2]))
	if r[2] > 0 {
		c.printf("%s %s %s %s %s %s c\n", X(x+w), Y(y+h-r[2]+k*r[2]), X(x+w-r[2]+k*r[2]), Y(y+h), X(x+w-r[2]), Y(y+h))
	}
	c.printf("%s %s l\n", X(x+r[3]), Y(y+h))
	if r[3] > 0 {
		c.printf("%s %s %s %s %s %s c\n", X(x+r[3]-k*r[3]), Y(y+h), X(x), Y(y+h-r[3]+k*r[3]), X(x), Y(y+h-r[3]))
	}
	c.printf("%s %s l\n", X(x), Y(y+r[0]))
	if r[0] > 0 {
		c.printf("%s %s %s %s %s %s c\n", X(x), Y(y+r[0]-k*r[0]), X(x+r[0]-k*r[0]), Y(y), X(x+r[0]), Y(y))
	}
	c.printf("h\n")
}

func (c *contentWriter) box(it layout.Item) {
	if it.W <= 0 || it.H <= 0 {
		return
	}
	if it.Color.Visible() {
		c.printf("q ")
		c.fill(it.Color)
		c.roundRect(it.X, it.Y, it.W, it.H, it.Radius)
		c.printf("f Q\n")
	}
	b := it.Border
	uniform := b[0].Visible()
	for i := 1; i < 4; i++ {
		if b[i] != b[0] {
			uniform = false
		}
	}
	if uniform {
		// One stroke along the middle of the border.
		bw := b[0].Width
		r := it.Radius
		for i := range r {
			r[i] = math.Max(0, r[i]-bw/2)
		}
		c.printf("q ")
		c.stroke(b[0].Color)
		c.printf("%s w %s", num(bw), dash(b[0].Style, bw))
		c.roundRect(it.X+bw/2, it.Y+bw/2, it.W-bw, it.H-bw, r)
		c.printf("S Q\n")
		return
	}
	x0, y0, x1, y1 := it.X, it.Y, it.X+it.W, it.Y+it.H
	// Each side's outer and inner corners: top, right, bottom, left.
	outer := [4][2][2]float64{{{x0, y0}, {x1, y0}}, {{x1, y0}, {x1, y1}}, {{x1, y1}, {x0, y1}}, {{x0, y1}, {x0, y0}}}
	ix0, iy0, ix1, iy1 := x0+b[layout.Left].Width*vis(b[layout.Left]), y0+b[layout.Top].Width*vis(b[layout.Top]), x1-b[layout.Right].Width*vis(b[layout.Right]), y1-b[layout.Bottom].Width*vis(b[layout.Bottom])
	inner := [4][2][2]float64{{{ix0, iy0}, {ix1, iy0}}, {{ix1, iy0}, {ix1, iy1}}, {{ix1, iy1}, {ix0, iy1}}, {{ix0, iy1}, {ix0, iy0}}}
	for side, s := range b {
		if !s.Visible() {
			continue
		}
		if s.Style == "solid" {
			// A trapezoid, so corners meet at a miter. Where no border
			// meets it, it reaches a little past the box, so the borders
			// of adjacent table cells join without a seam.
			o, in := outer[side], inner[side]
			if s.Color.A == 1 {
				o, in = extend(o, side, b), extend(in, side, b)
			}
			c.printf("q ")
			c.fill(s.Color)
			c.printf("%s %s m %s %s l %s %s l %s %s l h f Q\n",
				num(o[0][0]), num(c.h-o[0][1]), num(o[1][0]), num(c.h-o[1][1]),
				num(in[1][0]), num(c.h-in[1][1]), num(in[0][0]), num(c.h-in[0][1]))
			continue
		}
		// Dashed and dotted sides: a stroke along the middle.
		var ax, ay, bx, by float64
		hw := s.Width / 2
		switch side {
		case layout.Top:
			ax, ay, bx, by = x0, y0+hw, x1, y0+hw
		case layout.Right:
			ax, ay, bx, by = x1-hw, y0, x1-hw, y1
		case layout.Bottom:
			ax, ay, bx, by = x0, y1-hw, x1, y1-hw
		case layout.Left:
			ax, ay, bx, by = x0+hw, y0, x0+hw, y1
		}
		c.printf("q ")
		c.stroke(s.Color)
		c.printf("%s w %s%s %s m %s %s l S Q\n", num(s.Width), dash(s.Style, s.Width), num(ax), num(c.h-ay), num(bx), num(c.h-by))
	}
}

// extend lengthens a side's edge by a hair at the ends where the
// neighboring sides have no border.
func extend(e [2][2]float64, side int, b [4]layout.BorderSide) [2][2]float64 {
	const hair = 0.2
	before, after := b[(side+3)%4], b[(side+1)%4]
	// Directions of the edge, clockwise: right, down, left, up.
	dx := [4]float64{1, 0, -1, 0}[side]
	dy := [4]float64{0, 1, 0, -1}[side]
	if !before.Visible() {
		e[0][0] -= dx * hair
		e[0][1] -= dy * hair
	}
	if !after.Visible() {
		e[1][0] += dx * hair
		e[1][1] += dy * hair
	}
	return e
}

func vis(b layout.BorderSide) float64 {
	if b.Visible() {
		return 1
	}
	return 0
}

func dash(style string, w float64) string {
	switch style {
	case "dashed":
		return fmt.Sprintf("[%s %s] 0 d ", num(3*w), num(3*w))
	case "dotted":
		return fmt.Sprintf("1 J [0 %s] 0 d ", num(2*w))
	}
	return ""
}

// text shows a run of text, switching fonts where its face lacks
// glyphs.
func (c *contentWriter) text(it layout.Item) {
	if it.Text == "" || !it.Color.Visible() {
		return
	}
	c.printf("q ")
	c.fill(it.Color)
	c.printf("BT\n")
	if it.Spacing != 0 {
		c.printf("%s Tc\n", num(it.Spacing))
	}
	x := it.X
	for _, run := range c.fonts.Shape(it.Face, it.Text) {
		u := c.res.font(run.Face)
		c.printf("/%s %s Tf 1 0 0 1 %s %s Tm <", u.name, num(it.Size), num(x), num(c.h-it.Y))
		for i, g := range run.Gids {
			if _, ok := u.runes[g]; !ok {
				u.runes[g] = run.Runes[i]
			}
			c.printf("%04X", g)
		}
		c.printf("> Tj\n")
		x += run.Width*it.Size + it.Spacing*float64(len(run.Gids))
	}
	c.printf("ET Q\n")
}
