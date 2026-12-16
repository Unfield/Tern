package layout

import (
	"testing"
)

// TestLiveStyles: what live layout adds for apps' component libraries,
// which pages don't use: percentage corner radii, translate, a
// gradient's first color, spinning animations, and the state
// pseudo-classes, which match the attributes the native renderer keeps.
func TestLiveStyles(t *testing.T) {
	css := `
.dot { width: 40px; height: 20px; border-radius: 50% }
.moved { width: 40px; height: 20px; translate: 50% 10px }
.t { width: 40px; height: 20px; transform: translateX(-100%) translateY(4px) }
.g { height: 10px; background: linear-gradient(90deg, rgb(255, 0, 0) 25%, blue 50%) }
.ring { width: 20px; height: 20px; animation: spin 0.75s linear infinite }
@keyframes spin { to { transform: rotate(1turn) } }
.slide { width: 20px; height: 20px; animation: slide 1s infinite }
@keyframes slide { to { translate: 10px } }
input:checked { width: 30px }
button:disabled { opacity: 0.5 }
[popover] { width: 10px; height: 10px }
[popover]:popover-open { width: 50px }
dialog:modal { width: 60px }
`
	src := `<html><body>
<div class="dot"></div>
<div class="moved"></div>
<div class="t"></div>
<div class="g"></div>
<div class="ring"></div>
<div class="slide"></div>
<input type="radio" checked><input type="radio">
<button disabled>a</button><button>b</button>
<div popover tern-popover-open></div><div popover></div>
<dialog open tern-modal></dialog>
</body></html>`
	lv := NewLiveMedia(css, "input, button, dialog { display: block } ", mustFonts(t), Media{Width: 400, Height: 800})
	body := lv.Lay(liveDoc(t, src), 400, 800).Kids[0].Frame
	var fs []*Frame
	for _, k := range body.Kids {
		if k.Frame != nil {
			fs = append(fs, k.Frame)
		}
	}
	if len(fs) != 13 {
		t.Fatalf("%d frames", len(fs))
	}
	if r := fs[0].Radius; r != [4]float64{10, 10, 10, 10} {
		t.Errorf("50%% of a 40 by 20 box: radius %v, want 10", r)
	}
	if x, y := fs[1].X, fs[1].Y-fs[0].Y-fs[0].H; x != 20 || y != 10 {
		t.Errorf("translate: moved %v, %v; want 20, 10", x, y)
	}
	if x := fs[2].X; x != -40 {
		t.Errorf("translateX(-100%%): x %v, want -40", x)
	}
	if bg := fs[3].Background; bg != [4]float64{1, 0, 0, 1} {
		t.Errorf("gradient: background %v, want its first color", bg)
	}
	if s := fs[4].Spin; s != 0.75 {
		t.Errorf("spinner: spin %v, want 0.75", s)
	}
	if s := fs[5].Spin; s != 0 {
		t.Errorf("an animation that doesn't rotate spins: %v", s)
	}
	if fs[6].W != 30 || fs[7].W == 30 {
		t.Errorf(":checked: widths %v, %v", fs[6].W, fs[7].W)
	}
	if fs[8].Opacity != 0.5 || fs[9].Opacity != 1 {
		t.Errorf(":disabled: opacity %v, %v", fs[8].Opacity, fs[9].Opacity)
	}
	if fs[10].W != 50 || fs[11].W != 10 {
		t.Errorf(":popover-open: widths %v, %v", fs[10].W, fs[11].W)
	}
	if fs[12].W != 60 {
		t.Errorf(":modal: width %v", fs[12].W)
	}

	// Pages match none of the state pseudo-classes, as before.
	print := NewLive(css, "input, button, dialog { display: block } ", mustFonts(t))
	body = print.Lay(liveDoc(t, src), 400, 800).Kids[0].Frame
	n := 0
	for _, k := range body.Kids {
		if k.Frame != nil {
			if n == 6 && k.Frame.W == 30 {
				t.Error(":checked matches in print")
			}
			n++
		}
	}
}

// TestLivePseudoElements: live layout generates ::before and ::after
// boxes (a tab's underline, absolutely positioned; a text mark), drawn
// in their element's frame; pages don't.
func TestLivePseudoElements(t *testing.T) {
	css := `
.tab { position: relative; width: 100px; height: 30px }
.tab[aria-selected='true']::after { content: ''; position: absolute; left: 8px; right: 8px; bottom: 0; height: 2px; background: rgb(0, 0, 255) }
.req::after { content: " *"; color: red }
.track { height: 8px } .bar { height: 100%; width: 40% }
`
	src := `<html><body><div class="tab" aria-selected="true"></div><div class="tab"></div><p class="req">Name</p><div class="track"><div class="bar"></div></div></body></html>`
	lv := NewLiveMedia(css, "", mustFonts(t), Media{Width: 400, Height: 800})
	body := lv.Lay(liveDoc(t, src), 400, 800).Kids[0].Frame
	// Positioned frames paint after the flow: find them by class.
	byClass := map[string][]*Frame{}
	for _, k := range body.Kids {
		if k.Frame != nil {
			c := attr(k.Frame.Node, "class")
			byClass[c] = append(byClass[c], k.Frame)
		}
	}
	tab, other, req := byClass["tab"][0], byClass["tab"][1], byClass["req"][0]
	var line *Draw
	for _, k := range tab.Kids {
		if k.Draw != nil && k.Draw.Kind == DBox {
			line = k.Draw
		}
	}
	if line == nil || line.X != 8 || line.W != 84 || line.Y != 28 || line.H != 2 || line.Color != [4]float64{0, 0, 1, 1} {
		t.Fatalf("underline %+v", line)
	}
	if len(other.Kids) != 0 {
		t.Errorf("an unselected tab has %d children", len(other.Kids))
	}
	var text string
	for _, k := range req.Kids {
		if k.Draw != nil && k.Draw.Kind == DText {
			text += k.Draw.Text
		}
	}
	if text != "Name *" {
		t.Errorf("text %q", text)
	}
	if bar := byClass["track"][0].Kids[0].Frame; bar.H != 8 {
		t.Errorf("height: 100%% of 8px: %v", bar.H)
	}

	if print := NewLive(css, "", mustFonts(t)); len(print.css.pseudo) != 0 {
		t.Error("::after rules in print")
	}
}

// TestLiveShadowAppearance: box-shadow's largest outer shadow, through
// var(); appearance: none; and tern-min-width, a popover's width from
// its anchor, which wins over the author's width as an inline one does.
func TestLiveShadowAppearance(t *testing.T) {
	css := `
:root { --s: 0 1px 2px rgb(0 0 0 / 0.1), 0 12px 32px -8px rgb(0 0 0 / 0.5) }
.a { height: 10px; box-shadow: var(--s) }
.b { height: 10px; box-shadow: inset 0 0 4px red }
.c { height: 10px; box-shadow: none }
select { display: block; appearance: none }
.m { width: 20px; height: 10px }
`
	src := `<html><body>
<div class="a"></div><div class="b"></div><div class="c"></div>
<select></select>
<div class="m" tern-min-width="120px"></div>
</body></html>`
	lv := NewLiveMedia(css, "", mustFonts(t), Media{Width: 400, Height: 800})
	body := lv.Lay(liveDoc(t, src), 400, 800).Kids[0].Frame
	var fs []*Frame
	for _, k := range body.Kids {
		if k.Frame != nil {
			fs = append(fs, k.Frame)
		}
	}
	if len(fs) != 5 {
		t.Fatalf("%d frames", len(fs))
	}
	if s, c := fs[0].Shadow, fs[0].ShadowColor; s != [4]float64{0, 12, 32, -8} || c != [4]float64{0, 0, 0, 0.5} {
		t.Errorf("shadow %v %v, want the one with the most blur", s, c)
	}
	if fs[1].ShadowColor[3] != 0 || fs[2].ShadowColor[3] != 0 {
		t.Errorf("inset or none: shadows %v, %v", fs[1].ShadowColor, fs[2].ShadowColor)
	}
	if !fs[3].Plain || fs[0].Plain {
		t.Errorf("appearance: none: plain %v, %v", fs[3].Plain, fs[0].Plain)
	}
	if fs[4].W != 120 {
		t.Errorf("tern-min-width: width %v, want 120", fs[4].W)
	}
}

// TestHostFallback: a character the Go fonts lack falls back to a host
// face, which the host measures (it has no glyph table to read).
func TestHostFallback(t *testing.T) {
	fs := mustFonts(t)
	fs.AddHost([]HostFace{{Family: "system-ui", Weight: 400, Ascent: 0.9, Descent: 0.25}}, nil,
		func(key string, size float64, text string) float64 { return size * 0.8 * float64(len([]rune(text))) })
	f := fs.Pick([]string{DefaultFamily}, 400, false)
	if fc, _ := fs.fallback(f, '⌘'); !fc.Host() {
		t.Skip("the Go fonts have ⌘ now")
	}
	if w := fs.measure(f, "⌘"); w != 0.8 {
		t.Errorf("⌘: %v ems, want the host's 0.8", w)
	}
	if sh := fs.Shape(f, "a⌘"); len(sh) != 2 || sh[1].Width != 0.8 {
		t.Errorf("shaped %+v", sh)
	}
}
