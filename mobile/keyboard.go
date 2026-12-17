package mobile

import (
	"strings"

	"golang.org/x/net/html"
)

// What a text field asks of the keyboard: its inputmode, enterkeyhint
// and autocomplete attributes, its type where they say nothing, and
// readonly. The hosts map the results to UIKit's keyboard types, return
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
