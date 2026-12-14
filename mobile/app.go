package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Unfield/Tern/internal/layout"
	"github.com/Unfield/Tern/native/js"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// nativeUA is what a browser's defaults add for form controls, which
// documents hide and an app shows, and the system font as the default.
const nativeUA = `
html { font-size: 16px; line-height: normal; font-family: system-ui, -apple-system, sans-serif }
button { display: inline-block; box-sizing: border-box; text-align: center; padding: 1px 6px; border: 2px solid #767676; background-color: #e9e9ed }
input, textarea, select { display: inline-block; padding: 1px 2px; border: 2px solid #767676; background-color: white }
input[type=checkbox], input[type=radio] { width: 13px; height: 13px; padding: 0; margin: 3px 3px 3px 4px; border: 1px solid #767676 }
input[type=radio] { border-radius: 50% }
textarea { white-space: pre-wrap }
`

// Options configure an App.
type Options struct {
	// Bundle makes the realm of the compiled bundle (the package Tern's
	// JS→Go compiler wrote), whose global app has mount and event.
	Bundle func() *js.Realm
	// CSS is the app's stylesheet: the components' scoped CSS.
	CSS string
	// Width and Height are the viewport in CSS pixels (points on iOS).
	Width, Height float64
	// Fonts, if not nil, measures the host's system font, which
	// font-family: system-ui (and -apple-system) then names. Without it
	// text uses the Go fonts, which hosts register (App.FontFiles).
	Fonts HostFonts
	// Margin is how far beyond a scroll view's visible area views are
	// made, in CSS pixels; the default is one viewport height.
	Margin float64
}

// HostFonts is a host's text engine: the faces of its system font and a
// way to measure text in them.
type HostFonts interface {
	// Faces describes the system font's faces.
	Faces() []FontFace
	// Width returns the width of text in a face (FontFace.Key) at a size,
	// in CSS pixels.
	Width(key string, size float64, text string) float64
}

// FontFace is a face of the host's system font. Metrics are in ems.
type FontFace struct {
	Weight                       int
	Italic                       bool
	Ascent, Descent, LineGap     float64
	CapHeight                    float64
	UnderlinePos, UnderlineThick float64
}

// Key is how views name the face: "system-ui/600/normal".
func (f FontFace) Key() string {
	s := "normal"
	if f.Italic {
		s = "italic"
	}
	return fmt.Sprintf("system-ui/%d/%s", f.Weight, s)
}

// systemFamilies are the font-family names of the system font.
var systemFamilies = []string{"-apple-system", "BlinkMacSystemFont", "SF Pro", "SF Pro Text", "SF Pro Display", "ui-sans-serif"}

// Timing is where the time of the last call went.
type Timing struct {
	JS, Apply, Layout, Diff time.Duration
	Ops, Patches            int
}

// App is a mounted Svelte app and its views.
type App struct {
	rt     *js.Realm
	app    *js.Object
	live   *layout.Live
	fonts  *layout.FontSet
	width  float64
	height float64

	nodes     map[int]*html.Node
	ids       map[*html.Node]int
	fragments map[int]bool
	listens   map[int]map[string]bool
	inputs    map[*html.Node]bool
	root      *html.Node // <html>, holding the renderer's root

	frame *layout.Frame
	views *views

	Last Timing
}

// New makes an App: the bundle's realm and the layouter.
func New(o Options) (*App, error) {
	if o.Bundle == nil {
		return nil, errors.New("mobile: Options.Bundle is nil")
	}
	a, err := build(o)
	if err != nil {
		return nil, err
	}
	a.rt = o.Bundle()
	a.rt.RunJobs()
	obj, ok := a.rt.Global.Get("app").(*js.Object)
	if !ok {
		return nil, errors.New("mobile: the bundle has no global app (createNativeApp from @ternkit/tern/native)")
	}
	a.app = obj
	return a, nil
}

// build makes an App without its realm.
func build(o Options) (*App, error) {
	if o.Width <= 0 || o.Height <= 0 {
		return nil, errors.New("mobile: the viewport has no size")
	}
	fonts, err := layout.NewFontSet(nil)
	if err != nil {
		return nil, err
	}
	if o.Fonts != nil {
		var faces []layout.HostFace
		for _, f := range o.Fonts.Faces() {
			faces = append(faces, layout.HostFace{Family: "system-ui", Weight: f.Weight, Italic: f.Italic,
				Ascent: f.Ascent, Descent: f.Descent, LineGap: f.LineGap, CapHeight: f.CapHeight,
				UnderlinePos: f.UnderlinePos, UnderlineThick: f.UnderlineThick})
		}
		fonts.AddHost(faces, map[string][]string{"system-ui": systemFamilies}, o.Fonts.Width)
	}
	margin := o.Margin
	if margin <= 0 {
		margin = o.Height
	}
	a := &App{
		live: layout.NewLive(o.CSS, nativeUA, fonts), fonts: fonts,
		width: o.Width, height: o.Height,
		nodes: map[int]*html.Node{}, ids: map[*html.Node]int{}, fragments: map[int]bool{},
		listens: map[int]map[string]bool{}, inputs: map[*html.Node]bool{},
	}
	a.views = newViews(a, margin)
	return a, nil
}

// FontFiles returns the Go fonts text may use, for the host to register
// (CoreText) under FontFile.Key, so that it draws text as it was measured.
func (a *App) FontFiles() []FontFile {
	var out []FontFile
	for _, f := range a.fonts.Files() {
		out = append(out, FontFile{Key: f.Key(), Data: f.Data})
	}
	return out
}

// FontFile is a font for the host to register.
type FontFile struct {
	Key  string
	Data []byte
}

func (a *App) call(name string, args ...js.Value) (string, error) {
	fn, ok := a.app.Get(name).(*js.Object)
	if !ok {
		return "", fmt.Errorf("mobile: app.%s is not a function", name)
	}
	out := js.ToString(js.Call(fn, a.app, args...))
	a.rt.RunJobs()
	return out, nil
}

// Mount mounts the app with props (JSON) and returns the patches that
// create its views.
func (a *App) Mount(props string) ([]Patch, error) {
	t := time.Now()
	out, err := a.call("mount", props)
	if err != nil {
		return nil, err
	}
	var res struct {
		Root int               `json:"root"`
		Ops  []json.RawMessage `json:"ops"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		return nil, err
	}
	a.Last = Timing{JS: time.Since(t)}
	return a.mount(res.Root, res.Ops)
}

// mount builds the tree from the operations that mounted it under root.
func (a *App) mount(root int, ops []json.RawMessage) ([]Patch, error) {
	if err := a.apply(ops); err != nil {
		return nil, err
	}
	body := a.nodes[root]
	if body == nil {
		return nil, errors.New("mobile: mount returned no root")
	}
	a.root = &html.Node{Type: html.ElementNode, Data: "html", DataAtom: atom.Html}
	a.root.AppendChild(body)
	return a.update(), nil
}

// Event dispatches an event to node id and returns the patches it
// caused. typ is click, input, change or keydown; detail is JSON or "":
// {"value": ...} for input, {"checked": ...} for change, {"key": ...}
// for keydown.
func (a *App) Event(id int, typ, detail string) ([]Patch, error) {
	t := time.Now()
	if n := a.nodes[id]; n != nil && detail != "" {
		var d struct {
			Value   *string
			Checked *bool
		}
		if json.Unmarshal([]byte(detail), &d) == nil {
			if d.Value != nil {
				setAttr(n, "value", *d.Value)
				a.live.Changed(n)
			}
			if d.Checked != nil {
				if *d.Checked {
					setAttr(n, "checked", "")
				} else {
					removeAttr(n, "checked")
				}
				a.live.Changed(n)
			}
		}
	}
	args := []js.Value{float64(id), typ}
	if detail != "" {
		args = append(args, detail)
	}
	out, err := a.call("event", args...)
	if err != nil {
		return nil, err
	}
	var ops []json.RawMessage
	if err := json.Unmarshal([]byte(out), &ops); err != nil {
		return nil, err
	}
	a.Last = Timing{JS: time.Since(t)}
	if err := a.apply(ops); err != nil {
		return nil, err
	}
	return a.update(), nil
}

// Scroll tells the app that the host scrolled the scroll view of node id
// (0: the page) to x, y, and returns the patches that bring views into
// the visible area, and take away those far from it.
func (a *App) Scroll(id int, x, y float64) []Patch {
	t := time.Now()
	a.Last = Timing{}
	a.views.scrolled(id, x, y)
	p := a.views.sync(a.frame)
	a.Last.Diff, a.Last.Patches = time.Since(t), len(p)
	return p
}

// Resize lays the app out for a new viewport, such as after a rotation.
func (a *App) Resize(width, height float64) []Patch {
	a.width, a.height = width, height
	a.Last = Timing{}
	return a.update()
}

// apply replays the renderer's operations (@ternkit/tern/native) on the
// tree and marks what layout has to redo.
func (a *App) apply(raw []json.RawMessage) error {
	t := time.Now()
	defer func() { a.Last.Apply, a.Last.Ops = time.Since(t), len(raw) }()
	for _, r := range raw {
		var op []any
		if err := json.Unmarshal(r, &op); err != nil {
			return err
		}
		num := func(i int) int {
			if i >= len(op) {
				return 0
			}
			f, _ := op[i].(float64)
			return int(f)
		}
		str := func(i int) string {
			if i >= len(op) {
				return ""
			}
			s, _ := op[i].(string)
			return s
		}
		id := num(1)
		switch num(0) {
		case 0:
			n := &html.Node{Type: html.ElementNode, Data: str(2), DataAtom: atom.Lookup([]byte(str(2)))}
			a.add(id, n)
			if n.Data == "input" || n.Data == "textarea" {
				a.inputs[n] = true
				n.AppendChild(&html.Node{Type: html.TextNode, Data: " "})
			}
		case 1:
			a.add(id, &html.Node{Type: html.TextNode, Data: str(2)})
		case 2:
			a.add(id, &html.Node{Type: html.CommentNode})
		case 3:
			a.add(id, &html.Node{Type: html.DocumentNode})
			a.fragments[id] = true
		case 4:
			parent, n := a.nodes[id], a.nodes[num(2)]
			var anchor *html.Node
			if num(3) != 0 {
				anchor = a.nodes[num(3)]
			}
			if parent == nil || n == nil {
				return fmt.Errorf("mobile: insert of unknown node %v", op)
			}
			moved := []*html.Node{n}
			if a.fragments[num(2)] {
				moved = nil
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					moved = append(moved, c)
				}
			}
			for _, c := range moved {
				if c.Parent != nil {
					a.live.ChildrenChanged(c.Parent)
					c.Parent.RemoveChild(c)
				}
				parent.InsertBefore(c, anchor)
			}
			a.live.ChildrenChanged(parent)
		case 5:
			if n := a.nodes[id]; n != nil && n.Parent != nil {
				a.live.ChildrenChanged(n.Parent)
				n.Parent.RemoveChild(n)
				a.live.Removed(n)
			}
		case 6:
			if n := a.nodes[id]; n != nil {
				n.Data = str(2)
				a.live.Changed(n)
			}
		case 7:
			if n := a.nodes[id]; n != nil {
				setAttr(n, str(2), str(3))
				a.live.Changed(n)
			}
		case 8:
			if n := a.nodes[id]; n != nil {
				removeAttr(n, str(2))
				a.live.Changed(n)
			}
		case 9:
			if a.listens[id] == nil {
				a.listens[id] = map[string]bool{}
			}
			a.listens[id][str(2)] = true
			if n := a.nodes[id]; n != nil {
				a.live.Changed(n)
			}
		case 10:
			delete(a.listens[id], str(2))
			if n := a.nodes[id]; n != nil {
				a.live.Changed(n)
			}
		}
	}
	return nil
}

func (a *App) add(id int, n *html.Node) {
	a.nodes[id] = n
	a.ids[n] = id
}

func setAttr(n *html.Node, k, v string) {
	for i := range n.Attr {
		if n.Attr[i].Key == k {
			n.Attr[i].Val = v
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: k, Val: v})
}

func removeAttr(n *html.Node, k string) {
	for i := range n.Attr {
		if n.Attr[i].Key == k {
			n.Attr = append(n.Attr[:i], n.Attr[i+1:]...)
			return
		}
	}
}

func attr(n *html.Node, k string) (string, bool) {
	for _, at := range n.Attr {
		if at.Key == k {
			return at.Val, true
		}
	}
	return "", false
}

// update lays the tree out and returns the patches from the views the
// host has to the new ones.
func (a *App) update() []Patch {
	if a.root == nil {
		return nil
	}
	t := time.Now()
	// A text field's content is its value or placeholder, so that it is
	// as tall as a line of its font; the native field draws it.
	for in := range a.inputs {
		if in.Parent == nil && in != a.root {
			continue
		}
		s, _ := attr(in, "value")
		if s == "" {
			s, _ = attr(in, "placeholder")
		}
		if typ, _ := attr(in, "type"); typ == "checkbox" || typ == "radio" {
			s = ""
		}
		if s == "" {
			s = " "
		}
		if in.Data == "input" {
			s = strings.ReplaceAll(s, "\n", " ")
		}
		if c := in.FirstChild; c != nil && c.Data != s {
			c.Data = s
			a.live.Changed(in)
		}
	}
	a.frame = a.live.Lay(a.root, a.width, a.height)
	a.Last.Layout = time.Since(t)
	t = time.Now()
	p := a.views.sync(a.frame)
	a.Last.Diff, a.Last.Patches = time.Since(t), len(p)
	return p
}

// FullLayout turns incremental layout off (on): every update lays out
// the whole tree, for tests and measurements.
func (a *App) FullLayout(on bool) { a.live.Full = on }
