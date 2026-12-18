package layout

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// lay parses and lays out a document.
func lay(t *testing.T, src string, opts Options) []Page {
	t.Helper()
	d, err := ParseDocument(src, &opts, mustFonts(t))
	if err != nil {
		t.Fatal(err)
	}
	return d.Paginate()
}

// texts returns the text runs of a page, in order.
func texts(items []Item) []Item {
	var out []Item
	for _, it := range items {
		if it.Kind == IText {
			out = append(out, it)
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.5 }

func TestLineBreaking(t *testing.T) {
	l := &layouter{d: &Document{Fonts: mustFonts(t)}, faces: map[*style]*Face{}, c: &canvas{discard: true}}
	st := initialStyle()
	st.fontSize = 10
	collect := func(s *style, text string) []piece {
		c := &collector{l: l, space: true}
		c.text(text, s)
		return c.out
	}
	show := func(ln line) string {
		var b strings.Builder
		for _, p := range ln.pieces {
			if !p.hide && (p.kind == pText || p.kind == pSpace) {
				b.WriteString(p.text)
			}
		}
		return b.String()
	}
	all := func(ls []line) []string {
		var out []string
		for _, ln := range ls {
			out = append(out, show(ln))
		}
		return out
	}
	width := func(s string) float64 { return l.d.Fonts.measure(l.face(st), s) * st.fontSize }

	// Words wrap where the next doesn't fit; spaces collapse and trailing
	// ones hang.
	ls := l.lines(collect(st, "  the quick   brown\nfox jumps "), width("the quick brown")+1, 0)
	if got := all(ls); strings.Join(got, "|") != "the quick brown|fox jumps" {
		t.Errorf("wrapping: %q", got)
	}
	if !near(ls[0].width, width("the quick brown")) {
		t.Errorf("a trailing space counted: %v", ls[0].width)
	}
	if !ls[1].forced || ls[0].forced {
		t.Error("only the last line should be forced")
	}

	// A word longer than the line breaks between letters.
	room := width("abcdefghij") + 0.1
	ls = l.lines(collect(st, "abcdefghijklmnopqrstuvwxyz"), room, 0)
	if got := all(ls); len(got) != 3 || strings.Join(got, "") != "abcdefghijklmnopqrstuvwxyz" || got[0] != "abcdefghij" {
		t.Errorf("long word: %q", got)
	}
	for _, ln := range ls {
		if ln.width > room {
			t.Errorf("a line is %v wide, in %v", ln.width, room)
		}
	}

	// Hyphens and soft hyphens are break opportunities; a soft hyphen
	// shows only where the line breaks.
	ls = l.lines(collect(st, "well-known exam\u00adple"), width("well-known exam-")+0.1, 0)
	if got := all(ls); strings.Join(got, "|") != "well-known exam-|ple" {
		t.Errorf("hyphens: %q", got)
	}
	ls = l.lines(collect(st, "well-known"), width("known")+0.1, 0)
	if got := all(ls); strings.Join(got, "|") != "well-|known" {
		t.Errorf("hyphen break: %q", got)
	}

	// nowrap keeps a line whole; pre keeps spaces and newlines.
	nw := *st
	nw.whiteSpace = "nowrap"
	if ls := l.lines(collect(&nw, "one two three"), width("one"), 0); len(ls) != 1 {
		t.Errorf("nowrap: %d lines", len(ls))
	}
	pre := *st
	pre.whiteSpace = "pre"
	if got := all(l.lines(collect(&pre, "a  b\n\tc"), 1000, 0)); strings.Join(got, "|") != "a  b|        c" {
		t.Errorf("pre: %q", got)
	}
}

func TestTextAlignAndJustify(t *testing.T) {
	src := `<html><body style="width: 200pt">
		<p style="text-align: right; margin: 0">right</p>
		<p style="text-align: center; margin: 0">center</p>
		<p style="text-align: justify; margin: 0">aaa bbb ccc ddd eee fff ggg hhh iii jjj kkk lll mmm nnn ooo ppp qqq rrr</p>
	</body></html>`
	m := Margins{}
	pages := lay(t, src, Options{PageSize: Size{200, 400}, Margins: &m})
	tx := texts(pages[0].Body)
	if !near(tx[0].X+tx[0].W, 200) {
		t.Errorf("right: ends at %v", tx[0].X+tx[0].W)
	}
	if !near(tx[1].X, (200-tx[1].W)/2) {
		t.Errorf("center: starts at %v", tx[1].X)
	}
	// The first justified line ends at the right edge.
	first := tx[2].Y
	end := 0.0
	for _, it := range tx[2:] {
		if it.Y == first {
			end = math.Max(end, it.X+it.W)
		}
	}
	if !near(end, 200) {
		t.Errorf("justify: the first line ends at %v", end)
	}
}

func TestPagination(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body>`)
	for i := range 120 {
		b.WriteString(`<p style="margin: 0; line-height: 20pt">line ` + strconv.Itoa(i) + `</p>`)
	}
	b.WriteString(`<p style="break-before: page; margin: 0">after the break</p></body></html>`)
	m := Margins{Top: 50, Bottom: 50}
	pages := lay(t, b.String(), Options{PageSize: Size{300, 300}, Margins: &m})
	// 200pt a page holds ten 20pt lines; then the forced break.
	if len(pages) != 13 {
		t.Fatalf("got %d pages, want 13", len(pages))
	}
	for i, p := range pages[:12] {
		tx := texts(p.Body)
		if len(tx) != 10 {
			t.Errorf("page %d has %d lines", i+1, len(tx))
		}
		for _, it := range tx {
			if it.Y < p.ClipTop || it.Y > p.ClipBottom {
				t.Errorf("page %d: a line at %v is outside the body", i+1, it.Y)
			}
		}
	}
	if tx := texts(pages[12].Body); len(tx) != 1 || tx[0].Text != "after the break" {
		t.Errorf("the last page: %+v", tx)
	}
}

func TestOrphans(t *testing.T) {
	// Room for one line at the bottom of the first page: a paragraph of
	// two lines moves to the next page whole.
	src := `<html><body style="line-height: 20pt"><div style="height: 180pt"></div>
		<p style="margin: 0; width: 60pt">first second third</p></body></html>`
	m := Margins{}
	pages := lay(t, src, Options{PageSize: Size{200, 200}, Margins: &m})
	if len(pages) != 2 || len(texts(pages[0].Body)) != 0 {
		t.Fatalf("got %d pages, %d lines on the first", len(pages), len(texts(pages[0].Body)))
	}
}

func TestRunningHeaderAndFooter(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><div data-pdf="header" style="height: 30pt">Title</div>
		<div data-pdf="footer">Page <span data-pdf="page"></span> of <span data-pdf="pages"></span></div>`)
	for range 40 {
		b.WriteString(`<p>paragraph</p>`)
	}
	b.WriteString(`</body></html>`)
	pages := lay(t, b.String(), Options{PageSize: A5})
	if len(pages) < 2 {
		t.Fatalf("%d pages", len(pages))
	}
	for i, p := range pages {
		var run []string
		for _, it := range texts(p.Running) {
			run = append(run, it.Text)
		}
		want := "Title|Page " + strconv.Itoa(i+1) + " of " + strconv.Itoa(len(pages))
		if strings.Join(run, "|") != want {
			t.Errorf("page %d: %q, want %q", i+1, run, want)
		}
		// The body starts below the header.
		if p.ClipTop < 20*Millimeter+30 {
			t.Errorf("page %d: the body starts at %v, inside the header", i+1, p.ClipTop)
		}
	}
}

func TestTable(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><table style="width: 100%; border-collapse: collapse">
		<thead><tr><th style="width: 100pt; padding: 0; text-align: left">Name</th><th style="padding: 0; text-align: left">Note</th><th>Qty</th></tr></thead><tbody>`)
	for i := range 60 {
		b.WriteString(`<tr><td style="padding: 0">item ` + strconv.Itoa(i) + `</td><td>some longer text in the middle column</td><td>1</td></tr>`)
	}
	b.WriteString(`</tbody></table></body></html>`)
	pages := lay(t, b.String(), Options{PageSize: A5})
	if len(pages) < 2 {
		t.Fatalf("%d pages", len(pages))
	}
	for i, p := range pages {
		tx := texts(p.Body)
		if tx[0].Text != "Name" {
			t.Errorf("page %d doesn't start with the header row: %q", i+1, tx[0].Text)
		}
		// A row's cells are on one page: every "item" has its "1".
		items, qty := 0, 0
		for _, it := range tx {
			if strings.HasPrefix(it.Text, "item") {
				items++
			}
			if it.Text == "1" {
				qty++
			}
		}
		if items != qty {
			t.Errorf("page %d: %d names, %d quantities", i+1, items, qty)
		}
	}
	// The fixed column is 100pt wide; the rest share what's left.
	tx := texts(pages[0].Body)
	if !near(tx[1].X-tx[0].X, 100) {
		t.Errorf("the second column starts %vpt after the first", tx[1].X-tx[0].X)
	}
}

func TestTableColumnWidths(t *testing.T) {
	cs := colSizes{min: []float64{10, 20, 30}, max: []float64{50, 100, 30}, pct: []float64{0, 0, 0}, fixed: []float64{0, 0, 30}}
	w := widths(cs, 300)
	// Extra space goes to the auto columns, by their max width.
	if !near(w[0], 50+120*50.0/150) || !near(w[1], 100+120*100.0/150) || !near(w[2], 30) {
		t.Errorf("roomy: %v", w)
	}
	w = widths(cs, 120)
	// Between min and max: each column gets its min and a share of the rest.
	if !near(w[0]+w[1]+w[2], 120) || w[0] < 10 || w[1] < 20 {
		t.Errorf("tight: %v", w)
	}
	w = widths(colSizes{min: []float64{10, 10}, max: []float64{20, 20}, pct: []float64{25, 0}, fixed: []float64{0, 0}}, 200)
	if !near(w[0], 50) || !near(w[1], 150) {
		t.Errorf("percent: %v", w)
	}
}

func TestFlex(t *testing.T) {
	src := `<html><body><div style="display: flex; gap: 10pt; width: 310pt">
		<div style="flex: 1">a</div><div style="flex: 2">b</div><div style="width: 60pt; flex: none">c</div>
	</div>
	<div style="display: flex; justify-content: space-between; width: 300pt"><span>left</span><span>right</span></div>
	<div style="display: flex; flex-direction: column; align-items: center; width: 300pt"><span>mid</span></div>
	</body></html>`
	m := Margins{}
	pages := lay(t, src, Options{Margins: &m})
	tx := texts(pages[0].Body)
	// 310 - 20 gap - 60 = 230: a gets a third, b two thirds.
	if !near(tx[1].X, 230.0/3+10) || !near(tx[2].X, 230+20) {
		t.Errorf("grow: b at %v, c at %v", tx[1].X, tx[2].X)
	}
	if !near(tx[4].X+tx[4].W, 300) {
		t.Errorf("space-between: right ends at %v", tx[4].X+tx[4].W)
	}
	if !near(tx[5].X, (300-tx[5].W)/2) {
		t.Errorf("align-items center: at %v", tx[5].X)
	}
}

func TestMarginCollapse(t *testing.T) {
	src := `<html><body><p style="margin: 0 0 20pt">a</p><div><p style="margin: 30pt 0">b</p></div></body></html>`
	m := Margins{}
	pages := lay(t, src, Options{Margins: &m})
	tx := texts(pages[0].Body)
	// The 20pt and 30pt margins collapse to 30pt, through the div: the
	// baselines are a line and 30pt apart.
	lineH := 12 * 1.2
	if gap := tx[1].Y - tx[0].Y; gap < 30+lineH-3 || gap > 30+lineH+3 {
		t.Errorf("baselines %vpt apart, want about %v", gap, 30+lineH)
	}
}

func TestListMarkers(t *testing.T) {
	src := `<html><body><ol start="3"><li>c</li><li>d</li></ol><ul><li>x</li></ul><ol style="list-style-type: upper-roman"><li>i</li></ol></body></html>`
	pages := lay(t, src, Options{})
	var got []string
	for _, it := range texts(pages[0].Body) {
		got = append(got, it.Text)
	}
	if strings.Join(got, " ") != "3. c 4. d • x I. i" {
		t.Errorf("markers: %q", got)
	}
}

func TestImages(t *testing.T) {
	src := `<html><body style="width: 100pt"><img src="/a.png" style="max-width: 100%"><img src="/a.png" width="20"></body></html>`
	loads := 0
	m := Margins{}
	pages := lay(t, src, Options{Margins: &m, Images: func(src string) ([]byte, error) {
		loads++
		return testPNG(400, 200, false), nil
	}})
	if loads != 1 {
		t.Errorf("the image loaded %d times", loads)
	}
	var imgs []Item
	for _, it := range pages[0].Body {
		if it.Kind == IImage {
			imgs = append(imgs, it)
		}
	}
	if len(imgs) != 2 {
		t.Fatalf("%d images", len(imgs))
	}
	// 400px is 300pt; max-width scales it to the 100pt body, keeping its
	// aspect ratio.
	if !near(imgs[0].W, 100) || !near(imgs[0].H, 50) {
		t.Errorf("max-width: %vx%v", imgs[0].W, imgs[0].H)
	}
	if !near(imgs[1].W, 15) || !near(imgs[1].H, 7.5) {
		t.Errorf("width attribute: %vx%v", imgs[1].W, imgs[1].H)
	}
	fs := mustFonts(t)
	if _, err := ParseDocument(`<img src="/missing.png">`, &Options{}, fs); err == nil || !strings.Contains(err.Error(), "Options.Images") {
		t.Errorf("an image without a loader: %v", err)
	}
}

// TestTruncation: text-overflow: ellipsis shortens a line that overflows
// a box that clips; line-clamp keeps its lines and ends the last with an
// ellipsis.
func TestTruncation(t *testing.T) {
	opts := func() Options {
		m := Margins{}
		return Options{PageSize: Size{400, 400}, Margins: &m}
	}
	long := "The quick brown fox jumps over the lazy dog and keeps on running far away"
	run := func(css string) []Item {
		t.Helper()
		ps := lay(t, `<html><head><style>body{margin:0;font-size:10px;line-height:12px} p{margin:0;width:120px;`+css+`}</style></head><body><p>`+long+`</p></body></html>`, opts())
		return texts(ps[0].Body)
	}
	join := func(ts []Item) string {
		var b strings.Builder
		for _, it := range ts {
			b.WriteString(it.Text)
		}
		return b.String()
	}

	ts := run("white-space: nowrap; overflow: hidden; text-overflow: ellipsis")
	s := join(ts)
	if !strings.HasSuffix(s, "…") || strings.Contains(s, "lazy") || !strings.HasPrefix(s, "The quick") {
		t.Fatalf("ellipsis: %q", s)
	}
	end := ts[len(ts)-1]
	if right := end.X + end.W; right > 120+0.01 {
		t.Errorf("ellipsis line ends at %v", right)
	}
	// Without overflow hidden it overflows, whole.
	if s := join(run("white-space: nowrap; text-overflow: ellipsis")); s != long {
		t.Errorf("visible overflow: %q", s)
	}
	// Short text stays as it is.
	ps := lay(t, `<html><body style="margin:0"><p style="width:300px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">Short</p></body></html>`, opts())
	if s := join(texts(ps[0].Body)); s != "Short" {
		t.Errorf("short: %q", s)
	}

	// Two lines, the second with an ellipsis.
	ts = run("display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden")
	ys := map[float64]bool{}
	for _, it := range ts {
		ys[it.Y] = true
	}
	if len(ys) != 2 || !strings.HasSuffix(join(ts), "…") || strings.Contains(join(ts), "away") {
		t.Fatalf("clamp: %d lines, %q", len(ys), join(ts))
	}
	for _, it := range ts {
		if it.X+it.W > 120+0.01 {
			t.Errorf("clamped run %q ends at %v", it.Text, it.X+it.W)
		}
	}
}

// TestButtonCentersContent: a button taller than its content (a height,
// a min-height) centers it vertically, as browsers do; a flex button
// aligns it as flex says, a div doesn't move it.
func TestButtonCentersContent(t *testing.T) {
	src := `<html><body style="margin: 0; font-size: 10pt; line-height: 12pt">
		<button style="display: block; height: 60pt; padding: 0; border: 0">a</button>
		<button style="display: block; min-height: 40pt; padding: 0 0 10pt; border: 0">b</button>
		<button style="display: block; padding: 0; border: 0">c</button>
		<button style="display: flex; height: 60pt; padding: 0; border: 0">d</button>
		<div style="height: 60pt">e</div>
		<button style="display: block; height: 60pt; padding: 0; border: 0"><span style="display: block">f</span></button>
	</body></html>`
	m := Margins{}
	pages := lay(t, src, Options{PageSize: Size{200, 600}, Margins: &m})
	tx := texts(pages[0].Body)
	if len(tx) != 6 {
		t.Fatalf("%d runs", len(tx))
	}
	// The line box is 12pt tall: its top is where the text's line starts.
	top := func(i int) float64 { return tx[i].Y - tx[0].Y + 24 }
	for _, c := range []struct {
		i    int
		want float64
	}{
		{0, 24},       // (60 - 12) / 2 into the button at 0
		{1, 60 + 14},  // a content box of 40 above its padding: (40 - 12) / 2
		{2, 110},      // no room to center in
		{3, 122},      // flex: at the top
		{4, 182},      // a div: at the top
		{5, 242 + 24}, // a block inside, centered too
	} {
		if !near(top(c.i), c.want) {
			t.Errorf("%s: the line starts at %v, want %v", tx[c.i].Text, top(c.i), c.want)
		}
	}
}
