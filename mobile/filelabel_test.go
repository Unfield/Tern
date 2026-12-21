package mobile

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestFileLabel: a file input shows Choose File in the language the
// bundle set on <html>, the file's name, or the count it set for several.
func TestFileLabel(t *testing.T) {
	find := func(doc *html.Node) *html.Node {
		var in *html.Node
		var walk func(*html.Node)
		walk = func(n *html.Node) {
			if n.Data == "input" {
				in = n
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(doc)
		return in
	}
	for _, tc := range []struct{ src, want string }{
		{`<input type=file>`, "Choose File"},
		{`<html tern-file-choose="Datei auswählen"><input type=file>`, "Datei auswählen"},
		{`<html tern-file-choose="Datei auswählen"><input type=file value="C:\fakepath\a.pdf">`, "a.pdf"},
		{`<html><input type=file value="C:\fakepath\a.pdf" tern-files="3 Dateien">`, "3 Dateien"},
		{`<html><input type=file value="C:\fakepath\a.pdf" tern-files="">`, "a.pdf"},
		{`<html tern-file-choose="Datei auswählen"><input type=file value="" tern-files="3 Dateien">`, "Datei auswählen"},
	} {
		doc, err := html.Parse(strings.NewReader(tc.src))
		if err != nil {
			t.Fatal(err)
		}
		if got := fileLabel(find(doc)); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.src, got, tc.want)
		}
	}
}

// TestFileLabelLaidOut: the input is as wide as its text in the language
// the bundle set, which it sets after the screen opens and before the app
// mounts (createNativeApp), or after the page's locale loaded (the router).
func TestFileLabelLaidOut(t *testing.T) {
	width := func(after bool) (string, float64) {
		a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
		if err != nil {
			t.Fatal(err)
		}
		tr := newTree()
		body := tr.el("body")
		tr.op(11, 1, body, "")
		var doc int
		if !after {
			doc = tr.el("html", fileChooseAttr, "Datei auswählen, bitte")
		}
		in := tr.el("input", "type", "file")
		tr.insert(body, in, 0)
		if after {
			doc = tr.el("html", fileChooseAttr, "Datei auswählen, bitte")
		}
		_ = doc
		if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		v := a.Views()[elemKey(in)]
		return v.Text, v.W
	}
	_, en := func() (string, float64) {
		a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
		if err != nil {
			t.Fatal(err)
		}
		tr := newTree()
		body := tr.el("body")
		tr.op(11, 1, body, "")
		in := tr.el("input", "type", "file")
		tr.insert(body, in, 0)
		if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
			t.Fatal(err)
		}
		v := a.Views()[elemKey(in)]
		return v.Text, v.W
	}()
	for _, after := range []bool{false, true} {
		if text, w := width(after); text != "Datei auswählen, bitte" || w <= en {
			t.Errorf("after=%v: %q %v wide, Choose File %v", after, text, w, en)
		}
	}
}
