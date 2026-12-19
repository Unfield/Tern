package mobile

import (
	"math"
	"testing"
)

// TestFrameViews: an <iframe> is a web view, sized as browsers size it,
// with what its attributes mean.
func TestFrameViews(t *testing.T) {
	a, err := build(Options{CSS: `.wide { width: 100%; border: 0 } .tall { height: 400px } .ratio { width: 200px; aspect-ratio: 2 }`, Width: 390, Height: 2000, BaseURL: "https://app.example/base/"})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	plain := tr.el("iframe", "src", "/widget?x=1", "title", "The widget")
	wide := tr.el("iframe", "class", "wide", "srcdoc", "<p>Hi</p>", "sandbox", "allow-scripts allow-same-origin")
	tall := tr.el("iframe", "class", "tall", "src", "https://call.example/room", "allow", "camera; microphone 'none'; autoplay *; fullscreen; display-capture; geolocation", "loading", "lazy", "referrerpolicy", "origin")
	attrs := tr.el("iframe", "width", "320", "height", "180", "srcdoc", "<b>x</b>", "sandbox", "", "allowfullscreen", "")
	ratio := tr.el("iframe", "class", "ratio")
	for _, n := range []int{plain, wide, tall, attrs, ratio} {
		tr.insert(body, n, 0)
	}
	if _, err := a.mount(body, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	check := func(name string, id int, w, h float64, src, doc string, flags int, ref string) {
		t.Helper()
		v := vs[elemKey(id)]
		if v.Kind != "web" || math.Abs(v.W-w) > 0.01 || math.Abs(v.H-h) > 0.01 || v.Src != src || v.Doc != doc || v.Web != flags || v.Ref != ref {
			t.Errorf("%s: %+v", name, v)
		}
	}
	// 300 by 150 and a 2px inset border, as in browsers.
	check("plain", plain, 304, 154, "https://app.example/widget?x=1", "", 0, "https://app.example/base/")
	check("wide", wide, 390, 150, "https://app.example/base/", "<p>Hi</p>", webNoPopups, "")
	check("tall", tall, 304, 404, "https://call.example/room", "", webCamera|webAutoplay|webFullscreen|webDisplayCapture|webLazy, "https://app.example/")
	check("attributes", attrs, 324, 184, "", "<b>x</b>", webNoScripts|webNoPopups|webOpaque|webFullscreen, "")
	check("aspect-ratio", ratio, 204, 104, "", "", 0, "")
	if v := vs[elemKey(plain)]; v.Label != "The widget" || v.AX&axElement != 0 {
		t.Errorf("a web view's name is its title, and it is a container: %+v", v)
	}
}

// TestPostToFrame: contentWindow.postMessage (operation 27) is a post
// patch for the iframe's view.
func TestPostToFrame(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	f := tr.el("iframe", "srcdoc", "<p>x</p>")
	div := tr.el("div")
	tr.insert(body, f, 0)
	tr.insert(body, div, 0)
	a, _ := buildApp(t, tr, body, false, 0)
	tr.ops = nil
	tr.op(27, f, "*", `{"data":{"a":1},"origin":"http://localhost"}`)
	tr.op(27, div, "*", `{"data":1}`)
	if err := a.apply(parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	var posts []Patch
	for _, p := range a.out {
		if p.Op == "post" {
			posts = append(posts, p)
		}
	}
	if len(posts) != 1 || posts[0].Key != elemKey(f) || posts[0].Title != "*" || posts[0].Arg != `{"data":{"a":1},"origin":"http://localhost"}` || posts[0].S == 0 {
		t.Errorf("posts: %+v", posts)
	}
}

// TestReferrer: referrerpolicy as browsers apply it to the frame's first
// request.
func TestReferrer(t *testing.T) {
	src := "https://app.example/path/page?q=1#frag"
	for _, c := range []struct{ policy, target, want string }{
		{"", "https://app.example/x", "https://app.example/path/page?q=1"},
		{"", "https://call.example/x", "https://app.example/"},
		{"", "http://call.example/x", ""},
		{"no-referrer", "https://app.example/x", ""},
		{"origin", "http://call.example/x", "https://app.example/"},
		{"unsafe-url", "http://call.example/x", "https://app.example/path/page?q=1"},
		{"same-origin", "https://call.example/x", ""},
		{"same-origin", "https://app.example/x", "https://app.example/path/page?q=1"},
		{"strict-origin", "http://call.example/x", ""},
		{"strict-origin", "https://call.example/x", "https://app.example/"},
		{"origin-when-cross-origin", "https://call.example/x", "https://app.example/"},
		{"no-referrer-when-downgrade", "https://call.example/x", "https://app.example/path/page?q=1"},
		{"no-referrer-when-downgrade", "http://call.example/x", ""},
	} {
		if got := referrer(c.policy, src, c.target); got != c.want {
			t.Errorf("%q to %s: %q, want %q", c.policy, c.target, got, c.want)
		}
	}
}
