package i18n

import (
	"embed"
	"encoding/json"
	"path"
	"strings"
)

//go:embed builtin.json
var builtinJSON []byte

//go:embed builtin.*.json
var builtinFS embed.FS

// Builtin holds Tern's own texts in English: Tern UI's and the
// validation messages, under keys starting with "tern.". An app
// translates them in src/locales like its own messages.
var Builtin = func() map[string]string {
	m := map[string]string{}
	if err := json.Unmarshal(builtinJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

// Builtins holds Tern's own texts in every language it ships, by locale:
// "en" is Builtin, the others come from builtin.<locale>.json. A locale's
// file translates every key of builtin.json (a test checks it).
var Builtins = func() map[string]map[string]string {
	out := map[string]map[string]string{"en": Builtin}
	entries, err := builtinFS.ReadDir(".")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		raw, err := builtinFS.ReadFile(e.Name())
		if err != nil {
			panic(err)
		}
		m := map[string]string{}
		if err := json.Unmarshal(raw, &m); err != nil {
			panic(e.Name() + ": " + err.Error())
		}
		locale := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "builtin."), path.Ext(e.Name()))
		out[locale] = m
	}
	return out
}()

// BuiltinLocale returns the locale of Tern's own texts that serves an
// app's locale: the same tag ("de"), else its language ("de-AT" uses
// "de"), else "".
func BuiltinLocale(locale string) string {
	for l := range Builtins {
		if strings.EqualFold(l, locale) {
			return l
		}
	}
	lang, _, _ := strings.Cut(locale, "-")
	lang, _, _ = strings.Cut(lang, "_")
	for l := range Builtins {
		if strings.EqualFold(l, lang) {
			return l
		}
	}
	return ""
}

// builtinFor returns Tern's own texts in locale, or nil if Tern has none.
func builtinFor(locale string) map[string]string { return Builtins[BuiltinLocale(locale)] }

// TB formats one of Tern's own texts. It takes the first of: the app's
// message for key in locale, Tern's text in locale, the app's message in
// its default locale, Tern's text in the default locale, and Tern's
// English. c may be nil, for an app without translations: it gets
// English.
func (c *Catalog) TB(locale, key string, params map[string]any) string {
	if c != nil {
		if msg, ok := c.messages[locale][key]; ok {
			return Format(locale, msg, params)
		}
		if msg, ok := builtinFor(locale)[key]; ok {
			return Format(locale, msg, params)
		}
		if msg, ok := c.messages[c.Default][key]; ok {
			return Format(locale, msg, params)
		}
		if msg, ok := builtinFor(c.Default)[key]; ok {
			return Format(locale, msg, params)
		}
	}
	if locale == "" {
		locale = "en"
	}
	msg, ok := Builtin[key]
	if !ok {
		return key
	}
	return Format(locale, msg, params)
}

// Lower lowercases a label for use inside a sentence, such as a field's
// label in a validation message ({fieldLower}). German capitalizes nouns,
// so its labels are kept as they are.
func Lower(locale, s string) string {
	lang, _, _ := strings.Cut(strings.ToLower(locale), "-")
	lang, _, _ = strings.Cut(lang, "_")
	if lang == "de" || lang == "lb" {
		return s
	}
	return strings.ToLower(s)
}
