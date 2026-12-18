package layout

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// element parses a fragment and returns the element with id="t".
func element(t *testing.T, src string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var found *html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && attr(n, "id") == "t" {
			found = n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if found == nil {
		t.Fatal("no element with id t")
	}
	return found
}

func TestSelectors(t *testing.T) {
	n := element(t, `<div class="card svelte-abc"><ul><li>a</li><li class="x" id="t" data-k="v1">b</li><li>c</li></ul></div>`)
	for sel, want := range map[string]bool{
		"li":                            true,
		"*":                             true,
		".x":                            true,
		"li.x":                          true,
		"#t":                            true,
		".card li":                      true,
		".card > li":                    false,
		"ul > li":                       true,
		"li + li":                       true,
		"li ~ li":                       true,
		"li:first-child":                false,
		"li:nth-child(2)":               true,
		"li:nth-child(even)":            true,
		"li:nth-child(odd)":             false,
		"li:nth-last-child(2)":          true,
		"li:not(.x)":                    false,
		".card.svelte-abc li:where(.x)": true,
		":is(ol, ul) > li":              true,
		"[data-k]":                      true,
		`[data-k="v1"]`:                 true,
		"[data-k^=v]":                   true,
		"[data-k$=2]":                   false,
		"li:hover":                      false,
		"div li.y":                      false,
	} {
		s, ok := parseSelector(sel)
		if !ok {
			t.Errorf("%q didn't parse", sel)
			continue
		}
		if got := s.matches(n); got != want {
			t.Errorf("%q matches: got %v, want %v", sel, got, want)
		}
	}
	for _, bad := range []string{"li::before", "a >", "li:unknown-thing", ".", "#"} {
		if _, ok := parseSelector(bad); ok {
			t.Errorf("%q parsed; it should be skipped", bad)
		}
	}
}

func TestSpecificity(t *testing.T) {
	spec := func(s string) int {
		sel, ok := parseSelector(s)
		if !ok {
			t.Fatalf("%q didn't parse", s)
		}
		return sel.specificity()
	}
	if spec("#a") <= spec(".a.b.c") || spec(".a") <= spec("div p span") || spec("p.a") <= spec(".a") {
		t.Error("specificity order is wrong")
	}
	if spec(".a:where(.b)") != spec(".a") {
		t.Error(":where should add nothing")
	}
	if spec(":is(#a, .b)") != spec("#a") {
		t.Error(":is should count its most specific argument")
	}
}

func TestCascade(t *testing.T) {
	src := `<html><head><style>
		:root { --brand: #ff0000; --pad: 4px }
		p { color: blue; margin: 10px 20px }
		.a { color: green !important; padding: var(--pad) 8px }
		#t { color: black; font: italic bold 20px/1.5 "Inter", sans-serif }
		@media screen { p { color: purple } }
		@media print { p { border: 2px dashed var(--brand) } }
		p { margin-left: auto }
	</style></head><body><p id="t" class="a" style="margin-top: 1em">x</p></body></html>`
	n := element(t, src)
	st := &styler{}
	st.ua.parse(uaCSS)
	doc, _ := html.Parse(strings.NewReader(src))
	var css string
	var find func(*html.Node)
	find = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "style" {
			css += textContent(n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			find(c)
		}
	}
	find(doc)
	st.author.parse(css)
	root := st.compute(n.Parent.Parent, initialStyle()) // html
	body := st.compute(n.Parent, root)
	s := st.compute(n, body)

	if s.color != (Rgba{0, 128.0 / 255, 0, 1}) {
		t.Errorf("color: got %+v, want green from !important", s.color)
	}
	if !s.italic || s.weight != 700 || s.fontSize != 15 || s.families[0] != "Inter" {
		t.Errorf("font shorthand: %+v %v %v %v", s.italic, s.weight, s.fontSize, s.families)
	}
	if s.lineHeight != (lineHeight{v: 1.5, factor: true}) {
		t.Errorf("line-height: %+v", s.lineHeight)
	}
	if s.margin[Top] != pt(15) || s.margin[Right] != pt(15) || !s.margin[Left].isAuto() {
		t.Errorf("margins: %+v", s.margin)
	}
	if s.padding[Top] != pt(3) || s.padding[Right] != pt(6) {
		t.Errorf("padding from var(): %+v", s.padding)
	}
	if b := s.border[Top]; b.Width != 1.5 || b.Style != "dashed" || b.Color != (Rgba{1, 0, 0, 1}) {
		t.Errorf("border from @media print and var(): %+v", b)
	}
}

func TestValues(t *testing.T) {
	for in, want := range map[string]length{
		"10px": pt(7.5), "12pt": pt(12), "1in": pt(72), "25.4mm": pt(72), "2em": pt(24), "1.5rem": pt(15),
		"50%": {v: 50, u: uPct}, "auto": auto, "0": pt(0), "calc(10px + 2pt)": pt(9.5),
		"calc(50% - 10px)": {v: 50, u: uPct, add: -7.5},
	} {
		got, ok := parseLength(in, 12, 10)
		if !ok || abs(int((got.v-want.v)*1000)) > 1 || got.u != want.u || got.add != want.add {
			t.Errorf("%s: got %+v, want %+v", in, got, want)
		}
	}
	for _, bad := range []string{"10", "px", "1e999px", "calc(10px - 2)", "calc(10px -2px)", "calc(10px * 2px)", "calc(1px / 0)", "min(10%, 2px)", "calc((1px)"} {
		if _, ok := parseLength(bad, 12, 12); ok {
			t.Errorf("%q parsed", bad)
		}
	}
	for in, want := range map[string]Rgba{
		"#fff":                {1, 1, 1, 1},
		"#00000080":           {0, 0, 0, 128.0 / 255},
		"rgb(255, 0, 0)":      {1, 0, 0, 1},
		"rgba(0 0 255 / 50%)": {0, 0, 1, 0.5},
		"hsl(120, 100%, 50%)": {0, 1, 0, 1},
		"RebeccaPurple":       {0x66 / 255.0, 0x33 / 255.0, 0x99 / 255.0, 1},
		"transparent":         {},
	} {
		got, ok := parseColor(in, Rgba{})
		if !ok || got != want {
			t.Errorf("%s: got %+v %v, want %+v", in, got, ok, want)
		}
	}
	if _, ok := parseColor("nonsense", Rgba{}); ok {
		t.Error("an unknown color parsed")
	}
}

func TestPageRule(t *testing.T) {
	d, err := ParseDocument(`<html><style>@page { size: letter landscape; margin: 1in 0.5in }</style><body>x</body></html>`, &Options{PageSize: A5}, mustFonts(t))
	if err != nil {
		t.Fatal(err)
	}
	if d.Size != Letter.Landscape() {
		t.Errorf("size: %+v", d.Size)
	}
	if d.margin != (Margins{72, 36, 72, 36}) {
		t.Errorf("margins: %+v", d.margin)
	}
}

func mustFonts(t testing.TB) *FontSet {
	fs, err := NewFontSet(nil)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// TestScreenMedia: what a native app's screen matches. display-mode:
// native is Tern's: browsers never match it, so a rule in it is for the
// native app only.
func TestScreenMedia(t *testing.T) {
	m := Media{Width: 390, Height: 844}
	for q, want := range map[string]bool{
		"(display-mode: native)":                       true,
		"(display-mode: standalone)":                   true,
		"(display-mode: browser)":                      false,
		"not (display-mode: native)":                   false,
		"screen and (max-width: 40rem)":                true,
		"(min-width: 800px)":                           false,
		"(pointer: coarse) and (display-mode: native)": true,
		"print": false,
	} {
		if got := screenMediaApplies(q, m); got != want {
			t.Errorf("%s: %v", q, got)
		}
	}
}

// TestReducedMotion: prefers-reduced-motion follows Media.ReducedMotion,
// and MatchMedia is what window.matchMedia answers.
func TestReducedMotion(t *testing.T) {
	on, off := Media{Width: 390, Height: 844, ReducedMotion: true}, Media{Width: 390, Height: 844}
	for q, want := range map[string][2]bool{
		"(prefers-reduced-motion: reduce)":                        {true, false},
		"(prefers-reduced-motion: no-preference)":                 {false, true},
		"(prefers-reduced-motion)":                                {true, false},
		"not (prefers-reduced-motion: reduce)":                    {false, true},
		"(prefers-contrast: no-preference)":                       {true, true},
		"(max-width: 600px) and (prefers-reduced-motion: reduce)": {true, false},
	} {
		if got := [2]bool{MatchMedia(q, on), MatchMedia(q, off)}; got != want {
			t.Errorf("%s: reduced, not %v, want %v", q, got, want)
		}
	}
}

// TestDarkMedia: prefers-color-scheme follows Media.Dark, and a live
// layout's colors with it.
func TestDarkMedia(t *testing.T) {
	light, dark := Media{Width: 390, Height: 844}, Media{Width: 390, Height: 844, Dark: true}
	for q, want := range map[string][2]bool{
		"(prefers-color-scheme: light)":           {true, false},
		"(prefers-color-scheme: dark)":            {false, true},
		"not (prefers-color-scheme: dark)":        {true, false},
		"screen and (prefers-color-scheme: dark)": {false, true},
	} {
		if got := [2]bool{screenMediaApplies(q, light), screenMediaApplies(q, dark)}; got != want {
			t.Errorf("%s: light, dark %v, want %v", q, got, want)
		}
	}
	css := `:root{--bg:#fff} @media (prefers-color-scheme: dark){:root{--bg:#000}} body{margin:0;background:var(--bg);height:10px}`
	doc := `<html><body></body></html>`
	for _, m := range []Media{light, dark} {
		lv := NewLiveMedia(css, "", mustFonts(t), m)
		f := lv.Lay(liveDoc(t, doc), 390, 844)
		bg := f.Kids[0].Frame.Background
		want := [4]float64{1, 1, 1, 1}
		if m.Dark {
			want = [4]float64{0, 0, 0, 1}
		}
		if bg != want {
			t.Errorf("dark %v: body background %v", m.Dark, bg)
		}
	}
}

func TestGradientColor(t *testing.T) {
	for v, want := range map[string]string{
		"linear-gradient(to right, #ccc 1px, transparent 1px)":   "",
		"linear-gradient(90deg, red 25%, blue 50%)":              "red",
		"linear-gradient(to right, #ccc 10px, transparent 10px)": "#ccc",
		"linear-gradient(#eee, transparent)":                     "#eee",
	} {
		if got := gradientColor(v); got != want {
			t.Errorf("%s: %q, want %q", v, got, want)
		}
	}
}
