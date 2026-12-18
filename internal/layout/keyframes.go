package layout

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// CSS animations (@keyframes), for live layout: a box that runs one gets
// Look.Animation, which a host plays as a keyframe animation of opacity
// and the transform (Animation.Spec), with nothing of Go or JavaScript
// running per frame. Pages ignore them, so PDFs don't change.

// keyStop is one keyframe: its offset from 0 to 1, its declarations and
// the timing function from it to the next.
type keyStop struct {
	at     float64
	css    string
	easing string
}

// parseKeyframes reads a @keyframes block's body: "from { … } 50%, 75%
// { … } to { … }", sorted by offset, with the implicit from and to (the
// element's own style) added.
func parseKeyframes(body string) []keyStop {
	var out []keyStop
	for {
		body = strings.TrimSpace(body)
		i := strings.IndexByte(body, '{')
		if i < 0 {
			break
		}
		end := matchBrace(body, i)
		sel, css := body[:i], body[i+1:min(end, len(body))]
		if end < len(body) {
			body = body[end+1:]
		} else {
			body = ""
		}
		easing := ""
		for _, d := range parseDecls(css) {
			if d.name == "animation-timing-function" {
				easing = strings.ToLower(d.value)
			}
		}
		for _, s := range strings.Split(sel, ",") {
			s = strings.ToLower(strings.TrimSpace(s))
			at := -1.0
			switch s {
			case "from":
				at = 0
			case "to":
				at = 1
			default:
				if p, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64); err == nil && strings.HasSuffix(s, "%") {
					at = p / 100
				}
			}
			if at >= 0 && at <= 1 {
				out = append(out, keyStop{at: at, css: css, easing: easing})
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].at < out[j].at })
	if out[0].at > 0 {
		out = append([]keyStop{{at: 0}}, out...)
	}
	if out[len(out)-1].at < 1 {
		out = append(out, keyStop{at: 1})
	}
	return out
}

// Animation is a box's CSS animation: its keyframes and how they run.
type Animation struct {
	Name   string
	Dur    float64 // seconds
	Delay  float64 // seconds
	Easing string  // the animation's timing function
	// Count is animation-iteration-count; +Inf is infinite.
	Count float64
	// Direction is normal, reverse, alternate or alternate-reverse.
	Direction string
	// Fill is none, forwards, backwards or both.
	Fill  string
	stops []keyStop
}

// animProps are the animation's properties other than its name and
// duration, as a style keeps them.
type animProps struct {
	delay     float64
	easing    string
	count     float64 // 0: unset (1)
	direction string
	fill      string
}

// parseAnimationFull reads the animation shorthand's first animation:
// its name, duration and the rest. The first time is the duration, the
// second the delay.
func parseAnimationFull(v string) (name string, dur float64, p animProps) {
	first, _, _ := strings.Cut(v, ",")
	times := 0
	for _, f := range fields(first) {
		if d, ok := parseDuration(f); ok {
			switch times {
			case 0:
				dur = d
			case 1:
				p.delay = d
			}
			times++
			continue
		}
		switch {
		case f == "infinite":
			p.count = math.Inf(1)
		case f == "normal" || f == "reverse" || f == "alternate" || f == "alternate-reverse":
			p.direction = f
		case f == "forwards" || f == "backwards" || f == "both":
			p.fill = f
		case f == "none":
			name = "none"
		case isEasing(f) || strings.HasPrefix(f, "cubic-bezier(") || strings.HasPrefix(f, "steps("):
			p.easing = f
		case isNumber(f):
			if n, err := strconv.ParseFloat(f, 64); err == nil && n >= 0 {
				p.count = n
			}
		case animationWords[f] || strings.Contains(f, "("):
		default:
			if name == "" {
				name = f
			}
		}
	}
	return name, dur, p
}

// set sets one of the animation's longhands (the first
// of a list).
func (p *animProps) set(name, v string) {
	first := strings.TrimSpace(splitOutside(v, ',')[0])
	switch name {
	case "animation-delay":
		if d, ok := parseDurationSigned(first); ok {
			p.delay = d
		}
	case "animation-timing-function":
		p.easing = first
	case "animation-iteration-count":
		if first == "infinite" {
			p.count = math.Inf(1)
		} else if n, err := strconv.ParseFloat(first, 64); err == nil && n >= 0 {
			p.count = n
		}
	case "animation-direction":
		p.direction = first
	case "animation-fill-mode":
		p.fill = first
	}
}

// parseDurationSigned is parseDuration that allows a negative delay.
func parseDurationSigned(v string) (float64, bool) {
	if s, ok := strings.CutPrefix(v, "-"); ok {
		d, ok := parseDuration(s)
		return -d, ok
	}
	return parseDuration(v)
}

// animation returns the box's animation, if its name has keyframes that
// move or fade it.
func (lv *Live) animation(st *style) *Animation {
	if st.animName == "" || st.animName == "none" || st.animDur <= 0 {
		return nil
	}
	stops := lv.css.keyframes[st.animName]
	if stops == nil {
		stops = lv.ua.keyframes[st.animName]
	}
	if len(stops) < 2 {
		return nil
	}
	p := st.anim
	a := &Animation{Name: st.animName, Dur: st.animDur, Delay: p.delay, Easing: p.easing, Count: p.count,
		Direction: p.direction, Fill: p.fill, stops: stops}
	if a.Count == 0 {
		a.Count = 1
	}
	if a.Easing == "" {
		a.Easing = "ease"
	}
	if a.Direction == "" {
		a.Direction = "normal"
	}
	if a.Fill == "" {
		a.Fill = "none"
	}
	return a
}

// maxBaked bounds how many iterations of a finite animation are made
// into one: beyond it, the host repeats what was made.
const maxBaked = 8

// Spec is what a host plays for a box w by h pixels: "@ repeat fill",
// then channels as transitions have them ("o 1.2 0 1,0.5,…"), separated
// by ";". repeat is "inf" or 1: Go makes the iterations and directions
// into the channels' values, so that the host only loops or plays once;
// fill is none, forwards, backwards or both. With still (reduced motion)
// only opacity animates. "" when nothing moves or fades.
func (a *Animation) Spec(w, h float64, still bool) string {
	if a == nil || a.Dur <= 0 {
		return ""
	}
	// One run of the channels: an iteration, two for alternate, or all
	// of a finite count's iterations.
	iters := 1
	repeat := "1"
	switch {
	case math.IsInf(a.Count, 1):
		repeat = "inf"
		if strings.HasPrefix(a.Direction, "alternate") {
			iters = 2
		}
	default:
		iters = max(1, int(math.Ceil(a.Count)))
		if iters > maxBaked {
			iters = maxBaked
		}
	}
	total := a.Dur * float64(iters)
	if !math.IsInf(a.Count, 1) && a.Count < float64(iters) {
		total = a.Dur * a.Count
	}
	n := Samples(total)
	if per := Samples(a.Dur); iters > 1 && n < iters*(per-1)+1 {
		n = min(iters*(per-1)+1, 241)
	}
	ms := make([]Motion, len(a.stops))
	for i, s := range a.stops {
		ms[i] = MotionAt(s.css, w, h)
	}
	curves := make([]func(float64) float64, len(a.stops))
	for i, s := range a.stops {
		e := s.easing
		if e == "" {
			e = a.Easing
		}
		curves[i] = easingCurve(e)
	}
	frames := make([]Motion, n)
	for i := range frames {
		t := total * float64(i) / float64(n-1)
		k := int(t / a.Dur)
		p := t/a.Dur - float64(k)
		if k >= iters || i == n-1 && p == 0 && k > 0 {
			k, p = k-1, 1
		}
		reverse := a.Direction == "reverse" || a.Direction == "alternate" && k%2 == 1 || a.Direction == "alternate-reverse" && k%2 == 0
		if reverse {
			p = 1 - p
		}
		frames[i] = a.at(ms, curves, p)
	}
	var o, move, sc, rot bool
	for _, s := range a.stops {
		m := MotionAt(s.css, w, h)
		o = o || m.OpacitySet
		move = move || m.MoveSet
		sc = sc || m.ScaleSet
		rot = rot || m.RotateSet
	}
	var b strings.Builder
	add := func(name string, on bool, rest float64, get func(Motion) float64) {
		if !on || still && name != "o" {
			return
		}
		vals := make([]string, len(frames))
		moves := false
		for i, m := range frames {
			v := math.Round(get(m)*1e4)/1e4 + 0
			if v != rest {
				moves = true
			}
			vals[i] = strconv.FormatFloat(v, 'f', -1, 64)
		}
		if !moves {
			return
		}
		b.WriteByte(';')
		b.WriteString(name + " " + fmtSec(total) + " " + fmtSec(a.Delay) + " " + strings.Join(vals, ","))
	}
	add("o", o, 1, func(m Motion) float64 { return m.Opacity })
	add("x", move, 0, func(m Motion) float64 { return m.TX })
	add("y", move, 0, func(m Motion) float64 { return m.TY })
	add("sx", sc, 1, func(m Motion) float64 { return m.SX })
	add("sy", sc, 1, func(m Motion) float64 { return m.SY })
	add("r", rot, 0, func(m Motion) float64 { return m.Rotate })
	if b.Len() == 0 {
		return ""
	}
	return "@ " + repeat + " " + a.Fill + b.String()
}

// at is the animation's state at progress p of an iteration: the two
// keyframes around it, mixed by the first one's timing function.
func (a *Animation) at(ms []Motion, curves []func(float64) float64, p float64) Motion {
	k := 0
	for k < len(a.stops)-2 && p > a.stops[k+1].at {
		k++
	}
	from, to := a.stops[k].at, a.stops[k+1].at
	f := 1.0
	if to > from {
		f = curves[k](math.Max(0, math.Min(1, (p-from)/(to-from))))
	}
	x, y := ms[k], ms[k+1]
	mix := func(u, v float64) float64 { return u + (v-u)*f }
	return Motion{Opacity: mix(x.Opacity, y.Opacity), TX: mix(x.TX, y.TX), TY: mix(x.TY, y.TY),
		SX: mix(x.SX, y.SX), SY: mix(x.SY, y.SY), Rotate: mix(x.Rotate, y.Rotate)}
}

func fmtSec(s float64) string { return strconv.FormatFloat(math.Round(s*1000)/1000, 'f', -1, 64) }
