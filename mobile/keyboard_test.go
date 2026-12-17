package mobile

import "testing"

// TestFieldKeys: inputmode, enterkeyhint, autocomplete and readonly
// reach the host's view, the type giving the keyboard where inputmode
// says nothing; setSelectionRange and select become select patches.
func TestFieldKeys(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	code := tr.el("input", "inputmode", "numeric", "enterkeyhint", "Send", "autocomplete", "section-login one-time-code", "readonly", "")
	mail := tr.el("input", "type", "email", "autocomplete", "off")
	find := tr.el("input", "type", "search", "inputmode", "bogus")
	note := tr.el("textarea", "enterkeyhint", "next")
	for _, id := range []int{code, mail, find, note} {
		tr.insert(body, id, 0)
	}
	a, _ := buildApp(t, tr, body, false, 0)
	views := map[int]View{}
	for _, v := range a.Views() {
		views[v.Node] = v
	}
	for id, want := range map[int]View{
		code: {Keys: "numeric", Enter: "send", Auto: "one-time-code", ReadOnly: true},
		mail: {Keys: "email", Auto: "off"},
		find: {Keys: "search", Enter: "search"},
		note: {Enter: "next"},
	} {
		v := views[id]
		if v.Keys != want.Keys || v.Enter != want.Enter || v.Auto != want.Auto || v.ReadOnly != want.ReadOnly {
			t.Errorf("%s: %q %q %q %v, want %+v", v.Kind, v.Keys, v.Enter, v.Auto, v.ReadOnly, want)
		}
	}

	if err := a.apply(parsed(t, opsOf([]any{23, mail, 2, 5}, []any{23, note, 0, -1}))); err != nil {
		t.Fatal(err)
	}
	var sel []string
	for _, p := range a.update() {
		if p.Op == "select" {
			sel = append(sel, p.Key+" "+p.Arg)
		}
	}
	if len(sel) != 2 || sel[0] != elemKey(mail)+" 2 5" || sel[1] != elemKey(note)+" 0 -1" {
		t.Errorf("selections %q", sel)
	}
}
