package layout

import (
	"strconv"
	"strings"
	"testing"
)

// items returns n divs with ids i0, i1, ….
func items(n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(`<div id="i` + strconv.Itoa(i) + `"></div>`)
	}
	return b.String()
}

func TestGridFixedAndFr(t *testing.T) {
	_, f := layPos(t, `#g{display:grid;grid-template-columns:100px 1fr 3fr;gap:10px 20px} #g>div{height:30px}`,
		`<div id="g">`+items(4)+`</div>`)
	// 400 - 100 - 2*20 = 260 for 4fr.
	wantBox(t, "i0", f["i0"], 0, 0, 100, 30)
	wantBox(t, "i1", f["i1"], 120, 0, 65, 30)
	wantBox(t, "i2", f["i2"], 205, 0, 195, 30)
	wantBox(t, "i3", f["i3"], 0, 40, 100, 30)
	wantBox(t, "g", f["g"], 0, 0, 400, 70)
}

func TestGridAutoTracks(t *testing.T) {
	css := `#g{display:grid;grid-template-columns:auto auto} .w50{width:50px;height:10px} .w100{width:100px;height:10px}`
	body := `<div id="g"><div id="a"><div class="w50"></div></div><div id="b"><div class="w100"></div></div></div>`
	// Auto tracks take their max-content, then share the rest.
	_, f := layPos(t, css, body)
	wantBox(t, "a", f["a"], 0, 0, 175, 10)
	wantBox(t, "b", f["b"], 175, 0, 225, 10)
	// justify-content other than normal or stretch keeps them at it.
	_, f = layPos(t, css+` #g{justify-content:center}`, body)
	wantBox(t, "a", f["a"], 125, 0, 50, 10)
	wantBox(t, "b", f["b"], 175, 0, 100, 10)
	_, f = layPos(t, css+` #g{justify-content:space-between}`, body)
	wantBox(t, "b", f["b"], 300, 0, 100, 10)
	_, f = layPos(t, css+` #g{justify-content:end}`, body)
	wantBox(t, "a", f["a"], 250, 0, 50, 10)
}

func TestGridIntrinsicTracks(t *testing.T) {
	// "aaa bbb" wraps at min-content, and doesn't at max-content.
	css := `#g{display:grid;font-size:10px;line-height:10px} .x{width:60px;height:10px;display:inline-block;vertical-align:top} .y{width:40px;height:10px;display:inline-block;vertical-align:top}`
	body := `<div id="g"><div id="a"><span class="x"></span> <span class="y"></span></div><div id="b"></div></div>`
	lines := func(f *Frame) int { return int(f.H/11 + 0.01) }
	check := func(name string, f *Frame, w float64, n int) {
		t.Helper()
		if !close2(f.W, w) || lines(f) != n {
			t.Errorf("%s: %vx%v, want %v wide in %d lines", name, f.W, f.H, w, n)
		}
	}
	_, f := layPos(t, css+`#g{grid-template-columns:min-content 1fr}`, body)
	check("min-content", f["a"], 60, 2)
	_, f = layPos(t, css+`#g{grid-template-columns:max-content 1fr}`, body)
	if !close2(f["b"].X, f["a"].W) || f["a"].W < 100 || lines(f["a"]) != 1 {
		t.Errorf("max-content: a %vx%v, b at %v", f["a"].W, f["a"].H, f["b"].X)
	}
	_, f = layPos(t, css+`#g{grid-template-columns:minmax(120px,200px) 1fr}`, body)
	check("minmax", f["a"], 200, 1)
	// The fixed track leaves 100: the minmax track keeps its minimum.
	_, f = layPos(t, css+`#g{grid-template-columns:minmax(120px,200px) 1fr 300px}`, body)
	check("minmax at its minimum", f["a"], 120, 1)
	_, f = layPos(t, css+`#g{grid-template-columns:fit-content(80px) 1fr}`, body)
	check("fit-content(80px)", f["a"], 80, 2)
	_, f = layPos(t, css+`#g{grid-template-columns:fit-content(300px) 1fr}`, body)
	if f["a"].W < 100 || f["a"].W > 110 {
		t.Errorf("fit-content(300px): %v wide", f["a"].W)
	}
}

func TestGridFrWithMinContent(t *testing.T) {
	body := `<div id="g"><div id="a"><div style="width:300px;height:10px"></div></div><div id="b"></div></div>`
	// 1fr is minmax(auto, 1fr): the wide item keeps its track at 300.
	_, f := layPos(t, `#g{display:grid;grid-template-columns:1fr 1fr}`, body)
	wantBox(t, "a", f["a"], 0, 0, 300, 10)
	wantBox(t, "b", f["b"], 300, 0, 100, 10)
	// minmax(0, 1fr) shares evenly, and the content overflows.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr)}`, body)
	wantBox(t, "a", f["a"], 0, 0, 200, 10)
	wantBox(t, "b", f["b"], 200, 0, 200, 10)
	// A scroll container's automatic minimum is 0.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:1fr 1fr} #a{overflow:auto}`, body)
	wantBox(t, "a", f["a"], 0, 0, 200, 10)
	// A form control with a percentage width doesn't widen its track
	// with its text (CSS Sizing's compressible replaced elements).
	_, f = layPos(t, `#g{display:grid;width:200px} #t{display:block;width:100%;box-sizing:border-box;height:20px}`,
		`<div id="g"><textarea id="t">postgres://user:averylongpasswordwithoutanybreaks@localhost:5432/app</textarea></div>`)
	wantBox(t, "t", f["t"], 0, 0, 200, 20)
	// fr factors below 1 leave space.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:0.25fr 0.25fr} #g>div{height:5px}`, `<div id="g"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "b", f["b"], 100, 0, 100, 5)
}

func TestGridPercentTracks(t *testing.T) {
	_, f := layPos(t, `#g{display:grid;grid-template-columns:25% 1fr;column-gap:5%} #g>div{height:10px}`,
		`<div id="g"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 0, 100, 10)
	wantBox(t, "b", f["b"], 120, 0, 280, 10)
	// min() of a length and a percentage, as Tern UI's card grids use.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:minmax(min(500px, 50%), 1fr) 1fr;width:300px} #g>div{height:10px}`,
		`<div id="g"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 0, 150, 10)
}

func TestGridPlacement(t *testing.T) {
	css := `#g{display:grid;grid-template-columns:repeat(3,100px);grid-auto-rows:20px} #g>div{min-height:0}`
	_, f := layPos(t, css+`
		#a{grid-column:2 / span 2}
		#b{grid-row:2;grid-column:-2}
		#c{grid-area:3 / 1 / 4 / -1}
		#d{grid-column-start:span 2}`,
		`<div id="g"><div id="a"></div><div id="b"></div><div id="c"></div><div id="d"></div><div id="e"></div></div>`)
	wantBox(t, "a", f["a"], 100, 0, 200, 20)
	wantBox(t, "b", f["b"], 200, 20, 100, 20)
	wantBox(t, "c", f["c"], 0, 40, 300, 20)
	// d spans 2: row 1 has only column 1 free, so it goes to row 2.
	wantBox(t, "d", f["d"], 0, 20, 200, 20)
	// The cursor moved on: e goes after c, on row 4.
	wantBox(t, "e", f["e"], 0, 60, 100, 20)

	// dense backfills the hole in row 1.
	_, f = layPos(t, css+`#g{grid-auto-flow:row dense} #a{grid-column:2 / span 2} #d{grid-column:span 2}`,
		`<div id="g"><div id="a"></div><div id="d"></div><div id="e"></div></div>`)
	wantBox(t, "e", f["e"], 0, 0, 100, 20)
	wantBox(t, "d", f["d"], 0, 20, 200, 20)

	// A line before the explicit grid makes implicit columns there.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:100px 100px;grid-auto-columns:50px} #g>div{height:10px} #a{grid-column:-4}`,
		`<div id="g"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 0, 50, 10)
	wantBox(t, "b", f["b"], 50, 0, 100, 10)

	// End before start swaps; a span before a line counts back.
	_, f = layPos(t, css+`#a{grid-column:3 / 1} #b{grid-column:span 2 / 4;grid-row:2}`,
		`<div id="g"><div id="a"></div><div id="b"></div></div>`)
	wantBox(t, "a", f["a"], 0, 0, 200, 20)
	wantBox(t, "b", f["b"], 100, 20, 200, 20)
}

func TestGridAutoFlowColumn(t *testing.T) {
	_, f := layPos(t, `#g{display:grid;grid-auto-flow:column;grid-template-rows:20px 20px;grid-auto-columns:60px}`,
		`<div id="g">`+items(5)+`</div>`)
	wantBox(t, "i0", f["i0"], 0, 0, 60, 20)
	wantBox(t, "i1", f["i1"], 0, 20, 60, 20)
	wantBox(t, "i2", f["i2"], 60, 0, 60, 20)
	wantBox(t, "i4", f["i4"], 120, 0, 60, 20)
}

func TestGridImplicitTracks(t *testing.T) {
	_, f := layPos(t, `#g{display:grid;grid-template-columns:1fr 1fr;grid-auto-rows:15px 25px}`,
		`<div id="g">`+items(6)+`</div>`)
	wantBox(t, "i0", f["i0"], 0, 0, 200, 15)
	wantBox(t, "i2", f["i2"], 0, 15, 200, 25)
	wantBox(t, "i5", f["i5"], 200, 40, 200, 15)
	wantBox(t, "g", f["g"], 0, 0, 400, 55)
}

func TestGridAreas(t *testing.T) {
	css := `#g{display:grid;grid-template-areas:"head head" "side main" "foot foot";grid-template-columns:100px 1fr;grid-template-rows:30px 100px 20px}
		#h{grid-area:head} #s{grid-area:side} #m{grid-area:main} #f{grid-row:foot;grid-column:foot-start / foot-end}`
	_, f := layPos(t, css, `<div id="g"><div id="f"></div><div id="m"></div><div id="s"></div><div id="h"></div></div>`)
	wantBox(t, "h", f["h"], 0, 0, 400, 30)
	wantBox(t, "s", f["s"], 0, 30, 100, 100)
	wantBox(t, "m", f["m"], 100, 30, 300, 100)
	wantBox(t, "f", f["f"], 0, 130, 400, 20)
	// grid-template with areas.
	_, f = layPos(t, `#g{display:grid;grid-template:"a b" 40px "c c" auto / 50px 1fr} #x{grid-area:c;height:10px}`,
		`<div id="g"><div id="x"></div></div>`)
	wantBox(t, "x", f["x"], 0, 40, 400, 10)
}

func TestGridAlignment(t *testing.T) {
	base := `#g{display:grid;grid-template-columns:100px 100px;grid-template-rows:50px} #a{width:40px;height:20px} #b{height:10px}`
	body := `<div id="g"><div id="a"></div><div id="b"></div></div>`
	_, f := layPos(t, base, body)
	// Normal stretches an auto-sized item, on both axes.
	wantBox(t, "a", f["a"], 0, 0, 40, 20)
	wantBox(t, "b", f["b"], 100, 0, 100, 10)
	_, f = layPos(t, base+`#b{height:auto}`, body)
	wantBox(t, "b", f["b"], 100, 0, 100, 50)
	_, f = layPos(t, base+`#g{place-items:center}`, body)
	wantBox(t, "a", f["a"], 30, 15, 40, 20)
	_, f = layPos(t, base+`#g{align-items:end;justify-items:end}`, body)
	wantBox(t, "a", f["a"], 60, 30, 40, 20)
	_, f = layPos(t, base+`#g{place-items:center} #a{place-self:start end}`, body)
	wantBox(t, "a", f["a"], 60, 0, 40, 20)
	_, f = layPos(t, base+`#a{margin:auto}`, body)
	wantBox(t, "a", f["a"], 30, 15, 40, 20)
	_, f = layPos(t, base+`#a{justify-self:center;align-self:center}`, body)
	wantBox(t, "a", f["a"], 30, 15, 40, 20)
	// A shrink-to-fit item takes its content's width.
	_, f = layPos(t, base+`#b{justify-self:start} #b>i{display:block;width:30px;height:4px}`, `<div id="g"><div id="a"></div><div id="b"><i></i></div></div>`)
	wantBox(t, "b", f["b"], 100, 0, 30, 10)
	// align-content in a definite height.
	_, f = layPos(t, `#g{display:grid;height:100px;grid-template-rows:20px 20px;align-content:space-between} #g>div{height:20px}`, `<div id="g">`+items(2)+`</div>`)
	wantBox(t, "i1", f["i1"], 0, 80, 400, 20)
	_, f = layPos(t, `#g{display:grid;height:100px;grid-template-rows:20px 20px;align-content:center} #g>div{height:20px}`, `<div id="g">`+items(2)+`</div>`)
	wantBox(t, "i0", f["i0"], 0, 30, 400, 20)
}

func TestGridRepeatAuto(t *testing.T) {
	css := `#g{display:grid;gap:10px} #g>div{height:10px}`
	// 3 tracks of at least 100px fit in 400 with gaps: 126.67 each.
	_, f := layPos(t, css+`#g{grid-template-columns:repeat(auto-fill,minmax(100px,1fr))}`, `<div id="g">`+items(4)+`</div>`)
	w := (400 - 20) / 3.0
	wantBox(t, "i1", f["i1"], w+10, 0, w, 10)
	wantBox(t, "i3", f["i3"], 0, 20, w, 10)
	// auto-fill keeps the empty tracks; auto-fit collapses them.
	_, f = layPos(t, css+`#g{grid-template-columns:repeat(auto-fill,minmax(100px,1fr))}`, `<div id="g">`+items(2)+`</div>`)
	wantBox(t, "i1", f["i1"], w+10, 0, w, 10)
	_, f = layPos(t, css+`#g{grid-template-columns:repeat(auto-fit,minmax(100px,1fr))}`, `<div id="g">`+items(2)+`</div>`)
	wantBox(t, "i1", f["i1"], 205, 0, 195, 10)
	// Fixed tracks around the repeat count against the space.
	_, f = layPos(t, css+`#g{grid-template-columns:50px repeat(auto-fill,100px) 30px}`, `<div id="g">`+items(5)+`</div>`)
	// 50+10 + n*(100+10) + 30 <= 400: n = 2.
	wantBox(t, "i3", f["i3"], 280, 0, 30, 10)
	wantBox(t, "i4", f["i4"], 0, 20, 50, 10)
	// With min(): one column when the container is narrow.
	_, f = layPos(t, css+`#g{width:150px;grid-template-columns:repeat(auto-fit,minmax(min(16rem,100%),1fr))}`, `<div id="g">`+items(2)+`</div>`)
	wantBox(t, "i1", f["i1"], 0, 20, 150, 10)
}

func TestGridSpanningItems(t *testing.T) {
	// A spanning item grows the auto tracks it spans equally, past what
	// their own items need (CSS Grid 11.5.1).
	_, f := layPos(t, `#g{display:grid;grid-template-columns:auto auto;justify-content:start} #w{grid-column:span 2} #w>i{display:block;width:300px;height:5px} #n>i{display:block;width:100px;height:5px}`,
		`<div id="g"><div id="w"><i></i></div><div id="n"><i></i></div><div id="m"></div></div>`)
	wantBox(t, "w", f["w"], 0, 0, 300, 5)
	wantBox(t, "n", f["n"], 0, 5, 200, 5)
	wantBox(t, "m", f["m"], 200, 5, 100, 5)
	// A spanning item over fixed tracks doesn't change them; rows grow
	// for one spanning two rows.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:50px 50px;grid-auto-rows:auto} #t{grid-row:span 2;height:100px} #g>div:not(#t){height:10px}`,
		`<div id="g"><div id="t"></div><div id="x"></div><div id="y"></div></div>`)
	wantBox(t, "x", f["x"], 50, 0, 50, 10)
	wantBox(t, "y", f["y"], 50, 50, 50, 10)
}

func TestGridNesting(t *testing.T) {
	// A grid as a flex item: its max-content is its tracks'.
	_, f := layPos(t, `#f{display:flex} #g{display:grid;grid-template-columns:40px 60px;column-gap:10px} #g>div{height:10px} #r{flex:1;height:10px}`,
		`<div id="f"><div id="g"><div id="a"></div><div id="b"></div></div><div id="r"></div></div>`)
	wantBox(t, "g", f["g"], 0, 0, 110, 10)
	wantBox(t, "r", f["r"], 110, 0, 290, 10)
	// Flex in a grid item, and a grid in a grid.
	_, f = layPos(t, `#g{display:grid;grid-template-columns:1fr 1fr} #fl{display:flex;justify-content:space-between} #fl>i{width:20px;height:10px} #in{display:grid;grid-template-columns:repeat(4,1fr)} #in>i{height:5px}`,
		`<div id="g"><div id="fl"><i></i><i id="last"></i></div><div id="in"><i></i><i id="c2"></i></div></div>`)
	wantBox(t, "last", f["last"], 180, 0, 20, 10)
	wantBox(t, "c2", f["c2"], 50, 0, 50, 5)
	// An inline grid is as wide as its tracks.
	_, f = layPos(t, `#g{display:inline-grid;grid-template-columns:auto auto;gap:4px} #g>i{display:block;width:30px;height:8px}`,
		`<div><span id="g"><i></i><i></i></span></div>`)
	if !close2(f["g"].W, 64) {
		t.Errorf("inline-grid: %v wide", f["g"].W)
	}
	// A grid filling a min-height: auto 1fr rows, as a page layout.
	_, f = layPos(t, `#g{display:grid;grid-template-rows:auto 1fr auto;min-height:300px} #h,#ft{height:20px}`,
		`<div id="g"><div id="h"></div><div id="m"></div><div id="ft"></div></div>`)
	wantBox(t, "m", f["m"], 0, 20, 400, 260)
	wantBox(t, "ft", f["ft"], 0, 280, 400, 20)
	// A grid stretched by a flex column fills its rows too.
	_, f = layPos(t, `#c{display:flex;flex-direction:column;height:200px} #g{flex:1;display:grid;grid-template-rows:1fr 1fr}`,
		`<div id="c"><div id="g"><div id="x"></div><div id="y"></div></div></div>`)
	wantBox(t, "y", f["y"], 0, 100, 400, 100)
}

func TestGridText(t *testing.T) {
	// Text runs become anonymous items; items wrap text in their areas.
	_, f := layPos(t, `#g{display:grid;grid-template-columns:2rem 1fr;gap:12px;font-size:16px;line-height:20px} #m{width:22px;height:22px}`,
		`<ol><li id="g"><span id="m"></span><div id="t">a title that is long enough to wrap in the column</div></li></ol>`)
	if f["t"].X != 44 || f["t"].W != 400-40-44 {
		t.Errorf("the text column: x %v, %v wide", f["t"].X, f["t"].W)
	}
	if f["m"].W != 22 {
		t.Errorf("the marker stretched to %v", f["m"].W)
	}
}

func TestGridParse(t *testing.T) {
	tl, ok := parseTrackList("[a] 10px repeat(2, [b] 1fr minmax(0, 2fr)) [c] repeat(auto-fit, 50px) auto", 16, 16)
	if !ok || len(tl.before) != 5 || len(tl.auto) != 1 || !tl.fit || len(tl.after) != 1 {
		t.Fatalf("%+v %v", tl, ok)
	}
	if tl.before[2].max.kind != bFr || tl.before[2].max.fr != 2 || tl.before[2].min.kind != bLen {
		t.Errorf("minmax(0, 2fr): %+v", tl.before[2])
	}
	for _, bad := range []string{"repeat(auto-fill, 1fr)", "minmax(1fr, 2fr)", "10px foo", "repeat(0, 1fr)", "repeat(auto-fit, 1px) repeat(auto-fill, 2px)"} {
		if _, ok := parseTrackList(bad, 16, 16); ok {
			t.Errorf("%q parsed", bad)
		}
	}
	if _, ok := parseAreas(`"a a" "a b" "c b" "a a"`); ok {
		t.Error("an area that isn't a rectangle parsed")
	}
	a, ok := parseAreas(`"a a ." "b b ...."`)
	if !ok || a.cols != 3 || a.named["b"] != (gridRect{1, 0, 2, 2}) {
		t.Errorf("areas: %+v", a)
	}
	got := expand("grid-area", "x")
	if len(got) != 4 || got[3].value != "x" {
		t.Errorf("grid-area: x: %v", got)
	}
	got = expand("grid-area", "2 / 3")
	if got[2].value != "auto" || got[3].value != "auto" {
		t.Errorf("grid-area: 2 / 3: %v", got)
	}
	if g, ok := parseGridLine("span 3"); !ok || !g.span || g.n != 3 {
		t.Errorf("span 3: %+v", g)
	}
	if _, ok := parseGridLine("0"); ok {
		t.Error("line 0 parsed")
	}
	got = expand("place-content", "space-between center")
	if got[0].name != "align-content" || got[0].value != "space-between" || got[1].value != "center" {
		t.Errorf("place-content: %v", got)
	}
}

// TestGridIncremental: relaying a grid after a change gives what a full
// layout does.
func TestGridIncremental(t *testing.T) {
	css := `#g{display:grid;grid-template-columns:auto 1fr;gap:4px} .row{height:20px}`
	src := `<html><body><div id="g"><div>a</div><div class="row">b</div><div>c</div><div class="row">d</div></div></body></html>`
	lv := NewLive(css, "", mustFonts(t))
	doc := liveDoc(t, src)
	lv.Lay(doc, 400, 800)
	g := doc.LastChild.FirstChild
	first := g.FirstChild
	first.FirstChild.Data = "a much longer label"
	lv.Changed(first)
	got := lv.Lay(doc, 400, 800)
	full := NewLive(css, "", mustFonts(t))
	full.Full = true
	want := full.Lay(doc, 400, 800)
	var cmp func(path string, a, b *Frame)
	cmp = func(path string, a, b *Frame) {
		if !close2(a.X, b.X) || !close2(a.Y, b.Y) || !close2(a.W, b.W) || !close2(a.H, b.H) || len(a.Kids) != len(b.Kids) {
			t.Errorf("%s: %v,%v %vx%v, full %v,%v %vx%v", path, a.X, a.Y, a.W, a.H, b.X, b.Y, b.W, b.H)
			return
		}
		for i := range a.Kids {
			if a.Kids[i].Frame != nil && b.Kids[i].Frame != nil {
				cmp(path+"/"+a.Kids[i].Frame.Node.Data, a.Kids[i].Frame, b.Kids[i].Frame)
			}
		}
	}
	cmp("html", got, want)
}

// TestGridPages: rows are where a grid breaks across pages, as a table's,
// and a row that doesn't fit moves to the next page whole.
func TestGridPages(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><div style="display:grid;grid-template-columns:1fr 1fr 1fr;row-gap:6pt">`)
	for i := range 30 {
		n := strconv.Itoa(i)
		h := strconv.Itoa(20 + (i%4)*10)
		b.WriteString(`<div style="height:` + h + `pt;line-height:10pt">a` + n + `</div><div style="line-height:10pt">b` + n + `</div><div style="line-height:10pt;background:#eee">c` + n + `</div>`)
	}
	b.WriteString(`</div><p style="margin:0">after</p></body></html>`)
	m := Margins{Top: 50, Bottom: 50, Left: 20, Right: 20}
	pages := lay(t, b.String(), Options{PageSize: Size{300, 300}, Margins: &m})
	if len(pages) < 4 {
		t.Fatalf("%d pages", len(pages))
	}
	seen := 0
	for pi, p := range pages {
		rows := map[string]float64{}
		for _, it := range texts(p.Body) {
			if it.Y < p.ClipTop || it.Y > p.ClipBottom {
				t.Errorf("page %d: %q at %v is outside the body", pi+1, it.Text, it.Y)
			}
			if it.Text == "after" {
				continue
			}
			row := it.Text[1:]
			if y, ok := rows[row]; ok && !near(y, it.Y) {
				t.Errorf("page %d: row %s's cells are at %v and %v", pi+1, row, y, it.Y)
			}
			rows[row] = it.Y
			seen++
		}
		// A row's background box stays on its page.
		for _, it := range p.Body {
			if it.Kind == IBox && (it.Y < p.ClipTop-eps || it.Y+it.H > p.ClipBottom+eps) {
				t.Errorf("page %d: a cell's box from %v to %v crosses the page", pi+1, it.Y, it.Y+it.H)
			}
		}
	}
	if seen != 90 {
		t.Errorf("%d cells drawn, want 90", seen)
	}
}

// TestDisplayContents: an element with display: contents has no box, and
// its children are its parent's: a dl's div wrappers in a grid.
func TestDisplayContents(t *testing.T) {
	_, f := layPos(t, `dl{display:grid;grid-template-columns:100px 1fr;margin:0} dl div{display:contents} dt,dd{margin:0;height:20px}`,
		`<dl id="l"><div id="w"><dt id="k1">a</dt><dd id="v1">1</dd></div><div><dt id="k2">b</dt><dd id="v2">2</dd></div></dl>`)
	if f["w"] != nil {
		t.Error("the wrapper has a frame")
	}
	wantBox(t, "v1", f["v1"], 100, 0, 300, 20)
	wantBox(t, "k2", f["k2"], 0, 20, 100, 20)
	wantBox(t, "v2", f["v2"], 100, 20, 300, 20)
	// Its padding doesn't count, and its text joins the parent's line.
	_, f = layPos(t, `ul{display:contents;padding-left:40px} li{display:inline-block;width:50px;height:10px} #p{display:flex}`,
		`<div id="p"><ul><li id="a"></li><li id="b"></li></ul></div>`)
	wantBox(t, "a", f["a"], 0, 0, 50, 10)
	wantBox(t, "b", f["b"], 50, 0, 50, 10)
}
