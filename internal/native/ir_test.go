package native

import (
	"strings"
	"testing"
)

func TestParseAST(t *testing.T) {
	n := parseAST([]byte(` { "type" : "Program", "start": 3, "end":40, "none": null, "yes": true , "no":false,
		"text": "a \"b\" \\", "plain": "}],{", "num": -1.5e3,
		"empty": [ ], "one": {"type":"One","start":4,"end":5}, "bare": {},
		"list": [ {"type":"A", "list":[{"type":"B"}]}, null , {"type":"C"} ] } `))
	if n == nil || n.Type != "Program" || n.Start != 3 || n.End != 40 {
		t.Fatalf("root: %+v", n)
	}
	if n.Has("none") || n.Has("missing") || !n.Has("yes") || !n.Bool("yes") || n.Bool("no") {
		t.Error("null, missing or boolean fields")
	}
	if got := n.Str("text"); got != `a "b" \` {
		t.Errorf("text: %q", got)
	}
	if n.Str("plain") != "}],{" || n.Str("num") != "" || n.Raw("num") != "-1.5e3" || n.Raw("missing") != "" {
		t.Error("strings and raw values")
	}
	if n.Child("one").End != 5 || n.Child("bare") == nil || n.Child("list") != nil || n.List("one") != nil || len(n.List("empty")) != 0 {
		t.Error("children")
	}
	l := n.List("list")
	if len(l) != 3 || l[1] != nil || l[0].List("list")[0].Type != "B" {
		t.Errorf("list: %+v", l)
	}
	var types []string
	walkNodes(n, func(n *Node) { types = append(types, n.Type) })
	if got := strings.Join(types, " "); got != "Program One  A B C" {
		t.Errorf("walked %s", got)
	}
	for _, none := range []string{"", "null", "[]"} {
		if parseAST([]byte(none)) != nil {
			t.Errorf("a node from %q", none)
		}
	}
}
