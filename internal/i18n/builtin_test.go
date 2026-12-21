package i18n

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

// The browser's copy of the texts must match.
func TestBuiltinMatchesTypeScript(t *testing.T) {
	src, err := os.ReadFile("../../packages/tern/src/runtime/builtin.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, obj, ok := strings.Cut(string(src), "= ")
	if !ok {
		t.Fatal("no object in builtin.ts")
	}
	var ts map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(obj), ";")), &ts); err != nil {
		t.Fatal(err)
	}
	if len(ts) != len(Builtin) {
		t.Fatalf("builtin.ts has %d texts, builtin.json %d", len(ts), len(Builtin))
	}
	for k, v := range Builtin {
		if ts[k] != v {
			t.Errorf("%s: %q in TypeScript, %q in Go", k, ts[k], v)
		}
	}
}

func TestTB(t *testing.T) {
	var none *Catalog
	if got := none.TB("de", "tern.validate.required", map[string]any{"field": "Name"}); got != "Name is required." {
		t.Fatal(got)
	}
	c := &Catalog{Default: "en", messages: map[string]map[string]string{"de": {"tern.validate.required": "{field} fehlt."}, "en": {}, "fr": {}, "de-AT": {}}}
	for _, tc := range []struct{ locale, key, want string }{
		{"de", "tern.validate.required", "Name fehlt."},                      // the app's own wins
		{"de", "tern.validate.email", "Name muss eine E-Mail-Adresse sein."}, // Tern's German
		{"de-AT", "tern.validate.email", "Name muss eine E-Mail-Adresse sein."},
		{"en", "tern.validate.email", "Name must be an email address."},
		{"fr", "tern.validate.required", "Name is required."}, // no French: the default's
	} {
		if got := c.TB(tc.locale, tc.key, map[string]any{"field": "Name"}); got != tc.want {
			t.Errorf("TB(%s, %s) = %q, want %q", tc.locale, tc.key, got, tc.want)
		}
	}
	// A German default locale serves Tern's German to locales Tern lacks.
	c = &Catalog{Default: "de", messages: map[string]map[string]string{"de": {}, "fr": {}, "en": {}}}
	if got := c.TB("fr", "tern.ui.password.show", nil); got != "Passwort anzeigen" {
		t.Error(got)
	}
	if got := c.TB("en", "tern.ui.password.show", nil); got != "Show password" {
		t.Error(got)
	}
	if got := c.TB("de", "tern.ui.chat.newMessages", map[string]any{"n": 1}); got != "1 neue Nachricht" {
		t.Error(got)
	}
}

func TestMissingSkipsBuiltins(t *testing.T) {
	c := &Catalog{Default: "en", Locales: []string{"de", "en", "fr"}, messages: map[string]map[string]string{
		"en": {"hello": "Hello", "tern.ui.password.show": "Reveal password"},
		"de": {"hello": "Hallo"},
		"fr": {"hello": "Bonjour"},
	}}
	m := c.Missing()
	if len(m["de"]) != 0 {
		t.Errorf("de lacks only texts Tern translates: %v", m["de"])
	}
	if strings.Join(m["fr"], ",") != "tern.ui.password.show" {
		t.Errorf("fr = %v", m["fr"])
	}
}

func TestBuiltinLocale(t *testing.T) {
	for in, want := range map[string]string{"de": "de", "DE": "de", "de-AT": "de", "de_CH": "de", "en-GB": "en", "fr": "", "": ""} {
		if got := BuiltinLocale(in); got != want {
			t.Errorf("BuiltinLocale(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLower(t *testing.T) {
	if Lower("en", "Email") != "email" || Lower("", "Email") != "email" || Lower("de", "E-Mail") != "E-Mail" || Lower("de-AT", "Name") != "Name" {
		t.Fatal("Lower")
	}
}

// Every built-in translation has each English key, with the same
// placeholders and the same plural and select options, and nothing else.
// A new English text without its translations fails here.
func TestBuiltinTranslations(t *testing.T) {
	if len(Builtins) < 2 {
		t.Fatal("no translations embedded")
	}
	for locale, texts := range Builtins {
		if locale == "en" {
			continue
		}
		for key, en := range Builtin {
			msg, ok := texts[key]
			if !ok {
				t.Errorf("builtin.%s.json lacks %s", locale, key)
				continue
			}
			want, err := shape(en)
			if err != nil {
				t.Fatalf("builtin.json %s: %v", key, err)
			}
			got, err := shape(msg)
			if err != nil {
				t.Errorf("builtin.%s.json %s: %v", locale, key, err)
				continue
			}
			if got != want {
				t.Errorf("builtin.%s.json %s has %s, English has %s", locale, key, got, want)
			}
			if (en == "") != (msg == "") {
				t.Errorf("builtin.%s.json %s: empty in one language only", locale, key)
			}
			if strings.Count(en, "\n") != strings.Count(msg, "\n") {
				t.Errorf("builtin.%s.json %s: %d line breaks, English has %d", locale, key, strings.Count(msg, "\n"), strings.Count(en, "\n"))
			}
		}
		for key := range texts {
			if _, ok := Builtin[key]; !ok {
				t.Errorf("builtin.%s.json has %s, which builtin.json doesn't", locale, key)
			}
		}
	}
}

// shape describes a message's arguments, sorted: {name}, and plurals and
// selects with their options, each option's own arguments inside.
func shape(msg string) (string, error) {
	nodes, err := parse(msg)
	if err != nil {
		return "", err
	}
	return shapeOf(nodes), nil
}

func shapeOf(nodes []node) string {
	var parts []string
	for _, n := range nodes {
		switch {
		case n.arg == "" && n.text == "#":
			parts = append(parts, "#")
		case n.arg == "":
			continue
		case n.kind == "":
			parts = append(parts, "{"+n.arg+"}")
		default:
			opts := make([]string, 0, len(n.options))
			for k, body := range n.options {
				opts = append(opts, k+"("+shapeOf(body)+")")
			}
			sort.Strings(opts)
			parts = append(parts, "{"+n.arg+","+n.kind+":"+strings.Join(opts, " ")+"}")
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, " ")
}

// TestNativeTextsMatchJSON: Tern Native's copy of its own texts
// (packages/tern/src/native/texts.ts, from scripts/builtin.mjs) has every
// tern.native.* key of every language, as in the JSON files.
func TestNativeTextsMatchJSON(t *testing.T) {
	src, err := os.ReadFile("../../packages/tern/src/native/texts.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, obj, ok := strings.Cut(string(src), "= ")
	if !ok {
		t.Fatal("no object in texts.ts")
	}
	var ts map[string]map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(obj), ";")), &ts); err != nil {
		t.Fatal(err)
	}
	for locale, texts := range Builtins {
		n := 0
		for k, v := range texts {
			if !strings.HasPrefix(k, "tern.native.") {
				continue
			}
			n++
			if ts[locale][k] != v {
				t.Errorf("%s %s: %q in texts.ts, %q in the JSON", locale, k, ts[locale][k], v)
			}
		}
		if len(ts[locale]) != n {
			t.Errorf("%s: texts.ts has %d texts, the JSON %d: run node packages/tern/scripts/builtin.mjs", locale, len(ts[locale]), n)
		}
	}
}
