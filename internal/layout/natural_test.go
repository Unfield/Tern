package layout

import (
	"math"
	"testing"

	"golang.org/x/net/html"
)

// findTag returns the first element named tag under n.
func findTag(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := findTag(c, tag); f != nil {
			return f
		}
	}
	return nil
}

// frameOf returns the frame of node n under f.
func frameOf(f *Frame, n *html.Node) *Frame {
	if f.Node == n {
		return f
	}
	for _, k := range f.Kids {
		if k.Frame != nil {
			if g := frameOf(k.Frame, n); g != nil {
				return g
			}
		}
	}
	return nil
}

// TestNaturalImageSize: a native <img> without a CSS size takes the size
// of the picture the host loaded (Live.Natural), or its ratio, as in a
// browser: in a flex figure at width: 100%; height: 100% (a percentage
// of an auto height), it is as tall as the picture at that width, and
// is laid out again when the picture arrives. Before, it is 0 tall, or
// its width and height attributes give the ratio.
func TestNaturalImageSize(t *testing.T) {
	const css = `body{margin:0} figure{display:flex;margin:0;width:200px} figure img{width:100%;height:100%} .contain img{object-fit:contain}`
	cases := []struct {
		name, body    string
		before, after [2]float64 // the image's width and height
	}{
		{"unsized", `<figure><img src="/a.png"></figure>`, [2]float64{200, 0}, [2]float64{200, 100}},
		{"attributes", `<figure class="contain"><img src="/a.png" width="320" height="160"></figure>`, [2]float64{200, 100}, [2]float64{200, 100}},
		{"no CSS", `<p><img src="/a.png"></p>`, [2]float64{0, 0}, [2]float64{400, 200}},
		{"attributes, no CSS", `<p><img src="/a.png" width="40" height="40"></p>`, [2]float64{40, 40}, [2]float64{40, 40}},
		{"width attribute", `<p><img src="/a.png" width="100"></p>`, [2]float64{100, 0}, [2]float64{100, 50}},
	}
	for _, c := range cases {
		lv := NewLive(css, "", mustFonts(t))
		root := liveDoc(t, `<html><body>`+c.body+`<p>after</p></body></html>`)
		img := findTag(root, "img")
		size := func() [2]float64 {
			f := frameOf(lv.Lay(root, 400, 800), img)
			if f == nil {
				t.Fatalf("%s: no frame for the image", c.name)
			}
			return [2]float64{math.Round(f.W), math.Round(f.H)}
		}
		if got := size(); got != c.before {
			t.Errorf("%s: before the picture loads %v, want %v", c.name, got, c.before)
		}
		if !lv.Natural(img, "/a.png", 400, 200) {
			t.Errorf("%s: Natural reports no change", c.name)
		}
		if got := size(); got != c.after {
			t.Errorf("%s: with a 400 by 200 picture %v, want %v", c.name, got, c.after)
		}
		if lv.Natural(img, "/a.png", 400, 200) {
			t.Errorf("%s: the same size again is a change", c.name)
		}
		// A new src: its own picture's size, not the old one's.
		img.Attr = append(img.Attr[:0:0], html.Attribute{Key: "src", Val: "/b.png"})
		for _, a := range []string{"width", "height"} {
			if v := attr(findTag(liveDoc(t, `<html><body>`+c.body+`</body></html>`), "img"), a); v != "" {
				img.Attr = append(img.Attr, html.Attribute{Key: a, Val: v})
			}
		}
		lv.Changed(img)
		if got := size(); got != c.before {
			t.Errorf("%s: after src changed %v, want %v", c.name, got, c.before)
		}
	}
}

// TestTallFigureRatio: a figure 17rem wide with aspect-ratio 276 / 1200
// and max-height: 20rem is 20rem tall (its ratio's height, 1182px,
// capped), as a block, a flex and a grid container, and the tall
// picture inside (width: 100%; height: auto; max-height: 20rem;
// object-fit: contain) fills it once loaded, as in a browser. A flex or
// grid figure gave its content the uncapped height: the grid was 1182
// tall, and a centered image sat below the figure.
func TestTallFigureRatio(t *testing.T) {
	const css = `html,body{margin:0} figure{width:17rem;max-height:20rem;aspect-ratio:276 / 1200;margin:0} img{width:100%;height:auto;max-height:20rem;object-fit:contain}`
	for _, display := range []string{"block", "flex", "grid", "flex; align-items: center"} {
		lv := NewLive(css, "", mustFonts(t))
		root := liveDoc(t, `<html><body><figure style="display: `+display+`"><img src="/tall.png"></figure><p>after</p></body></html>`)
		fig, img, p := findTag(root, "figure"), findTag(root, "img"), findTag(root, "p")
		lv.Lay(root, 400, 800)
		lv.Natural(img, "/tall.png", 276, 1200)
		f := lv.Lay(root, 400, 800)
		ff, fi, fp := frameOf(f, fig), frameOf(f, img), frameOf(f, p)
		if ff == nil || fi == nil || fp == nil {
			t.Fatalf("%s: missing frames", display)
		}
		if ff.W != 272 || ff.H != 320 {
			t.Errorf("%s: the figure is %vx%v, want 272x320", display, ff.W, ff.H)
		}
		if fi.X != 0 || fi.Y != 0 || fi.W != 272 || fi.H != 320 {
			t.Errorf("%s: the image is %vx%v at %v,%v, want 272x320 at 0,0", display, fi.W, fi.H, fi.X, fi.Y)
		}
		if fp.Y < 320 || fp.Y > 340 {
			t.Errorf("%s: the paragraph after the figure is at %v", display, fp.Y)
		}
	}
}

// TestGridScrollRow: a scroll container in a minmax(0, 1fr) row of a
// 100dvh grid, under a header, is the row's height, and its content
// scrolls in it, as in a browser (an account page's list): it was as
// tall as its content, past the viewport.
func TestGridScrollRow(t *testing.T) {
	const css = `html,body{margin:0} .g{display:grid;grid-template-rows:auto minmax(0,1fr);height:100dvh} .h{height:73px} .l{overflow-y:auto;padding:16px} .r{height:50px}`
	for _, inner := range []string{"block", "grid; align-content: start"} {
		lv := NewLive(css, "", mustFonts(t))
		rows := ""
		for range 20 {
			rows += `<div class="r">x</div>`
		}
		root := liveDoc(t, `<html><body><div class="g"><div class="h">h</div><section class="l" style="display: `+inner+`">`+rows+`</section></div></body></html>`)
		f := lv.Lay(root, 400, 700)
		g, l := frameOf(f, findTag(root, "div")), frameOf(f, findTag(root, "section"))
		if g == nil || l == nil {
			t.Fatalf("%s: missing frames", inner)
		}
		if g.H != 700 || l.Y != 73 || l.H != 627 {
			t.Errorf("%s: the grid is %v tall, its scroll row at %v is %v tall, want 700, 73 and 627", inner, g.H, l.Y, l.H)
		}
	}
}
