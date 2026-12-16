package layout

import (
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/net/html"
)

// liveDoc parses src and returns its <html>.
func liveDoc(t *testing.T, src string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc.FirstChild
}

// TestLiveShares: a list's rows share their styles and looks, so that a
// long list costs little more than its elements. A flex row's spans are
// blockified once per style, not once per row.
func TestLiveShares(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><div class="list">`)
	for range 200 {
		b.WriteString(`<div class="row"><span class="name">Row</span><span class="num">#1</span></div>`)
	}
	b.WriteString(`</div></body></html>`)
	lv := NewLive(`.row{display:flex;gap:8px;padding:8px;background:#fff;border-bottom:1px solid #eee}`, "", mustFonts(t))
	f := lv.Lay(liveDoc(t, b.String()), 400, 800)
	list := f.Kids[0].Frame.Kids[0].Frame
	if len(list.Kids) != 200 {
		t.Fatalf("%d rows", len(list.Kids))
	}
	first, last := list.Kids[0].Frame, list.Kids[199].Frame
	if first.Look != last.Look || first.Kids[0].Frame.Look != last.Kids[0].Frame.Look {
		t.Error("rows styled alike don't share their look")
	}
	if n := len(lv.blocked); n > 4 {
		t.Errorf("%d blockified styles for 400 flex items of 2 styles", n)
	}
	if n := len(lv.looks); n > 10 {
		t.Errorf("%d looks", n)
	}
	if first.Background != [4]float64{1, 1, 1, 1} || first.Border[2].Width != 1 {
		t.Errorf("look %+v", *first.Look)
	}
}

// TestStructural: styles are shared unless a selector looks at siblings;
// pseudo-classes about the element alone (:disabled, :hover) keep them
// shared, so a button's :disabled rule doesn't make a long list slow.
func TestStructural(t *testing.T) {
	for css, want := range map[string]bool{
		`.a:disabled{opacity:.5} a:hover{color:red} .b:focus-within{color:red}`: false,
		`li:first-child{margin:0}`:          true,
		`.a + .b{margin:0}`:                 true,
		`.a:not(:last-child){margin:0}`:     true,
		`:root{--x:1} .a:not(.b){margin:0}`: false,
	} {
		if got := NewLive(css, "", mustFonts(t)).structural; got != want {
			t.Errorf("%s: structural %v, want %v", css, got, want)
		}
	}
}

// TestFrameSize: a live layout keeps a frame per element; 128 bytes is a
// size class, one byte more is the next (144).
func TestFrameSize(t *testing.T) {
	if n := unsafe.Sizeof(Frame{}); n > 128 {
		t.Errorf("Frame is %d bytes", n)
	}
}
