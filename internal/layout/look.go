package layout

import (
	"math"
	"strconv"
	"strings"
)

// What live layout reads of a box's look that pages don't: transforms
// other than translations, gradients, outlines, every box-shadow,
// transitions and aspect-ratio. Pages ignore all of it (PDFs don't
// change); a native host draws it (package mobile).

// tfFn is one function of a transform list, with its arguments: lengths
// (translate, resolved against the box when it is laid out) or numbers
// (scale factors, angles in degrees, a matrix's six values).
type tfFn struct {
	name string
	off  [2]offset
	n    []float64
}

// parseTransformList parses the transform property. It returns nil for
// none, and ok false for what doesn't parse (the declaration is
// ignored).
func parseTransformList(v string, em, rem float64) (fns []tfFn, ok bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "none" || v == "" {
		return nil, true
	}
	for _, f := range fields(v) {
		name, args, found := strings.Cut(f, "(")
		if !found || !strings.HasSuffix(args, ")") {
			return nil, false
		}
		parts := splitOutside(strings.TrimSuffix(args, ")"), ',')
		if len(parts) == 1 {
			// Arguments separated by spaces, as some write them.
			parts = fields(parts[0])
		}
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		fn := tfFn{name: name}
		switch name {
		case "translate", "translatex", "translatey", "translate3d":
			for i := 0; i < len(parts) && i < 2; i++ {
				o, ok := parseOffset(parts[i], em, rem)
				if !ok {
					return nil, false
				}
				fn.off[i] = o
			}
			switch name {
			case "translatey":
				fn.off = [2]offset{{}, fn.off[0]}
			case "translatex":
				fn.off[1] = offset{}
			}
			fn.name = "translate"
		case "scale", "scalex", "scaley", "scale3d":
			var xs []float64
			for i := 0; i < len(parts) && i < 2; i++ {
				x, ok := parseFactor(parts[i])
				if !ok {
					return nil, false
				}
				xs = append(xs, x)
			}
			if len(xs) == 0 {
				return nil, false
			}
			sx, sy := xs[0], xs[0]
			if len(xs) > 1 {
				sy = xs[1]
			}
			switch name {
			case "scalex":
				sy = 1
			case "scaley":
				sx, sy = 1, xs[0]
			}
			fn.name, fn.n = "scale", []float64{sx, sy}
		case "rotate", "rotatez":
			a, ok := parseAngle(parts[len(parts)-1])
			if !ok {
				return nil, false
			}
			fn.name, fn.n = "rotate", []float64{a}
		case "skew", "skewx", "skewy":
			var as []float64
			for i := 0; i < len(parts) && i < 2; i++ {
				a, ok := parseAngle(parts[i])
				if !ok {
					return nil, false
				}
				as = append(as, a)
			}
			if len(as) == 0 {
				return nil, false
			}
			ax, ay := as[0], 0.0
			if len(as) > 1 {
				ay = as[1]
			}
			if name == "skewy" {
				ax, ay = 0, as[0]
			}
			fn.name, fn.n = "skew", []float64{ax, ay}
		case "matrix":
			if len(parts) != 6 {
				return nil, false
			}
			for _, p := range parts {
				x, err := strconv.ParseFloat(p, 64)
				if err != nil {
					return nil, false
				}
				fn.n = append(fn.n, x)
			}
		case "perspective", "rotatex", "rotatey", "translatez", "scalez":
			continue // 3D: nothing a flat view shows
		default:
			return nil, false
		}
		fns = append(fns, fn)
	}
	return fns, true
}

// parseFactor parses a scale factor: a number or a percentage.
func parseFactor(s string) (float64, bool) {
	if p, ok := strings.CutSuffix(s, "%"); ok {
		v, err := strconv.ParseFloat(p, 64)
		return v / 100, err == nil
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

// parseAngle parses a CSS angle, in degrees: deg, rad, grad, turn, or a
// bare 0.
func parseAngle(s string) (float64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, u := range []struct {
		suffix string
		scale  float64
	}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"turn", 360}} {
		if p, ok := strings.CutSuffix(s, u.suffix); ok {
			v, err := strconv.ParseFloat(p, 64)
			return v * u.scale, err == nil
		}
	}
	if s == "0" {
		return 0, true
	}
	return 0, false
}

// parseScaleProp parses the scale property: none, or one or two factors.
func parseScaleProp(v string) ([2]float64, bool) {
	f := fields(strings.ToLower(v))
	if len(f) == 0 || f[0] == "none" {
		return [2]float64{1, 1}, len(f) > 0
	}
	sx, ok := parseFactor(f[0])
	if !ok {
		return [2]float64{1, 1}, false
	}
	sy := sx
	if len(f) > 1 {
		if sy, ok = parseFactor(f[1]); !ok {
			return [2]float64{1, 1}, false
		}
	}
	return [2]float64{sx, sy}, true
}

// parseRotateProp parses the rotate property: none, or an angle (about
// z; an axis other than z is ignored).
func parseRotateProp(v string) (float64, bool) {
	f := fields(strings.ToLower(v))
	if len(f) == 0 {
		return 0, false
	}
	if f[0] == "none" {
		return 0, true
	}
	if len(f) > 1 && f[0] != "z" {
		return 0, true
	}
	return parseAngle(f[len(f)-1])
}

// parseOrigin parses transform-origin: keywords, lengths and
// percentages, x first; the default is the center.
func parseOrigin(v string, em, rem float64) ([2]offset, bool) {
	out := [2]offset{{set: true, pct: 50}, {set: true, pct: 50}}
	f := fields(strings.ToLower(v))
	if len(f) == 0 {
		return out, false
	}
	// A vertical keyword first swaps the order: "top left".
	if len(f) >= 2 && (f[0] == "top" || f[0] == "bottom") && (f[1] == "left" || f[1] == "right" || f[1] == "center") {
		f[0], f[1] = f[1], f[0]
	}
	if len(f) == 1 && (f[0] == "top" || f[0] == "bottom") {
		f = []string{"center", f[0]}
	}
	kw := map[string]float64{"left": 0, "top": 0, "center": 50, "right": 100, "bottom": 100}
	for i := 0; i < len(f) && i < 2; i++ {
		if p, ok := kw[f[i]]; ok {
			out[i] = offset{set: true, pct: p}
			continue
		}
		o, ok := parseOffset(f[i], em, rem)
		if !ok || !o.set {
			return out, false
		}
		out[i] = o
	}
	return out, true
}

// hasTransform reports whether a style turns or scales its box (a
// translation alone moves the frame).
func (s *style) hasTransform() bool {
	if s.rotate != 0 || s.scaleSet {
		return true
	}
	for _, f := range s.tf {
		if f.name != "translate" {
			return true
		}
	}
	return false
}

// boxMatrix is the box's transform in pixels, for a border box w by h
// pixels, about its transform-origin: the translate, rotate and scale
// properties, then the transform list, as CSS combines them.
func (s *style) boxMatrix(w, h float64) matrix {
	m := identity
	if t := s.translate; t[0].set || t[1].set {
		m = m.mul(matrix{1, 0, 0, 1, t[0].of(w*pxToPt) * ptToPx, t[1].of(h*pxToPt) * ptToPx})
	}
	if s.rotate != 0 {
		m = m.mul(rotation(s.rotate))
	}
	if s.scaleSet {
		m = m.mul(matrix{s.scale[0], 0, 0, s.scale[1], 0, 0})
	}
	for _, f := range s.tf {
		switch f.name {
		case "translate":
			m = m.mul(matrix{1, 0, 0, 1, f.off[0].of(w*pxToPt) * ptToPx, f.off[1].of(h*pxToPt) * ptToPx})
		case "scale":
			m = m.mul(matrix{f.n[0], 0, 0, f.n[1], 0, 0})
		case "rotate":
			m = m.mul(rotation(f.n[0]))
		case "skew":
			m = m.mul(matrix{1, math.Tan(f.n[1] * math.Pi / 180), math.Tan(f.n[0] * math.Pi / 180), 1, 0, 0})
		case "matrix":
			m = m.mul(matrix{f.n[0], f.n[1], f.n[2], f.n[3], f.n[4], f.n[5]})
		}
	}
	return m
}

func rotation(deg float64) matrix {
	r := deg * math.Pi / 180
	c, s := math.Cos(r), math.Sin(r)
	// Exact quarter turns.
	c, s = math.Round(c*1e9)/1e9, math.Round(s*1e9)/1e9
	return matrix{c, s, -s, c, 0, 0}
}

// turned is the sum of the style's rotations, in degrees: a matrix
// can't tell a half turn and a turn and a half apart, a transition
// between them can.
func (s *style) turned() float64 {
	a := s.rotate
	for _, f := range s.tf {
		if f.name == "rotate" {
			a += f.n[0]
		}
	}
	return a
}

// Transform is a box's transform other than its translation: scale,
// rotation in degrees, skew (the tangent of skewX's angle) and the
// origin it turns about, in pixels from the border box's top left. The
// view's linear part is R(Rotate) · skewX(Skew) · scale(SX, SY).
type Transform struct {
	SX, SY, Rotate, Skew float64
	OX, OY               float64
}

// decompose splits m's linear part into a Transform (CSS's 2D
// "unmatrix"); turned is the rotation the style asked for, which picks
// among the angles that are the same turn.
func decompose(m matrix, turned float64) Transform {
	a, b, c, d := m[0], m[1], m[2], m[3]
	sx := math.Hypot(a, b)
	if sx == 0 {
		return Transform{SX: 0, SY: 0}
	}
	a, b = a/sx, b/sx
	shear := a*c + b*d
	c, d = c-a*shear, d-b*shear
	sy := math.Hypot(c, d)
	if sy != 0 {
		shear /= sy
	}
	if a*d-b*c < 0 {
		// A flip: one scale is negative.
		a, b, sx, shear = -a, -b, -sx, -shear
	}
	angle := math.Atan2(b, a) * 180 / math.Pi
	if turned != 0 {
		angle += math.Round((turned-angle)/360) * 360
	}
	r := func(v float64) float64 { return math.Round(v*1e4) / 1e4 }
	return Transform{SX: r(sx), SY: r(sy), Rotate: r(angle), Skew: r(shear)}
}

// String formats the transform for a view: "sx sy rotate skew ox oy".
func (t Transform) String() string {
	var b strings.Builder
	for i, v := range []float64{t.SX, t.SY, t.Rotate, t.Skew, t.OX, t.OY} {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.FormatFloat(math.Round(v*1e4)/1e4+0, 'f', -1, 64))
	}
	return b.String()
}

// Gradients.

// gradStop is a color stop: its color and position (a fraction of the
// gradient line, or of nothing yet: set false).
type gradStop struct {
	c   Rgba
	pos offset
	set bool
}

// parseGradient reads a linear-gradient() or radial-gradient() (or their
// repeating- forms, drawn once): the kind ('L' or 'R'), its geometry's
// words, and its stops. ok is false for anything else.
func parseGradient(v string, current Rgba, em, rem float64) (kind byte, head []string, stops []gradStop, ok bool) {
	v = strings.TrimSpace(v)
	name, args, found := strings.Cut(v, "(")
	if !found || !strings.HasSuffix(args, ")") {
		return 0, nil, nil, false
	}
	switch strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), "repeating-") {
	case "linear-gradient", "-webkit-linear-gradient":
		kind = 'L'
	case "radial-gradient", "-webkit-radial-gradient":
		kind = 'R'
	default:
		return 0, nil, nil, false
	}
	parts := splitOutside(strings.TrimSuffix(args, ")"), ',')
	for i, part := range parts {
		words := fields(strings.TrimSpace(part))
		if len(words) == 0 {
			return 0, nil, nil, false
		}
		c, isColor := parseColor(words[0], current)
		if !isColor {
			if i == 0 {
				head = words
				continue
			}
			if len(words) == 1 {
				continue // a color hint: interpolation is linear
			}
			return 0, nil, nil, false
		}
		if len(words) == 1 {
			stops = append(stops, gradStop{c: c})
			continue
		}
		for _, w := range words[1:] {
			o, ok := parseOffset(w, em, rem)
			if !ok || !o.set {
				return 0, nil, nil, false
			}
			stops = append(stops, gradStop{c: c, pos: o, set: true})
		}
	}
	if len(stops) < 2 {
		return 0, nil, nil, false
	}
	return kind, head, stops, true
}

// gradientSpec lays a gradient out for a border box w by h pixels, as a
// view draws it: "L x0 y0 x1 y1" for a linear gradient from (x0, y0) to
// (x1, y1), or "R cx cy rx ry" for a radial one centered at (cx, cy)
// with radii rx and ry, in fractions of the box; then each stop as
// "position r g b a", positions from 0 to 1 along the line or radius.
// "" if it can't be drawn.
func gradientSpec(v string, current Rgba, em, rem, w, h float64) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	kind, head, stops, ok := parseGradient(v, current, em, rem)
	if !ok {
		return ""
	}
	var geo [4]float64
	var length float64 // the gradient line's length or the radius, in pixels
	if kind == 'L' {
		angle := 180.0 // to bottom
		switch {
		case len(head) == 0:
		case head[0] == "to":
			dx, dy := 0.0, 0.0
			for _, k := range head[1:] {
				switch k {
				case "left":
					dx = -1
				case "right":
					dx = 1
				case "top":
					dy = -1
				case "bottom":
					dy = 1
				}
			}
			switch {
			case dx != 0 && dy != 0:
				// To a corner: the line is perpendicular to the diagonal
				// through the two other corners.
				angle = math.Atan2(dx*h, -dy*w) * 180 / math.Pi
			case dx != 0:
				angle = 90 * dx
			case dy < 0:
				angle = 0
			}
		default:
			a, ok := parseAngle(head[0])
			if !ok {
				return ""
			}
			angle = a
		}
		r := angle * math.Pi / 180
		sin, cos := math.Sin(r), math.Cos(r)
		length = math.Abs(w*sin) + math.Abs(h*cos)
		x0, y0 := w/2-sin*length/2, h/2+cos*length/2
		x1, y1 := w/2+sin*length/2, h/2-cos*length/2
		geo = [4]float64{x0 / w, y0 / h, x1 / w, y1 / h}
	} else {
		circle := false
		size := "farthest-corner"
		cx, cy := w/2, h/2
		var radii []float64
		for i := 0; i < len(head); i++ {
			switch k := head[i]; k {
			case "circle":
				circle = true
			case "ellipse":
			case "closest-side", "farthest-side", "closest-corner", "farthest-corner":
				size = k
			case "at":
				pos, _ := parseOrigin(strings.Join(head[i+1:], " "), em, rem)
				cx, cy = pos[0].of(w*pxToPt)*ptToPx, pos[1].of(h*pxToPt)*ptToPx
				i = len(head)
			default:
				l, ok := parseLength(k, em, rem)
				if !ok || l.isAuto() {
					return ""
				}
				base := w
				if len(radii) == 1 {
					base = h
				}
				radii = append(radii, l.of(base*pxToPt)*ptToPx)
			}
		}
		fx, fy := math.Max(cx, w-cx), math.Max(cy, h-cy)
		nx, ny := math.Min(cx, w-cx), math.Min(cy, h-cy)
		var rx, ry float64
		switch {
		case len(radii) == 1:
			rx, ry = radii[0], radii[0]
		case len(radii) >= 2:
			rx, ry = radii[0], radii[1]
		case size == "closest-side" && circle:
			rx = math.Min(nx, ny)
			ry = rx
		case size == "closest-side":
			rx, ry = nx, ny
		case size == "farthest-side" && circle:
			rx = math.Max(fx, fy)
			ry = rx
		case size == "farthest-side":
			rx, ry = fx, fy
		case size == "closest-corner" && circle:
			rx = math.Hypot(nx, ny)
			ry = rx
		case size == "closest-corner":
			rx, ry = nx*math.Sqrt2, ny*math.Sqrt2
		case circle:
			rx = math.Hypot(fx, fy)
			ry = rx
		default:
			rx, ry = fx*math.Sqrt2, fy*math.Sqrt2
		}
		if rx <= 0 || ry <= 0 {
			return ""
		}
		length = rx
		geo = [4]float64{cx / w, cy / h, rx / w, ry / h}
	}
	// Positions: the first defaults to 0 and the last to 1, those
	// between are spread evenly, and none is before the one before it.
	pos := make([]float64, len(stops))
	for i, s := range stops {
		switch {
		case s.set:
			pos[i] = s.pos.of(length*pxToPt) * ptToPx / length
		case i == 0:
			pos[i] = 0
		case i == len(stops)-1:
			pos[i] = 1
		default:
			pos[i] = math.NaN()
		}
	}
	for i := 0; i < len(pos); i++ {
		if !math.IsNaN(pos[i]) {
			continue
		}
		j := i
		for math.IsNaN(pos[j]) {
			j++
		}
		for k := i; k < j; k++ {
			pos[k] = pos[i-1] + (pos[j]-pos[i-1])*float64(k-i+1)/float64(j-i+1)
		}
		i = j
	}
	for i := 1; i < len(pos); i++ {
		pos[i] = math.Max(pos[i], pos[i-1])
	}
	// A transparent stop takes its neighbor's color at no alpha, as a
	// browser blends in premultiplied colors: red to transparent fades
	// red, not to gray.
	cols := make([]Rgba, len(stops))
	for i, s := range stops {
		cols[i] = s.c
		if s.c.A == 0 {
			switch {
			case i+1 < len(stops) && stops[i+1].c.A > 0:
				cols[i] = stops[i+1].c
			case i > 0:
				cols[i] = stops[i-1].c
			}
			cols[i].A = 0
		}
	}
	return formatGradient(kind, geo, pos, cols)
}

// formatGradient formats a gradient for a host: its kind ('L' or 'R'),
// its geometry in fractions of the box, and its stops' positions and
// colors.
func formatGradient(kind byte, geo [4]float64, pos []float64, cols []Rgba) string {
	var b strings.Builder
	b.WriteByte(kind)
	num := func(v float64) {
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(math.Round(v*1e4)/1e4+0, 'f', -1, 64))
	}
	for _, g := range geo {
		num(g)
	}
	for i, p := range pos {
		num(p)
		c := cols[i]
		num(c.R)
		num(c.G)
		num(c.B)
		num(c.A)
	}
	return b.String()
}

// firstGradient returns the first gradient function in a background
// value, or "".
func firstGradient(v string) string {
	for _, f := range fields(v) {
		name, _, ok := strings.Cut(f, "(")
		if ok && strings.HasSuffix(strings.ToLower(name), "gradient") {
			return f
		}
	}
	return ""
}

// Shadows.

// boxShadow is one outer box-shadow: offset, blur and spread in points,
// and its color.
type boxShadow struct {
	x, y, blur, spread float64
	c                  Rgba
}

// parseShadows reads box-shadow's outer shadows, first on top as CSS
// paints them. Inset shadows are skipped; none is none.
func parseShadows(v string, current Rgba, em, rem float64) []boxShadow {
	var out []boxShadow
	for _, part := range splitComma(v) {
		var ls []float64
		c := current
		ok := true
		for _, f := range fields(part) {
			lf := strings.ToLower(f)
			if lf == "inset" {
				ok = false
				break
			}
			if l, lok := parseLength(lf, em, rem); lok && l.fixed() {
				ls = append(ls, l.v)
				continue
			}
			if col, cok := parseColor(f, current); cok {
				c = col
				continue
			}
			ok = false
			break
		}
		if !ok || len(ls) < 2 || len(ls) > 4 || c.A == 0 {
			continue
		}
		s := boxShadow{x: ls[0], y: ls[1], c: c}
		if len(ls) > 2 {
			s.blur = ls[2]
		}
		if len(ls) > 3 {
			s.spread = ls[3]
		}
		out = append(out, s)
	}
	return out
}

// shadowSpec formats shadows for a view, "x y blur spread r g b a" in
// pixels each, separated by ";".
func shadowSpec(ss []boxShadow) string {
	var b strings.Builder
	for i, s := range ss {
		if i > 0 {
			b.WriteByte(';')
		}
		for j, v := range []float64{s.x * ptToPx, s.y * ptToPx, s.blur * ptToPx, s.spread * ptToPx, s.c.R, s.c.G, s.c.B, s.c.A} {
			if j > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(strconv.FormatFloat(math.Round(v*1000)/1000+0, 'f', -1, 64))
		}
	}
	return b.String()
}

// Transitions.

// transition is one property's CSS transition.
type transition struct {
	prop       string // opacity, transform, translate, rotate, scale, background-color, all
	dur, delay float64
	ease       string // a timing function, as written
}

// transitionProps are the properties whose transitions a native view
// runs; the others change at once.
var transitionProps = map[string]bool{"all": true, "opacity": true, "transform": true, "translate": true, "rotate": true,
	"scale": true, "background-color": true, "background": true}

// parseTransitions reads the transition shorthand.
func parseTransitions(v string) []transition {
	var out []transition
	for _, part := range splitComma(strings.ToLower(v)) {
		t := transition{prop: "all", ease: "ease"}
		times := 0
		for _, f := range fields(part) {
			if d, ok := parseDuration(f); ok {
				if times == 0 {
					t.dur = d
				} else {
					t.delay = d
				}
				times++
				continue
			}
			if isEasing(f) {
				t.ease = f
				continue
			}
			if f == "none" {
				t.prop = "none"
				continue
			}
			if f != "normal" && f != "allow-discrete" {
				t.prop = f
			}
		}
		out = append(out, t)
	}
	return out
}

func isEasing(f string) bool {
	switch f {
	case "linear", "ease", "ease-in", "ease-out", "ease-in-out", "step-start", "step-end":
		return true
	}
	return strings.HasPrefix(f, "cubic-bezier(") || strings.HasPrefix(f, "steps(") || strings.HasPrefix(f, "linear(")
}

// setTransitionList applies a transition longhand: one value per
// transition, repeated as CSS repeats them.
func (s *style) setTransitionList(name, v string) {
	vals := splitComma(strings.ToLower(v))
	if name == "transition-property" {
		ts := make([]transition, len(vals))
		for i, p := range vals {
			ts[i] = transition{prop: strings.TrimSpace(p), ease: "ease"}
			if len(s.transitions) > 0 {
				o := s.transitions[i%len(s.transitions)]
				ts[i].dur, ts[i].delay, ts[i].ease = o.dur, o.delay, o.ease
			}
		}
		s.transitions = ts
		return
	}
	if len(s.transitions) == 0 {
		s.transitions = []transition{{prop: "all", ease: "ease"}}
	}
	ts := append([]transition(nil), s.transitions...)
	for i := range ts {
		val := strings.TrimSpace(vals[i%len(vals)])
		switch name {
		case "transition-duration":
			ts[i].dur, _ = parseDuration(val)
		case "transition-delay":
			ts[i].delay, _ = parseDuration(val)
		case "transition-timing-function":
			ts[i].ease = val
		}
	}
	s.transitions = ts
}

// transitionSpec formats the transitions a view runs: "prop dur delay
// e0,e1,…" separated by ";", where e are the timing function's progress
// at evenly spaced times (see Easing).
func transitionSpec(ts []transition) string {
	var b strings.Builder
	for _, t := range ts {
		if !transitionProps[t.prop] || t.dur <= 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(';')
		}
		b.WriteString(t.prop)
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(t.dur, 'f', -1, 64))
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(t.delay, 'f', -1, 64))
		b.WriteByte(' ')
		b.WriteString(FormatSamples(Easing(t.ease, Samples(t.dur))))
	}
	return b.String()
}

// Samples is how many evenly spaced samples an animation of dur seconds
// gets: one a frame at 60 Hz, between 2 and 61, as Svelte samples its
// transitions into CSS keyframes.
func Samples(dur float64) int {
	return max(2, min(61, int(math.Ceil(dur*60))+1))
}

// Easing samples a CSS timing function at n evenly spaced times from 0
// to 1: the progress at each. Unknown functions are ease.
func Easing(f string, n int) []float64 {
	curve := easingCurve(f)
	out := make([]float64, n)
	for i := range out {
		out[i] = curve(float64(i) / float64(n-1))
	}
	return out
}

// easingCurve is a CSS timing function: the progress at a time from 0
// to 1. Unknown functions are ease.
func easingCurve(f string) func(float64) float64 {
	f = strings.ToLower(strings.TrimSpace(f))
	var curve func(float64) float64
	bez := func(x1, y1, x2, y2 float64) func(float64) float64 {
		return func(t float64) float64 { return cubicBezier(x1, y1, x2, y2, t) }
	}
	switch f {
	case "linear":
		curve = func(t float64) float64 { return t }
	case "ease-in":
		curve = bez(0.42, 0, 1, 1)
	case "ease-out":
		curve = bez(0, 0, 0.58, 1)
	case "ease-in-out":
		curve = bez(0.42, 0, 0.58, 1)
	case "step-start":
		curve = func(t float64) float64 { return 1 }
	case "step-end":
		curve = func(t float64) float64 {
			if t >= 1 {
				return 1
			}
			return 0
		}
	default:
		curve = bez(0.25, 0.1, 0.25, 1)
		if args, ok := strings.CutPrefix(f, "cubic-bezier("); ok {
			p := numbers(strings.TrimSuffix(args, ")"))
			if len(p) == 4 {
				curve = bez(p[0], p[1], p[2], p[3])
			}
		} else if args, ok := strings.CutPrefix(f, "steps("); ok {
			parts := splitOutside(strings.TrimSuffix(args, ")"), ',')
			steps, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			start := len(parts) > 1 && strings.Contains(parts[1], "start")
			if steps > 0 {
				curve = func(t float64) float64 {
					k := math.Floor(t * float64(steps))
					if start {
						k++
					}
					return math.Min(1, k/float64(steps))
				}
			}
		}
	}
	return curve
}

// cubicBezier is the progress at time t of a timing function with
// control points (x1, y1) and (x2, y2).
func cubicBezier(x1, y1, x2, y2, t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	bx := func(s float64) float64 { return 3*x1*s*(1-s)*(1-s) + 3*x2*s*s*(1-s) + s*s*s }
	by := func(s float64) float64 { return 3*y1*s*(1-s)*(1-s) + 3*y2*s*s*(1-s) + s*s*s }
	// The curve's parameter at x = t, by bisection: x grows with s.
	lo, hi := 0.0, 1.0
	for range 40 {
		m := (lo + hi) / 2
		if bx(m) < t {
			lo = m
		} else {
			hi = m
		}
	}
	return by((lo + hi) / 2)
}

// FormatSamples formats samples as numbers separated by commas.
func FormatSamples(s []float64) string {
	var b strings.Builder
	for i, v := range s {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(math.Round(v*1e4)/1e4+0, 'f', -1, 64))
	}
	return b.String()
}

// parseAspect parses aspect-ratio: "16 / 9", "1.5", "auto 4/3"; 0 for
// auto or what doesn't parse.
func parseAspect(v string) float64 {
	v = strings.ToLower(strings.TrimSpace(strings.Replace(v, "auto", "", 1)))
	if v == "" {
		return 0
	}
	a, b, found := strings.Cut(v, "/")
	w, err := strconv.ParseFloat(strings.TrimSpace(a), 64)
	if err != nil || w <= 0 {
		return 0
	}
	if !found {
		return w
	}
	h, err := strconv.ParseFloat(strings.TrimSpace(b), 64)
	if err != nil || h <= 0 {
		return 0
	}
	return w / h
}
