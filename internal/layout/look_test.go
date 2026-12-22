package layout

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// layFrames lays src's body out at 400 by 800 with css and returns the
// body's child frames by class (the first word of it).
func layFrames(t *testing.T, css, src string) map[string]*Frame {
	t.Helper()
	lv := NewLiveMedia(css, "", mustFonts(t), Media{Width: 400, Height: 800})
	body := lv.Lay(liveDoc(t, "<html><body>"+src+"</body></html>"), 400, 800).Kids[0].Frame
	out := map[string]*Frame{}
	var walk func(f *Frame)
	walk = func(f *Frame) {
		for _, k := range f.Kids {
			if k.Frame != nil {
				c, _, _ := strings.Cut(attr(k.Frame.Node, "class"), " ")
				if c != "" {
					out[c] = k.Frame
				}
				walk(k.Frame)
			}
		}
	}
	walk(body)
	return out
}

// TestLiveTransforms: scale, rotate, skew and matrix() reach the view
// as a decomposed transform about the origin, translations move the
// frame, and a turned box's extent covers its corners.
func TestLiveTransforms(t *testing.T) {
	css := `
div { width: 100px; height: 40px }
.r { transform: rotate(90deg) }
.r2 { rotate: 270deg }
.s { scale: 1.5 }
.s2 { transform: scaleX(2) scaleY(50%); transform-origin: top left }
.both { transform: translate(10px, 20px) rotate(45deg) scale(2) }
.o { transform: rotate(0.5turn); transform-origin: 10px 20px }
.m { transform: matrix(1, 0, 0, 1, 7, 9) }
.k { transform: skewX(45deg) }
.n { transform: none; rotate: none; scale: none }
`
	fs := layFrames(t, css, `<div class="r"></div><div class="r2"></div><div class="s"></div><div class="s2"></div>
<div class="both"></div><div class="o"></div><div class="m"></div><div class="k"></div><div class="n"></div>`)
	for class, want := range map[string]string{
		"r":    "1 1 90 0 50 20",
		"r2":   "1 1 270 0 50 20",
		"s":    "1.5 1.5 0 0 50 20",
		"s2":   "2 0.5 0 0 0 0",
		"both": "2 2 45 0 50 20",
		"o":    "1 1 180 0 10 20",
		"k":    "1 1 0 1 50 20",
		"m":    "",
		"n":    "",
	} {
		if got := fs[class].Transform; got != want {
			t.Errorf("%s: transform %q, want %q", class, got, want)
		}
	}
	if tr := fs["both"].Translate; tr != [2]float64{10, 20} {
		t.Errorf("translate then rotate: translation %v", tr)
	}
	if m := fs["m"]; m.Translate != [2]float64{7, 9} || m.X != 7 {
		t.Errorf("matrix(): translation %v, x %v", m.Translate, m.X)
	}
	// A quarter turn of 100 by 40 about its center covers 40 by 100.
	if e := fs["r"].Extent; math.Abs(e[0]-30) > 1e-6 || math.Abs(e[1]+30) > 1e-6 || math.Abs(e[2]-70) > 1e-6 || math.Abs(e[3]-70) > 1e-6 {
		t.Errorf("turned extent %v", e)
	}
}

// TestDecompose: a matrix made from scale, skew and rotation comes back
// as them.
func TestDecompose(t *testing.T) {
	for _, c := range []Transform{{SX: 2, SY: 3, Rotate: 30}, {SX: 1, SY: 1, Rotate: -120, Skew: 0.5}, {SX: -1, SY: 1}} {
		r := c.Rotate * math.Pi / 180
		cos, sin := math.Cos(r), math.Sin(r)
		m := matrix{cos * c.SX, sin * c.SX, (cos*c.Skew - sin) * c.SY, (sin*c.Skew + cos) * c.SY, 0, 0}
		got := decompose(m, c.Rotate)
		got.OX, got.OY = 0, 0
		// A flip comes back as a half turn and a flip of the other axis,
		// which draws the same: compare the matrices.
		r2 := got.Rotate * math.Pi / 180
		c2, s2 := math.Cos(r2), math.Sin(r2)
		m2 := matrix{c2 * got.SX, s2 * got.SX, (c2*got.Skew - s2) * got.SY, (s2*got.Skew + c2) * got.SY, 0, 0}
		for i := range 4 {
			if math.Abs(m[i]-m2[i]) > 1e-3 {
				t.Errorf("%+v: decomposed %+v draws %v, want %v", c, got, m2, m)
				break
			}
		}
	}
}

// TestLiveGradients: linear gradients by angle, side and corner, radial
// ones by shape and size, stop positions, and a transparent stop; a
// pattern with a background-size isn't drawn.
func TestLiveGradients(t *testing.T) {
	css := `
div { width: 200px; height: 100px }
.down { background: linear-gradient(red, blue) }
.right { background-image: linear-gradient(to right, red, lime 30%, blue) }
.corner { background: linear-gradient(to bottom right, red, blue) }
.fade { background: linear-gradient(90deg, red, transparent) }
.circle { background: radial-gradient(circle, red, blue) }
.ellipse { background: radial-gradient(closest-side at 25% 50%, red 50%, blue) }
.pattern { background: linear-gradient(#000 1px, transparent 0) 0 0 / 20px 20px }
.sized { background-image: linear-gradient(red, blue); background-size: 20px 20px }
.over { background: blue linear-gradient(red, transparent) }
`
	fs := layFrames(t, css, `<div class="down"></div><div class="right"></div><div class="corner"></div><div class="fade"></div>
<div class="circle"></div><div class="ellipse"></div><div class="pattern"></div><div class="sized"></div><div class="over"></div>`)
	for class, want := range map[string]string{
		"down":    "L 0.5 0 0.5 1 0 1 0 0 1 1 0 0 1 1",
		"right":   "L 0 0.5 1 0.5 0 1 0 0 1 0.3 0 1 0 1 1 0 0 1 1",
		"fade":    "L 0 0.5 1 0.5 0 1 0 0 1 1 1 0 0 0",
		"circle":  "R 0.5 0.5 0.559 1.118 0 1 0 0 1 1 0 0 1 1",
		"ellipse": "R 0.25 0.5 0.25 0.5 0.5 1 0 0 1 1 0 0 1 1",
		"pattern": "",
		"sized":   "",
	} {
		if got := fs[class].Gradient; got != want {
			t.Errorf("%s: gradient %q, want %q", class, got, want)
		}
	}
	// To a corner: the 50% line runs through the other two corners, so
	// the line is perpendicular to (200, -100).
	g := strings.Fields(fs["corner"].Gradient)
	x0, y0, x1, y1 := num(g[1])*200, num(g[2])*100, num(g[3])*200, num(g[4])*100
	if dot := (x1-x0)*200 + (y1-y0)*-100; math.Abs(dot) > 0.1 || x1 <= x0 || y1 <= y0 {
		t.Errorf("to bottom right: line (%v,%v)-(%v,%v)", x0, y0, x1, y1)
	}
	if o := fs["over"]; o.Background != [4]float64{0, 0, 1, 1} || o.Gradient == "" {
		t.Errorf("color under a gradient: background %v, gradient %q", o.Background, o.Gradient)
	}
}

func num(s string) float64 {
	var v float64
	for _, f := range numbers(s) {
		v = f
	}
	return v
}

// TestLiveOutlineTransition: outline and outline-offset, and the CSS
// transitions a view runs (opacity, transforms, background color), with
// their timing sampled.
func TestLiveOutlineTransition(t *testing.T) {
	css := `
div { height: 10px }
.o { outline: 2px solid rgb(255, 0, 0); outline-offset: 3px }
.none { outline: none }
.cur { color: blue; outline: 1px solid }
.t { transition: opacity 0.2s linear, rotate 100ms ease-out 50ms, width 1s }
.long { transition-property: transform, background-color; transition-duration: 0.1s }
`
	fs := layFrames(t, css, `<div class="o"></div><div class="none"></div><div class="cur"></div><div class="t"></div><div class="long"></div>`)
	if o := fs["o"].Outline; o != "2 3 1 0 0 1" {
		t.Errorf("outline %q", o)
	}
	if fs["none"].Outline != "" {
		t.Errorf("outline: none: %q", fs["none"].Outline)
	}
	if o := fs["cur"].Outline; o != "1 0 0 0 1 1" {
		t.Errorf("outline in currentColor: %q", o)
	}
	tr := strings.Split(fs["t"].Transition, ";")
	if len(tr) != 2 || !strings.HasPrefix(tr[0], "opacity 0.2 0 0,") || !strings.HasPrefix(tr[1], "rotate 0.1 0.05 0,") {
		t.Fatalf("transitions %q", fs["t"].Transition)
	}
	if s := strings.Split(strings.Fields(tr[0])[3], ","); len(s) != 13 || s[6] != "0.5" || s[12] != "1" {
		t.Errorf("linear over 0.2s: %v", s)
	}
	if l := fs["long"].Transition; !strings.HasPrefix(l, "transform 0.1 0 ") || !strings.Contains(l, ";background-color 0.1 0 ") {
		t.Errorf("longhands: %q", l)
	}
}

// TestEasing: CSS timing functions sampled.
func TestEasing(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-3 }
	if e := Easing("linear", 5); !near(e[1], 0.25) || !near(e[4], 1) {
		t.Errorf("linear %v", e)
	}
	// ease-out runs ahead of linear, ease-in behind.
	if e := Easing("ease-out", 3); e[1] <= 0.5 || !near(e[0], 0) || !near(e[2], 1) {
		t.Errorf("ease-out %v", e)
	}
	if e := Easing("cubic-bezier(0.42, 0, 1, 1)", 3); e[1] >= 0.5 {
		t.Errorf("ease-in %v", e)
	}
	if e := Easing("steps(2)", 5); !near(e[1], 0) || !near(e[2], 0.5) || !near(e[4], 1) {
		t.Errorf("steps(2) %v", e)
	}
	if Samples(0.3) != 19 || Samples(0) != 2 || Samples(10) != 61 {
		t.Errorf("samples %d %d %d", Samples(0.3), Samples(0), Samples(10))
	}
}

// TestAspectRatio: aspect-ratio sizes a block's height from its width,
// a width from a set height, an image without its own size, and grows
// with content unless clipped.
func TestAspectRatio(t *testing.T) {
	css := `
.wide { width: 160px; aspect-ratio: 16 / 9 }
.pad { width: 100px; padding: 10px; aspect-ratio: 1 }
.bb { width: 100px; padding: 10px; box-sizing: border-box; aspect-ratio: 2 }
.tall { height: 50px; aspect-ratio: 2; display: inline-block }
.grow { width: 100px; aspect-ratio: 10 }
.clip { width: 100px; aspect-ratio: 10; overflow: hidden }
.inner { height: 30px }
img.pic { width: 200px; aspect-ratio: 4 / 3 }
.gridc { display: grid; place-items: center; width: 200px; aspect-ratio: 2 }
.flexc { display: flex; align-items: center; width: 200px; aspect-ratio: 2 }
.mid { width: 20px; height: 20px }
.mid2 { width: 20px; height: 20px }
`
	fs := layFrames(t, css, `<div class="wide"></div><div class="pad"></div><div class="bb"></div><div class="tall"></div>
<div class="grow"><div class="inner"></div></div><div class="clip"><div class="inner"></div></div><img class="pic" src="x.png">
<div class="gridc"><div class="mid"></div></div><div class="flexc"><div class="mid2"></div></div>`)
	// Flex and grid content aligns in the height the ratio gives.
	if m := fs["mid"]; m == nil || m.Y != 40 {
		t.Errorf("grid: the content isn't centered in the ratio's height: %+v", m)
	}
	if m := fs["mid2"]; m == nil || m.Y != 40 {
		t.Errorf("flex: the content isn't centered in the ratio's height: %+v", m)
	}
	for class, want := range map[string][2]float64{
		"wide":  {160, 90},
		"pad":   {120, 120},
		"bb":    {100, 50},
		"tall":  {100, 50},
		"grow":  {100, 30},
		"clip":  {100, 10},
		"pic":   {200, 150},
		"gridc": {200, 100},
		"flexc": {200, 100},
	} {
		if f := fs[class]; f == nil || f.W != want[0] || f.H != want[1] {
			if f == nil {
				t.Errorf("%s: no frame", class)
				continue
			}
			t.Errorf("%s: %v by %v, want %v by %v", class, f.W, f.H, want[0], want[1])
		}
	}
}

// TestMotionChannels: the frames Svelte's fly, scale and slide write
// become channels a view animates.
func TestMotionChannels(t *testing.T) {
	fly := []string{"transform: translate(0px, 20px); opacity: 0", "transform: translate(0px, 10px); opacity: 0.5", "transform: translate(0px, 0px); opacity: 1"}
	if got := FormatChannels(MotionChannels(fly, 100, 50, 100)); got != "o=0,0.5,1 y=20,10,0" {
		t.Errorf("fly: %q", got)
	}
	scale := []string{"transform: scale(0.5); opacity: 0", "transform: scale(1); opacity: 1"}
	if got := FormatChannels(MotionChannels(scale, 100, 50, 100)); got != "o=0,1 sx=0.5,1 sy=0.5,1" {
		t.Errorf("scale: %q", got)
	}
	slide := []string{"overflow: hidden;opacity: 0;height: 0px;padding-top: 0px;min-height: 0", "overflow: hidden;opacity: 1;height: 50px;min-height: 0", "overflow: hidden;opacity: 1;height: 100px;min-height: 0"}
	if got := FormatChannels(MotionChannels(slide, 100, 50, 100)); got != "o=0,1,1 h=0,0.5,1" {
		t.Errorf("slide: %q", got)
	}
	pct := []string{"transform: translate(-100%, 0)", "transform: translate(0%, 0)"}
	if got := FormatChannels(MotionChannels(pct, 80, 50, 100)); got != "x=-80,0" {
		t.Errorf("translate(%%): %q", got)
	}
	if got := MotionChannels([]string{"opacity: 1", "opacity: 1"}, 10, 10, 100); len(got) != 0 {
		t.Errorf("still: %v", got)
	}
}

// TestSticky: a sticky header stays in the flow and knows how far it
// may stick within its section.
func TestSticky(t *testing.T) {
	css := `.sec { padding-bottom: 10px } .head { position: sticky; top: 4px; height: 20px } .row { height: 100px }`
	fs := layFrames(t, css, `<div class="sec"><div class="head"></div><div class="row"></div></div>`)
	h := fs["head"]
	if h == nil || !h.Sticky || h.StickyTop != 4 || h.Y != 0 || StickyRoom(fs["sec"], h) != 100 {
		t.Fatalf("sticky head: %+v", h)
	}
	if r := fs["row"]; r.Y != 20 {
		t.Errorf("the row moved: y %v", r.Y)
	}
}

// TestGradientWidePill: on a wide, flat box (a 635×90 pill), a 135deg
// gradient's line is as long as the box's projection onto it, so its
// corners get the first and last colors, as in a browser.
func TestGradientWidePill(t *testing.T) {
	spec := gradientSpec("linear-gradient(135deg, #8b7cff, #3dd6c6)", Rgba{}, 16, 16, 635, 90)
	f := strings.Fields(spec)
	if len(f) != 15 || f[0] != "L" {
		t.Fatalf("spec %q", spec)
	}
	var n [4]float64
	for i := range n {
		n[i], _ = strconv.ParseFloat(f[i+1], 64)
	}
	// t at a point (in pixels) along the line from (x0, y0) to (x1, y1).
	at := func(x, y float64) float64 {
		x0, y0, x1, y1 := n[0]*635, n[1]*90, n[2]*635, n[3]*90
		dx, dy := x1-x0, y1-y0
		return ((x-x0)*dx + (y-y0)*dy) / (dx*dx + dy*dy)
	}
	for _, c := range []struct{ x, y, want float64 }{{0, 0, 0}, {635, 90, 1}, {317.5, 45, 0.5}} {
		if got := at(c.x, c.y); math.Abs(got-c.want) > 0.01 {
			t.Errorf("at %v,%v: %v, want %v (spec %s)", c.x, c.y, got, c.want, spec)
		}
	}
}

// TestCalcInRadiusAndBoxes: calc(), min() and max() with var() work in
// border-radius (shorthand with one or more corners, and longhands), gap,
// inset, padding and margin, as in a browser: Tern UI's
// calc(var(--tern-radius) + 2px) cards are round.
func TestCalcInRadiusAndBoxes(t *testing.T) {
	for _, tc := range []struct {
		css    string
		radius [4]float64
		k      [4]float64 // k's x, y, width, height
		lx     float64
	}{
		{"#b{border-radius:calc(var(--r) + 2px)}", [4]float64{10, 10, 10, 10}, [4]float64{0, 0, 8, 100}, 8},
		{"#b{border-top-left-radius:calc(var(--r) + 2px)}", [4]float64{10, 0, 0, 0}, [4]float64{0, 0, 8, 100}, 8},
		{"#b{border-radius:calc(var(--r) + 2px) 4px}", [4]float64{10, 4, 10, 4}, [4]float64{0, 0, 8, 100}, 8},
		{"#b{border-radius:calc(var(--r) + 2px) / 4px}", [4]float64{10, 10, 10, 10}, [4]float64{0, 0, 8, 100}, 8},
		{"#b{border-radius:calc(var(--r) / 2)}", [4]float64{4, 4, 4, 4}, [4]float64{0, 0, 8, 100}, 8},
		{"#b{border-radius:calc(var(--r) / 2) / 1px}", [4]float64{4, 4, 4, 4}, [4]float64{0, 0, 8, 100}, 8},
		{"#b{gap:calc(var(--r) + 2px)}", [4]float64{}, [4]float64{0, 0, 8, 100}, 18},
		{"#b{column-gap:max(var(--r), 3px)}", [4]float64{}, [4]float64{0, 0, 8, 100}, 16},
		{"#b{position:relative} #k{position:absolute;inset:calc(var(--r) + 2px)}", [4]float64{}, [4]float64{10, 10, 380, 80}, 0},
		{"#b{padding:calc(var(--r) / 2) calc(var(--r) * 2)}", [4]float64{}, [4]float64{16, 4, 8, 100}, 24},
	} {
		_, f := layPos(t, `:root{--r:8px} #b{display:flex;height:100px} `+tc.css, `<div id="b"><div id="k">x</div><div id="l">y</div></div>`)
		if f["b"].Radius != tc.radius {
			t.Errorf("%s: radius %v, want %v", tc.css, f["b"].Radius, tc.radius)
		}
		wantBox(t, tc.css, f["k"], tc.k[0], tc.k[1], tc.k[2], tc.k[3])
		if !close2(f["l"].X, tc.lx) {
			t.Errorf("%s: l at %v, want %v", tc.css, f["l"].X, tc.lx)
		}
	}
}

// TestPointerEventsInherit: pointer-events is inherited, so the children
// of a pointer-events: none wrapper let touches through too, unless they
// say auto.
func TestPointerEventsInherit(t *testing.T) {
	_, f := layPos(t, `#w{pointer-events:none} #a{pointer-events:auto}`, `<div id="w"><div id="k">x</div><div id="a">y</div></div>`)
	if !f["w"].NoHit || !f["k"].NoHit || f["a"].NoHit {
		t.Errorf("no hit: wrapper %v, child %v, auto child %v; want true, true, false", f["w"].NoHit, f["k"].NoHit, f["a"].NoHit)
	}
}
