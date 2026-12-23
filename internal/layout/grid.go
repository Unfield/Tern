package layout

import (
	"math"
	"slices"
	"strings"
)

// CSS Grid layout (CSS Grid Level 1): the explicit grid from
// grid-template-*, items placed by line numbers, spans, area names and
// auto-placement, tracks sized by the spec's algorithm (11.3–11.8:
// intrinsic sizes from the items, spanning items, fr), and the items
// aligned in their areas. Pages break between rows, as between table
// rows. Not supported: subgrid, masonry, named lines other than an
// area's, baseline alignment (start instead), and the order property.

// Axes, as indices of the [2] arrays below.
const (
	axisCol = 0
	axisRow = 1
)

// gspan is a run of tracks: n from start, counted from 0.
type gspan struct{ start, n int }

func (s gspan) end() int { return s.start + s.n }

// gridPlan is a grid's structure: its tracks and where its items are.
// It depends on the number of automatic repetitions only, so a box keeps
// the last one.
type gridPlan struct {
	reps  [2]int         // the automatic repetitions it was made with
	items []*box         // the grid items, in document order
	areas [][2]gspan     // each item's columns and rows
	n     [2]int         // tracks in the implicit grid
	off   [2]int         // implicit tracks before the explicit grid
	tmpl  [2][]trackSize // the explicit tracks of grid-template-*
	// The automatic repetition's tracks, as indices of tmpl, for auto-fit.
	autoStart, autoN [2]int
	fit              [2]bool
}

// explicitTracks returns an axis's explicit tracks with reps repetitions
// of its automatic repeat.
func explicitTracks(tl trackList, reps int) (out []trackSize, autoStart, autoN int) {
	out = append(out, tl.before...)
	autoStart = len(out)
	for range reps {
		out = append(out, tl.auto...)
	}
	autoN = len(out) - autoStart
	return append(out, tl.after...), autoStart, autoN
}

// repetitions is how many times an automatic repeat fits in avail
// (CSS Grid 7.2.3.2): once when avail is indefinite.
func repetitions(tl trackList, avail float64, definite bool, gap float64) int {
	if tl.auto == nil {
		return 0
	}
	if !definite {
		return 1
	}
	size := func(ts trackSize) float64 {
		mn, mx := 0.0, -1.0
		if ts.min.kind == bLen {
			mn, _ = ts.min.l.resolve(avail, true)
		}
		if ts.max.kind == bLen {
			mx, _ = ts.max.l.resolve(avail, true)
		}
		if mx >= 0 {
			return math.Max(mn, mx)
		}
		return mn
	}
	fixed, rep := 0.0, 0.0
	for _, ts := range tl.before {
		fixed += size(ts) + gap
	}
	for _, ts := range tl.after {
		fixed += size(ts) + gap
	}
	for _, ts := range tl.auto {
		rep += size(ts) + gap
	}
	if rep <= eps {
		return 1
	}
	n := int(math.Floor((avail + gap - fixed + eps) / rep))
	limit := (maxTracks - len(tl.before) - len(tl.after)) / len(tl.auto)
	return max(1, min(n, limit))
}

// plan returns b's grid structure for the given repetitions.
func (l *layouter) plan(b *box, reps [2]int) *gridPlan {
	if p := b.gplan; p != nil && p.reps == reps {
		return p
	}
	g := b.st.gridProp()
	p := &gridPlan{reps: reps}
	var explicit [2]int
	for a, tl := range [2]trackList{g.cols, g.rows} {
		p.tmpl[a], p.autoStart[a], p.autoN[a] = explicitTracks(tl, reps[a])
		p.fit[a] = tl.fit
		explicit[a] = len(p.tmpl[a])
	}
	if ar := g.areas; ar != nil {
		explicit[axisCol] = max(explicit[axisCol], ar.cols)
		explicit[axisRow] = max(explicit[axisRow], ar.rows)
	}
	p.items = append(p.items, b.children...)
	p.place(g, explicit)
	b.gplan = p
	return p
}

// gridLineIndex resolves a placement to a line index in the explicit grid
// (CSS Grid 8.3): false for auto, spans and names it doesn't know.
func gridLineIndex(gl gridLine, axis int, end bool, explicit int, areas *gridAreas) (int, bool) {
	if gl.span || gl.auto() {
		return 0, false
	}
	if gl.name != "" {
		if areas == nil {
			return 0, false
		}
		name, side := gl.name, end
		r, ok := areas.named[name]
		if !ok {
			// An area's implicit lines: name-start and name-end.
			switch {
			case strings.HasSuffix(name, "-start"):
				r, ok = areas.named[strings.TrimSuffix(name, "-start")]
				side = false
			case strings.HasSuffix(name, "-end"):
				r, ok = areas.named[strings.TrimSuffix(name, "-end")]
				side = true
			}
			if !ok {
				return 0, false
			}
		}
		switch {
		case axis == axisCol && !side:
			return r.c0, true
		case axis == axisCol:
			return r.c1, true
		case !side:
			return r.r0, true
		}
		return r.r1, true
	}
	if gl.n > 0 {
		return gl.n - 1, true
	}
	return explicit + 1 + gl.n, true
}

// resolveSpan turns an item's start and end into tracks: definite when
// either is a line.
func resolveSpan(s, e gridLine, axis, explicit int, areas *gridAreas) (gspan, bool) {
	si, sok := gridLineIndex(s, axis, false, explicit, areas)
	ei, eok := gridLineIndex(e, axis, true, explicit, areas)
	n := 1
	switch {
	case sok && eok:
		if si > ei {
			si, ei = ei, si
		}
		if si == ei {
			ei = si + 1
		}
		return gspan{si, ei - si}, true
	case sok:
		if e.span {
			n = e.n
		}
		return gspan{si, n}, true
	case eok:
		if s.span {
			n = s.n
		}
		return gspan{ei - n, n}, true
	}
	if s.span {
		n = s.n
	} else if e.span {
		n = e.n
	}
	return gspan{0, n}, false
}

// cells is the occupied cells of a grid being placed, by across and down
// track.
type cells map[[2]int]struct{}

func (c cells) free(across, down gspan) bool {
	for d := down.start; d < down.end(); d++ {
		for a := across.start; a < across.end(); a++ {
			if _, ok := c[[2]int{a, d}]; ok {
				return false
			}
		}
	}
	return true
}

func (c cells) mark(across, down gspan) {
	for d := down.start; d < down.end(); d++ {
		for a := across.start; a < across.end(); a++ {
			c[[2]int{a, d}] = struct{}{}
		}
	}
}

// place places the items (CSS Grid 8.5) and counts the tracks.
func (p *gridPlan) place(g *gridProps, explicit [2]int) {
	type pitem struct {
		span [2]gspan
		def  [2]bool
	}
	items := make([]pitem, len(p.items))
	minStart := [2]int{}
	for i, c := range p.items {
		ig := c.st.gridProp()
		for a := range 2 {
			s, e := ig.place[colStart], ig.place[colEnd]
			if a == axisRow {
				s, e = ig.place[rowStart], ig.place[rowEnd]
			}
			items[i].span[a], items[i].def[a] = resolveSpan(s, e, a, explicit[a], g.areas)
			if items[i].def[a] {
				minStart[a] = min(minStart[a], items[i].span[a].start)
			}
		}
	}
	// Lines before the explicit grid make implicit tracks there.
	p.off = [2]int{-minStart[0], -minStart[1]}
	for i := range items {
		for a := range 2 {
			if items[i].def[a] {
				items[i].span[a].start += p.off[a]
			}
		}
	}
	// Across is the axis the cursor moves along first: columns, or rows
	// with grid-auto-flow: column.
	across, down := axisCol, axisRow
	if g.flowColumn {
		across, down = axisRow, axisCol
	}
	occ := cells{}
	placed := make([]bool, len(items))
	// 1. Items with a definite position on both axes.
	for i := range items {
		if it := &items[i]; it.def[0] && it.def[1] {
			occ.mark(it.span[across], it.span[down])
			placed[i] = true
		}
	}
	// 2. Items locked to a row (a column, flowing by column).
	lockedCursor := map[int]int{}
	for i := range items {
		it := &items[i]
		if placed[i] || !it.def[down] {
			continue
		}
		start := 0
		if !g.dense {
			start = lockedCursor[it.span[down].start]
		}
		s := it.span[across]
		for s.start = start; !occ.free(s, it.span[down]); s.start++ {
		}
		it.span[across] = s
		it.def[across] = true
		occ.mark(s, it.span[down])
		lockedCursor[it.span[down].start] = s.end()
		placed[i] = true
	}
	// 3. The tracks across.
	nAcross := p.off[across] + explicit[across]
	for i := range items {
		it := &items[i]
		if placed[i] || it.def[across] {
			nAcross = max(nAcross, it.span[across].end())
		} else {
			nAcross = max(nAcross, it.span[across].n)
		}
	}
	// 4. The rest, by the auto-placement cursor.
	ca, cd := 0, 0
	for i := range items {
		if placed[i] {
			continue
		}
		it := &items[i]
		sa, sd := it.span[across], it.span[down]
		if it.def[across] {
			if g.dense {
				cd = 0
			} else if sa.start < ca {
				cd++
			}
			for sd.start = cd; !occ.free(sa, sd); sd.start++ {
			}
		} else {
			if g.dense {
				ca, cd = 0, 0
			}
			for {
				if ca+sa.n > nAcross {
					ca = 0
					cd++
					continue
				}
				sa.start, sd.start = ca, cd
				if occ.free(sa, sd) {
					break
				}
				ca++
			}
		}
		cd = sd.start
		ca = sa.end()
		occ.mark(sa, sd)
		it.span[across], it.span[down] = sa, sd
	}
	p.n[across] = nAcross
	p.n[down] = p.off[down] + explicit[down]
	p.areas = make([][2]gspan, len(items))
	for i, it := range items {
		p.areas[i] = it.span
		p.n[down] = max(p.n[down], it.span[down].end())
	}
}

// trackFn is the sizing function of track i on an axis.
func (p *gridPlan) trackFn(g *gridProps, axis, i int) trackSize {
	e := i - p.off[axis]
	tmpl := p.tmpl[axis]
	if e >= 0 && e < len(tmpl) {
		return tmpl[e]
	}
	auto := g.autoCols
	if axis == axisRow {
		auto = g.autoRows
	}
	if len(auto) == 0 {
		return trackSize{}
	}
	if e >= 0 {
		return auto[(e-len(tmpl))%len(auto)]
	}
	return auto[len(auto)-1-(-e-1)%len(auto)]
}

// collapsed reports the auto-fit tracks without items on an axis, which
// take no space and no gaps.
func (p *gridPlan) collapsed(axis int) []bool {
	out := make([]bool, p.n[axis])
	if !p.fit[axis] || p.autoN[axis] == 0 {
		return out
	}
	start := p.off[axis] + p.autoStart[axis]
	for i := start; i < start+p.autoN[axis]; i++ {
		out[i] = true
	}
	for _, ar := range p.areas {
		s := ar[axis]
		for i := s.start; i < s.end(); i++ {
			out[i] = false
		}
	}
	return out
}

// Track sizing.

type sizingMode uint8

const (
	sizeDefinite   sizingMode = iota // in a definite space
	sizeMinContent                   // under a min-content constraint
	sizeMaxContent                   // under a max-content constraint, or an indefinite space
)

// gtrack is a track being sized.
type gtrack struct {
	minK, maxK  breadthKind // percentages that don't resolve are auto
	minV, maxV  float64
	fr          float64
	base, limit float64
	collapsed   bool
}

func (t *gtrack) flexible() bool { return t.maxK == bFr }
func (t *gtrack) intrinsicMin() bool {
	return t.minK == bAuto || t.minK == bMinContent || t.minK == bMaxContent
}
func (t *gtrack) intrinsicMax() bool { return t.maxK != bLen && t.maxK != bFr }

// contrib is an item's size contributions on an axis, margin box: its
// minimum contribution (with its automatic minimum size), min-content
// and max-content.
type contrib struct {
	minimum, minC, maxC float64
}

// sized is what a track sizer needs of an item.
type sized struct {
	span gspan
	c    contrib
}

// newTracks resolves an axis's sizing functions against avail.
func newTracks(p *gridPlan, g *gridProps, axis int, avail float64, mode sizingMode) []gtrack {
	col := p.collapsed(axis)
	tr := make([]gtrack, p.n[axis])
	for i := range tr {
		t := &tr[i]
		if col[i] {
			t.minK, t.maxK, t.collapsed = bLen, bLen, true
			continue
		}
		ts := p.trackFn(g, axis, i)
		t.minK, t.maxK, t.fr = ts.min.kind, ts.max.kind, ts.max.fr
		if t.minK == bLen {
			if v, ok := ts.min.l.resolve(avail, mode == sizeDefinite); ok {
				t.minV = math.Max(0, v)
			} else {
				t.minK = bAuto
			}
		}
		switch t.maxK {
		case bLen:
			if v, ok := ts.max.l.resolve(avail, mode == sizeDefinite); ok {
				t.maxV = math.Max(0, v)
			} else {
				t.maxK = bAuto
			}
		case bFit:
			if v, ok := ts.max.l.resolve(avail, mode == sizeDefinite); ok {
				t.maxV = math.Max(0, v)
			} else {
				t.maxK = bMaxContent
			}
		}
		if t.minK == bLen {
			t.base = t.minV
		}
		t.limit = math.Inf(1)
		if t.maxK == bLen {
			t.limit = math.Max(t.maxV, t.base)
		}
	}
	return tr
}

// gapsIn is the space the gaps between a span's tracks take.
func gapsIn(tr []gtrack, s gspan, gap float64) float64 {
	n := 0
	for i := s.start; i < s.end(); i++ {
		if !tr[i].collapsed {
			n++
		}
	}
	return gap * float64(max(0, n-1))
}

// sizeTracks runs the track sizing algorithm (CSS Grid 11.3–11.8) on an
// axis and leaves the sizes in the tracks' base.
func sizeTracks(tr []gtrack, items []sized, avail float64, mode sizingMode, gap float64, stretch bool) {
	spansFlex := func(s gspan) bool {
		for i := s.start; i < s.end(); i++ {
			if tr[i].flexible() {
				return true
			}
		}
		return false
	}
	// minContrib is what an intrinsic minimum takes from an item: its
	// minimum contribution, or under a content constraint its limited
	// min-content contribution.
	minContrib := func(it sized) float64 {
		if mode == sizeDefinite {
			return it.c.minimum
		}
		v := it.c.minC
		if it.span.n == 1 && tr[it.span.start].maxK == bLen {
			v = math.Min(v, tr[it.span.start].maxV)
		}
		return math.Max(v, it.c.minimum)
	}
	// 11.5.2: items spanning one track that isn't flexible.
	seen := make([]bool, len(tr))
	for _, it := range items {
		if it.span.n != 1 {
			continue
		}
		t := &tr[it.span.start]
		if t.collapsed || t.flexible() {
			continue
		}
		switch t.minK {
		case bMinContent:
			t.base = math.Max(t.base, it.c.minC)
		case bMaxContent:
			t.base = math.Max(t.base, it.c.maxC)
		case bAuto:
			if mode == sizeMaxContent && t.maxK == bMaxContent {
				t.base = math.Max(t.base, it.c.maxC)
			} else {
				t.base = math.Max(t.base, minContrib(it))
			}
		}
		v := -1.0
		switch t.maxK {
		case bMinContent:
			v = it.c.minC
		case bMaxContent, bAuto:
			v = it.c.maxC
		case bFit:
			v = math.Min(it.c.maxC, t.maxV)
		}
		if v >= 0 {
			if !seen[it.span.start] || v > t.limit {
				t.limit = v
			}
			seen[it.span.start] = true
		}
	}
	for i := range tr {
		if t := &tr[i]; t.limit < t.base {
			t.limit = t.base
		}
	}
	// 11.5.3: items spanning several tracks, none flexible, by span.
	var multi []sized
	for _, it := range items {
		if it.span.n > 1 && !spansFlex(it.span) {
			multi = append(multi, it)
		}
	}
	slices.SortStableFunc(multi, func(a, b sized) int { return a.span.n - b.span.n })
	for i := 0; i < len(multi); {
		j := i
		for j < len(multi) && multi[j].span.n == multi[i].span.n {
			j++
		}
		group := multi[i:j]
		i = j
		distributeGroup(tr, group, gap, true, func(t *gtrack) bool { return t.intrinsicMin() }, minContrib, false)
		distributeGroup(tr, group, gap, true, func(t *gtrack) bool {
			return t.minK == bMaxContent || (t.minK == bAuto && mode == sizeMaxContent)
		}, func(it sized) float64 { return it.c.maxC }, false)
		for k := range tr {
			if t := &tr[k]; t.limit < t.base {
				t.limit = t.base
			}
		}
		distributeGroup(tr, group, gap, false, func(t *gtrack) bool { return t.intrinsicMax() }, func(it sized) float64 { return it.c.minC }, false)
		distributeGroup(tr, group, gap, false, func(t *gtrack) bool {
			return t.maxK == bAuto || t.maxK == bMaxContent || t.maxK == bFit
		}, func(it sized) float64 { return it.c.maxC }, false)
	}
	// 11.5.4: items spanning flexible tracks, all at once, to the
	// flexible tracks' minimums.
	var flexed []sized
	for _, it := range items {
		if spansFlex(it.span) {
			flexed = append(flexed, it)
		}
	}
	if len(flexed) > 0 {
		distributeGroup(tr, flexed, gap, true, func(t *gtrack) bool { return t.flexible() && t.intrinsicMin() }, minContrib, true)
	}
	// 11.5.5: growth limits still infinite are the base sizes.
	for i := range tr {
		if t := &tr[i]; math.IsInf(t.limit, 1) || t.limit < t.base {
			t.limit = t.base
		}
	}
	total := func() float64 {
		s, n := 0.0, 0
		for _, t := range tr {
			if !t.collapsed {
				s += t.base
				n++
			}
		}
		return s + gap*float64(max(0, n-1))
	}
	// 11.6: maximize the tracks.
	switch mode {
	case sizeMaxContent:
		for i := range tr {
			if t := &tr[i]; !t.flexible() {
				t.base = t.limit
			}
		}
	case sizeDefinite:
		growUpTo(tr, avail-total(), func(t *gtrack) bool { return t.limit > t.base+eps }, true)
	}
	// 11.7: expand the flexible tracks.
	hasFlex := false
	for _, t := range tr {
		hasFlex = hasFlex || (t.flexible() && !t.collapsed)
	}
	if hasFlex && mode != sizeMinContent {
		var fr float64
		if mode == sizeDefinite {
			fr = findFr(tr, gspan{0, len(tr)}, avail, gap)
		} else {
			for _, t := range tr {
				if t.flexible() && !t.collapsed {
					if t.fr > 1 {
						fr = math.Max(fr, t.base/t.fr)
					} else {
						fr = math.Max(fr, t.base)
					}
				}
			}
			for _, it := range flexed {
				fr = math.Max(fr, findFr(tr, it.span, it.c.maxC, gap))
			}
		}
		for i := range tr {
			if t := &tr[i]; t.flexible() && !t.collapsed {
				t.base = math.Max(t.base, fr*t.fr)
			}
		}
	}
	// 11.8: stretch auto tracks.
	if stretch && mode == sizeDefinite {
		growUpTo(tr, avail-total(), func(t *gtrack) bool { return t.maxK == bAuto && !t.collapsed }, false)
	}
}

// growUpTo shares space equally among the tracks ok picks, capped at
// their growth limits if capped.
func growUpTo(tr []gtrack, space float64, ok func(*gtrack) bool, capped bool) {
	for range len(tr) + 1 {
		if space <= eps {
			return
		}
		n := 0
		for i := range tr {
			if ok(&tr[i]) {
				n++
			}
		}
		if n == 0 {
			return
		}
		share := space / float64(n)
		for i := range tr {
			t := &tr[i]
			if !ok(t) {
				continue
			}
			add := share
			if capped {
				add = math.Min(add, t.limit-t.base)
			}
			t.base += add
			space -= add
		}
		if !capped {
			return
		}
	}
}

// distributeGroup grows the base sizes (or growth limits) of the tracks
// the items span, for those of them affected picks, until each item's
// contribution fits (CSS Grid 11.5.1). Items of one group plan their
// increases independently; each track takes the largest. byFr shares the
// space by flex factor instead of equally.
func distributeGroup(tr []gtrack, items []sized, gap float64, base bool, affected func(*gtrack) bool, size func(sized) float64, byFr bool) {
	planned := make([]float64, len(tr))
	touched := false
	for _, it := range items {
		space := size(it) - gapsIn(tr, it.span, gap)
		var tracks []int
		for i := it.span.start; i < it.span.end(); i++ {
			t := &tr[i]
			if base || math.IsInf(t.limit, 1) {
				space -= t.base
			} else {
				space -= t.limit
			}
			if !t.collapsed && affected(t) {
				tracks = append(tracks, i)
			}
		}
		if space <= eps || len(tracks) == 0 {
			continue
		}
		inc := shareSpace(tr, tracks, space, base, byFr)
		for k, i := range tracks {
			planned[i] = math.Max(planned[i], inc[k])
			touched = true
		}
	}
	if !touched {
		return
	}
	for i := range tr {
		t := &tr[i]
		if planned[i] == 0 {
			continue
		}
		if base {
			t.base += planned[i]
			continue
		}
		if math.IsInf(t.limit, 1) {
			t.limit = t.base
		}
		t.limit += planned[i]
		if t.maxK == bFit {
			t.limit = math.Max(t.base, math.Min(t.limit, t.maxV))
		}
	}
}

// shareSpace splits space among tracks: base sizes first up to their
// growth limits, then past them (to the tracks with an intrinsic
// maximum, else all); growth limits equally.
func shareSpace(tr []gtrack, tracks []int, space float64, base, byFr bool) []float64 {
	inc := make([]float64, len(tracks))
	weight := func(k int) float64 { return 1 }
	if byFr {
		sum := 0.0
		for _, i := range tracks {
			sum += tr[i].fr
		}
		if sum > 0 {
			weight = func(k int) float64 { return tr[tracks[k]].fr / sum * float64(len(tracks)) }
		}
	}
	if !base || byFr {
		for k := range tracks {
			inc[k] = space * weight(k) / float64(len(tracks))
		}
		return inc
	}
	frozen := make([]bool, len(tracks))
	for range len(tracks) + 1 {
		n := 0
		for k := range tracks {
			if !frozen[k] {
				n++
			}
		}
		if n == 0 || space <= eps {
			break
		}
		share := space / float64(n)
		for k, i := range tracks {
			if frozen[k] {
				continue
			}
			t := &tr[i]
			room := math.Inf(1)
			if !math.IsInf(t.limit, 1) {
				room = math.Max(0, t.limit-t.base-inc[k])
			}
			add := math.Min(share, room)
			inc[k] += add
			space -= add
			if add < share-eps/10 {
				frozen[k] = true
			}
		}
	}
	if space > eps {
		var past []int
		for k, i := range tracks {
			if tr[i].intrinsicMax() {
				past = append(past, k)
			}
		}
		if len(past) == 0 {
			past = make([]int, len(tracks))
			for k := range past {
				past[k] = k
			}
		}
		for _, k := range past {
			inc[k] += space / float64(len(past))
		}
	}
	return inc
}

// findFr finds the size of an fr for the tracks of s filling space
// (CSS Grid 11.7.1).
func findFr(tr []gtrack, s gspan, space, gap float64) float64 {
	inflexible := map[int]bool{}
	for range s.n + 1 {
		left := space - gapsIn(tr, s, gap)
		sum := 0.0
		for i := s.start; i < s.end(); i++ {
			t := &tr[i]
			if t.collapsed {
				continue
			}
			if !t.flexible() || inflexible[i] {
				left -= t.base
				continue
			}
			sum += t.fr
		}
		if sum < 1 {
			sum = 1
		}
		fr := math.Max(0, left/sum)
		again := false
		for i := s.start; i < s.end(); i++ {
			t := &tr[i]
			if t.flexible() && !t.collapsed && !inflexible[i] && fr*t.fr < t.base-eps/10 {
				inflexible[i] = true
				again = true
			}
		}
		if !again {
			return fr
		}
	}
	return 0
}

// trackStarts places tracks one after the other from start, gap and
// between apart: the starts and ends of each.
func trackStarts(tr []gtrack, start, gap, between float64) (starts, ends []float64) {
	starts = make([]float64, len(tr))
	ends = make([]float64, len(tr))
	x := start
	first := true
	for i, t := range tr {
		if t.collapsed {
			starts[i], ends[i] = x, x
			continue
		}
		if !first {
			x += gap + between
		}
		first = false
		starts[i] = x
		x += t.base
		ends[i] = x
	}
	return starts, ends
}

// distribute returns the offset of the first track and the space added
// between tracks for justify-content or align-content.
func distribute(mode string, free float64, n int) (start, between float64) {
	if free <= 0 || n == 0 {
		return 0, 0
	}
	switch mode {
	case "end", "flex-end", "right", "center", "space-between", "space-around", "space-evenly":
		return justify(mode, free, n)
	}
	return 0, 0
}

func liveTracks(tr []gtrack) int {
	n := 0
	for _, t := range tr {
		if !t.collapsed {
			n++
		}
	}
	return n
}

// selfAlign is where an item goes in its area on one axis: start, end,
// center, or stretch (normal: stretch, start for images).
func selfAlign(self, items string, image bool) string {
	a := self
	if a == "" || a == "auto" {
		a = items
	}
	switch a {
	case "center":
		return "center"
	case "end", "flex-end", "self-end", "right":
		return "end"
	case "start", "flex-start", "self-start", "left", "baseline", "first baseline", "last baseline":
		return "start"
	case "stretch":
		if image {
			return "start"
		}
		return "stretch"
	}
	if image {
		return "start"
	}
	return "stretch"
}

// colContrib is an item's contribution to the columns it spans.
func (l *layouter) colContrib(c *box, s gspan, tr []gtrack, gap float64) contrib {
	mn, mx := l.intrinsic(c)
	st := c.st
	m := st.marginsOf(0)
	outer := m[Left] + m[Right]
	k := contrib{minC: mn, maxC: mx}
	if compressible(c) && (st.width.u == uPct || st.maxWidth.u == uPct) {
		// A form control or image with a percentage width can be as
		// narrow as its area (CSS Sizing 5.2.2): its min-content
		// contribution is its frame alone.
		k.minC = st.frameX(0) + outer
		mn = k.minC
	}
	switch {
	case !st.minWidth.isAuto():
		w := st.minWidth.of(0)
		if !st.borderBox {
			w += st.frameX(0)
		}
		k.minimum = w + outer
	case c.kind != kImage && st.clips():
		k.minimum = st.frameX(0) + outer
	default:
		k.minimum = autoMinimum(mn, s, tr, gap)
	}
	return k
}

// compressible reports whether a box is a compressible replaced
// element: a form control or an image.
func compressible(c *box) bool {
	switch c.tag {
	case "input", "select", "textarea", "button", "img", "iframe":
		return true
	}
	return c.kind == kImage
}

// autoMinimum applies the automatic minimum size's conditions (CSS Grid
// 6.6) to a content-based minimum v: none unless the item spans a track
// with an auto minimum, none if it spans several tracks and one is
// flexible, and no more than tracks with fixed maximums hold.
func autoMinimum(v float64, s gspan, tr []gtrack, gap float64) float64 {
	autoMin, flex, fixed := false, false, true
	sum := gapsIn(tr, s, gap)
	for i := s.start; i < s.end(); i++ {
		t := &tr[i]
		autoMin = autoMin || t.minK == bAuto
		flex = flex || t.flexible()
		if t.maxK == bLen {
			sum += t.maxV
		} else {
			fixed = false
		}
	}
	if !autoMin || (flex && s.n > 1) {
		return 0
	}
	if fixed {
		v = math.Min(v, sum)
	}
	return v
}

// gridIntrinsic returns a grid container's min-content and max-content
// content widths.
func (l *layouter) gridIntrinsic(b *box) (minW, maxW float64) {
	g := b.st.gridProp()
	p := l.plan(b, [2]int{repetitions(g.cols, 0, false, 0), repetitions(g.rows, 0, false, 0)})
	gap := 0.0
	if b.st.colGap.fixed() {
		gap = b.st.colGap.v
	}
	size := func(mode sizingMode) float64 {
		tr := newTracks(p, g, axisCol, 0, mode)
		items := make([]sized, len(p.items))
		for i, c := range p.items {
			s := p.areas[i][axisCol]
			items[i] = sized{span: s, c: l.colContrib(c, s, tr, gap)}
		}
		sizeTracks(tr, items, 0, mode, gap, false)
		total := 0.0
		for _, t := range tr {
			total += t.base
		}
		return total + gap*float64(max(0, liveTracks(tr)-1))
	}
	return size(sizeMinContent), size(sizeMaxContent)
}

// gridLayout lays out a grid container's items in a content box w wide
// at x, y and returns the content height. cb is the container's
// containing block width, for its own height; o says whether its parent
// sized it (a flex item stretched or grown).
func (l *layouter) gridLayout(b *box, x, y, w, cb float64, o blockOpts) float64 {
	st := b.st
	g := st.gridProp()
	frameY := st.frameY(cb)
	innerH, definite := innerHeight(st, cb)
	if o.height > 0 {
		innerH, definite = math.Max(0, o.height-frameY), true
	}
	minH := innerMinHeight(st, cb)
	if o.minH > 0 {
		minH = math.Max(minH, o.minH-frameY)
	}
	if definite {
		minH = innerH
	}
	colGap := st.colGap.of(w)
	rowGap := 0.0
	if st.rowGap.u != uPct || definite {
		rowGap = st.rowGap.of(innerH)
	}
	p := l.plan(b, [2]int{repetitions(g.cols, w, true, colGap), repetitions(g.rows, innerH, definite, rowGap)})
	if len(p.items) == 0 && p.n[0] == 0 && p.n[1] == 0 {
		return minH
	}

	// Columns.
	cols := newTracks(p, g, axisCol, w, sizeDefinite)
	sz := make([]sized, len(p.items))
	for i, c := range p.items {
		s := p.areas[i][axisCol]
		sz[i] = sized{span: s, c: l.colContrib(c, s, cols, colGap)}
	}
	jc := st.justify
	sizeTracks(cols, sz, w, sizeDefinite, colGap, jc == "normal" || jc == "stretch")
	used := 0.0
	for _, t := range cols {
		used += t.base
	}
	used += colGap * float64(max(0, liveTracks(cols)-1))
	cstart, cbetween := distribute(jc, w-used, liveTracks(cols))
	colStarts, colEnds := trackStarts(cols, x+cstart, colGap, cbetween)

	// The items' widths in their areas, and their heights at them.
	type placed struct {
		aw, w, off float64 // area width, border-box width, x in the area
		m          edges
		h          float64 // measured border-box height
	}
	pl := make([]placed, len(p.items))
	for i, c := range p.items {
		s := p.areas[i][axisCol]
		aw := 0.0
		if s.n > 0 {
			aw = math.Max(0, colEnds[s.end()-1]-colStarts[s.start])
		}
		cst := c.st
		m := cst.marginsOf(aw)
		autoL, autoR := cst.margin[Left].isAuto(), cst.margin[Right].isAuto()
		if st.rtl {
			// Laid out left to right with the sides swapped, then
			// mirrored.
			m[Left], m[Right] = m[Right], m[Left]
			autoL, autoR = autoR, autoL
		}
		align := selfAlign(cst.gridProp().justifySelf, st.justifyItems, c.kind == kImage)
		var bw float64
		if align == "stretch" && cst.width.isAuto() && !autoL && !autoR {
			bw = math.Max(cst.clampWidth(aw-m[Left]-m[Right], aw), cst.frameX(aw))
		} else {
			bw = l.shrinkWidth(c, aw)
		}
		free := aw - bw - m[Left] - m[Right]
		off := 0.0
		switch {
		case autoL && autoR:
			off = free / 2
		case autoL:
			off = free
		case autoR:
		case align == "center":
			off = free / 2
		case align == "end":
			off = free
		}
		if bw <= 0 {
			bw = 1e-9 // blockOpts' 0 is "from the style"
		}
		h := l.measure(func() float64 {
			return l.block(c, 0, 0, aw, blockOpts{width: bw, noCollapse: true})
		})
		pl[i] = placed{aw: aw, w: bw, off: off + m[Left], m: m, h: h}
	}

	// Rows.
	rowSized := func(avail float64, mode sizingMode) []gtrack {
		rows := newTracks(p, g, axisRow, avail, mode)
		for i, c := range p.items {
			s := p.areas[i][axisRow]
			cst := c.st
			outer := pl[i].h + pl[i].m[Top] + pl[i].m[Bottom]
			k := contrib{minC: outer, maxC: outer}
			switch {
			case !cst.minHeight.isAuto() && cst.minHeight.fixed():
				hh := cst.minHeight.v
				if !cst.borderBox {
					hh += cst.frameY(pl[i].aw)
				}
				k.minimum = hh + pl[i].m[Top] + pl[i].m[Bottom]
			case c.kind != kImage && cst.clips():
				k.minimum = cst.frameY(pl[i].aw) + pl[i].m[Top] + pl[i].m[Bottom]
			default:
				k.minimum = autoMinimum(outer, s, rows, rowGap)
			}
			sz[i] = sized{span: s, c: k}
		}
		ac := g.alignContent
		sizeTracks(rows, sz, avail, mode, rowGap, ac == "" || ac == "normal" || ac == "stretch")
		return rows
	}
	sum := func(tr []gtrack, gap float64) float64 {
		s := 0.0
		for _, t := range tr {
			s += t.base
		}
		return s + gap*float64(max(0, liveTracks(tr)-1))
	}
	var rows []gtrack
	if definite {
		rows = rowSized(innerH, sizeDefinite)
	} else {
		rows = rowSized(0, sizeMaxContent)
		if minH > sum(rows, rowGap)+eps {
			// A min-height (or a parent's stretch) is room for the
			// flexible and auto rows.
			rows = rowSized(minH, sizeDefinite)
		}
	}
	usedH := sum(rows, rowGap)
	rstart, rbetween := distribute(g.alignContent, math.Max(innerH, minH)-usedH, liveTracks(rows))
	rowStarts, rowEnds := trackStarts(rows, rstart, rowGap, rbetween)

	// Draw. Pages go row by row: a row that doesn't fit on the page and
	// fits on the next starts there, and what its items push past their
	// row moves the rows below. Live layout keeps document order.
	order := make([]int, len(p.items))
	for i := range order {
		order[i] = i
	}
	paged := l.c.band > 0
	if paged {
		slices.SortStableFunc(order, func(a, b int) int { return p.areas[a][axisRow].start - p.areas[b][axisRow].start })
	}
	shift := 0.0 // pages: how far rows moved down
	tops := make([]float64, len(rows)+1)
	next := 0 // the next row whose top isn't known
	settle := func(upTo int) {
		for ; next <= upTo && next < len(rows); next++ {
			t := y + rowStarts[next] + shift
			if paged && !rows[next].collapsed {
				if nt := l.fit(t, rows[next].base); nt != t {
					shift += nt - t
					t = nt
				}
			}
			tops[next] = t
		}
	}
	rowBottom := func(r int) float64 { return y + rowEnds[r] + shift }
	for _, i := range order {
		c := p.items[i]
		it := &pl[i]
		rs := p.areas[i][axisRow]
		settle(rs.start)
		top := tops[rs.start]
		ah := math.Max(0, rowBottom(rs.end()-1)-top)
		cst := c.st
		autoT, autoB := cst.margin[Top].isAuto(), cst.margin[Bottom].isAuto()
		ow := blockOpts{width: it.w, noCollapse: true}
		align := selfAlign(cst.alignSelf, st.alignItems, c.kind == kImage)
		free := ah - it.h - it.m[Top] - it.m[Bottom]
		off := 0.0
		_, specH := cst.specHeight(it.aw)
		switch {
		case autoT && autoB:
			off = free / 2
		case autoT:
			off = free
		case autoB:
		case align == "stretch" && !specH && c.kind != kImage && cst.clips():
			// A scroll container is its area's height, as stretched: a
			// minmax(0, 1fr) row shorter than its content scrolls it.
			ow.height = math.Max(0, ah-it.m[Top]-it.m[Bottom])
		case align == "stretch" && !specH && c.kind != kImage:
			ow.minH = math.Max(0, ah-it.m[Top]-it.m[Bottom])
		case align == "center":
			off = free / 2
		case align == "end":
			off = free
		}
		cx := colStarts[p.areas[i][axisCol].start]
		ex := cx + it.off
		if st.rtl {
			ex = 2*x + w - ex - it.w
		}
		h := l.block(c, ex, top+it.m[Top]+off, it.aw, ow)
		if paged && rs.n == 1 && h > math.Max(it.h, ow.minH)+eps {
			// Content that moved to the next page made the item taller:
			// the rows below move down.
			if end := top + off + it.m[Top] + h + it.m[Bottom]; end > rowBottom(rs.start)+eps {
				shift += end - rowBottom(rs.start)
			}
		}
	}
	settle(len(rows) - 1)
	h := minH
	if len(rows) > 0 {
		// Items overflowing their areas don't make the grid taller.
		h = math.Max(h, rowBottom(len(rows)-1)-y)
	}
	return h
}
