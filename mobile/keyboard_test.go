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
	form := tr.el("form", "autocapitalize", "words", "spellcheck", "false")
	user := tr.el("input", "autocapitalize", "off", "autocorrect", "off")
	named := tr.el("input")
	chat := tr.el("textarea", "autocapitalize", "characters", "autocorrect", "on", "spellcheck", "")
	for _, id := range []int{user, named, chat} {
		tr.insert(form, id, 0)
	}
	tr.insert(body, form, 0)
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

	// autocapitalize (the form's too), autocorrect and spellcheck (from
	// an ancestor).
	for id, want := range map[int][3]string{
		user:  {"none", "off", "off"},
		named: {"words", "", "off"},
		chat:  {"characters", "on", "on"},
		mail:  {"", "", ""},
	} {
		v := views[id]
		if got := [3]string{v.Caps, v.Correct, v.Spell}; got != want {
			t.Errorf("%s %d: caps, correct, spell %q, want %q", v.Kind, id, got, want)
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

	// What selectionStart asks: script's selection, then the user's,
	// which doesn't call the app; a value set by script forgets it.
	sel1 := func(id int) any {
		v, _ := a.rt.call([]any{"selection", id})
		return v
	}
	if v := sel1(mail); v != "2 5" {
		t.Errorf("script's selection: %v", v)
	}
	if v := sel1(note); v != "" {
		t.Errorf("to the end: %v", v)
	}
	if out, err := a.Event(mail, selectionEvent, `{"start":1,"end":3}`); err != nil || out != nil {
		t.Fatalf("selection event: %v, %v", out, err)
	}
	if v := sel1(mail); v != "1 3" {
		t.Errorf("user's selection: %v", v)
	}
	if err := a.apply(parsed(t, opsOf([]any{7, mail, "value", "x"}))); err != nil {
		t.Fatal(err)
	}
	if v := sel1(mail); v != "" {
		t.Errorf("after a value: %v", v)
	}
}

// TestTapAway: a tap beside a focused field closes the keyboard; one on
// a control, or in it, doesn't, and without a focused field nothing
// happens.
func TestTapAway(t *testing.T) {
	tr := newTree()
	body := tr.el("body")
	add := func(parent int, tag string, attrs ...string) int {
		id := tr.el(tag, attrs...)
		tr.insert(parent, id, 0)
		return id
	}
	thread := add(body, "div")
	bubble := add(thread, "p")
	link := add(bubble, "a", "href", "/x")
	bold := add(link, "b")
	anchor := add(bubble, "a")
	field := add(body, "textarea")
	send := add(body, "button", "disabled", "")
	icon := add(send, "span")
	label := add(body, "label")
	option := add(body, "div", "role", "option")
	a, _ := buildApp(t, tr, body, false, 0)
	away := func(id int) string {
		t.Helper()
		out, err := a.Event(id, awayEvent, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(out) == 0 {
			return ""
		}
		return out[0].Op + " " + out[0].Key
	}
	if got := away(bubble); got != "" {
		t.Errorf("no field focused: %q", got)
	}
	a.focus = field
	for name, id := range map[string]int{"page": 0, "thread": thread, "bubble": bubble, "a without href": anchor} {
		if got := away(id); got != "blur "+elemKey(field) {
			t.Errorf("%s: %q, want the field's blur", name, got)
		}
	}
	for name, id := range map[string]int{"link": link, "in a link": bold, "field": field, "button": send, "in a button": icon, "label": label, "option": option} {
		if got := away(id); got != "" {
			t.Errorf("%s: %q, want nothing", name, got)
		}
	}
}

// TestTextAreaEmptyLine: an empty line is as tall as one with text, so a text
// area doesn't grow with the first letter typed on it.
func TestTextAreaEmptyLine(t *testing.T) {
	height := func(value string) float64 {
		tr := newTree()
		body := tr.el("body")
		id := tr.el("textarea", "style", "line-height: 40px", "value", value)
		tr.insert(body, id, 0)
		a, _ := buildApp(t, tr, body, false, 0)
		for _, v := range a.Views() {
			if v.Node == id {
				return v.H
			}
		}
		t.Fatal("no text area")
		return 0
	}
	if e, o := height(""), height("T"); e != o {
		t.Errorf("empty %v, one letter %v", e, o)
	}
	if e, o := height("T\n"), height("T\nT"); e != o {
		t.Errorf("empty second line %v, one letter on it %v", e, o)
	}
}
