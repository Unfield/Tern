package layout

import "testing"

// A logical name that ends in its axis has no edge to turn physical; it
// used to cut the name past its end and panic.
func TestLogicalNamesEndingInTheirAxis(t *testing.T) {
	for _, name := range []string{"scroll-padding-block", "scroll-margin-inline", "overscroll-behavior-block", "overscroll-behavior-inline", "contain-intrinsic-block"} {
		got := physical([]decl{{name: name, value: "8px"}}, false)
		if len(got) != 1 || got[0].name != name || got[0].value != "8px" {
			t.Errorf("%s: %+v", name, got)
		}
	}
	got := physical([]decl{{name: "padding-inline-start", value: "4px"}}, true)
	if len(got) != 1 || got[0].name != "padding-right" {
		t.Errorf("padding-inline-start in rtl: %+v", got)
	}
}
