package mobile

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/Unfield/Tern/internal/layout"
)

// Motion: Svelte's transitions and animations (transition:, in:, out:,
// animate:) and CSS transitions, as animations the host runs by itself.
//
// The renderer sends a transition as the CSS it writes at each frame
// (operation 24; @ternkit/tern/native's motion.ts). Go turns the frames
// into channels for the element's size (layout.MotionChannels) and puts
// them on the view's patch, in its An:
//
//	add   An plays as the view appears (an intro)
//	anim  An plays on view K, which stays at its last frame (an outro
//	      that keeps the element in layout until it ends)
//	del   An plays before the view goes (an outro that took the element
//	      out of layout at once: one that animates its height or width)
//	set, shift
//	      An moves the view from what it was to what it is now
//
// An is entries separated by ";", each "channel duration delay values"
// (seconds; values separated by ","), sampled evenly over the duration.
// Keyframe channels, for add, anim and del, are values: o (a factor of
// the view's opacity), x and y (a translation in points), sx and sy
// (scale), r (rotation in degrees), h and w (the part of the height or
// width that shows, from the top or left). Progress channels, for set
// and shift, go from the old value (0) to the new (1): po opacity, pc
// the background color, pt the transform, pf the frame.
//
// With reduced motion, only opacity and color animate.

// motionSpec is a transition's or animation's spec, as motion.ts sends
// it.
type motionSpec struct {
	Dur    float64     `json:"d"` // milliseconds
	Delay  float64     `json:"l"`
	Frames []string    `json:"f"`
	Easing []float64   `json:"e"`
	Dists  [][]float64 `json:"ds"` // distance, duration
	// collapse: the frames set height or width, so the element leaves
	// layout as it goes (and enters it as it comes): what moves for it
	// moves along, with flow's progress.
	collapse bool
	flow     []float64
}

// motion is an App's transitions.
type motion struct {
	specs []*motionSpec
	// The intro, outro and animation of each element.
	in, out, flip map[*html.Node]*motionSpec
	// Intros to play when the element's view appears; inserted, the
	// elements inserted by the operations being applied.
	play     map[*html.Node]bool
	inserted map[*html.Node]bool
	// Outros that keep their element in layout until they end, by
	// number, and the number of each element's.
	leaving   map[int]*html.Node
	leavingOf map[*html.Node]int
	nextLeave int
	// anims are the outros of leaving elements the host hasn't been
	// sent, ghosts those of views whose element left layout, by key.
	anims  map[*html.Node]*motionSpec
	ghosts map[string]*motionSpec
	// flow is what moves along with an intro or outro that changes
	// layout in this update: a progress channel's duration, delay and
	// values; moved says the tree's structure changed (animate: runs).
	flow  *motionSpec
	moved bool
}

func newMotion() *motion {
	return &motion{in: map[*html.Node]*motionSpec{}, out: map[*html.Node]*motionSpec{}, flip: map[*html.Node]*motionSpec{},
		play: map[*html.Node]bool{}, inserted: map[*html.Node]bool{}, leaving: map[int]*html.Node{}, leavingOf: map[*html.Node]int{},
		anims: map[*html.Node]*motionSpec{}, ghosts: map[string]*motionSpec{}}
}

// leaveEvent tells Tick that an outro ended: its element goes.
const leaveEvent = "tern:leave"

// spec reads operation 24's spec: JSON, which gets the next number, or
// "#n"; nil for "" or one it can't read.
func (m *motion) spec(s string) *motionSpec {
	if s == "" {
		return nil
	}
	if n, ok := strings.CutPrefix(s, "#"); ok {
		i, err := strconv.Atoi(n)
		if err != nil || i < 0 || i >= len(m.specs) {
			return nil
		}
		return m.specs[i]
	}
	sp := &motionSpec{}
	if err := json.Unmarshal([]byte(s), sp); err != nil {
		sp = nil
	}
	if sp != nil && len(sp.Frames) > 1 {
		for _, c := range layout.MotionChannels(sp.Frames, 100, 100, 100) {
			if c.Name == "h" || c.Name == "w" {
				sp.collapse, sp.flow = true, c.Values
				break
			}
		}
	}
	// Numbered even when unreadable, as motion.ts numbers it.
	m.specs = append(m.specs, sp)
	return sp
}

// setMotion is operation 24: element n's intro, outro or animation.
func (a *App) setMotion(n *html.Node, kind, spec string) {
	m := a.motion
	sp := m.spec(spec)
	if n == nil {
		return
	}
	var to map[*html.Node]*motionSpec
	switch kind {
	case "in":
		to = m.in
	case "out":
		to = m.out
	case "flip":
		to = m.flip
	default:
		return
	}
	if sp == nil {
		delete(to, n)
		return
	}
	to[n] = sp
	if kind == "in" && m.inserted[n] {
		a.maybePlay(n)
	}
}

// maybePlay plays n's intro if its insertion put it on a screen that
// was already shown: as Svelte's transitions are local, one whose
// element came with an ancestor that was inserted doesn't play, and
// nothing plays as a screen first renders.
func (a *App) maybePlay(n *html.Node) {
	if a.motion.in[n] == nil {
		return
	}
	if sc := a.screenOf(n); sc != nil && !sc.fresh {
		a.motion.play[n] = true
		if sp := a.motion.in[n]; sp.collapse && sp.Dur > 0 {
			a.motion.flowWith(sp, false)
		}
	}
}

// flowWith makes sp's height the progress of what moves in this update.
func (m *motion) flowWith(sp *motionSpec, out bool) {
	f := &motionSpec{Dur: sp.Dur, Delay: sp.Delay, Easing: sp.flow}
	if out {
		f.Easing = make([]float64, len(sp.flow))
		for i, v := range sp.flow {
			f.Easing[i] = 1 - v
		}
	}
	m.flow = f
}

// inserting notes that n was inserted (operation 4).
func (a *App) inserting(n *html.Node) {
	m := a.motion
	m.moved = true
	if n.Type != html.ElementNode {
		return
	}
	m.inserted[n] = true
	if m.leavingOf[n] != 0 {
		// Back before its outro ended (a keyed each moved it).
		a.endLeave(n, false)
	}
	a.maybePlay(n)
}

// removing is operation 5 for element n: false keeps it, as its outro
// plays first.
func (a *App) removing(n *html.Node) bool {
	m := a.motion
	m.moved = true
	sp := m.out[n]
	if sp == nil || sp.Dur <= 0 || len(sp.Frames) < 2 {
		return true
	}
	sc := a.screenOf(n)
	if sc == nil || sc.fresh {
		return true
	}
	if sp.collapse {
		// Out of layout now; the view's ghost plays the outro.
		m.ghosts[elemKey(a.ids[n])] = sp
		m.flowWith(sp, true)
		return true
	}
	if m.leavingOf[n] != 0 {
		return false
	}
	m.nextLeave++
	id := m.nextLeave
	m.leaving[id] = n
	m.leavingOf[n] = id
	m.anims[n] = sp
	time.AfterFunc(time.Duration((sp.Dur+sp.Delay)*float64(time.Millisecond)), func() {
		a.rt.push(hostEvent{Kind: leaveEvent, ID: id})
	})
	return false
}

// leave removes the element whose outro number id ended.
func (a *App) leave(id int) {
	if n := a.motion.leaving[id]; n != nil {
		a.endLeave(n, true)
	}
}

// endLeave ends n's outro; remove takes it out of the tree, as Svelte
// did when it started.
func (a *App) endLeave(n *html.Node, remove bool) {
	m := a.motion
	id := m.leavingOf[n]
	delete(m.leaving, id)
	delete(m.leavingOf, n)
	delete(m.anims, n)
	if !remove || n.Parent == nil {
		return
	}
	if sc := a.screenOf(n); sc != nil {
		sc.live.ChildrenChanged(n.Parent)
		sc.live.Removed(n)
		sc.dirty = true
	}
	n.Parent.RemoveChild(n)
	a.forget(n)
}

// forgetMotion drops what motion knows of n, which was removed.
func (m *motion) forget(n *html.Node) {
	if len(m.in) > 0 {
		delete(m.in, n)
	}
	if len(m.out) > 0 {
		delete(m.out, n)
	}
	if len(m.flip) > 0 {
		delete(m.flip, n)
	}
	if id := m.leavingOf[n]; id != 0 {
		delete(m.leaving, id)
		delete(m.leavingOf, n)
		delete(m.anims, n)
	}
	delete(m.play, n)
}

// synced clears what one update's sync used.
func (m *motion) synced() {
	clear(m.play)
	clear(m.ghosts)
	clear(m.inserted)
	m.flow, m.moved = nil, false
}

// still reports whether only opacity and color may animate.
func (a *App) still() bool { return a.opts.ReducedMotion }

// keyframes formats sp's frames as keyframe channels for a view w by h.
func (a *App) keyframes(sp *motionSpec, w, h float64) string {
	var b strings.Builder
	for _, c := range layout.MotionChannels(sp.Frames, w, h, 100) {
		if a.still() && c.Name != "o" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(';')
		}
		entry(&b, c.Name, sp.Dur/1000, sp.Delay/1000, c.Values)
	}
	return b.String()
}

func entry(b *strings.Builder, name string, dur, delay float64, vals []float64) {
	b.WriteString(name)
	b.WriteByte(' ')
	b.WriteString(fnum(dur))
	b.WriteByte(' ')
	b.WriteString(fnum(delay))
	b.WriteByte(' ')
	for i, v := range vals {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(fnum(v))
	}
}

func fnum(v float64) string { return strconv.FormatFloat(math.Round(v*1e4)/1e4+0, 'f', -1, 64) }

// flipDur is an animation's duration in seconds for a move of d points.
func (sp *motionSpec) flipDur(d float64) float64 {
	ds := sp.Dists
	if len(ds) == 0 {
		return sp.Dur / 1000
	}
	for i := 1; i < len(ds); i++ {
		if len(ds[i]) < 2 || len(ds[i-1]) < 2 {
			return 0
		}
		if d <= ds[i][0] {
			f := (d - ds[i-1][0]) / (ds[i][0] - ds[i-1][0])
			return (ds[i-1][1] + f*(ds[i][1]-ds[i-1][1])) / 1000
		}
	}
	last := ds[len(ds)-1]
	if len(last) < 2 {
		return 0
	}
	// Past the table: as the last two grow, so on.
	if len(ds) > 1 && len(ds[len(ds)-2]) == 2 {
		p := ds[len(ds)-2]
		return (last[1] + (d-last[0])*(last[1]-p[1])/(last[0]-p[0])) / 1000
	}
	return last[1] / 1000
}

// changes is the animation of a view that changed from old to v, whose
// frame is f, and moved by its parent's layout: CSS transitions of
// opacity, color and transform, an animate:'s move, and a move along with
// an intro or outro that changes layout.
func (vs *views) changes(old, v *View, f *layout.Frame, oldTr [2]float64) string {
	a := vs.a
	var b strings.Builder
	add := func(name string, dur, delay float64, vals []float64) {
		if b.Len() > 0 {
			b.WriteByte(';')
		}
		entry(&b, name, dur, delay, vals)
	}
	framed := old.X != v.X || old.Y != v.Y || old.W != v.W || old.H != v.H
	moving := false
	if f != nil && f.Transition != "" {
		for _, t := range strings.Split(f.Transition, ";") {
			fs := strings.SplitN(t, " ", 4)
			if len(fs) < 4 {
				continue
			}
			dur, _ := strconv.ParseFloat(fs[1], 64)
			delay, _ := strconv.ParseFloat(fs[2], 64)
			vals := samples(fs[3])
			all := fs[0] == "all"
			if (all || fs[0] == "opacity") && old.Fade != v.Fade {
				add("po", dur, delay, vals)
			}
			if (all || fs[0] == "background-color" || fs[0] == "background") && old.Fill != v.Fill {
				add("pc", dur, delay, vals)
			}
			tf := all || fs[0] == "transform" || fs[0] == "rotate" || fs[0] == "scale" || fs[0] == "translate"
			if tf && old.Transform != v.Transform && !a.still() {
				add("pt", dur, delay, vals)
			}
			if tf && framed && !moving && f.Translate != oldTr && !a.still() {
				add("pf", dur, delay, vals)
				moving = true
			}
		}
	}
	if framed && f != nil && !moving && !a.still() && a.motion.moved {
		if sp := a.motion.flip[f.Node]; sp != nil && (old.X != v.X || old.Y != v.Y) {
			if d := sp.flipDur(math.Hypot(v.X-old.X, v.Y-old.Y)); d > 0 {
				add("pf", d, sp.Delay/1000, sp.Easing)
				moving = true
			}
		}
	}
	if framed && !moving && !a.still() && a.motion.flow != nil {
		fl := a.motion.flow
		add("pf", fl.Dur/1000, fl.Delay/1000, fl.Easing)
	}
	return b.String()
}

// flowAn is the animation of views that moved with the flow, for a shift.
func (vs *views) flowAn() string {
	fl := vs.a.motion.flow
	if fl == nil || vs.a.still() {
		return ""
	}
	var b strings.Builder
	entry(&b, "pf", fl.Dur/1000, fl.Delay/1000, fl.Easing)
	return b.String()
}

func samples(s string) []float64 {
	fs := strings.Split(s, ",")
	out := make([]float64, 0, len(fs))
	for _, f := range fs {
		v, err := strconv.ParseFloat(f, 64)
		if err == nil {
			out = append(out, v)
		}
	}
	return out
}

// outros are the patches that start the outros of sc's elements that
// stay in layout while they play: the host makes their views inert and
// animates them; the views go when the outros end.
func (a *App) outros(sc *screen) []Patch {
	m := a.motion
	var out []Patch
	for n, sp := range m.anims {
		if a.screenOf(n) != sc {
			continue
		}
		delete(m.anims, n)
		k := elemKey(a.ids[n])
		s := sc.views.shown[k]
		if s == nil {
			continue
		}
		if an := a.keyframes(sp, s.v.W, s.v.H); an != "" {
			out = append(out, Patch{Op: "anim", Key: k, An: an})
		}
	}
	return out
}
