package pdf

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
	fonts *fontSet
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
	fonts, err := newFontSet(opts.Fonts)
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
			out = append(out, FontFile{Key: faceKey(f), Data: f.data})
		}
	}
	return out
}

func faceKey(f *face) string {
	style := "normal"
	if f.italic {
		style = "italic"
	}
	return fmt.Sprintf("%s/%d/%s", f.family, f.weight, style)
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
	d := &document{opts: &lt.opts, fonts: lt.fonts, images: map[string]*bitmap{}}
	st := &styler{ua: lt.ua, author: lt.css, cache: lt.styles}
	cw := width * pxToPt
	d.size = Size{cw, 1e9}
	b := &builder{d: d, st: st}
	d.root = b.element(root, lt.root)
	if d.root == nil {
		return nil, 0, bg
	}
	pageBG := d.root.st.bg
	for _, c := range d.root.children {
		if c.tag == "body" && !pageBG.visible() {
			pageBG = c.st.bg
		}
	}
	l := &layouter{d: d, faces: map[*style]*face{}, c: &canvas{items: make([]item, 0, lt.items+lt.items/4)}, keepBoxes: true}
	rm := d.root.st.marginsOf(cw)
	total := rm[top] + l.block(d.root, 0, rm[top], cw, blockOpts{noCollapse: true}) + rm[bottom]

	lt.items = len(l.c.items)
	col := func(c rgba) [4]float64 { return [4]float64{c.r, c.g, c.b, c.a} }
	items = make([]LayoutItem, 0, len(l.c.items))
	for _, it := range l.c.items {
		out := LayoutItem{Node: it.node, X: it.x * ptToPx, Y: it.y * ptToPx, W: it.w * ptToPx, H: it.h * ptToPx, Color: col(it.color)}
		switch it.kind {
		case iBox:
			out.Kind = "box"
			for i := range 4 {
				out.Radius[i] = it.radius[i] * ptToPx
				out.Padding[i] = it.pad[i] * ptToPx
				if s := it.border[i]; s.visible() {
					out.Border[i] = LayoutBorder{Width: s.width * ptToPx, Color: col(s.color)}
				}
			}
		case iText:
			out.Kind = "text"
			out.Text = it.text
			out.Font = faceKey(it.face)
			out.Size = it.size * ptToPx
			out.Baseline = it.y * ptToPx
			out.Y = (it.y - it.face.ascent*it.size) * ptToPx
			out.H = (it.face.ascent + it.face.descent) * it.size * ptToPx
		case iRect:
			out.Kind = "rect"
		default:
			continue
		}
		items = append(items, out)
	}
	return items, total * ptToPx, col(pageBG)
}
