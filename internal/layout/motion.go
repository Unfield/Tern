package layout

import (
	"math"
	"strconv"
	"strings"
)

// Motion is what one frame of a transition's CSS sets, as Svelte's
// transitions write it (opacity: 0.4; transform: translate(0, 12px);
// height: 40px), in the terms a native view animates: opacity, a
// translation in pixels, scale, rotation in degrees, and a height or
// width in pixels. The Set fields say which the frame sets.
type Motion struct {
	Opacity             float64
	TX, TY              float64
	SX, SY              float64
	Rotate              float64
	Height, Width       float64
	OpacitySet, MoveSet bool
	HeightSet, WidthSet bool
	ScaleSet, RotateSet bool
}

// MotionAt reads a frame of a transition's CSS for a box w by h pixels
// (percentages in translate() are of the box).
func MotionAt(css string, w, h float64) Motion {
	m := Motion{Opacity: 1, SX: 1, SY: 1}
	st := initialStyle()
	const em = 12 // a transition's frames are in px
	for _, d := range parseDecls(css) {
		v := strings.ToLower(d.value)
		switch d.name {
		case "opacity":
			if o, ok := parseAlpha(v); ok {
				m.Opacity, m.OpacitySet = o, true
			}
		case "transform", "translate", "rotate", "scale", "transform-origin":
			st.apply(d.name, v, st, em)
		case "height", "width":
			l, ok := parseLength(v, em, em)
			if !ok || !l.fixed() {
				continue
			}
			if d.name == "height" {
				m.Height, m.HeightSet = l.v*ptToPx, true
			} else {
				m.Width, m.WidthSet = l.v*ptToPx, true
			}
		}
	}
	if st.tf != nil || st.rotate != 0 || st.scaleSet || st.translate[0].set || st.translate[1].set {
		mx := st.boxMatrix(w, h)
		m.TX, m.TY = mx[4], mx[5]
		m.MoveSet = m.TX != 0 || m.TY != 0 || st.translate[0].set || hasFn(st.tf, "translate")
		if st.hasTransform() {
			t := decompose(mx, st.turned())
			m.SX, m.SY, m.Rotate = t.SX, t.SY, t.Rotate
			m.ScaleSet = hasFn(st.tf, "scale") || hasFn(st.tf, "matrix") || st.scaleSet
			m.RotateSet = hasFn(st.tf, "rotate") || hasFn(st.tf, "matrix") || st.rotate != 0
		}
	}
	return m
}

func hasFn(fns []tfFn, name string) bool {
	for _, f := range fns {
		if f.name == name {
			return true
		}
	}
	return false
}

// Channel is one animated value of a transition, sampled evenly over its
// duration.
type Channel struct {
	Name   string // o, x, y, sx, sy, r, h (a fraction of the height), w
	Values []float64
}

// MotionChannels turns a transition's frames into the channels a view
// animates, for a box w by h pixels; height and width are fractions of
// size, the value the frames were made with (a neutral 100px), and
// channels that never change from rest are left out.
func MotionChannels(frames []string, w, h, size float64) []Channel {
	ms := make([]Motion, len(frames))
	var o, move, sc, rot, hs, ws bool
	for i, f := range frames {
		ms[i] = MotionAt(f, w, h)
		o = o || ms[i].OpacitySet
		move = move || ms[i].MoveSet
		sc = sc || ms[i].ScaleSet
		rot = rot || ms[i].RotateSet
		hs = hs || ms[i].HeightSet
		ws = ws || ms[i].WidthSet
	}
	var out []Channel
	add := func(name string, on bool, rest float64, get func(Motion) float64) {
		if !on {
			return
		}
		vals := make([]float64, len(ms))
		still := true
		for i, m := range ms {
			vals[i] = math.Round(get(m)*1e4) / 1e4
			if vals[i] != rest {
				still = false
			}
		}
		if !still {
			out = append(out, Channel{Name: name, Values: vals})
		}
	}
	add("o", o, 1, func(m Motion) float64 { return m.Opacity })
	add("x", move, 0, func(m Motion) float64 { return m.TX })
	add("y", move, 0, func(m Motion) float64 { return m.TY })
	add("sx", sc, 1, func(m Motion) float64 { return m.SX })
	add("sy", sc, 1, func(m Motion) float64 { return m.SY })
	add("r", rot, 0, func(m Motion) float64 { return m.Rotate })
	add("h", hs, 1, func(m Motion) float64 {
		if !m.HeightSet {
			return 1
		}
		return m.Height / size
	})
	add("w", ws, 1, func(m Motion) float64 {
		if !m.WidthSet {
			return 1
		}
		return m.Width / size
	})
	return out
}

// FormatChannels formats channels for a view: "o=0,0.5,1 y=12,6,0".
func FormatChannels(cs []Channel) string {
	var b strings.Builder
	for i, c := range cs {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(c.Name)
		b.WriteByte('=')
		for j, v := range c.Values {
			if j > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.FormatFloat(v+0, 'f', -1, 64))
		}
	}
	return b.String()
}
