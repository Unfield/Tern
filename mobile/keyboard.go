package mobile

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// What a text field asks of the keyboard: its inputmode, enterkeyhint,
// autocomplete, autocapitalize, autocorrect and spellcheck attributes,
// its type where they say nothing, and readonly. The hosts map the results to UIKit's keyboard types, return
// keys and text content types, and Android's input types, IME actions
// and autofill hints.

// inputModes are inputmode's values.
var inputModes = map[string]bool{"none": true, "text": true, "decimal": true, "numeric": true, "tel": true, "search": true, "email": true, "url": true}

// typeKeys is the keyboard an input's type asks for.
var typeKeys = map[string]string{"number": "decimal", "tel": "tel", "email": "email", "url": "url", "search": "search"}

// enterHints are enterkeyhint's values.
var enterHints = map[string]bool{"enter": true, "done": true, "go": true, "next": true, "previous": true, "search": true, "send": true}

// fieldKeys sets v's keyboard, return key, autofill and read-only state
// from n's attributes and type.
func fieldKeys(v *View, n *html.Node, typ string) {
	if m, _ := attr(n, "inputmode"); inputModes[strings.ToLower(strings.TrimSpace(m))] {
		v.Keys = strings.ToLower(strings.TrimSpace(m))
	} else {
		v.Keys = typeKeys[typ]
	}
	if e, _ := attr(n, "enterkeyhint"); enterHints[strings.ToLower(strings.TrimSpace(e))] {
		v.Enter = strings.ToLower(strings.TrimSpace(e))
	} else if typ == "search" {
		v.Enter = "search"
	}
	if a, ok := attr(n, "autocomplete"); ok {
		v.Auto = autofillToken(a)
	}
	if r, ok := attr(n, "readonly"); ok && r != "false" {
		v.ReadOnly = true
	}
	v.Caps = autocapitalize(n)
	if c, ok := attr(n, "autocorrect"); ok {
		v.Correct = onOff(c, "on")
	}
	// spellcheck is inherited, as in HTML.
	for p := n; p != nil; p = p.Parent {
		if p.Type != html.ElementNode {
			continue
		}
		if sp, ok := attr(p, "spellcheck"); ok {
			v.Spell = onOff(sp, "true")
			break
		}
	}
}

// autocapitalize is a field's autocapitalize, or its form's: none,
// sentences, words or characters, or empty for the default.
func autocapitalize(n *html.Node) string {
	for p := n; p != nil; p = p.Parent {
		if p.Type != html.ElementNode || p != n && p.Data != "form" {
			continue
		}
		c, ok := attr(p, "autocapitalize")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(c)) {
		case "off", "none":
			return "none"
		case "on", "sentences":
			return "sentences"
		case "words":
			return "words"
		case "characters":
			return "characters"
		}
		// An invalid value is the default.
		return ""
	}
	return ""
}

// onOff reads an enumerated on/off attribute: "off" for off or false,
// "on" for on, true, the empty string, or yes (what turns it on).
func onOff(v, yes string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "off", "false":
		return "off"
	case "", "on", "true", yes:
		return "on"
	}
	return ""
}

// autofillToken is the field name of an autocomplete attribute, such as
// current-password for "section-login current-password", or off.
func autofillToken(a string) string {
	f := strings.Fields(strings.ToLower(a))
	if len(f) == 0 {
		return ""
	}
	t := f[len(f)-1]
	// "shipping email webauthn": the name comes before webauthn.
	if t == "webauthn" && len(f) > 1 {
		t = f[len(f)-2]
	}
	return t
}

// The user's selection in a text field. The hosts send selectionEvent
// with {"start", "end"} (UTF-16 offsets) whenever the selection or the
// caret moves; Go keeps it without calling the app, and the renderer's
// selectionStart and selectionEnd ask for it (the host function's
// "selection"). Script's setSelectionRange (operation 23) sets it too,
// and a value set by script forgets it, as the caret goes to the end.
const selectionEvent = "tern:selection"

// setSelection keeps element id's selection.
func (a *App) setSelection(id, start, end int) {
	if a.selections == nil {
		a.selections = map[int][2]int{}
	}
	a.selections[id] = [2]int{start, end}
}

// selectionOf answers "selection": "start end", or "" when the user
// hasn't selected in the field.
func (a *App) selectionOf(id int) string {
	s, ok := a.selections[id]
	if !ok {
		return ""
	}
	return strconv.Itoa(s[0]) + " " + strconv.Itoa(s[1])
}

// awayEvent is the host's event for a tap while a text field has the
// keyboard, on the element it landed on (0: none, the page itself). Go
// handles it, and JavaScript never sees it.
const awayEvent = "tern:away"

// tapAway closes the keyboard after a tap on something that isn't a
// control, as a tap beside a field does in a browser and in the system's
// own chat apps. A tap on a button, a link or another field leaves the
// keyboard to what it does: a composer's send button keeps it open.
func (a *App) tapAway(id int) []Patch {
	field := a.nodes[a.focus]
	if field == nil || a.keepsKeyboard(a.nodes[id]) {
		return nil
	}
	sc := a.screenOf(field)
	if sc == nil {
		return nil
	}
	// The host's blur, change and focusout events follow.
	return []Patch{{Op: "blur", S: sc.id, Key: elemKey(a.focus)}}
}

// keepsKeyboard reports whether n is, or is inside, a control.
func (a *App) keepsKeyboard(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "button", "input", "select", "textarea", "label", "summary", "option", "iframe", "video", "audio":
			return true
		case "a":
			if hasAttr(n, "href") {
				return true
			}
		}
		if interactiveRoles[roleOf(n)] {
			return true
		}
	}
	return false
}
