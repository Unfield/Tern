package layout

import (
	"strings"
	"testing"
)

// TestFlexBasisOverHeight: in a column, flex: 1 (a flex-basis of 0)
// sizes an item on the main axis, not its height (keel Chat's thread:
// ChatThread's .tern-chat has a height of 28rem, the app flexes it).
func TestFlexBasisOverHeight(t *testing.T) {
	_, f := layPos(t, `
		#c{display:flex;flex-direction:column;height:300px}
		#head{height:50px}
		#t{flex:1;min-height:0;height:448px;display:flex;flex-direction:column}
		#in{flex:1;min-height:0}
		#foot{height:30px}`,
		`<div id="c"><div id="head"></div><div id="t"><div id="in"></div><div id="foot"></div></div></div>`)
	wantBox(t, "t", f["t"], 0, 50, 400, 250)
	// The item's own items flex in its flexed height, not in its height.
	wantBox(t, "in", f["in"], 0, 0, 400, 220)
	wantBox(t, "foot", f["foot"], 0, 220, 400, 30)

	// Taller than the container's free space, it grows past its height
	// too.
	_, f = layPos(t, `
		#c{display:flex;flex-direction:column;height:600px}
		#t{flex:1;height:100px}`,
		`<div id="c"><div id="t"></div></div>`)
	wantBox(t, "t", f["t"], 0, 0, 400, 600)

	// Without min-height: 0 the item shrinks no further than its content
	// (its automatic minimum size), but below its height.
	_, f = layPos(t, `
		#c{display:flex;flex-direction:column;height:300px}
		#t{flex:1;height:448px}
		#t div{height:100px}`,
		`<div id="c"><div id="t"><div></div></div></div>`)
	wantBox(t, "t", f["t"], 0, 0, 400, 300)
	_, f = layPos(t, `
		#c{display:flex;flex-direction:column;height:300px}
		#t{flex:1;height:448px}
		#t div{height:400px}`,
		`<div id="c"><div id="t"><div></div></div></div>`)
	wantBox(t, "t", f["t"], 0, 0, 400, 400)
}

// TestFlexColumnShrinks: items shrink to fit a column's height, by
// flex-shrink and down to their minimum sizes.
func TestFlexColumnShrinks(t *testing.T) {
	_, f := layPos(t, `
		#c{display:flex;flex-direction:column;height:300px}
		#a{height:200px;min-height:0}
		#b{height:200px;min-height:0;flex-shrink:3}`,
		`<div id="c"><div id="a"></div><div id="b"></div></div>`)
	// 100px too much: a gives 1/4 of it, b 3/4.
	wantBox(t, "a", f["a"], 0, 0, 400, 175)
	wantBox(t, "b", f["b"], 0, 175, 400, 125)
}

// TestPercentInFlexedItem: a percentage height resolves against a flex
// item's flexed size (CSS Flexbox 9.8), on both axes.
func TestPercentInFlexedItem(t *testing.T) {
	_, f := layPos(t, `
		.shell{height:600px;display:flex;flex-direction:column}
		.head{height:100px}
		.body{flex:1}
		.wrap{height:100%}
		.half{height:50%}`,
		`<div class="shell"><div class="head"></div><div class="body" id="body"><div class="wrap" id="wrap"><div class="half" id="half"></div></div></div></div>`)
	wantBox(t, "body", f["body"], 0, 100, 400, 500)
	wantBox(t, "wrap", f["wrap"], 0, 0, 400, 500)
	wantBox(t, "half", f["half"], 0, 0, 400, 250)

	// 100dvh, as keel Chat's shell has it.
	_, f = layPos(t, `
		.shell{height:100dvh;display:flex;flex-direction:column}
		.head{height:100px}
		.body{flex:1}
		.wrap{height:100%}`,
		`<div class="shell"><div class="head"></div><div class="body"><div class="wrap" id="wrap"></div></div></div>`)
	wantBox(t, "wrap", f["wrap"], 0, 0, 400, 700)

	// A stretched item in a row of a definite height is definite too.
	_, f = layPos(t, `
		.row{display:flex;height:200px}
		.item{width:100px}
		.in{height:50%}`,
		`<div class="row"><div class="item" id="item"><div class="in" id="in"></div></div></div>`)
	wantBox(t, "item", f["item"], 0, 0, 100, 200)
	wantBox(t, "in", f["in"], 0, 0, 100, 100)

	// Without a definite height, a percentage is auto.
	_, f = layPos(t, `
		.col{display:flex;flex-direction:column}
		.body{flex:1}
		.wrap{height:100%}
		.wrap div{height:40px}`,
		`<div class="col"><div class="body"><div class="wrap" id="wrap"><div></div></div></div></div>`)
	wantBox(t, "wrap", f["wrap"], 0, 0, 400, 40)
}

// TestFlexReverse: row-reverse and column-reverse start at the main
// axis's end (ChatThread's own messages: .message.own).
func TestFlexReverse(t *testing.T) {
	_, f := layPos(t, `
		#m{display:flex;flex-direction:row-reverse;gap:10px;height:40px}
		#a{width:50px;margin-left:5px}
		#b{width:30px}`,
		`<div id="m"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 350, 0, 50, 40)
	wantBox(t, "b", f["b"], 350-5-10-30, 0, 30, 40)

	// justify-content: flex-end packs them at the left.
	_, f = layPos(t, `
		#m{display:flex;flex-direction:row-reverse;justify-content:flex-end;height:40px}
		#a{width:50px}
		#b{width:30px}`,
		`<div id="m"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "b", f["b"], 0, 0, 30, 40)
	wantBox(t, "a", f["a"], 30, 0, 50, 40)

	// Right to left, row-reverse runs from the left.
	_, f = layPos(t, `
		#m{display:flex;flex-direction:row-reverse;direction:rtl;height:40px}
		#a{width:50px}
		#b{width:30px}`,
		`<div id="m"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 0, 50, 40)
	wantBox(t, "b", f["b"], 50, 0, 30, 40)

	// column-reverse: the first item at the bottom.
	_, f = layPos(t, `
		#m{display:flex;flex-direction:column-reverse;height:100px}
		#a{height:20px}
		#b{height:30px}`,
		`<div id="m"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 80, 400, 20)
	wantBox(t, "b", f["b"], 0, 50, 400, 30)
	// Without a height, in reverse order from the top.
	_, f = layPos(t, `
		#m{display:flex;flex-direction:column-reverse}
		#a{height:20px}
		#b{height:30px}`,
		`<div id="m"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "b", f["b"], 0, 0, 400, 30)
	wantBox(t, "a", f["a"], 0, 30, 400, 20)
}

// TestChatOwnMessage: ChatThread's own message, with its CSS: the stack
// at the right, its bubble at the stack's end.
func TestChatOwnMessage(t *testing.T) {
	_, f := layPos(t, `
		.message{position:relative;display:flex;align-items:flex-end;gap:8px}
		.message.own{flex-direction:row-reverse}
		.avatar{flex:none;width:28px;height:28px}
		.stack{display:flex;flex-direction:column;align-items:flex-start;gap:2px;min-width:0;max-width:85%}
		.own .stack{align-items:flex-end}
		.line{position:relative;display:flex;align-items:center;gap:4px;max-width:100%}
		.own .line{flex-direction:row-reverse}
		.bubble{width:120px;height:30px}
		.bar{position:absolute;top:0;inset-inline-start:8px;width:60px;height:20px}
		.own .bar{inset-inline-start:auto;inset-inline-end:8px}`,
		`<div class="message own" id="m"><div class="stack" id="stack"><div class="line" id="line"><div class="bubble" id="bubble"></div><div class="bar" id="bar"></div></div><div class="bubble" style="width:60px" id="small"></div></div></div>`)
	wantBox(t, "stack", f["stack"], 400-120, 0, 120, 62)
	wantBox(t, "line", f["line"], 0, 0, 120, 30)
	wantBox(t, "small", f["small"], 60, 32, 60, 30)
	wantBox(t, "bar", f["bar"], 120-8-60, 0, 60, 20)
}

// TestPercentInFlexedItemIncremental: when the flexed size changes, a
// percentage height under the item follows it in an incremental layout.
func TestPercentInFlexedItemIncremental(t *testing.T) {
	css := `html,body{margin:0} .shell{height:600px;display:flex;flex-direction:column} .head{width:40px} .body{flex:1} .wrap{height:100%}`
	src := `<html><body><div class="shell"><div class="head">a</div><div class="body" id="body"><div class="wrap" id="wrap">w</div></div></div></body></html>`
	lv := NewLive(css, "", mustFonts(t))
	doc := liveDoc(t, src)
	heights := func(root *Frame) (body, wrap float64) {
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
		return byID["body"].H, byID["wrap"].H
	}
	b0, w0 := heights(lv.Lay(doc, 400, 800))
	if !close2(b0, w0) {
		t.Fatalf("wrap %v, body %v", w0, b0)
	}
	head := doc.LastChild.FirstChild.FirstChild
	head.FirstChild.Data = "many words that wrap over several lines here"
	lv.Changed(head)
	b1, w1 := heights(lv.Lay(doc, 400, 800))
	if b1 >= b0 || !close2(b1, w1) {
		t.Errorf("after the head grew: body %v (was %v), wrap %v", b1, b0, w1)
	}
}

// TestFlexItemBreaksAnywhere: a flex item's automatic minimum width is its
// min-content width, which overflow-wrap: anywhere and word-break:
// break-all or break-word make a letter's: a long link in a chat bubble
// wraps inside the row, as in a browser, instead of widening the item
// past the row (to the left, in an own message's row-reverse). With
// overflow-wrap: break-word or normal the word's width stays the
// minimum, and the item overflows in browsers too.
func TestFlexItemBreaksAnywhere(t *testing.T) {
	const text = `See https://example.com/a/very/long/path/that/does/not/break/anywhere/at/all ok`
	for _, tc := range []struct {
		css  string
		fits bool
	}{
		{"overflow-wrap:anywhere", true},
		{"word-break:break-all", true},
		{"word-break:break-word", true},
		{"overflow-wrap:break-word", false},
		{"", false},
	} {
		_, f := layPos(t, `#c{display:flex;flex-direction:row-reverse;width:300px} #i{padding:0 10px} #c{`+tc.css+`}`,
			`<div id="c"><div id="i"><span>`+text+`</span></div></div>`)
		i := f["i"]
		if fits := i.X >= 0 && i.W <= 300+eps; fits != tc.fits {
			t.Errorf("%q: item at %v, %v wide; fits %v, want %v", tc.css, i.X, i.W, fits, tc.fits)
		}
		if tc.fits {
			wantBox(t, tc.css, i, 0, 0, 300, i.H)
		}
	}
	// An element inside that sets it back to normal keeps its words whole.
	_, f := layPos(t, `#c{display:flex;width:300px;overflow-wrap:anywhere} #n{overflow-wrap:normal}`,
		`<div id="c"><div id="i"><span id="n">`+text+`</span></div></div>`)
	if f["i"].W <= 300 {
		t.Errorf("overflow-wrap: normal inside: %v wide", f["i"].W)
	}
}

// TestLongWordBreaks: a long word without spaces or hyphens (German has
// them) breaks between letters to fit, as overflow-wrap: anywhere and
// break-word do in a browser, and a chat bubble's column with anywhere
// stays inside its row. Grapheme clusters stay whole.
func TestLongWordBreaks(t *testing.T) {
	const word = `Donaudampfschifffahrtsgesellschaftskapitänsmützenabzeichenherstellungsunternehmensverwaltungsgebäude`
	_, f := layPos(t, `#c{display:flex;width:300px} #s{display:flex;flex-direction:column;align-items:flex-start;min-width:0;max-width:85%} #b{min-width:0;padding:7px 12px;overflow-wrap:anywhere} #t{white-space:pre-wrap}`,
		`<div id="c"><div id="s"><div id="b"><span id="t">`+word+` – nur damit wir sehen …</span></div></div></div>`)
	b := f["b"]
	if b.X < 0 || b.W > 255+eps || b.Extent[2] > b.W+eps {
		t.Fatalf("bubble at %v, %v wide, extent %v: wider than 85%% of 300", b.X, b.W, b.Extent)
	}
	var lines []string
	for _, k := range b.Kids {
		if d := k.Draw; d != nil {
			if d.X+d.W > b.W-12+eps {
				t.Errorf("line %q runs out of the bubble: %v + %v", d.Text, d.X, d.W)
			}
			lines = append(lines, d.Text)
		}
	}
	if len(lines) < 4 || !strings.HasPrefix(strings.Join(lines, ""), word) {
		t.Errorf("lines %q", lines)
	}

	// In a block of a definite width, break-word breaks it too.
	_, f = layPos(t, `#b{width:200px;overflow-wrap:break-word}`, `<div id="b">`+word+`</div>`)
	if f["b"].Extent[2] > 200+eps {
		t.Errorf("break-word: extent %v", f["b"].Extent)
	}

	for s, want := range map[string]string{"äb": "ä", "a\u0308b": "a\u0308", "👍🏽x": "👍🏽", "👩\u200d💻x": "👩\u200d💻", "🇩🇪🇫🇷": "🇩🇪", "❤️x": "❤️"} {
		if got := cluster(s); got != want {
			t.Errorf("cluster(%q) = %q, want %q", s, got, want)
		}
	}
}

// TestFlexColumnAutoMargins: in a column, auto margins take the free
// height before justify-content does: margin-top: auto puts an item at
// the bottom, auto on both sides centers it.
func TestFlexColumnAutoMargins(t *testing.T) {
	_, f := layPos(t, `
		#c{display:flex;flex-direction:column;height:300px;justify-content:center}
		#a{height:50px}
		#b{height:40px;margin-top:auto}`,
		`<div id="c"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 0, 400, 50)
	wantBox(t, "b", f["b"], 0, 260, 400, 40)

	_, f = layPos(t, `
		#c{display:flex;flex-direction:column;min-height:300px}
		#a{height:50px;margin:auto 0}`,
		`<div id="c"><div id="a"></div></div>`)
	wantBox(t, "a", f["a"], 0, 125, 400, 50)
}
