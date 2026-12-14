// Package core is the Go side of Tern Native's Phase 0 spike: it runs
// App.svelte (compiled with Svelte's client runtime and a custom renderer,
// then from JavaScript to Go: package bundle), mirrors the tree the
// renderer builds, lays it out with CSS (Tern's pdf layouter, one tall
// page at the screen's width) and turns the result into a list of native
// views. After each event it sends only what changed: patches.
//
//	Svelte (bundle, Go)  --ops-->  mirror tree (html.Node)
//	   --pdf.Layout-->  items  --views-->  diff  --patches (JSON)-->  Swift
//
// It is not safe for concurrent use: the host calls it from one thread
// (the main thread on iOS).
package core

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Unfield/Tern/native/js"
	"github.com/Unfield/Tern/pdf"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"nativetodo/core/bundle"
)

//go:embed app.css
var appCSS string

// View is one native view. Kinds: "box" (UIView: background, border,
// radius), "button" (UIButton), "input" (UITextField), "text" (UILabel)
// and "rect" (a filled UIView: lines). Coordinates are points from the
// top left of the scroll view's content.
type View struct {
	Kind string     `json:"t"`
	Node int        `json:"n,omitempty"`
	X    float64    `json:"x"`
	Y    float64    `json:"y"`
	W    float64    `json:"w"`
	H    float64    `json:"h"`
	Base float64    `json:"b,omitempty"` // text: baseline
	Fill [4]float64 `json:"c"`           // background; text: color
	// Radius is the largest corner radius; UIKit rounds all corners alike.
	Radius  float64    `json:"r,omitempty"`
	BorderW float64    `json:"bw,omitempty"`
	BorderC [4]float64 `json:"bc"`
	Text    string     `json:"s,omitempty"` // text; input: value
	Font    string     `json:"f,omitempty"`
	Size    float64    `json:"z,omitempty"`
	Fg      [4]float64 `json:"fg"`           // input: text color
	Pad     [4]float64 `json:"p"`            // input: padding
	Hint    string     `json:"ph,omitempty"` // input: placeholder
	Tap     bool       `json:"tap,omitempty"`
	Label   string     `json:"a11y,omitempty"` // button: accessibility label
}

// Patch is one change to the native views.
type Patch struct {
	Op    string  `json:"op"` // add, set, del, page
	Key   string  `json:"k,omitempty"`
	After string  `json:"after,omitempty"` // add: the view it goes above; "" is the bottom
	View  *View   `json:"v,omitempty"`
	H     float64 `json:"h,omitempty"` // page: content height
	// page: background
	BG *[4]float64 `json:"bg,omitempty"`
}

// Timing is where the time of an update went.
type Timing struct {
	JS, Apply, Layout, Diff time.Duration
	Ops, Patches            int
}

// App is a mounted component and its views.
type App struct {
	rt     *js.Realm
	app    *js.Object
	layout *pdf.Layout
	width  float64

	nodes     map[int]*html.Node
	ids       map[*html.Node]int
	fragments map[int]bool
	listens   map[int]map[string]bool
	inputs    map[*html.Node]bool
	root      *html.Node // <html>, holding the renderer's <body>

	views  map[string]View
	height float64
	bg     [4]float64

	Last Timing
}

// New makes the app's realm (the compiled bundle) and layouter.
func New(width float64) (*App, error) {
	lt, err := pdf.NewLayout(appCSS, pdf.Options{})
	if err != nil {
		return nil, err
	}
	rt := bundle.New(nil)
	rt.RunJobs()
	obj, ok := rt.Global.Get("app").(*js.Object)
	if !ok {
		return nil, fmt.Errorf("core: the bundle has no app object")
	}
	return &App{
		rt: rt, app: obj, layout: lt, width: width,
		nodes: map[int]*html.Node{}, ids: map[*html.Node]int{}, fragments: map[int]bool{},
		listens: map[int]map[string]bool{}, inputs: map[*html.Node]bool{},
		views: map[string]View{},
	}, nil
}

// Fonts returns the font files the views name, for the host to register.
func (a *App) Fonts() []pdf.FontFile { return a.layout.Fonts() }

func (a *App) call(name string, args ...js.Value) string {
	out := js.ToString(js.Call(a.app.Get(name), a.app, args...))
	a.rt.RunJobs()
	return out
}

// Mount mounts App.svelte with props (JSON) and returns the patches that
// create its views.
func (a *App) Mount(props string) ([]Patch, error) {
	t := time.Now()
	var res struct {
		Root int               `json:"root"`
		Ops  []json.RawMessage `json:"ops"`
	}
	if err := json.Unmarshal([]byte(a.call("mount", props)), &res); err != nil {
		return nil, err
	}
	a.Last = Timing{JS: time.Since(t)}
	if err := a.apply(res.Ops); err != nil {
		return nil, err
	}
	body := a.nodes[res.Root]
	a.root = &html.Node{Type: html.ElementNode, Data: "html", DataAtom: atom.Html}
	a.root.AppendChild(body)
	return a.update(), nil
}

// Event dispatches an event to node id (click, input, keydown) and
// returns the patches it caused. detail is JSON or "": {"value": ...}
// for input, {"key": ...} for keydown.
func (a *App) Event(id int, typ, detail string) ([]Patch, error) {
	t := time.Now()
	if n := a.nodes[id]; n != nil && typ == "input" {
		var d struct{ Value string }
		if json.Unmarshal([]byte(detail), &d) == nil {
			setAttr(n, "value", d.Value)
		}
	}
	args := []js.Value{float64(id), typ}
	if detail != "" {
		args = append(args, detail)
	}
	var ops []json.RawMessage
	if err := json.Unmarshal([]byte(a.call("event", args...)), &ops); err != nil {
		return nil, err
	}
	a.Last = Timing{JS: time.Since(t)}
	if err := a.apply(ops); err != nil {
		return nil, err
	}
	if len(ops) == 0 {
		return nil, nil
	}
	return a.update(), nil
}

// apply replays the renderer's operations (src/renderer.js) on the mirror.
func (a *App) apply(raw []json.RawMessage) error {
	t := time.Now()
	defer func() { a.Last.Apply, a.Last.Ops = time.Since(t), len(raw) }()
	for _, r := range raw {
		var op []any
		if err := json.Unmarshal(r, &op); err != nil {
			return err
		}
		num := func(i int) int { f, _ := op[i].(float64); return int(f) }
		str := func(i int) string { s, _ := op[i].(string); return s }
		id := num(1)
		switch num(0) {
		case 0:
			n := &html.Node{Type: html.ElementNode, Data: str(2), DataAtom: atom.Lookup([]byte(str(2)))}
			a.add(id, n)
			if n.Data == "input" {
				a.inputs[n] = true
				n.AppendChild(&html.Node{Type: html.TextNode})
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
				return fmt.Errorf("core: insert of unknown node %v", op)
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
					c.Parent.RemoveChild(c)
				}
				parent.InsertBefore(c, anchor)
			}
		case 5:
			if n := a.nodes[id]; n != nil && n.Parent != nil {
				n.Parent.RemoveChild(n)
			}
		case 6:
			if n := a.nodes[id]; n != nil {
				n.Data = str(2)
			}
		case 7:
			if n := a.nodes[id]; n != nil {
				setAttr(n, str(2), str(3))
			}
		case 8:
			if n := a.nodes[id]; n != nil {
				removeAttr(n, str(2))
			}
		case 9:
			if a.listens[id] == nil {
				a.listens[id] = map[string]bool{}
			}
			a.listens[id][str(2)] = true
		case 10:
			delete(a.listens[id], str(2))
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

func attr(n *html.Node, k string) string {
	for _, at := range n.Attr {
		if at.Key == k {
			return at.Val
		}
	}
	return ""
}

// update lays the tree out, builds the views and returns the patches
// from the last views to these.
func (a *App) update() []Patch {
	t := time.Now()
	// An input's text is its value or placeholder, so that it is as tall
	// as a line of its font; the native field draws it.
	for in := range a.inputs {
		s := attr(in, "value")
		if s == "" {
			s = attr(in, "placeholder")
		}
		if s == "" {
			s = " "
		}
		in.FirstChild.Data = s
	}
	items, height, bg := a.layout.Lay(a.root, a.width)
	a.Last.Layout = time.Since(t)

	t = time.Now()
	next, order := a.buildViews(items)
	var patches []Patch
	if height != a.height || bg != a.bg {
		a.height, a.bg = height, bg
		patches = append(patches, Patch{Op: "page", H: round(height), BG: &bg})
	}
	for k := range a.views {
		if _, ok := next[k]; !ok {
			patches = append(patches, Patch{Op: "del", Key: k})
		}
	}
	prev := ""
	for _, k := range order {
		v := next[k]
		old, ok := a.views[k]
		switch {
		case !ok:
			patches = append(patches, Patch{Op: "add", Key: k, After: prev, View: &v})
		case old != v:
			patches = append(patches, Patch{Op: "set", Key: k, View: &v})
		}
		prev = k
	}
	a.views = next
	a.Last.Diff = time.Since(t)
	a.Last.Patches = len(patches)
	return patches
}

// buildViews turns layout items into views, keyed by what they show: b<id> for
// an element's box, t<id>.<i> for the i-th text run in an element, r<id>.<i>
// for lines.
func (a *App) buildViews(items []pdf.LayoutItem) (map[string]View, []string) {
	views := make(map[string]View, len(items))
	order := make([]string, 0, len(items))
	runs := map[int]int{}
	rects := map[int]int{}
	for _, it := range items {
		id := a.ids[it.Node]
		var tag string
		if it.Node != nil {
			tag = it.Node.Data
		}
		switch it.Kind {
		case "box":
			v := View{Kind: "box", Node: id, X: round(it.X), Y: round(it.Y), W: round(it.W), H: round(it.H), Fill: col(it.Color)}
			for _, r := range it.Radius {
				v.Radius = math.Max(v.Radius, round(r))
			}
			// UIKit borders are the same on every side: take the widest.
			for _, b := range it.Border {
				if b.Width > v.BorderW {
					v.BorderW, v.BorderC = round(b.Width), col(b.Color)
				}
			}
			v.Tap = a.listens[id]["click"]
			switch tag {
			case "button":
				v.Kind = "button"
				v.Label = strings.TrimSpace(textOf(it.Node))
			case "input":
				v.Kind = "input"
				v.Text = attr(it.Node, "value")
				v.Hint = attr(it.Node, "placeholder")
				for i, p := range it.Padding {
					v.Pad[i] = round(p)
				}
			default:
				if v.Fill[3] == 0 && v.BorderW == 0 && !v.Tap {
					continue // nothing to see or touch
				}
			}
			k := "b" + strconv.Itoa(id)
			views[k] = v
			order = append(order, k)
		case "text":
			if tag == "input" {
				// The field draws its text: take its font from the run.
				k := "b" + strconv.Itoa(id)
				v := views[k]
				v.Font, v.Size, v.Fg = it.Font, round(it.Size), col(it.Color)
				views[k] = v
				continue
			}
			k := "t" + strconv.Itoa(id) + "." + strconv.Itoa(runs[id])
			runs[id]++
			views[k] = View{Kind: "text", Node: id, X: round(it.X), Y: round(it.Y), W: round(it.W), H: round(it.H), Base: round(it.Baseline), Fill: col(it.Color), Text: it.Text, Font: it.Font, Size: round(it.Size)}
			order = append(order, k)
		case "rect":
			k := "r" + strconv.Itoa(id) + "." + strconv.Itoa(rects[id])
			rects[id]++
			views[k] = View{Kind: "rect", Node: id, X: round(it.X), Y: round(it.Y), W: round(it.W), H: round(it.H), Fill: col(it.Color)}
			order = append(order, k)
		}
	}
	return views, order
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textOf(c))
	}
	return b.String()
}

func round(v float64) float64 { return math.Round(v*100) / 100 }

func col(c [4]float64) [4]float64 {
	for i := range c {
		c[i] = math.Round(c[i]*1000) / 1000
	}
	return c
}

// Seed returns props with n todos, for measuring long lists.
func Seed(n int) string {
	type todo struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}
	todos := []todo{
		{1, "Release v1.30 schreiben", true},
		{2, "Tern Native: Phase 0", false},
		{3, "Simulator-Screenshots", false},
	}
	for i := len(todos); i < n; i++ {
		todos = append(todos, todo{i + 1, fmt.Sprintf("Aufgabe %d mit etwas längerem Titel", i+1), i%3 == 0})
	}
	if n < len(todos) {
		todos = todos[:n]
	}
	b, _ := json.Marshal(map[string]any{"todos": todos})
	return string(b)
}

// Views returns the current views by key.
func (a *App) Views() map[string]View { return a.views }
