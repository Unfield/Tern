package mobile

import (
	"math"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// View is one native view, as the host makes it. Kinds:
//
//	box     a view: background, border, corner radius, clipping (UIView)
//	scroll  a scroll view: a box whose children scroll (UIScrollView)
//	button  a <button> (UIControl)
//	input   an <input>: a native text field (UITextField)
//	textarea a <textarea>: a text view (UITextView) as tall as its lines
//	check   a checkbox or radio button
//	switch  <input type=checkbox switch> (UISwitch)
//	range   <input type=range> (UISlider): Text the value, Range
//	date    <input type=date>, time or datetime-local (UIDatePicker)
//	select  a <select>: a button with a menu (UIMenu) of Opts, Text the
//	        selected option's label; Type multiple for <select multiple>,
//	        Range then the selected indexes and Text their labels
//	color   <input type=color>: a swatch of Text (#rrggbb) that opens
//	        the color picker
//	text    a run of text on a baseline (UILabel)
//	rect    a filled rectangle: a line-through, an inline background
//	image   an <img> (UIImageView), which the host loads from Src
//	web     an <iframe>: a web view (WKWebView, android.webkit.WebView)
//	        that loads Src, or Doc (srcdoc) with Src as its base URL;
//	        Web its flags and Ref its first request's Referer (frames.go)
//	shape   a shape of an inline <svg> (CAShapeLayer): Text is its outline
//	        in absolute M, L, C and Z commands from the view's top left,
//	        Fill its fill, Fg and BorderW its stroke, Type the stroke's
//	        cap and join and the fill rule ("round round evenodd"; ""
//	        parts are butt, miter and nonzero)
//
// Coordinates are CSS pixels (points) from the parent view's top left; a
// scroll view's children are in its content's coordinates.
type View struct {
	Kind string  `json:"t"`
	Node int     `json:"n,omitempty"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	// Fill is the background; for text, the text's color.
	Fill [4]float64 `json:"c"`
	// Radius is the largest corner radius and Corners the corners that
	// have one (1 top left, 2 top right, 4 bottom right, 8 bottom left):
	// UIKit rounds the corners it rounds alike.
	Radius  float64    `json:"r,omitempty"`
	Corners int        `json:"rc,omitempty"`
	BorderW float64    `json:"bw,omitempty"`
	BorderC [4]float64 `json:"bc"`
	// Edges are the border's sides when they differ (then BorderW is
	// 0): for top, right, bottom and left, width red green blue alpha,
	// separated by spaces.
	Edges string `json:"be,omitempty"`
	// Fade is 1 - opacity.
	Fade float64 `json:"fd,omitempty"`
	// Hidden is visibility: hidden.
	Hidden bool `json:"hd,omitempty"`
	Clip   bool `json:"cl,omitempty"`
	// NoHit is pointer-events: none: touches pass through the view.
	NoHit bool `json:"nh,omitempty"`
	// Spacing is text's letter-spacing, after each character, which its
	// width includes: the host draws it so (kerning, letterSpacing).
	Spacing float64 `json:"ls,omitempty"`
	// Scroll views: which axes scroll, and the content's size.
	ScrollX bool    `json:"sx,omitempty"`
	ScrollY bool    `json:"sy,omitempty"`
	CW      float64 `json:"cw,omitempty"`
	CH      float64 `json:"ch,omitempty"`
	// Overscroll is overscroll-behavior on the block axis: "" (bounce
	// when the content is larger), contain or none (no bounce).
	Overscroll string `json:"os,omitempty"`
	// Text: the text and its baseline; input: the value.
	Text string  `json:"s,omitempty"`
	Base float64 `json:"b,omitempty"`
	Font string  `json:"f,omitempty"`
	Size float64 `json:"z,omitempty"`
	// Inputs: text color, padding (top, right, bottom, left), placeholder,
	// type, whether a checkbox is checked.
	Fg   [4]float64 `json:"fg"`
	Pad  [4]float64 `json:"p"`
	Hint string     `json:"ph,omitempty"`
	// LineH is a text field's line height (CSS line-height), which its
	// lines are drawn at, as layout measured them.
	LineH float64 `json:"lh,omitempty"`
	// Align is where a text field's text goes: "" the start edge, or
	// left, right or center (CSS text-align).
	Align   string `json:"ta,omitempty"`
	Type    string `json:"it,omitempty"`
	Checked bool   `json:"on,omitempty"`
	// Text fields (keyboard.go): the keyboard to show (Keys: text,
	// numeric, decimal, tel, email, url, search or none), the return
	// key's label (Enter: enter, done, go, next, previous, search or
	// send), what autofill may put there (Auto: an autocomplete token,
	// such as username, new-password or one-time-code; off for none) and
	// whether it is read only.
	Keys     string `json:"kb,omitempty"`
	Enter    string `json:"ek,omitempty"`
	Auto     string `json:"ac,omitempty"`
	ReadOnly bool   `json:"ro,omitempty"`
	// Caps, Correct and Spell are a text field's autocapitalize (none,
	// sentences, words, characters), autocorrect and spellcheck (on,
	// off); empty leaves the type's default.
	Caps    string `json:"cp,omitempty"`
	Correct string `json:"cr,omitempty"`
	Spell   string `json:"sc,omitempty"`
	// Tap: the element listens to click.
	Tap bool `json:"tap,omitempty"`
	// Image: the image's URL, absolute or data:, and how it fits its
	// box (object-fit: fill, contain, cover, none or scale-down).
	Src string `json:"u,omitempty"`
	Fit string `json:"fit,omitempty"`
	// Web views (an <iframe>, frames.go): the srcdoc document (Src is
	// then its base URL, "" for an opaque origin), the flags (web*), and
	// the Referer of the first request, from referrerpolicy.
	Doc string `json:"doc,omitempty"`
	Web int    `json:"wf,omitempty"`
	Ref string `json:"rp,omitempty"`
	// Controls: a select's options, one per line, label and value
	// separated by a tab, and the selected one's index in Range (a
	// multiple select's indexes, separated by spaces); a
	// range's "min max step" (step 0 is any); a date's "min max".
	Opts  string `json:"o,omitempty"`
	Range string `json:"rg,omitempty"`
	// Off is a disabled control.
	Off bool `json:"off,omitempty"`
	// Gestures (gestures.go). Swipe is the element's swipe actions and
	// Menu its context menu, one item per line; Press: a long press
	// fires contextmenu; Refresh: a scroll view's pull to refresh fires
	// refresh on that node; Pan: pointer events, for a drag.
	Swipe   string `json:"sw,omitempty"`
	Menu    string `json:"cm,omitempty"`
	Press   bool   `json:"lp,omitempty"`
	Refresh int    `json:"rf,omitempty"`
	Pan     bool   `json:"pan,omitempty"`
	// Reorder mode (reorder.go): Reorder is a row of a list in reorder
	// mode, which the host gives a grip that drags it, and RowMoves the
	// screen reader's actions it can take, "move label" lines (move is
	// up, down, top or bottom).
	Reorder  bool   `json:"rr,omitempty"`
	RowMoves string `json:"mv,omitempty"`
	// The pointer (hover.go), where a mouse points: Cursor is the
	// cursor over the element (pointer: a link's, or CSS cursor:
	// pointer; "" the arrow), Tip its title attribute, a tooltip, and
	// Moves that it listens for pointermove or mousemove while the
	// pointer hovers.
	Cursor string `json:"cu,omitempty"`
	Tip    string `json:"tt,omitempty"`
	Moves  bool   `json:"hm,omitempty"`
	// Anim is a CSS animation (@keyframes) the host plays: "@ repeat
	// fill" then channels, see layout.Animation.Spec; it restarts when
	// it changes.
	Anim string `json:"ca,omitempty"`
	// Spin is the seconds a turn takes: the host spins the view (a CSS
	// animation whose keyframes rotate it, as a spinner's).
	Spin float64 `json:"sp,omitempty"`
	// Plain is appearance: none: a select shows no arrow of its own
	// (the page draws one).
	Plain bool `json:"pl,omitempty"`
	// Shadow is box-shadow's outer shadows, first on top, separated by
	// ";": "x y blur spread r g b a" each, offset, blur and spread in
	// points, the color from 0 to 1.
	Shadow string `json:"sh,omitempty"`
	// Transform is the view's transform other than its translation
	// (which X and Y include): "sx sy rotate skew ox oy", scale, rotation
	// in degrees, the tangent of skewX's angle, and the point it turns
	// about from the view's top left (layout.Transform).
	Transform string `json:"tf,omitempty"`
	// Gradient is the background's gradient, drawn over Fill: "L x0 y0
	// x1 y1" or "R cx cy rx ry" in fractions of the view, then
	// "position r g b a" for each stop.
	Gradient string `json:"gr,omitempty"`
	// Outline is "width offset r g b a": a line drawn outside the
	// border, offset from it, following its corners.
	Outline string `json:"ol,omitempty"`
	// Stick is position: sticky: "top max", the view stays top points
	// below the top of its scroll view's (or the page's) visible area,
	// moving down at most max points from where it is.
	Stick string `json:"sk,omitempty"`
	// Accessibility (a11y.go): the role, the accessible name, flags
	// (ax*), a heading's level, the value, the hint, a range's "min max
	// now" and an item's "pos size".
	Role  string `json:"role,omitempty"`
	Label string `json:"a11y,omitempty"`
	AX    int    `json:"ax,omitempty"`
	Level int    `json:"lv,omitempty"`
	Value string `json:"av,omitempty"`
	Desc  string `json:"ad,omitempty"`
	Span  string `json:"ar,omitempty"`
	Set   string `json:"as,omitempty"`
}

// Patch is one change to the views. Ops:
//
//	add    make view K with V as a child of P, above sibling After ("" is
//	       the bottom); P "" is the page
//	set    change view K to V
//	del    remove view K and its subtree
//	move   put view K above sibling After in P
//	shift  move P's children From through To (in their order) by DX, DY
//	page   the page's content size W by H and background BG; N is the
//	       node a pull to refresh of the page fires refresh on (0: none);
//	       Type is how it scrolls: "" when it is taller than the screen,
//	       bouncing; none without bouncing; contain as ""; hidden not
//	       at all (overflow-y: hidden on <html> or <body>)
//	fill   the color BG to paint the screen below the viewport with (the
//	       home indicator's area): what an element fixed at the
//	       viewport's bottom shows at its bottom edge; no BG: none
//	reset  remove every screen and view (a reload)
//	offset scroll scroll view K (or the page, K "") to DX, DY
//	screen open screen S, for URL, on top of the others
//	close  close screen S
//	title  set screen S's title to Title
//	url    screen S shows URL now (it rendered another page in place)
//	focus  give view K (a text field) the keyboard
//	open   open URL, which isn't the app's, in the system's browser
//	scheme the app is laid out in Title's color scheme, light or dark:
//	       the host's bars follow it
//	look   the app's appearance is Type (dark, light: the host keeps
//	       its windows, keyboard and alerts in it; system: it follows
//	       the phone) and its tint Title (#rrggbbaa, "" the platform's)
//	dir    the app is laid out in direction Title, ltr or rtl: the host
//	       mirrors its bars, tabs and back gesture (see rtl.go)
//	tabs   show a tab bar with Tabs, each tab a stack of screens
//	tab    show tab Tab
//	bar    the items of screen S's navigation bar are Bar
//	navbar screen S's navigation bar is Type: "" (with its title), inline
//	       (a small title, never a large one), hidden or transparent (no
//	       background or title, the page under it)
//	tabbar screen S hides the tab bar (Type hidden) or not ("")
//	refreshed  the refresh that fired on node N is done: the host ends
//	       its spinner
//	haptic play haptic feedback Title: light, medium, heavy, selection,
//	       success, warning or error
//	vibrate vibrate in the pattern Title, milliseconds on, off, on, …
//	       separated by commas ("" stops)
//	device a request N to the platform's API Title, with Arg (JSON): the
//	       host answers with App.Answer (see device.go)
//	layer  show or move layer K of node N, of kind Title (sheet, alert,
//	       popover), in P ("" is the screen) (see layers.go)
//	unlayer remove layer K
//	anim   play An on view K, which keeps its last frame (motion.go)
//	post   deliver Arg, a message as JSON, to web view K's page if its
//	       origin is Title (or Title is "*") (frames.go)
//
// A screen patch's Tab is the tab whose stack the screen is pushed on.
// Every patch but reset is for screen S: each screen has its own views
// and its own page.
type Patch struct {
	Op    string      `json:"op"`
	S     int         `json:"s,omitempty"`
	URL   string      `json:"url,omitempty"`
	Title string      `json:"title,omitempty"`
	Key   string      `json:"k,omitempty"`
	P     string      `json:"p,omitempty"`
	After string      `json:"after,omitempty"`
	View  *View       `json:"v,omitempty"`
	From  string      `json:"from,omitempty"`
	To    string      `json:"to,omitempty"`
	DX    float64     `json:"dx,omitempty"`
	DY    float64     `json:"dy,omitempty"`
	W     float64     `json:"w,omitempty"`
	H     float64     `json:"h,omitempty"`
	BG    *[4]float64 `json:"bg,omitempty"`
	Tab   int         `json:"tab,omitempty"`
	Tabs  []Tab       `json:"tabs,omitempty"`
	Bar   []BarItem   `json:"bar,omitempty"`
	N     int         `json:"n,omitempty"`
	Arg   string      `json:"arg,omitempty"`
	Type  string      `json:"type,omitempty"`
	// An is the animation of an add, anim, del, set or shift (motion.go).
	An string `json:"an,omitempty"`
}

// rect is left, top, right, bottom.
type rect [4]float64

func (r rect) move(dx, dy float64) rect { return rect{r[0] + dx, r[1] + dy, r[2] + dx, r[3] + dy} }
func (r rect) meets(o rect) bool        { return r[0] <= o[2] && o[0] <= r[2] && r[1] <= o[3] && o[1] <= r[3] }
func (r rect) holds(o rect) bool        { return r[0] <= o[0] && r[1] <= o[1] && o[2] <= r[2] && o[3] <= r[3] }
func (r rect) cut(o rect) rect {
	return rect{math.Max(r[0], o[0]), math.Max(r[1], o[1]), math.Min(r[2], o[2]), math.Min(r[3], o[3])}
}

// shown is what the host has of a view.
type shown struct {
	v     View
	frame *layout.Frame // an element's frame as last synced
	vis   rect          // the area that was visible, in the frame's coordinates
	full  bool          // every descendant is shown
	kids  []string      // the children's keys in the host's order
	p     string        // the parent's key
	// stale marks a view with a scroll view under it that scrolled.
	stale bool
	// tr is the frame's translation as last synced (motion.go).
	tr [2]float64
}

// views is what the host shows, and the diff from it to the next layout.
type views struct {
	a      *App
	sc     *screen
	margin float64
	// synced is set by the first sync. A scroll view's first sync (the
	// page's, or one that just appeared) makes only the views on screen,
	// and sets more: the next sync, a frame later, adds the margin, so
	// that what appears first costs only what is seen.
	synced  bool
	more    bool
	shown   map[string]*shown
	scrolls map[int][2]float64 // scroll offsets by node (0: the page)
	pageW   float64
	pageH   float64
	pageBG  [4]float64
	// refresh is the node a pull to refresh of the page fires on, as
	// the App found it, and pageRefresh what the host was told.
	refresh, pageRefresh int
	pageMode             string
	out                  []Patch
	// layers are the top layer's elements the host shows, by node, and
	// fixed the elements with position: fixed, which are layers too.
	layers map[int]*layer
	fixed  map[*html.Node]bool
	// fill is the color below the viewport the host was told (syncFill).
	fill [4]float64
	// topFill is the color sent for above the page (a fill patch of type top).
	topFill [4]float64
	// layered is the layout the layers were last synced with, layeredN
	// the scroll count then, and scrollN the scrolls so far.
	layered           *layout.Frame
	layeredN, scrollN int
}

func newViews(a *App, margin float64) *views {
	return &views{a: a, margin: margin, shown: map[string]*shown{"": {}}, scrolls: map[int][2]float64{}, layers: map[int]*layer{}, fixed: map[*html.Node]bool{}}
}

func (vs *views) scrolled(id int, x, y float64) {
	vs.scrolls[id] = [2]float64{x, y}
	vs.scrollN++
	for k := elemKey(id); k != ""; {
		s := vs.shown[k]
		if s == nil {
			break
		}
		s.stale = true
		k = s.p
	}
}

// elemKey is the key of an element's view.
func elemKey(id int) string {
	b := make([]byte, 0, 8)
	b = append(b, 'e')
	return string(strconv.AppendInt(b, int64(id), 10))
}

// pageScrolls is how the page scrolls, from <html> and <body>: "hidden"
// (overflow-y: hidden or clip: not at all), "none" (overscroll-behavior:
// none: no bounce or glow past its ends), "contain", or "" (it scrolls
// and bounces when it is taller than the screen).
func pageScrolls(root, body *layout.Frame) string {
	if root.Look != nil && root.ClipY || body != nil && body.Look != nil && body.ClipY {
		return "hidden"
	}
	if root.Look != nil && root.Overscroll != "" {
		return root.Overscroll
	}
	if body != nil && body.Look != nil {
		return body.Overscroll
	}
	return ""
}

// sync returns the patches from what the host shows to root.
func (vs *views) sync(root *layout.Frame) []Patch {
	vs.out = vs.out[:0]
	if root == nil {
		return nil
	}
	w, h := math.Max(vs.a.width, root.X+root.Extent[2]), root.Y+root.Extent[3]
	bg := root.Background
	var body *layout.Frame
	if len(root.Kids) > 0 && root.Kids[0].Frame != nil {
		if b := root.Kids[0].Frame; b.Node != nil && b.Node.Data == "body" {
			body = b
		}
	}
	if bg[3] == 0 && body != nil {
		bg = body.Background
	}
	mode := pageScrolls(root, body)
	if w != vs.pageW || h != vs.pageH || bg != vs.pageBG || vs.refresh != vs.pageRefresh || mode != vs.pageMode {
		vs.pageW, vs.pageH, vs.pageBG, vs.pageRefresh, vs.pageMode = w, h, bg, vs.refresh, mode
		vs.out = append(vs.out, Patch{Op: "page", W: round(w), H: round(h), BG: &bg, N: vs.refresh, Type: mode})
	}
	off := vs.scrolls[0]
	m := vs.margin
	if !vs.synced {
		vs.synced, vs.more, m = true, true, 0
	}
	// What is above or left of the page's start can't be scrolled to,
	// as in a browser: a skip link at top: -3rem stays out of sight.
	vis := rect{0, math.Max(0, off[1]-m), math.Inf(1), off[1] + vs.a.viewH() + m}
	vs.kids("", []layout.Kid{{Frame: root}}, nil, vis)
	vs.syncLayers(root)
	out := make([]Patch, len(vs.out))
	copy(out, vs.out)
	return out
}

// want is a child the host should show.
type want struct {
	key   string
	frame *layout.Frame
	draw  *layout.Draw
	vis   rect // a frame's visible area in its own coordinates
	// stick is a sticky frame's View.Stick: it depends on its parent.
	stick string
}

// kids syncs the children of view pk: the frames and drawing in kids
// that meet vis (in pk's coordinates). owner is pk's element, whose
// drawing is keyed by its id.
func (vs *views) kids(pk string, kids []layout.Kid, owner *layout.Frame, vis rect) (full bool) {
	p := vs.shown[pk]
	full = true
	var wants []want
	draws := 0
	ownerID := 0
	skipDraws := false
	hideDraws := false
	if owner != nil {
		ownerID = vs.a.ids[owner.Node]
		skipDraws = isField(owner.Node)
		hideDraws = wrapsControl(vs.a, owner.Node)
	}
	for i := range kids {
		k := &kids[i]
		if f := k.Frame; f != nil {
			ext := rect{f.X + f.Extent[0], f.Y + f.Extent[1], f.X + f.Extent[2], f.Y + f.Extent[3]}
			stick := ""
			if f.Sticky && owner != nil {
				// Shown while its parent is: it moves down that far.
				room := layout.StickyRoom(owner, f)
				ext[3] += room
				stick = fnum(f.StickyTop) + " " + fnum(room)
			}
			if (f.Fixed || len(vs.a.layered) > 0 && vs.a.layered[f.Node]) && pk != layerKey(vs.a.ids[f.Node]) {
				// In its layer (layers.go).
				if f.Fixed {
					vs.fixed[f.Node] = true
				}
				continue
			}
			if !vis.meets(ext) {
				full = false
				continue
			}
			key := elemKey(vs.a.ids[f.Node])
			wants = append(wants, want{key: key, frame: f, vis: vs.inner(f, vis.move(-f.X, -f.Y), vs.shown[key] == nil), stick: stick})
			continue
		}
		d := k.Draw
		n := draws
		draws++
		if skipDraws {
			continue
		}
		if !vis.meets(rect{d.X, d.Y, d.X + d.W, d.Y + d.H}) {
			full = false
			continue
		}
		wants = append(wants, want{key: "d" + strconv.Itoa(ownerID) + "." + strconv.Itoa(n), draw: d})
	}

	// Remove what is gone.
	keep := make(map[string]int, len(wants))
	for i, w := range wants {
		keep[w.key] = i
	}
	var old []string
	for _, k := range p.kids {
		if _, ok := keep[k]; ok {
			old = append(old, k)
			continue
		}
		s := vs.shown[k]
		if s == nil || s.p != pk {
			continue // moved to another parent
		}
		del := Patch{Op: "del", Key: k}
		if sp := vs.a.motion.ghosts[k]; sp != nil {
			del.An = vs.a.keyframes(sp, s.v.W, s.v.H)
		}
		vs.out = append(vs.out, del)
		vs.forget(k)
	}
	// Keep the longest run of children already in order; move the rest.
	pos := make(map[string]int, len(old))
	for i, k := range old {
		pos[k] = i
	}
	seq := make([]int, len(wants))
	for i, w := range wants {
		if j, ok := pos[w.key]; ok {
			seq[i] = j
		} else {
			seq[i] = -1
		}
	}
	stay := increasing(seq)
	type delta struct {
		dx, dy float64
		ok     bool
		from   [2]float64 // where the host has it
	}
	moves := make([]delta, len(wants))
	var sets []Patch
	prev := ""
	for i, w := range wants {
		s := vs.shown[w.key]
		var v View
		switch {
		case w.draw != nil:
			v = drawView(w.draw)
			if hideDraws {
				// Read as its control's name.
				v.AX = axHidden
			}
		case s != nil && s.frame == w.frame:
			// The same frame: only where it is can have changed.
			v = s.v
			v.X, v.Y = round(w.frame.X), round(w.frame.Y)
		default:
			v = vs.frameView(w.frame)
		}
		if w.frame != nil {
			v.Stick = w.stick
		}
		switch {
		case s == nil:
			s = &shown{v: v, p: pk}
			vs.shown[w.key] = s
			vv := v
			add := Patch{Op: "add", Key: w.key, P: pk, After: prev, View: &vv}
			if w.frame != nil {
				s.tr = w.frame.Translate
				if m := vs.a.motion; m.play[w.frame.Node] {
					add.An = vs.a.keyframes(m.in[w.frame.Node], v.W, v.H)
				}
			}
			vs.out = append(vs.out, add)
		case seq[i] < 0 || !stay[i]:
			vs.out = append(vs.out, Patch{Op: "move", Key: w.key, P: pk, After: prev})
			s.p = pk
			fallthrough
		default:
			if s.v != v {
				an := ""
				if w.frame != nil {
					an = vs.changes(&s.v, &v, w.frame, s.tr)
				}
				moved := s.v
				moved.X, moved.Y = v.X, v.Y
				if moved == v && seq[i] >= 0 && stay[i] && (an == "" || an == vs.flowAn()) {
					moves[i] = delta{v.X - s.v.X, v.Y - s.v.Y, true, [2]float64{s.v.X, s.v.Y}}
				} else {
					vv := v
					sets = append(sets, Patch{Op: "set", Key: w.key, View: &vv, An: an})
				}
				s.v = v
			}
		}
		if w.frame != nil {
			s.tr = w.frame.Translate
		}
		prev = w.key
	}
	vs.out = append(vs.out, sets...)
	// Runs of children that moved alike are one shift. Rounding makes
	// alike within a hundredth; the host's position is what counts.
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.0101 }
	for i := 0; i < len(wants); {
		m := moves[i]
		if !m.ok {
			i++
			continue
		}
		j := i
		for j+1 < len(wants) && moves[j+1].ok && near(moves[j+1].dx, m.dx) && near(moves[j+1].dy, m.dy) {
			j++
		}
		if i == j {
			vv := vs.shown[wants[i].key].v
			vs.out = append(vs.out, Patch{Op: "set", Key: wants[i].key, View: &vv, An: vs.flowAn()})
		} else {
			dx, dy := round(m.dx), round(m.dy)
			for k := i; k <= j; k++ {
				s := vs.shown[wants[k].key]
				s.v.X, s.v.Y = round(moves[k].from[0]+dx), round(moves[k].from[1]+dy)
			}
			vs.out = append(vs.out, Patch{Op: "shift", P: pk, From: wants[i].key, To: wants[j].key, DX: dx, DY: dy, An: vs.flowAn()})
		}
		i = j + 1
	}

	p.kids = p.kids[:0]
	for _, w := range wants {
		p.kids = append(p.kids, w.key)
	}
	// Then each child frame's own children.
	for _, w := range wants {
		if w.frame == nil {
			continue
		}
		s := vs.shown[w.key]
		f := w.frame
		ext := rect{f.Extent[0], f.Extent[1], f.Extent[2], f.Extent[3]}
		if s.frame == f && !s.stale && (s.vis == w.vis || (s.full && w.vis.holds(ext) && s.vis.holds(ext))) {
			full = full && s.full
			continue
		}
		s.frame, s.vis, s.stale = f, w.vis, false
		s.full = vs.kids(w.key, f.Kids, f, w.vis)
		full = full && s.full
	}
	return full
}

// inner is the part of a frame's coordinates whose content may be seen,
// given vis, the area visible in its own coordinates. A scroll view that
// is new gets no margin yet (see more).
func (vs *views) inner(f *layout.Frame, vis rect, isNew bool) rect {
	if f.Clip {
		vis = vis.cut(rect{0, 0, f.W, f.H})
	}
	if f.ScrollX || f.ScrollY {
		off := vs.scrolls[vs.a.ids[f.Node]]
		vis = vis.move(off[0], off[1])
		m := vs.margin
		if isNew {
			m, vs.more = 0, true
		}
		if f.ScrollY {
			vis[1], vis[3] = vis[1]-m, vis[3]+m
		}
		if f.ScrollX {
			vis[0], vis[2] = vis[0]-m, vis[2]+m
		}
	}
	return vis
}

// forget drops a view and its subtree from what the host shows.
func (vs *views) forget(k string) {
	s := vs.shown[k]
	if s == nil {
		return
	}
	for _, c := range s.kids {
		vs.forget(c)
	}
	delete(vs.shown, k)
}

// increasing marks a longest increasing subsequence of seq, ignoring
// negative entries: the children that can stay where they are.
func increasing(seq []int) []bool {
	stay := make([]bool, len(seq))
	var tails []int // indexes into seq
	prev := make([]int, len(seq))
	for i, v := range seq {
		if v < 0 {
			continue
		}
		lo, hi := 0, len(tails)
		for lo < hi {
			m := (lo + hi) / 2
			if seq[tails[m]] < v {
				lo = m + 1
			} else {
				hi = m
			}
		}
		if lo > 0 {
			prev[i] = tails[lo-1]
		} else {
			prev[i] = -1
		}
		if lo == len(tails) {
			tails = append(tails, i)
		} else {
			tails[lo] = i
		}
	}
	if len(tails) > 0 {
		for i := tails[len(tails)-1]; i >= 0; i = prev[i] {
			stay[i] = true
		}
	}
	return stay
}

// isTextField reports whether n is a text field that is enabled: a
// <textarea>, or an <input> that takes typed text.
func isTextField(n *html.Node) bool {
	if n == nil || hasAttr(n, "disabled") {
		return false
	}
	if n.Data == "textarea" {
		return true
	}
	if n.Data != "input" {
		return false
	}
	switch strings.ToLower(attrOr(n, "type")) {
	case "", "text", "search", "email", "password", "tel", "url", "number":
		return true
	}
	return false
}

func isField(n *html.Node) bool {
	return n != nil && (n.Data == "input" || n.Data == "textarea" || n.Data == "select")
}

// frameView is the view of an element's frame.
func (vs *views) frameView(f *layout.Frame) View {
	n := f.Node
	id := vs.a.ids[n]
	v := View{Kind: "box", Node: id, X: round(f.X), Y: round(f.Y), W: round(f.W), H: round(f.H),
		Fill: col(f.Background), Hidden: f.Hidden, Clip: f.Clip, NoHit: f.NoHit}
	v.Radius, v.Corners = radius(f.Radius)
	// UIKit borders are the same on every side; others are edges.
	if b := f.Border; b[1] == b[0] && b[2] == b[0] && b[3] == b[0] {
		v.BorderW, v.BorderC = round(f.Border[0].Width), col(f.Border[0].Color)
	} else {
		var e []string
		for _, b := range f.Border {
			c := col(b.Color)
			for _, x := range []float64{round(b.Width), c[0], c[1], c[2], c[3]} {
				e = append(e, strconv.FormatFloat(x, 'f', -1, 64))
			}
		}
		v.Edges = strings.Join(e, " ")
	}
	if f.Opacity < 1 {
		v.Fade = round(1 - f.Opacity)
	}
	v.Spin = f.Spin
	if f.Animation != nil {
		v.Anim = f.Animation.Spec(v.W, v.H, vs.a.still())
	}
	v.Shadow, v.Transform, v.Gradient, v.Outline = f.Shadows, f.Transform, f.Gradient, f.Outline
	if ls := vs.a.listens[id]; ls != nil {
		v.Tap, v.Press, v.Pan = ls["click"], ls["contextmenu"], ls["pointermove"]
		v.Moves = ls["pointermove"] || ls["mousemove"]
	}
	v.Cursor = cursorOf(f.Cursor)
	if t, ok := attr(n, "title"); ok && n.Data != "svg" {
		v.Tip = strings.TrimSpace(t)
	}
	if len(vs.a.gestures) > 0 {
		vs.a.gestureItems(&v, n)
	}
	if n.Data == "a" {
		// A link's default action is to follow it.
		_, href := attr(n, "href")
		v.Tap = v.Tap || href
		if href && f.Cursor == "" {
			v.Cursor = "pointer" // a browser's for a link
		}
	}
	switch n.Data {
	case "button":
		v.Kind = "button"
	case "input", "textarea", "select":
		typ, _ := attr(n, "type")
		v.Plain = n.Data == "select" && f.Plain
		v.Font, v.Size, v.Fg = f.Font, round(f.FontSize), col(f.Color)
		for i, p := range f.Padding {
			v.Pad[i] = round(p + f.Border[i].Width)
		}
		_, v.Off = attr(n, "disabled")
		if d, _ := attr(n, "disabled"); d == "false" {
			v.Off = false
		}
		switch {
		case controlView(&v, n, typ):
			if v.Kind == "switch" {
				v.Checked = hasAttr(n, "checked")
			}
		case typ == "checkbox" || typ == "radio":
			v.Kind = "check"
			v.Checked = hasAttr(n, "checked")
			v.Font, v.Size, v.Pad = "", 0, [4]float64{}
		default:
			if v.Kind != "textarea" {
				v.Kind = "input"
			}
			v.Text, _ = attr(n, "value")
			v.Hint, _ = attr(n, "placeholder")
			v.LineH = round(f.LineHeight)
			v.Align = f.TextAlign
			if n.Data == "textarea" {
				typ = "textarea"
			}
			fieldKeys(&v, n, typ)
		}
		if n.Data == "select" && hasAttr(n, "multiple") {
			typ = "multiple"
		}
		v.Type = typ
	case "label":
		// A tap on it opens its file picker, toggles its checkbox or
		// focuses its text field.
		if !v.Tap {
			c := labeledControl(vs.a, n)
			v.Tap = labelsFile(n) || c != nil && (isToggle(c) || isTextField(c))
		}
	case "iframe":
		vs.a.frameView(&v, n)
	case "img":
		v.Kind = "image"
		src, _ := attr(n, "src")
		v.Src = vs.a.resolve(src)
		v.Fit = f.Fit
		for i, p := range f.Padding {
			v.Pad[i] = round(p + f.Border[i].Width)
		}
	}
	if (f.ScrollX || f.ScrollY) && v.Kind != "textarea" && v.Kind != "input" {
		// A text field scrolls its own text: overflow: auto on a
		// <textarea> doesn't make it a scroll view.
		v.Kind = "scroll"
		v.ScrollX, v.ScrollY = f.ScrollX, f.ScrollY
		v.Overscroll = f.Overscroll
		v.CW, v.CH = round(f.ContentW), round(f.ContentH)
		v.Refresh = vs.a.refreshOf[id]
	}
	vs.access(&v, f)
	if len(vs.a.reorders) > 0 {
		vs.reorderView(&v, n)
	}
	return v
}

func drawView(d *layout.Draw) View {
	switch d.Kind {
	case layout.DText:
		return View{Kind: "text", X: round(d.X), Y: round(d.Y), W: round(d.W), H: round(d.H), Base: round(d.Baseline - d.Y),
			Fill: col(d.Color), Text: d.Text, Font: d.Font, Size: round(d.Size), Spacing: round(d.Spacing), Transform: d.Transform}
	case layout.DBox:
		v := View{Kind: "rect", X: round(d.X), Y: round(d.Y), W: round(d.W), H: round(d.H), Fill: col(d.Color)}
		v.Radius, v.Corners = radius(d.Radius)
		for _, b := range d.Border {
			if b.Width > v.BorderW {
				v.BorderW, v.BorderC = round(b.Width), col(b.Color)
			}
		}
		return v
	case layout.DShape:
		s := d.Shape
		v := View{Kind: "shape", X: round(d.X), Y: round(d.Y), W: round(d.W), H: round(d.H), Text: s.Path,
			Fill: col(s.Fill), Fg: col(s.Stroke), BorderW: round(s.StrokeWidth), Gradient: s.Gradient}
		if s.Cap != "" || s.Join != "" || s.EvenOdd {
			rule := ""
			if s.EvenOdd {
				rule = "evenodd"
			}
			v.Type = s.Cap + " " + s.Join + " " + rule
		}
		return v
	}
	return View{Kind: "rect", X: round(d.X), Y: round(d.Y), W: round(d.W), H: round(d.H), Fill: col(d.Color)}
}

func radius(r [4]float64) (float64, int) {
	m, corners := 0.0, 0
	for i, c := range r {
		if c > 0 {
			corners |= 1 << i
			m = math.Max(m, c)
		}
	}
	if corners == 15 {
		corners = 0 // all: the default
	}
	return round(m), corners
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

// Views returns the views the host has now on every screen, by key, for
// tests and tools.
func (a *App) Views() map[string]View {
	out := map[string]View{}
	for _, sc := range a.screens {
		for k, s := range sc.views.shown {
			if k != "" && k[0] != 'L' { // not a layer (layers.go)
				out[k] = s.v
			}
		}
	}
	return out
}

// ScreenViews returns the views of one screen.
func (a *App) ScreenViews(id int) map[string]View {
	out := map[string]View{}
	if sc := a.screens[id]; sc != nil {
		for k, s := range sc.views.shown {
			if k != "" && k[0] != 'L' { // not a layer (layers.go)
				out[k] = s.v
			}
		}
	}
	return out
}

// shownOf finds a view on any screen; key "" is the top screen's page.
func (a *App) shownOf(key string) *shown {
	if key == "" {
		if sc := a.top(); sc != nil {
			return sc.views.shown[""]
		}
		return nil
	}
	for _, sc := range a.screens {
		if s := sc.views.shown[key]; s != nil {
			return s
		}
	}
	return nil
}

// Parent returns the key of a view's parent ("" is the page).
func (a *App) Parent(key string) string {
	if s := a.shownOf(key); s != nil {
		return s.p
	}
	return ""
}

// Children returns the keys of a view's children in the host's order
// ("" is the top screen's page).
func (a *App) Children(key string) []string {
	if s := a.shownOf(key); s != nil {
		return append([]string(nil), s.kids...)
	}
	return nil
}

// cursorOf is the cursor a host shows for CSS cursor c: pointer, text,
// not-allowed, grab, grabbing, crosshair, the resize cursors, or ""
// (the arrow) for the others.
func cursorOf(c string) string {
	switch c {
	case "pointer", "text", "not-allowed", "grab", "grabbing", "crosshair", "col-resize", "row-resize", "ew-resize", "ns-resize":
		return c
	}
	return ""
}
