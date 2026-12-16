package layout

import (
	"math"
	"strconv"
	"strings"
)

// CSS Grid's properties (grid.go lays the grid out).

// gridProps are an element's grid properties, as a grid container and as
// a grid item. Styles that set none share nil, which keeps them small.
type gridProps struct {
	// The explicit grid: grid-template-columns, -rows and -areas.
	cols, rows trackList
	areas      *gridAreas
	// grid-auto-columns and -rows; nil is auto.
	autoCols, autoRows []trackSize
	// grid-auto-flow.
	flowColumn, dense bool
	// align-content, and justify-self (the item's).
	alignContent, justifySelf string
	// The item's placement: grid-row-start, grid-column-start,
	// grid-row-end, grid-column-end.
	place [4]gridLine
}

// Indices of gridProps.place.
const (
	rowStart = iota
	colStart
	rowEnd
	colEnd
)

// gridOf returns s's grid properties for setting, made on first use.
// Styles being computed own theirs: copies of a style share them only
// once it is done.
func (s *style) gridOf() *gridProps {
	if s.gp == nil {
		s.gp = &gridProps{}
	}
	return s.gp
}

// gridProp returns s's grid properties, or the initial ones.
func (s *style) gridProp() *gridProps {
	if s.gp == nil {
		return &noGrid
	}
	return s.gp
}

var noGrid gridProps

// trackList is grid-template-columns or -rows: tracks, with at most one
// repeat(auto-fill) or repeat(auto-fit) among them. Repeats with a count
// are expanded.
type trackList struct {
	before, after []trackSize
	auto          []trackSize // the tracks of the automatic repeat, nil if none
	fit           bool        // auto-fit: empty repeated tracks collapse
	set           bool        // not none
}

// trackSize is a track's sizing function: minmax(min, max).
type trackSize struct {
	min, max breadth
}

type breadthKind uint8

const (
	bAuto breadthKind = iota
	bLen              // a length or percentage (tlen)
	bMinContent
	bMaxContent
	bFr  // max only
	bFit // fit-content(l), max only
)

type breadth struct {
	kind breadthKind
	l    tlen
	fr   float64
}

// tlen is a track length: a length or percentage, or min(), max(),
// clamp() or calc() of them (min(16rem, 100%)), resolved when the
// container's size is known.
type tlen struct {
	fn   byte // 0: args[0]; 'n' min; 'x' max; 'c' clamp; '+' the sum of args[0] and args[1]
	n    int
	args [3]length
}

// resolve returns the length against base, the container's content size.
// A percentage of an indefinite size doesn't resolve: it is auto, except
// inside min() and max(), where the other arguments decide.
func (t tlen) resolve(base float64, definite bool) (float64, bool) {
	one := func(l length) (float64, bool) {
		if l.u == uPct && !definite {
			return 0, false
		}
		return l.of(base), true
	}
	switch t.fn {
	case 0:
		return one(t.args[0])
	case '+':
		a, ok1 := one(t.args[0])
		b, ok2 := one(t.args[1])
		return a + b, ok1 && ok2
	case 'c':
		lo, ok1 := one(t.args[0])
		v, ok2 := one(t.args[1])
		hi, ok3 := one(t.args[2])
		if !ok1 || !ok2 || !ok3 {
			if ok1 {
				return lo, true
			}
			return 0, false
		}
		return math.Max(lo, math.Min(v, hi)), true
	}
	var out float64
	got := false
	for _, a := range t.args[:t.n] {
		v, ok := one(a)
		if !ok {
			continue
		}
		switch {
		case !got:
			out = v
		case t.fn == 'n':
			out = math.Min(out, v)
		default:
			out = math.Max(out, v)
		}
		got = true
	}
	return out, got
}

// parseTlen parses a track length; percentages are allowed anywhere.
func parseTlen(s string, em, rem float64) (tlen, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if l, ok := parseLength(s, em, rem); ok && !l.isAuto() {
		return tlen{args: [3]length{l}}, true
	}
	if strings.HasPrefix(s, "calc(") && strings.HasSuffix(s, ")") {
		f := fields(s[5 : len(s)-1])
		if len(f) == 1 {
			return parseTlen(f[0], em, rem)
		}
		if len(f) != 3 || (f[1] != "+" && f[1] != "-") {
			return tlen{}, false
		}
		a, ok1 := parseLength(f[0], em, rem)
		b, ok2 := parseLength(f[2], em, rem)
		if !ok1 || !ok2 || a.isAuto() || b.isAuto() {
			return tlen{}, false
		}
		if f[1] == "-" {
			b.v = -b.v
		}
		return tlen{fn: '+', args: [3]length{a, b}}, true
	}
	for _, fn := range [...]string{"min(", "max(", "clamp("} {
		if !strings.HasPrefix(s, fn) || !strings.HasSuffix(s, ")") {
			continue
		}
		parts := splitOutside(s[len(fn):len(s)-1], ',')
		if len(parts) == 0 || len(parts) > 3 || (fn == "clamp(" && len(parts) != 3) {
			return tlen{}, false
		}
		t := tlen{fn: map[string]byte{"min(": 'n', "max(": 'x', "clamp(": 'c'}[fn], n: len(parts)}
		for i, p := range parts {
			l, ok := parseLength(strings.TrimSpace(p), em, rem)
			if !ok || l.isAuto() {
				return tlen{}, false
			}
			t.args[i] = l
		}
		return t, true
	}
	return tlen{}, false
}

// parseBreadth parses a min or max track sizing function.
func parseBreadth(s string, em, rem float64) (breadth, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "auto":
		return breadth{kind: bAuto}, true
	case "min-content":
		return breadth{kind: bMinContent}, true
	case "max-content":
		return breadth{kind: bMaxContent}, true
	}
	if strings.HasSuffix(s, "fr") {
		if f, err := strconv.ParseFloat(s[:len(s)-2], 64); err == nil && f >= 0 && !math.IsInf(f, 0) {
			return breadth{kind: bFr, fr: f}, true
		}
		return breadth{}, false
	}
	t, ok := parseTlen(s, em, rem)
	if !ok {
		return breadth{}, false
	}
	if t.fn == 0 && t.args[0].v < 0 {
		return breadth{}, false
	}
	return breadth{kind: bLen, l: t}, true
}

// parseTrackSize parses one track: a breadth, minmax() or fit-content().
func parseTrackSize(s string, em, rem float64) (trackSize, bool) {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "minmax(") && strings.HasSuffix(lower, ")"):
		parts := splitOutside(s[7:len(s)-1], ',')
		if len(parts) != 2 {
			return trackSize{}, false
		}
		mn, ok1 := parseBreadth(parts[0], em, rem)
		mx, ok2 := parseBreadth(parts[1], em, rem)
		if !ok1 || !ok2 || mn.kind == bFr {
			return trackSize{}, false
		}
		return trackSize{mn, mx}, true
	case strings.HasPrefix(lower, "fit-content(") && strings.HasSuffix(lower, ")"):
		t, ok := parseTlen(s[12:len(s)-1], em, rem)
		if !ok {
			return trackSize{}, false
		}
		return trackSize{breadth{kind: bAuto}, breadth{kind: bFit, l: t}}, true
	}
	b, ok := parseBreadth(s, em, rem)
	if !ok {
		return trackSize{}, false
	}
	if b.kind == bFr {
		return trackSize{breadth{kind: bAuto}, b}, true
	}
	return trackSize{b, b}, true
}

// maxTracks caps how many tracks a repeat() makes.
const maxTracks = 1000

// parseTrackList parses grid-template-columns or -rows. Line names
// ([name]) are skipped: placement doesn't use them.
func parseTrackList(v string, em, rem float64) (trackList, bool) {
	var tl trackList
	if strings.EqualFold(strings.TrimSpace(v), "none") {
		return tl, true
	}
	tl.set = true
	add := func(ts trackSize) bool {
		if len(tl.before)+len(tl.after) >= maxTracks {
			return false
		}
		if tl.auto != nil {
			tl.after = append(tl.after, ts)
		} else {
			tl.before = append(tl.before, ts)
		}
		return true
	}
	for _, f := range fields(stripLineNames(v)) {
		lower := strings.ToLower(f)
		if !strings.HasPrefix(lower, "repeat(") || !strings.HasSuffix(lower, ")") {
			ts, ok := parseTrackSize(f, em, rem)
			if !ok {
				return trackList{}, false
			}
			add(ts)
			continue
		}
		count, list, ok := strings.Cut(f[7:len(f)-1], ",")
		if !ok {
			return trackList{}, false
		}
		var tracks []trackSize
		for _, t := range fields(list) {
			ts, ok := parseTrackSize(t, em, rem)
			if !ok {
				return trackList{}, false
			}
			tracks = append(tracks, ts)
		}
		if len(tracks) == 0 {
			return trackList{}, false
		}
		switch c := strings.ToLower(strings.TrimSpace(count)); c {
		case "auto-fill", "auto-fit":
			if tl.auto != nil {
				return trackList{}, false
			}
			// The repeated tracks need a definite size (CSS Grid 7.2.3.2).
			for _, t := range tracks {
				if (t.min.kind != bLen) && (t.max.kind != bLen) {
					return trackList{}, false
				}
			}
			tl.auto, tl.fit = tracks, c == "auto-fit"
		default:
			n, err := strconv.Atoi(c)
			if err != nil || n < 1 {
				return trackList{}, false
			}
			for range min(n, maxTracks) {
				for _, t := range tracks {
					if !add(t) {
						break
					}
				}
			}
		}
	}
	return tl, true
}

// stripLineNames drops [name] groups from a track list.
func stripLineNames(v string) string {
	if !strings.Contains(v, "[") {
		return v
	}
	var b strings.Builder
	depth := 0
	for i := 0; i < len(v); i++ {
		switch c := v[i]; {
		case c == '[':
			depth++
			b.WriteByte(' ')
		case c == ']' && depth > 0:
			depth--
			b.WriteByte(' ')
		case depth == 0:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// parseAutoTracks parses grid-auto-columns or -rows.
func parseAutoTracks(v string, em, rem float64) ([]trackSize, bool) {
	var out []trackSize
	for _, f := range fields(v) {
		ts, ok := parseTrackSize(f, em, rem)
		if !ok {
			return nil, false
		}
		out = append(out, ts)
	}
	return out, len(out) > 0
}

// gridAreas is grid-template-areas: the named areas, as rectangles of
// tracks, and the size of the grid they make.
type gridAreas struct {
	rows, cols int
	named      map[string]gridRect
}

// gridRect is an area: [r0, r1) by [c0, c1), counted from 0.
type gridRect struct{ r0, c0, r1, c1 int }

// parseAreas parses grid-template-areas: one string per row.
func parseAreas(v string) (*gridAreas, bool) {
	v = strings.TrimSpace(v)
	if strings.EqualFold(v, "none") {
		return nil, true
	}
	var rows [][]string
	for len(v) > 0 {
		q := v[0]
		if q != '"' && q != '\'' {
			return nil, false
		}
		end := strings.IndexByte(v[1:], q)
		if end < 0 {
			return nil, false
		}
		row := areaTokens(v[1 : end+1])
		if len(row) == 0 || (len(rows) > 0 && len(row) != len(rows[0])) {
			return nil, false
		}
		rows = append(rows, row)
		v = strings.TrimSpace(v[end+2:])
	}
	if len(rows) == 0 {
		return nil, false
	}
	a := &gridAreas{rows: len(rows), cols: len(rows[0]), named: map[string]gridRect{}}
	for r, row := range rows {
		for c, name := range row {
			if name == "." {
				continue
			}
			rc, ok := a.named[name]
			if !ok {
				a.named[name] = gridRect{r, c, r + 1, c + 1}
				continue
			}
			// Areas must be rectangles: grow this one, then check it.
			rc.r1, rc.c1 = max(rc.r1, r+1), max(rc.c1, c+1)
			a.named[name] = rc
		}
	}
	for name, rc := range a.named {
		for r := rc.r0; r < rc.r1; r++ {
			for c := rc.c0; c < rc.c1; c++ {
				if rows[r][c] != name {
					return nil, false
				}
			}
		}
	}
	return a, true
}

// areaTokens splits a row of grid-template-areas: names, and runs of
// dots for empty cells.
func areaTokens(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case isSpace(c):
			i++
		case c == '.':
			for i < len(s) && s[i] == '.' {
				i++
			}
			out = append(out, ".")
		default:
			j := i
			for j < len(s) && !isSpace(s[j]) && s[j] != '.' {
				j++
			}
			out = append(out, s[i:j])
			i = j
		}
	}
	return out
}

// gridLine is a placement: grid-column-start and its kin.
type gridLine struct {
	span bool
	n    int    // a line number (not 0), or the span; 0 with no name is auto
	name string // an area's name, or a line name-start or name-end
}

func (g gridLine) auto() bool { return !g.span && g.n == 0 && g.name == "" }

// parseGridLine parses one placement value: auto, a line number, span N,
// or a name. Named lines with a number (name 2) count as the name.
func parseGridLine(v string) (gridLine, bool) {
	f := strings.Fields(v)
	var g gridLine
	for _, w := range f {
		lw := strings.ToLower(w)
		switch {
		case lw == "auto" && len(f) == 1:
			return gridLine{}, true
		case lw == "span":
			g.span = true
		default:
			if n, err := strconv.Atoi(w); err == nil {
				if n == 0 {
					return gridLine{}, false
				}
				g.n = max(-10000, min(n, 10000))
				continue
			}
			if g.name != "" || lw == "auto" {
				return gridLine{}, false
			}
			g.name = w
		}
	}
	if g.span {
		if g.n < 0 {
			return gridLine{}, false
		}
		if g.name != "" {
			// span name: lines by name aren't supported; span 1.
			g.name = ""
		}
		if g.n == 0 {
			g.n = 1
		}
		g.n = min(g.n, maxTracks)
	}
	return g, true
}

// applyGrid sets a grid property; false if name isn't one.
func (s *style) applyGrid(name, v, lower string, em, rem float64) bool {
	switch name {
	case "grid-template-columns", "grid-template-rows":
		tl, ok := parseTrackList(v, em, rem)
		if !ok {
			return true
		}
		if name == "grid-template-columns" {
			s.gridOf().cols = tl
		} else {
			s.gridOf().rows = tl
		}
	case "grid-template-areas":
		if a, ok := parseAreas(v); ok {
			s.gridOf().areas = a
		}
	case "grid-auto-columns", "grid-auto-rows":
		ts, ok := parseAutoTracks(v, em, rem)
		if !ok {
			return true
		}
		if name == "grid-auto-columns" {
			s.gridOf().autoCols = ts
		} else {
			s.gridOf().autoRows = ts
		}
	case "grid-auto-flow":
		g := s.gridOf()
		g.flowColumn, g.dense = false, false
		for _, w := range strings.Fields(lower) {
			switch w {
			case "column":
				g.flowColumn = true
			case "dense":
				g.dense = true
			}
		}
	case "grid-row-start", "grid-column-start", "grid-row-end", "grid-column-end":
		if gl, ok := parseGridLine(v); ok {
			i := map[string]int{"grid-row-start": rowStart, "grid-column-start": colStart, "grid-row-end": rowEnd, "grid-column-end": colEnd}[name]
			s.gridOf().place[i] = gl
		}
	case "align-content":
		s.gridOf().alignContent = alignValue(lower)
	case "justify-self":
		s.gridOf().justifySelf = alignValue(lower)
	default:
		return false
	}
	return true
}

// alignValue drops the safe and unsafe keywords from an alignment.
func alignValue(v string) string {
	return strings.TrimPrefix(strings.TrimPrefix(v, "safe "), "unsafe ")
}

// copyGrid copies one grid property from src, for inherit and initial.
func (s *style) copyGrid(name string, src *style) {
	if s.gp == nil && src.gp == nil {
		return
	}
	g, o := s.gridOf(), src.gridProp()
	switch name {
	case "grid-template-columns":
		g.cols = o.cols
	case "grid-template-rows":
		g.rows = o.rows
	case "grid-template-areas":
		g.areas = o.areas
	case "grid-auto-columns":
		g.autoCols = o.autoCols
	case "grid-auto-rows":
		g.autoRows = o.autoRows
	case "grid-auto-flow":
		g.flowColumn, g.dense = o.flowColumn, o.dense
	case "grid-row-start":
		g.place[rowStart] = o.place[rowStart]
	case "grid-column-start":
		g.place[colStart] = o.place[colStart]
	case "grid-row-end":
		g.place[rowEnd] = o.place[rowEnd]
	case "grid-column-end":
		g.place[colEnd] = o.place[colEnd]
	case "align-content":
		g.alignContent = o.alignContent
	case "justify-self":
		g.justifySelf = o.justifySelf
	}
}

// expandGrid expands the grid shorthands and place-*; ok is false for
// other names.
func expandGrid(name, value string) (out []decl, ok bool) {
	one := func(n, v string) decl { return decl{name: n, value: v} }
	slash := func(v string) []string {
		parts := strings.Split(v, "/")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts
	}
	// isName reports whether a placement is a name alone, which the
	// omitted end copies.
	isName := func(v string) bool {
		f := strings.Fields(v)
		if len(f) != 1 {
			return false
		}
		lw := strings.ToLower(f[0])
		_, err := strconv.Atoi(lw)
		return err != nil && lw != "auto" && lw != "span"
	}
	switch name {
	case "grid-row", "grid-column":
		p := slash(value)
		if len(p) > 2 || p[0] == "" {
			return nil, true
		}
		end := "auto"
		if len(p) == 2 {
			end = p[1]
		} else if isName(p[0]) {
			end = p[0]
		}
		return []decl{one(name+"-start", p[0]), one(name+"-end", end)}, true
	case "grid-area":
		p := slash(value)
		if len(p) > 4 || p[0] == "" {
			return nil, true
		}
		for len(p) < 4 {
			// Omitted: the name from the side opposite, else auto.
			src := p[0]
			if len(p) > 1 {
				src = p[len(p)-2]
			}
			if isName(src) {
				p = append(p, src)
			} else {
				p = append(p, "auto")
			}
		}
		return []decl{one("grid-row-start", p[0]), one("grid-column-start", p[1]), one("grid-row-end", p[2]), one("grid-column-end", p[3])}, true
	case "grid-template", "grid":
		v := strings.TrimSpace(value)
		if strings.EqualFold(v, "none") {
			return []decl{one("grid-template-rows", "none"), one("grid-template-columns", "none"), one("grid-template-areas", "none")}, true
		}
		if strings.ContainsAny(v, `"'`) {
			return expandTemplateAreas(v), true
		}
		p := slash(v)
		if len(p) != 2 || strings.Contains(strings.ToLower(v), "auto-flow") {
			return nil, true // grid's auto-flow forms aren't supported
		}
		return []decl{one("grid-template-rows", p[0]), one("grid-template-columns", p[1]), one("grid-template-areas", "none")}, true
	case "grid-row-gap", "grid-column-gap":
		return []decl{one(strings.TrimPrefix(name, "grid-"), value)}, true
	case "place-items", "place-self", "place-content":
		f := fields(strings.ToLower(value))
		// place-content: space-between center; first baseline counts as one.
		var vals []string
		for i := 0; i < len(f); i++ {
			w := f[i]
			if (w == "first" || w == "last" || w == "safe" || w == "unsafe") && i+1 < len(f) {
				w += " " + f[i+1]
				i++
			}
			vals = append(vals, w)
		}
		if len(vals) == 1 {
			vals = append(vals, vals[0])
		}
		if len(vals) != 2 {
			return nil, true
		}
		switch name {
		case "place-items":
			return []decl{one("align-items", vals[0]), one("justify-items", vals[1])}, true
		case "place-self":
			return []decl{one("align-self", vals[0]), one("justify-self", vals[1])}, true
		}
		return []decl{one("align-content", vals[0]), one("justify-content", vals[1])}, true
	}
	return nil, false
}

// expandTemplateAreas expands grid-template's form with areas:
// "a a" 40px "b c" auto / 1fr 2fr.
func expandTemplateAreas(v string) []decl {
	cols := "none"
	if i := strings.LastIndexAny(v, `"'`); i >= 0 {
		if j := strings.IndexByte(v[i:], '/'); j >= 0 {
			cols = strings.TrimSpace(v[i+j+1:])
			v = v[:i+j]
		}
	}
	var areas, rows []string
	for v = strings.TrimSpace(v); v != ""; v = strings.TrimSpace(v) {
		q := v[0]
		if q != '"' && q != '\'' {
			return nil
		}
		end := strings.IndexByte(v[1:], q)
		if end < 0 {
			return nil
		}
		areas = append(areas, v[:end+2])
		v = strings.TrimSpace(v[end+2:])
		size := "auto"
		if v != "" && v[0] != '"' && v[0] != '\'' {
			f := fields(v)
			size = f[0]
			v = v[len(f[0]):]
		}
		rows = append(rows, size)
	}
	return []decl{
		{name: "grid-template-areas", value: strings.Join(areas, " ")},
		{name: "grid-template-rows", value: strings.Join(rows, " ")},
		{name: "grid-template-columns", value: cols},
	}
}
