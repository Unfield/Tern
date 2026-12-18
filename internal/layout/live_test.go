package layout

import (
	"math"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/net/html"
)

// liveDoc parses src and returns its <html>.
func liveDoc(t *testing.T, src string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc.FirstChild
}

// TestLiveShares: a list's rows share their styles and looks, so that a
// long list costs little more than its elements. A flex row's spans are
// blockified once per style, not once per row.
func TestLiveShares(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><div class="list">`)
	for range 200 {
		b.WriteString(`<div class="row"><span class="name">Row</span><span class="num">#1</span></div>`)
	}
	b.WriteString(`</div></body></html>`)
	lv := NewLive(`.row{display:flex;gap:8px;padding:8px;background:#fff;border-bottom:1px solid #eee}`, "", mustFonts(t))
	f := lv.Lay(liveDoc(t, b.String()), 400, 800)
	list := f.Kids[0].Frame.Kids[0].Frame
	if len(list.Kids) != 200 {
		t.Fatalf("%d rows", len(list.Kids))
	}
	first, last := list.Kids[0].Frame, list.Kids[199].Frame
	if first.Look != last.Look || first.Kids[0].Frame.Look != last.Kids[0].Frame.Look {
		t.Error("rows styled alike don't share their look")
	}
	if n := len(lv.blocked); n > 4 {
		t.Errorf("%d blockified styles for 400 flex items of 2 styles", n)
	}
	if n := len(lv.looks); n > 10 {
		t.Errorf("%d looks", n)
	}
	if first.Background != [4]float64{1, 1, 1, 1} || first.Border[2].Width != 1 {
		t.Errorf("look %+v", *first.Look)
	}
}

// TestStructural: styles are shared unless a selector looks at siblings;
// pseudo-classes about the element alone (:disabled, :hover) keep them
// shared, so a button's :disabled rule doesn't make a long list slow.
func TestStructural(t *testing.T) {
	for css, want := range map[string]bool{
		`.a:disabled{opacity:.5} a:hover{color:red} .b:focus-within{color:red}`: false,
		`li:first-child{margin:0}`:          true,
		`.a + .b{margin:0}`:                 true,
		`.a:not(:last-child){margin:0}`:     true,
		`:root{--x:1} .a:not(.b){margin:0}`: false,
	} {
		if got := NewLive(css, "", mustFonts(t)).structural; got != want {
			t.Errorf("%s: structural %v, want %v", css, got, want)
		}
	}
}

// TestFrameSize: a live layout keeps a frame per element; 128 bytes is a
// size class, one byte more is the next (144).
func TestFrameSize(t *testing.T) {
	if n := unsafe.Sizeof(Frame{}); n > 128 {
		t.Errorf("Frame is %d bytes", n)
	}
}

// TestEnvSafeArea: env(safe-area-inset-*) is the Media's safe area (0
// without one), also in shorthands and calc(); another name takes its
// fallback.
func TestEnvSafeArea(t *testing.T) {
	css := `body { margin: 0 } .a { padding: env(safe-area-inset-top) 0 0 env(safe-area-inset-left, 3px) } .b { height: calc(env(safe-area-inset-top) + 10px) } .c { height: env(unknown-thing, 7px) }`
	src := `<html><body><div class="a">x</div><div class="b"></div><div class="c"></div></body></html>`
	var h0 float64
	for _, top := range []float64{0, 91} {
		lv := NewLiveMedia(css, "", mustFonts(t), Media{Width: 390, Height: 800, SafeArea: [4]float64{top, 0, 0, 0}})
		f := lv.Lay(liveDoc(t, src), 390, 800)
		body := f.Kids[0].Frame
		a, b, c := body.Kids[0].Frame, body.Kids[1].Frame, body.Kids[2].Frame
		if got := b.H; got != top+10 {
			t.Errorf("top %v: calc height %v", top, got)
		}
		if c.H != 7 {
			t.Errorf("fallback height %v", c.H)
		}
		if top == 0 {
			h0 = a.H
		} else if a.H != h0+top {
			t.Errorf("top %v: padded box %v high, %v without", top, a.H, h0)
		}
	}
}

// TestEnvInCalc: env() with a fallback works inside calc() of any number
// of terms, nested calc(), min(), max() and clamp(), and with vh and
// percentages, in every length property (a real app's
// height: calc(100vh - env(safe-area-inset-top, 0px) - 80px) was dropped).
func TestEnvInCalc(t *testing.T) {
	css := `body { margin: 0 }
		.h { height: calc(100vh - env(safe-area-inset-top, 0px) - 80px) }
		.mn { min-height: calc(50vh - env(safe-area-inset-top, 0px) - 10px) }
		.mx { height: 900px; max-height: calc(100vh - (env(safe-area-inset-top) + 20px) * 2) }
		.w { width: calc(100% - env(safe-area-inset-left, 0px) - 2 * 10px); margin-top: calc(env(safe-area-inset-top) / 2 + 1px); height: 1px }
		.n { height: calc(calc(env(safe-area-inset-top) + 4px) * 2) }
		.m { height: max(calc(env(safe-area-inset-top) - 100px), min(30px, 2rem + 4px)) }
		.c { height: clamp(10px, env(safe-area-inset-top) - 1px, 40px) }
		.f { height: calc(env(unknown, 12px) + env(safe-area-inset-bottom, 9px) - 2px) }
		.rel { position: relative; height: 100px } .abs { position: absolute; top: calc(env(safe-area-inset-top) - 20px - 1px); left: 0; width: 10px; height: 10px }`
	src := `<html><body><div class="h"></div><div class="mn"></div><div class="mx"></div><div class="w"></div><div class="n"></div><div class="m"></div><div class="c"></div><div class="f"></div><div class="rel"><div class="abs"></div></div></body></html>`
	lv := NewLiveMedia(css, "", mustFonts(t), Media{Width: 390, Height: 800, SafeArea: [4]float64{47, 0, 0, 5}})
	f := lv.Lay(liveDoc(t, src), 390, 800)
	k := f.Kids[0].Frame.Kids
	want := []struct {
		name string
		got  float64
		v    float64
	}{
		{"height", k[0].Frame.H, 800 - 47 - 80},
		{"min-height", k[1].Frame.H, 400 - 47 - 10},
		{"max-height", k[2].Frame.H, 800 - (47+20)*2},
		{"width", k[3].Frame.W, 390 - 5 - 20},
		{"margin-top", k[3].Frame.Y - (k[2].Frame.Y + k[2].Frame.H), 47.0/2 + 1},
		{"nested calc", k[4].Frame.H, (47 + 4) * 2},
		{"max(min())", k[5].Frame.H, 30},
		{"clamp", k[6].Frame.H, 40},
		{"fallbacks", k[7].Frame.H, 12 - 2},
		{"top", k[8].Frame.Kids[0].Frame.Y, 47 - 21},
	}
	for _, w := range want {
		if math.Abs(w.got-w.v) > 0.01 {
			t.Errorf("%s: %v, want %v", w.name, w.got, w.v)
		}
	}
}
