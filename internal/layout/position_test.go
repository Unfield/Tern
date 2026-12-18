package layout

import (
	"math"
	"strings"
	"testing"
)

// layPos lays out body content with css in a 400 by 800 viewport and
// returns the body's frame and the frames by id.
func layPos(t *testing.T, css, body string) (*Frame, map[string]*Frame) {
	t.Helper()
	lv := NewLive("html,body{margin:0;padding:0} "+css, "", mustFonts(t))
	root := lv.Lay(liveDoc(t, "<html><body>"+body+"</body></html>"), 400, 800)
	byID := map[string]*Frame{}
	var walk func(f *Frame)
	walk = func(f *Frame) {
		for _, a := range f.Node.Attr {
			if a.Key == "id" {
				byID[a.Val] = f
			}
		}
		for _, k := range f.Kids {
			if k.Frame != nil {
				walk(k.Frame)
			}
		}
	}
	walk(root)
	return root.Kids[0].Frame, byID
}

func close2(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func wantBox(t *testing.T, name string, f *Frame, x, y, w, h float64) {
	t.Helper()
	if f == nil {
		t.Fatalf("%s: no frame", name)
	}
	if !close2(f.X, x) || !close2(f.Y, y) || !close2(f.W, w) || !close2(f.H, h) {
		t.Errorf("%s: %v,%v %vx%v, want %v,%v %vx%v", name, f.X, f.Y, f.W, f.H, x, y, w, h)
	}
}

func TestRelative(t *testing.T) {
	_, f := layPos(t, `div{height:20px} #r{position:relative;top:10px;left:5px} #s{position:relative;bottom:4px;right:6px}`,
		`<div id="a"></div><div id="r"></div><div id="b"></div><div id="s"></div>`)
	wantBox(t, "a", f["a"], 0, 0, 400, 20)
	wantBox(t, "r", f["r"], 5, 30, 400, 20)
	// The flow is as if r didn't move.
	wantBox(t, "b", f["b"], 0, 40, 400, 20)
	wantBox(t, "s", f["s"], -6, 56, 400, 20)
}

func TestAbsolute(t *testing.T) {
	body, f := layPos(t, `
		#p{position:relative;margin:10px;padding:5px;border:2px solid #000;height:100px}
		#tl{position:absolute;top:4px;left:8px;right:8px;height:10px}
		#br{position:absolute;right:0;bottom:0;width:30px;height:20px}
		#below{position:absolute;top:calc(100% + 6px);left:0;right:0;height:40px}
		#fill{position:absolute;inset:0}
		#next{height:10px}`,
		`<div id="p"><div id="tl"></div><div id="br"></div><div id="below"></div><div id="fill"></div></div><div id="next"></div>`)
	// p's padding box is 10+2 from the page, 376 by 110 (border-box
	// height 100 + 2 * 2 of border: content-box sizing).
	// (p's top margin collapses through the body's.)
	wantBox(t, "p", f["p"], 10, 0, 380, 114)
	// Children are from p's border box: the padding box starts at 2,2.
	wantBox(t, "tl", f["tl"], 2+8, 2+4, 376-16, 10)
	wantBox(t, "br", f["br"], 2+376-30, 2+110-20, 30, 20)
	wantBox(t, "below", f["below"], 2, 2+110+6, 376, 40)
	wantBox(t, "fill", f["fill"], 2, 2, 376, 110)
	// Absolute boxes take no room: next follows p's margin box.
	wantBox(t, "next", f["next"], 0, 114+10, 400, 10)
	if body.H != 134 {
		t.Errorf("body is %v tall, want 134", body.H)
	}
}

// TestAbsoluteStatic: without offsets on an axis, a box stays where it
// would be; in a flex container, aligned as its only item, as the
// search icon in an input is.
func TestAbsoluteStatic(t *testing.T) {
	_, f := layPos(t, `
		form{position:relative;display:flex;align-items:center;height:40px;padding:0 0 0 10px}
		#icon{position:absolute;left:12px;width:14px;height:14px}
		input{flex:1;height:40px}
		#end{position:absolute;right:4px;display:block;width:20px;height:10px}
		#plain{height:30px;padding-top:6px}
		#in{position:absolute;width:5px;height:5px}`,
		`<form><span id="icon"></span><input><span id="end"></span></form><div id="plain"><div id="in"></div></div>`)
	wantBox(t, "icon", f["icon"], 12, 13, 14, 14)
	wantBox(t, "end", f["end"], 400-4-20, 15, 20, 10)
	wantBox(t, "in", f["in"], 0, 6, 5, 5)
}

// TestAbsoluteShrinks: an absolute box without a width is as wide as its
// content, up to the containing block.
func TestAbsoluteShrinks(t *testing.T) {
	_, f := layPos(t, `#p{position:relative;height:50px} #a{position:absolute;top:0;left:10px;font-size:16px}`,
		`<div id="p"><div id="a">Hi</div></div>`)
	if a := f["a"]; a.W <= 0 || a.W > 40 || a.X != 10 {
		t.Errorf("shrink-to-fit: %v wide at %v", a.W, a.X)
	}
	_, f = layPos(t, `#p{position:relative;height:50px} #a{position:absolute;top:0;left:10px;font-size:16px}`,
		`<div id="p"><div id="a">`+strings.Repeat("word ", 100)+`</div></div>`)
	if a := f["a"]; !close2(a.W, 390) {
		t.Errorf("long text: %v wide, want 390", a.W)
	}
}

// TestAbsoluteInInline: an absolute box in an inline element is laid out
// by the block around it, against the nearest positioned ancestor.
func TestAbsoluteInInline(t *testing.T) {
	_, f := layPos(t, `#p{position:relative;height:60px;margin-top:20px} #a{position:absolute;bottom:0;left:0;width:10px;height:10px}`,
		`<div id="p">Text <span>with <b id="a"></b> inside</span></div>`)
	wantBox(t, "a", f["a"], 0, 50, 10, 10)
}

// TestFixedAndSticky: fixed is laid out against the viewport, at the top
// of the page; sticky stays in the flow.
func TestFixedAndSticky(t *testing.T) {
	_, f := layPos(t, `#w{margin-top:100px;position:relative;height:10px} #fx{position:fixed;bottom:0;left:0;right:0;height:50px} #st{position:sticky;top:0;height:30px}`,
		`<div id="w"><div id="fx"></div></div><div id="st"></div>`)
	// fx is a child of w (at 100): the viewport's bottom is 800.
	wantBox(t, "fx", f["fx"], 0, 800-50-100, 400, 50)
	wantBox(t, "st", f["st"], 0, 10, 400, 30) // w's margin collapses through the body's
}

// TestZIndex: children paint in z-index order, and a positive z-index
// raises its non-positioned ancestors among their siblings.
func TestZIndex(t *testing.T) {
	body, f := layPos(t, `div{height:10px}
		#neg{position:relative;z-index:-1}
		#rel{position:relative}
		#two{position:absolute;z-index:2}
		#one{position:absolute;z-index:1}
		#menu{position:absolute;z-index:50;top:100%}`,
		`<div id="two"></div><div id="a"></div><div id="rel"></div><div id="one"></div><div id="neg"></div><div id="wrap"><div id="field"><div id="menu"></div></div></div><div id="after"></div>`)
	var order []string
	for _, k := range body.Kids {
		if k.Frame != nil {
			for _, a := range k.Frame.Node.Attr {
				if a.Key == "id" {
					order = append(order, a.Val)
				}
			}
		}
	}
	want := "neg a after rel one two wrap"
	if got := strings.Join(order, " "); got != want {
		t.Errorf("paint order %q, want %q", got, want)
	}
	if f["wrap"].z != 50 {
		t.Errorf("wrap raised to %d", f["wrap"].z)
	}
}

func TestPointerEvents(t *testing.T) {
	_, f := layPos(t, `#n{pointer-events:none;height:5px}`, `<div id="n"></div><div id="y"></div>`)
	if !f["n"].NoHit || f["y"].NoHit {
		t.Error("pointer-events: none")
	}
}

// TestPositionIncremental: positioned frames come out the same when a
// layout reuses what it can.
func TestPositionIncremental(t *testing.T) {
	css := `#p{position:relative;padding:4px} .row{height:20px} #menu{position:absolute;top:100%;left:0;right:0;z-index:5} .r{position:relative;left:3px}`
	src := `<html><body><div id="p"><div class="row r">a</div><div class="row">b</div><div id="menu"><div class="row">m</div></div></div><div class="row r">c</div></body></html>`
	lv := NewLive(css, "", mustFonts(t))
	doc := liveDoc(t, src)
	lv.Lay(doc, 400, 800)
	// Change the last row's text and lay out again, reusing the rest.
	body := doc.LastChild
	last := body.LastChild
	last.FirstChild.Data = "changed"
	lv.Changed(last)
	got := lv.Lay(doc, 400, 800)
	full := NewLive(css, "", mustFonts(t))
	full.Full = true
	want := full.Lay(doc, 400, 800)
	var cmp func(path string, a, b *Frame)
	cmp = func(path string, a, b *Frame) {
		if !close2(a.X, b.X) || !close2(a.Y, b.Y) || !close2(a.W, b.W) || !close2(a.H, b.H) || len(a.Kids) != len(b.Kids) {
			t.Errorf("%s: %v,%v %vx%v (%d kids), full %v,%v %vx%v (%d)", path, a.X, a.Y, a.W, a.H, len(a.Kids), b.X, b.Y, b.W, b.H, len(b.Kids))
			return
		}
		for i := range a.Kids {
			if a.Kids[i].Frame != nil && b.Kids[i].Frame != nil {
				cmp(path+"/"+a.Kids[i].Frame.Node.Data, a.Kids[i].Frame, b.Kids[i].Frame)
			}
		}
	}
	cmp("html", got, want)
}

// TestGridCenters: a grid with place-items: center centers its item, as
// an icon's box does.
func TestGridCenters(t *testing.T) {
	_, f := layPos(t, `#g{display:grid;place-items:center;width:30px;height:20px} #i{width:10px;height:6px}`,
		`<div id="g"><div id="i"></div></div>`)
	wantBox(t, "i", f["i"], 10, 7, 10, 6)
}

// TestInlineFlexBaseline: an inline-flex button sits on its label's
// baseline, not its bottom edge, so a form around it is no taller than
// the button and the label lines up with the text beside the form.
func TestInlineFlexBaseline(t *testing.T) {
	_, f := layPos(t, `nav{display:flex;align-items:center;gap:12px;font-size:14px;height:40px}
		button{display:inline-flex;align-items:center;min-height:28px;padding:4px 11px;border:1px solid #ccc;box-sizing:border-box;font-size:13px;line-height:1.2}`,
		`<nav><span id="who">Test Reader</span><form id="f"><button id="b">Sign out</button></form></nav>`)
	form, b := f["f"], f["b"]
	if form.H > b.H+0.5 {
		t.Errorf("the form is %v tall around a %v button", form.H, b.H)
	}
	// The label's baseline is near the span's: both centered, 13 and 14 px.
	label := b.Kids[0].Draw
	who := f["who"]
	var whoBase float64
	for _, k := range who.Kids {
		if k.Draw != nil {
			whoBase = who.Y + k.Draw.Baseline
		}
	}
	labelBase := form.Y + b.Y + label.Baseline
	if d := math.Abs(labelBase - whoBase); d > 1 {
		t.Errorf("label baseline %v, text beside it %v", labelBase, whoBase)
	}
}

// TestFlexBaseline: align-items: baseline lines up the first baselines of
// items with text of different sizes (Shelf's link title and its host);
// an item without text sits on its bottom edge. Pages keep the start.
func TestFlexBaseline(t *testing.T) {
	css := `li{display:flex;align-items:baseline;gap:12px;padding:12px 0}
		a{display:inline-block;font-size:16px;font-weight:500} .host{font-size:14px} .box{width:10px;height:30px}`
	body := `<ul><li id="li"><a id="a" href="/">Go</a><span id="h" class="host">go.dev</span><div id="x" class="box"></div></li></ul>`
	_, f := layPos(t, css, body)
	base := func(id string) float64 {
		fr := f[id]
		for _, k := range fr.Kids {
			if k.Draw != nil && k.Draw.Kind == DText {
				return fr.Y + k.Draw.Baseline
			}
		}
		t.Fatalf("%s: no text", id)
		return 0
	}
	a, h := base("a"), base("h")
	if d := math.Abs(a - h); d > 0.01 {
		t.Errorf("baselines: title %v, host %v", a, h)
	}
	if x := f["x"]; !close2(x.Y+x.H, a) {
		t.Errorf("the box's bottom is at %v, the baseline at %v", x.Y+x.H, a)
	}
	// align-self: baseline on one item, the others start.
	_, g := layPos(t, `li{display:flex;font-size:14px} .big{font-size:30px} .b{align-self:baseline}`,
		`<ul><li><span id="p" class="big b">A</span><span id="q" class="b">b</span><span id="r">c</span></li></ul>`)
	if g["r"].Y != g["p"].Y {
		t.Errorf("a start item at %v, the first item at %v", g["r"].Y, g["p"].Y)
	}
	if g["q"].Y <= g["p"].Y {
		t.Errorf("the small baseline item at %v isn't below the big one's top %v", g["q"].Y, g["p"].Y)
	}
}

// TestInlineFlexFirstItemBaseline: an inline flex box sits in its line
// on its first item's baseline (CSS Flexbox 8.5), and an item without
// lines of its own, such as a switch's track, gives the bottom of its
// border box. The line then keeps the strut's depth below that, so a
// block after it starts below the line, as in browsers; and an offset
// takes calc() of more than two terms.
func TestInlineFlexFirstItemBaseline(t *testing.T) {
	_, f := layPos(t, `body{font-size:16px;line-height:24px}
		#sw{display:inline-flex;align-items:center;gap:10px;font-size:14px}
		#b{display:inline-block;width:36px;height:20px;position:relative;padding:0;border:0}
		#th{position:absolute;left:calc(100% - 2px - 15px);width:15px;height:15px}
		#n{height:10px}`,
		`<div><span id="sw"><button id="b"><span id="th"></span></button><span>Only active</span></span><div id="n"></div></div>`)
	sw, n := f["sw"], f["n"]
	if bottom := sw.Y + sw.H; n.Y < bottom+2 {
		t.Errorf("the block after the line starts at %v, right below the switch's %v: no room for the strut", n.Y, bottom)
	}
	if th := f["th"]; th == nil || !close2(th.X, 36-2-15) {
		t.Errorf("thumb: %+v, want x %v", th, 36-2-15)
	}
}

// TestFlexColumnMinHeight: a column flex container with a min-height
// and no height is at least that tall, and the room its items leave goes
// to justify-content and flex-grow, as in browsers; also in a flex:1
// item that a min-height column grew, and in a stretched row item. The
// container still grows with content taller than its min-height.
func TestFlexColumnMinHeight(t *testing.T) {
	_, f := layPos(t, `
		.c { display: flex; flex-direction: column }
		#welcome { justify-content: center; min-height: 200px }
		#page { min-height: 100vh }
		#head { height: 20px }
		#main { flex: 1; justify-content: center }
		.box { height: 20px }
		#tall { min-height: 30px; justify-content: flex-end }
		#row { display: flex; height: 100px }
		#col { justify-content: center; width: 100px }`,
		`<div id="welcome" class="c"><div id="w1" class="box"></div></div>
		<div id="page" class="c"><div id="head"></div><div id="main" class="c"><div id="m1" class="box"></div></div></div>
		<div id="tall" class="c"><div class="box"></div><div class="box"></div></div>
		<div id="row"><div id="col" class="c"><div id="r1" class="box"></div></div></div>`)
	wantBox(t, "welcome", f["welcome"], 0, 0, 400, 200)
	wantBox(t, "w1", f["w1"], 0, 90, 400, 20)
	wantBox(t, "page", f["page"], 0, 200, 400, 800)
	wantBox(t, "main", f["main"], 0, 20, 400, 780)
	wantBox(t, "m1", f["m1"], 0, 380, 400, 20)
	wantBox(t, "tall", f["tall"], 0, 1000, 400, 40)
	wantBox(t, "col", f["col"], 0, 0, 100, 100)
	wantBox(t, "r1", f["r1"], 0, 40, 100, 20)
}
