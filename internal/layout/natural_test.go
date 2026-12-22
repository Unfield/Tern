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
