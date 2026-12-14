package layout

import (
	"fmt"

	"golang.org/x/net/html"
)

// This file is the Tern Native spike's way into the layouter
// (examples/native-todo on the spike branch): it lays out a live element
// tree at a screen's width, in one tall page, and returns what each
// element draws, in CSS pixels, so that a native host can place views.
// It is experimental and not a stable API.

// nativeUA is what a browser's defaults add for form controls, which
// documents hide (uaCSS) and an app shows.
const nativeUA = `
html { font-size: 16px; line-height: normal }
button { display: inline-block; box-sizing: border-box; text-align: center; padding: 1px 6px; border: 2px solid #767676; background-color: #e9e9ed }
input { display: inline-block; padding: 1px 2px; border: 2px solid #767676; background-color: white }
`

// A Layout lays out element trees with a stylesheet. It is not safe for
// concurrent use.
type Layout struct {
	fonts *FontSet
	ua    stylesheet
	css   stylesheet
	opts  Options
	// styles are kept between layouts unless a selector depends on
	// siblings, which the cache doesn't track.
	styles map[*html.Node]cachedStyle
	root   *style
	items  int // the last layout's, to size the next
}

// LayoutItem is something an element draws, in CSS pixels from the top
// left of the page.
type LayoutItem struct {
	// Kind is "box" (an element's border box: background, border,
	// radius; one for every element that is laid out), "text" (a run of
	// text on a baseline) or "rect" (a filled rectangle, such as a
	// line-through).
	Kind string
	// Node is the element: the box's own, or the element whose content
	// the text or rectangle belongs to.
	Node       *html.Node
	X, Y, W, H float64
	// Baseline is a text run's baseline; Y and H are its line's ascent
	// and descent around it.
	Baseline float64
	// Color is a box's background and a text's or rectangle's color, as
	// red, green, blue and alpha from 0 to 1.
	Color   [4]float64
	Radius  [4]float64 // top left, top right, bottom right, bottom left
	Border  [4]LayoutBorder
	Padding [4]float64 // top, right, bottom, left
	Text    string
	Font    string // the key of a face in Fonts
	Size    float64
}

// LayoutBorder is one side of a box's border.
type LayoutBorder struct {
	Width float64
	Color [4]float64
}

// FontFile is a face text can use, by the key LayoutItem.Font names.
type FontFile struct {
	Key  string
	Data []byte
}

// NewLayout parses css, the app's stylesheet.
func NewLayout(css string, opts Options) (*Layout, error) {
	fonts, err := NewFontSet(opts.Fonts)
	if err != nil {
		return nil, err
	}
	lt := &Layout{fonts: fonts, opts: opts}
	lt.ua.parse(uaCSS + nativeUA)
	lt.css.parse(css)
	for i := range lt.css.rules {
		lt.css.rules[i].order = i
	}
	lt.root = initialStyle()
	lt.root.display = dBlock
	if !structural(lt.ua.rules) && !structural(lt.css.rules) {
		lt.styles = map[*html.Node]cachedStyle{}
	}
	return lt, nil
}

// Fonts returns the faces text may use.
func (lt *Layout) Fonts() []FontFile {
	var out []FontFile
	for _, faces := range lt.fonts.families {
		for _, f := range faces {
			out = append(out, FontFile{Key: faceKey(f), Data: f.Data})
		}
	}
	return out
}

func faceKey(f *Face) string {
	style := "normal"
	if f.Italic {
		style = "italic"
	}
	return fmt.Sprintf("%s/%d/%s", f.Family, f.Weight, style)
}

const ptToPx = 1 / pxToPt

// structural reports whether a rule's selector depends on an element's
// siblings, such as :first-child or a + b.
func structural(rules []rule) bool {
	var sel func(c complexSelector) bool
	sel = func(c complexSelector) bool {
		for _, cb := range c.combs {
			if cb == '+' || cb == '~' {
				return true
			}
		}
		for _, p := range c.parts {
			for _, ps := range p.pseudos {
				switch ps.name {
				case "is", "where", "not":
					for _, a := range ps.args {
						if sel(a) {
							return true
						}
					}
				case "root":
				default:
					return true
				}
			}
		}
		return false
	}
	for _, r := range rules {
		if sel(r.sel) {
			return true
		}
	}
	return false
}

// Lay lays out the tree under root, an <html> element, width CSS pixels
// wide, and returns the items in paint order and the page's height and
// background.
func (lt *Layout) Lay(root *html.Node, width float64) (items []LayoutItem, height float64, bg [4]float64) {
	d := &Document{Opts: &lt.opts, Fonts: lt.fonts, images: map[string]*Bitmap{}}
	st := &styler{ua: lt.ua, author: lt.css, cache: lt.styles}
	cw := width * pxToPt
	d.Size = Size{cw, 1e9}
	b := &builder{d: d, st: st}
	d.root = b.element(root, lt.root)
	if d.root == nil {
		return nil, 0, bg
	}
	pageBG := d.root.st.bg
	for _, c := range d.root.children {
		if c.tag == "body" && !pageBG.Visible() {
			pageBG = c.st.bg
		}
	}
	l := &layouter{d: d, faces: map[*style]*Face{}, c: &canvas{items: make([]Item, 0, lt.items+lt.items/4)}, keepBoxes: true}
	rm := d.root.st.marginsOf(cw)
	total := rm[Top] + l.block(d.root, 0, rm[Top], cw, blockOpts{noCollapse: true}) + rm[Bottom]

	lt.items = len(l.c.items)
	col := func(c Rgba) [4]float64 { return [4]float64{c.R, c.G, c.B, c.A} }
	items = make([]LayoutItem, 0, len(l.c.items))
	for _, it := range l.c.items {
		out := LayoutItem{Node: it.node, X: it.X * ptToPx, Y: it.Y * ptToPx, W: it.W * ptToPx, H: it.H * ptToPx, Color: col(it.Color)}
		switch it.Kind {
		case IBox:
			out.Kind = "box"
			for i := range 4 {
				out.Radius[i] = it.Radius[i] * ptToPx
				out.Padding[i] = it.pad[i] * ptToPx
				if s := it.Border[i]; s.Visible() {
					out.Border[i] = LayoutBorder{Width: s.Width * ptToPx, Color: col(s.Color)}
				}
			}
		case IText:
			out.Kind = "text"
			out.Text = it.Text
			out.Font = faceKey(it.Face)
			out.Size = it.Size * ptToPx
			out.Baseline = it.Y * ptToPx
			out.Y = (it.Y - it.Face.Ascent*it.Size) * ptToPx
			out.H = (it.Face.Ascent + it.Face.Descent) * it.Size * ptToPx
		case IRect:
			out.Kind = "rect"
		default:
			continue
		}
		items = append(items, out)
	}
	return items, total * ptToPx, col(pageBG)
}
