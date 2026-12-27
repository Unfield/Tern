package layout

import (
	"encoding/binary"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// siblingTests are the parts of a stylesheet's selectors that depend on
// where an element is among its siblings, or on its children: li:last-child,
// .a + .b, p:empty. Everything else a selector asks is an element's tag
// and attributes and its ancestors', so an element's computed style
// follows from its parent's style, its tag and attributes, and which of
// these tests it passes: the key live layout shares styles by. One
// :last-child rule in an app's CSS then costs only the elements it could
// match.
type siblingTests struct {
	tests []siblingTest
	// byName are the tests an element with a tag and class attribute
	// could pass, by index: for most elements, none.
	byName map[tagClass][]int
}

// siblingTest is a selector from its part i leftwards.
type siblingTest struct {
	sel complexSelector
	i   int
}

type tagClass struct{ tag, class string }

func (t *siblingTests) add(rules []rule) {
	for _, r := range rules {
		for i, p := range r.sel.parts {
			if p.structural() || i < len(r.sel.combs) && siblingComb(r.sel.combs[i]) {
				t.tests = append(t.tests, siblingTest{r.sel, i})
			}
		}
	}
}

// passed returns the tests n passes, as a string to compare and to put
// in a key: "" for none.
func (t *siblingTests) passed(n *html.Node) string {
	if t == nil || len(t.tests) == 0 {
		return ""
	}
	name := tagClass{n.Data, attr(n, "class")}
	could, ok := t.byName[name]
	if !ok {
		have := strings.Fields(name.class)
		for i, s := range t.tests {
			p := s.sel.parts[s.i]
			if p.tag != "" && p.tag != "*" && p.tag != n.Data {
				continue
			}
			if !slices.ContainsFunc(p.classes, func(c string) bool { return !slices.Contains(have, c) }) {
				could = append(could, i)
			}
		}
		if t.byName == nil || len(t.byName) > 1<<12 {
			t.byName = map[tagClass][]int{}
		}
		t.byName[name] = could
	}
	var out []byte
	for _, i := range could {
		if s := t.tests[i]; s.sel.matchFrom(s.i, n) {
			out = binary.AppendUvarint(out, uint64(i))
		}
	}
	return string(out)
}

func siblingComb(c byte) bool { return c == '+' || c == '~' }

// structural reports whether what the compound asks depends on an
// element's siblings or children, such as :first-child, :empty or
// :not(a + b).
func (c compound) structural() bool {
	for _, p := range c.pseudos {
		switch p.name {
		case "first-child", "last-child", "only-child", "first-of-type", "last-of-type", "only-of-type",
			"nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type", "empty":
			return true
		}
		for _, a := range p.args {
			if slices.ContainsFunc(a.combs, siblingComb) || slices.ContainsFunc(a.parts, compound.structural) {
				return true
			}
		}
	}
	return false
}
