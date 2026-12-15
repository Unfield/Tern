package layout

import (
	"math"
	"strings"
	"testing"
)

func shapesOf(f *Frame) []*Shape {
	var out []*Shape
	for _, k := range f.Kids {
		if k.Draw != nil && k.Draw.Kind == DShape {
			out = append(out, k.Draw.Shape)
		}
	}
	return out
}

func TestSVGIcon(t *testing.T) {
	// The search box's magnifier: viewBox 16, drawn at 14 by 14.
	_, f := layPos(t, `p{color:#336699}`,
		`<p><svg id="s" viewBox="0 0 16 16" width="14" height="14"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5" /><path d="M10.5 10.5L14 14" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" /></svg></p>`)
	s := f["s"]
	if s == nil || s.W != 14 || s.H != 14 {
		t.Fatalf("svg frame %+v", s)
	}
	sh := shapesOf(s)
	if len(sh) != 2 {
		t.Fatalf("%d shapes", len(sh))
	}
	blue := [4]float64{0x33 / 255.0, 0x66 / 255.0, 0x99 / 255.0, 1}
	c, line := sh[0], sh[1]
	if c.Fill[3] != 0 || c.Stroke != blue || !close2(c.StrokeWidth, 1.5*14/16) {
		t.Errorf("circle paint %+v", c)
	}
	// The circle starts at its right: (7+4.5) * 14/16.
	if !strings.HasPrefix(c.Path, "M 10.06 6.13 C ") || !strings.HasSuffix(c.Path, " Z") || strings.Count(c.Path, "C") != 4 {
		t.Errorf("circle path %q", c.Path)
	}
	// The path has no fill attribute: SVG fills black by default.
	if line.Path != "M 9.19 9.19 L 12.25 12.25" || line.Cap != "round" || line.Fill != [4]float64{0, 0, 0, 1} {
		t.Errorf("line %+v", line)
	}
}

// TestSVGStyles: CSS overrides presentation attributes, inherits through
// g, and sizes the svg.
func TestSVGStyles(t *testing.T) {
	_, f := layPos(t, `svg{width:20px;height:10px;fill:none;stroke:red;stroke-width:2} .on{stroke:blue} .r{stroke:red}`,
		`<div><svg id="s" viewBox="0 0 10 10" fill="green"><g class="on" stroke-linejoin="round"><polyline points="1 1 9 9 1 9" /></g><rect class="r" x="2" y="2" width="6" height="6" rx="1" stroke="black" /><line x1="0" y1="0" x2="1" y2="1" stroke="black" /></svg></div>`)
	s := f["s"]
	if s.W != 20 || s.H != 10 {
		t.Fatalf("svg is %vx%v", s.W, s.H)
	}
	sh := shapesOf(s)
	if len(sh) != 3 {
		t.Fatalf("%d shapes", len(sh))
	}
	// meet: scale 1, centered horizontally (5 px each side).
	if sh[0].Path != "M 6 1 L 14 9 L 6 9" || sh[0].Fill[3] != 0 || sh[0].Stroke != [4]float64{0, 0, 1, 1} || sh[0].Join != "round" || sh[0].StrokeWidth != 2 {
		t.Errorf("polyline %+v", sh[0])
	}
	// The rect's own rule beats its attribute; the line's attribute beats
	// what it inherits.
	if sh[1].Stroke != [4]float64{1, 0, 0, 1} || strings.Count(sh[1].Path, "C") != 4 {
		t.Errorf("rect %+v", sh[1])
	}
	if sh[2].Stroke != [4]float64{0, 0, 0, 1} {
		t.Errorf("line %+v", sh[2])
	}
}

func TestPathData(t *testing.T) {
	cases := []struct{ d, want string }{
		{"M1 2L3 4", "M 1 2 L 3 4"},
		{"m1 2 3 4 h2v-1z", "M 1 2 L 4 6 L 6 6 L 6 5 Z"},
		{"M0,0 H10 V10 H0 Z", "M 0 0 L 10 0 L 10 10 L 0 10 Z"},
		{"M0 0Q5 10 10 0T20 0", "M 0 0 C 3.33 6.67 6.67 6.67 10 0 C 13.33 -6.67 16.67 -6.67 20 0"},
		{"M0 0C1 1 2 1 3 0S5-1 6 0", "M 0 0 C 1 1 2 1 3 0 C 4 -1 5 -1 6 0"},
		{"M.5.5l1e1-2", "M 0.5 0.5 L 10.5 -1.5"},
		{"M0 0 L 1", "M 0 0"}, // an error ends the path
	}
	for _, c := range cases {
		if got := formatPath(parsePathData(c.d), 1, 1, 0, 0); got != c.want {
			t.Errorf("%q: %q, want %q", c.d, got, c.want)
		}
	}
	// A half circle as an arc ends where it says, through the far side.
	p := parsePathData("M0 0 A5 5 0 0 1 10 0")
	n := len(p)
	if p[n-2] != 10 || p[n-1] != 0 {
		t.Errorf("arc ends at %v,%v", p[n-2], p[n-1])
	}
	minY := 0.0
	for i := 0; i < len(p); {
		switch p[i] {
		case cmdM, cmdL:
			i += 3
		case cmdC:
			for k := range 3 {
				minY = math.Min(minY, p[i+2+2*k])
			}
			i += 7
		default:
			i++
		}
	}
	// Sweep 1 goes clockwise on screen, from the left above the center.
	if minY > -4.9 {
		t.Errorf("arc reaches y %v, want -5", minY)
	}
}

func TestTransform(t *testing.T) {
	m := parseTransform("translate(10 20) scale(2)")
	if x, y := m.apply(1, 1); x != 12 || y != 22 {
		t.Errorf("translate scale: %v,%v", x, y)
	}
	m = parseTransform("rotate(90 5 5)")
	if x, y := m.apply(10, 5); !close2(x, 5) || !close2(y, 10) {
		t.Errorf("rotate about 5,5: %v,%v", x, y)
	}
}
