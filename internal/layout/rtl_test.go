package layout

import (
	"strings"
	"testing"
)

// TestRTL: direction: rtl and dir="rtl" run flex rows, grid columns and
// blocks of a fixed width from the right; logical properties follow the
// direction. Frames are relative to their parent's.
func TestRTL(t *testing.T) {
	css := `
.row { display: flex; gap: 10px; height: 20px }
.row > div { width: 50px }
.grid { display: grid; grid-template-columns: 100px 1fr; height: 20px }
.fixed { width: 100px; height: 10px }
.logical { height: 10px; margin-inline-start: 30px; padding-inline-end: 7px; border-inline-start: 2px solid red }
.col { display: flex; flex-direction: column; align-items: flex-start }
.col > div { width: 60px; height: 10px }
`
	body := `<div dir="rtl" id="r">
<div class="row" id="row"><div id="a"></div><div id="b" style="margin-inline-start: 5px"></div></div>
<div class="grid"><div id="g1"></div><div id="g2"></div></div>
<div class="fixed" id="fixed"></div>
<div class="logical" id="logical"></div>
<div class="col"><div id="c1"></div></div>
<div style="direction: ltr" class="row"><div id="l1"></div></div>
</div>`
	_, f := layPos(t, css, body)
	wantBox(t, "first flex item at the right", f["a"], 350, 0, 50, 20)
	wantBox(t, "second, after the gap and its start margin", f["b"], 285, 0, 50, 20)
	wantBox(t, "first grid column at the right", f["g1"], 300, 0, 100, 20)
	wantBox(t, "second grid column", f["g2"], 0, 0, 300, 20)
	wantBox(t, "a block of a fixed width at the right", f["fixed"], 300, 40, 100, 10)
	wantBox(t, "margin-inline-start is the right margin", f["logical"], 0, 50, 370, 10)
	if p := f["logical"].Padding; p[1] != 0 || p[3] != 7 {
		t.Errorf("padding-inline-end is the left padding: %v", p)
	}
	if b := f["logical"].Border; b[1].Width != 2 || b[3].Width != 0 {
		t.Errorf("border-inline-start is the right border: %v", b)
	}
	wantBox(t, "align-items: flex-start in a column is the right", f["c1"], 340, 0, 60, 10)
	wantBox(t, "direction: ltr inside", f["l1"], 0, 0, 50, 20)

	_, f = layPos(t, css, `<div id="row2" class="row" style="direction: rtl"><div id="x"></div></div><div class="row"><div id="y"></div></div>`)
	wantBox(t, "direction: rtl", f["x"], 350, 0, 50, 20)
	wantBox(t, "left to right still", f["y"], 0, 0, 50, 20)
}

// TestRTLText: a right-to-left line starts at the right, its runs in
// mirrored order; text-align: start and end follow the direction, left
// and right don't.
func TestRTLText(t *testing.T) {
	lay := func(body string) *Frame {
		lv := NewLive("html,body{margin:0;padding:0} p{margin:0;width:300px}", "", mustFonts(t))
		return lv.Lay(liveDoc(t, "<html><body>"+body+"</body></html>"), 400, 800).Kids[0].Frame
	}
	runs := func(f *Frame) []Draw {
		var out []Draw
		var walk func(f *Frame)
		walk = func(f *Frame) {
			for _, k := range f.Kids {
				if k.Frame != nil {
					walk(k.Frame)
				} else if k.Draw != nil && k.Draw.Kind == DText {
					out = append(out, *k.Draw)
				}
			}
		}
		walk(f)
		return out
	}
	for _, tc := range []struct {
		body  string
		right bool
	}{
		{`<p dir="rtl">שלום</p>`, true},
		{`<p dir="rtl" style="text-align: start">שלום</p>`, true},
		{`<p dir="rtl" style="text-align: end">שלום</p>`, false},
		{`<p dir="rtl" style="text-align: left">שלום</p>`, false},
		{`<p dir="rtl" style="text-align: right">שלום</p>`, true},
		{`<p>hello</p>`, false},
		{`<p style="text-align: end">hello</p>`, true},
	} {
		rs := runs(lay(tc.body))
		if len(rs) != 1 {
			t.Fatalf("%s: %d runs", tc.body, len(rs))
		}
		atRight := rs[0].X+rs[0].W > 299 && rs[0].X > 1
		if atRight != tc.right {
			t.Errorf("%s: run at %v, %v wide", tc.body, rs[0].X, rs[0].W)
		}
	}
	// Two runs (two styles) in mirrored order: the first is right.
	rs := runs(lay(`<p dir="rtl">אחת <b>שתיים</b></p>`))
	if len(rs) != 2 || rs[0].X <= rs[1].X || rs[0].Text != "אחת " {
		t.Errorf("runs %+v", rs)
	}
	// Left-to-right words keep their order in a right-to-left line, as
	// one block: "see <code>x</code> here" reads left to right, at the
	// right, and the Hebrew word before them is right of them.
	rs = runs(lay(`<p dir="rtl">ראה see <code>dir</code> here</p>`))
	byText := map[string]Draw{}
	for _, r := range rs {
		byText[strings.TrimSpace(r.Text)] = r
	}
	he, see, code, here := byText["ראה"], byText["see"], byText["dir"], byText["here"]
	if see.Text == "" || code.Text == "" || here.Text == "" || he.Text == "" {
		t.Fatalf("runs %+v", rs)
	}
	if !(see.X < code.X && code.X < here.X && here.X < he.X) {
		t.Errorf("mixed line out of order: %+v", rs)
	}
	if he.X+he.W < 299 {
		t.Errorf("the line doesn't start at the right: %+v", he)
	}
	// An English paragraph in a right-to-left box reads left to right.
	rs = runs(lay(`<p dir="rtl">a <b>b</b> c</p>`))
	if len(rs) != 3 || !(rs[0].X < rs[1].X && rs[1].X < rs[2].X) || rs[2].X+rs[2].W < 299 {
		t.Errorf("English in rtl: %+v", rs)
	}
}
