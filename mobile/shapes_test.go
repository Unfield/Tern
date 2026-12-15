package mobile

import (
	"strings"
	"testing"
)

// TestSVGViews: an inline <svg> becomes a box with a shape view per
// shape, in front of its siblings when it is positioned; pointer-events
// none reaches the host.
func TestSVGViews(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	form := tr.el("form", "style", "position: relative; display: flex; align-items: center; height: 40px")
	tr.insert(body, form, 0)
	glass := tr.el("span", "style", "position: absolute; left: 12px; display: grid; place-items: center; pointer-events: none; color: #336699")
	tr.insert(form, glass, 0)
	svg := tr.el("svg", "viewBox", "0 0 16 16", "width", "14", "height", "14")
	tr.insert(glass, svg, 0)
	tr.insert(svg, tr.el("circle", "cx", "7", "cy", "7", "r", "4.5", "fill", "none", "stroke", "currentColor", "stroke-width", "1.5"), 0)
	tr.insert(svg, tr.el("path", "d", "M10.5 10.5L14 14", "stroke", "currentColor", "stroke-linecap", "round"), 0)
	input := tr.el("input", "style", "flex: 1; height: 40px")
	tr.insert(form, input, 0)
	// The input comes after the icon in the DOM: the icon, positioned,
	// still paints in front of it.
	a, p := buildApp(t, tr, body, false, 1e6)
	h := newHost()
	h.apply(t, p)
	views := a.Views()
	var shapes []View
	for _, v := range views {
		if v.Kind == "shape" {
			shapes = append(shapes, v)
		}
	}
	if len(shapes) != 2 {
		t.Fatalf("%d shape views: %s", len(shapes), h.dump())
	}
	for _, s := range shapes {
		if s.Fg != [4]float64{0.2, 0.4, 0.6, 1} || !strings.HasPrefix(s.Text, "M ") {
			t.Errorf("shape %+v", s)
		}
	}
	formKey := ""
	for k, v := range views {
		if v.Node == a.ids[a.nodes[form]] {
			formKey = k
		}
	}
	kids := a.Children(formKey)
	if len(kids) != 2 || views[kids[1]].Node != a.ids[a.nodes[glass]] {
		t.Errorf("the icon isn't in front of the input: %v", kids)
	}
	if g := views[kids[len(kids)-1]]; !g.NoHit || g.Y != 13 || g.X != 12 {
		t.Errorf("icon view %+v", g)
	}
}
