package layout

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// phone is a screen, where the state pseudo-classes match.
var phone = Media{Width: 400, Height: 800}

// TestSiblingsShare: rules that look at siblings, wherever they are in the
// app's CSS, cost only the elements they could match: a long list's rows
// share their styles still, but for the first and the last.
func TestSiblingsShare(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><div class="list">`)
	for range 200 {
		b.WriteString(`<div class="row"><span class="name">Row</span></div>`)
	}
	b.WriteString(`</div></body></html>`)
	const row = `.row{display:flex;border-bottom:1px solid #eee}`
	for css, want := range map[string]int{
		row: 6, // html, head, body, the list, a row and its span
		row + `td:last-child{padding:0} .nav a + a{margin:0} .x:empty{display:none} .y:not(:first-child){margin:0}`:     6,
		row + `.row:hover{color:red} button:disabled{opacity:.5} .row:focus-within{color:red} .row:not(.on){color:red}`: 6,
		row + `.row:last-child{border:0}`:             8, // the last row, and its span
		row + `.row + .row{margin-top:1px}`:           8,
		row + `.row:nth-child(even){background:#eee}`: 8,
		row + `.row:first-child::before{content:"a"}`: 8,
	} {
		lv := NewLiveMedia(css, "", mustFonts(t), phone)
		lv.Lay(liveDoc(t, b.String()), 400, 800)
		if n := len(lv.shared); n != want {
			t.Errorf("%s: %d styles, want %d", css, n, want)
		}
	}
}

// TestSiblingsIncremental: with rules that look at siblings, a tree that
// changes step by step lays out as a new one does, whatever it reuses.
func TestSiblingsIncremental(t *testing.T) {
	const css = `
		div { padding: 1px }
		.a:first-child { margin-top: 3px }
		.a:last-child > .b { padding-left: 5px }
		.a + .b { margin-top: 7px }
		.on ~ .a { padding-top: 11px }
		.on + .a .b { height: 13px }
		.b:empty { height: 17px }
		.a:empty + div { margin-left: 19px }
		.a:nth-child(3n+1) { width: 230px }
		.b:nth-last-child(2) .a { width: 290px }
		.a:not(:last-child) { border-bottom: 1px solid #f00 }
		.b:not(.on + .b) { border-left: 2px solid #0f0 }
		.a:is(.on ~ *, :only-child) { color: #00f }
		p:last-of-type { margin: 0 }
		.a:hover + .a { margin-top: 23px }
		.b:first-child::before { content: "x"; display: block; height: 29px }`
	fonts := mustFonts(t)
	classes := []string{"a", "b", "a on", "b on", "a b"}
	for seed := range uint64(60) {
		rng := rand.New(rand.NewPCG(seed, 1))
		doc := liveDoc(t, `<html><body></body></html>`)
		body := doc.LastChild
		lv := NewLiveMedia(css, "", fonts, phone)
		var els []*html.Node
		newEl := func() *html.Node {
			n := &html.Node{Type: html.ElementNode, Data: []string{"div", "div", "p"}[rng.IntN(3)]}
			n.Attr = []html.Attribute{{Key: "class", Val: classes[rng.IntN(len(classes))]}}
			return n
		}
		for step := range 40 {
			pick := func() *html.Node {
				if len(els) == 0 {
					return body
				}
				return els[rng.IntN(len(els))]
			}
			what := ""
			switch k := rng.IntN(7); {
			case k < 3 || len(els) < 4: // insert
				p, n := pick(), newEl()
				if rng.IntN(3) == 0 {
					p = body
				}
				var before *html.Node
				if rng.IntN(2) == 0 {
					before = p.FirstChild
				}
				p.InsertBefore(n, before)
				els = append(els, n)
				lv.ChildrenChanged(p)
				what = "insert"
			case k == 3: // remove
				n := pick()
				p := n.Parent
				p.RemoveChild(n)
				lv.Removed(n)
				lv.ChildrenChanged(p)
				kept := els[:0]
				for _, e := range els {
					top := e
					for top.Parent != nil {
						top = top.Parent
					}
					if top.LastChild == doc || top == doc || doc.Parent == top {
						kept = append(kept, e)
					}
				}
				els = kept
				what = "remove"
			case k == 4: // class
				n := pick()
				n.Attr[0].Val = classes[rng.IntN(len(classes))]
				lv.Changed(n)
				what = "class"
			case k == 5: // hover
				n := pick()
				if len(n.Attr) > 1 {
					n.Attr = n.Attr[:1]
				} else {
					n.Attr = append(n.Attr, html.Attribute{Key: HoverAttr})
				}
				lv.Changed(n)
				what = "hover"
			default: // text
				p := pick()
				p.AppendChild(&html.Node{Type: html.TextNode, Data: "t"})
				lv.ChildrenChanged(p)
				what = "text"
			}
			got := dumpFrames(lv.Lay(doc, 400, 800))
			want := dumpFrames(NewLiveMedia(css, "", fonts, phone).Lay(doc, 400, 800))
			if got != want {
				t.Fatalf("seed %d, step %d (%s): laid out\n%s\na new layout\n%s", seed, step, what, got, want)
			}
		}
	}
}

func dumpFrames(f *Frame) string {
	var b strings.Builder
	var walk func(f *Frame, depth int)
	walk = func(f *Frame, depth int) {
		fmt.Fprintf(&b, "%*s%s %.2f,%.2f %.2fx%.2f %v %v\n", depth, "", f.Node.Data, f.X, f.Y, f.W, f.H, f.Border, f.Background)
		for _, k := range f.Kids {
			if k.Frame != nil {
				walk(k.Frame, depth+1)
			} else if k.Draw != nil {
				fmt.Fprintf(&b, "%*s%v %.2f,%.2f %v\n", depth+1, "", k.Draw.Kind, k.Draw.X, k.Draw.Y, k.Draw.Color)
			}
		}
	}
	walk(f, 0)
	return b.String()
}
