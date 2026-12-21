package mobile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The app's own language. An app that knows its user's language (an
// account's) sets it with setLocale from @ternkit/tern, which calls the
// host function's "language": from then on, and after a restart, it comes
// first in navigator.languages, Intl's default locale is it (with the
// phone's region when it names none: en with the region Germany is
// en-DE), Tern's own texts and src/locales follow it, and requests to the
// app's server ask for it (Accept-Language). "" goes back to the phone's
// languages. Go keeps it in the app's data directory; the hosts make the
// system's own sheets follow it (the "locale.set" device request).

// languageFile is the app's language, in the data directory.
const languageFile = "tern-language"

// languageRe is a BCP 47 tag as setLocale takes it: de, pt-BR, zh-Hant.
var languageRe = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`)

// readAppLanguage returns the language kept in dir, or "".
func readAppLanguage(dir string) string {
	if dir == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(dir, languageFile))
	if err != nil {
		return ""
	}
	if t := strings.TrimSpace(string(b)); languageRe.MatchString(t) {
		return t
	}
	return ""
}

// setAppLanguage makes tag the app's language, or with "" the phone's,
// and keeps it in the data directory.
func (r *runtime) setAppLanguage(tag string) error {
	tag = localeTag(tag)
	if tag != "" && !languageRe.MatchString(tag) {
		return fmt.Errorf("setLocale: %q is not a language tag such as de or pt-BR", tag)
	}
	if r.dataDir != "" {
		path := filepath.Join(r.dataDir, languageFile)
		if tag == "" {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		} else {
			if err := os.MkdirAll(r.dataDir, 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(path, []byte(tag+"\n"), 0o600); err != nil {
				return err
			}
		}
	}
	if r.env != nil {
		r.env.mu.Lock()
		r.env.app = tag
		r.env.mu.Unlock()
	}
	return nil
}

// withFirst returns langs with tag first, and without another entry for
// the same tag.
func withFirst(tag string, langs []string) []string {
	if tag == "" {
		return langs
	}
	out := []string{tag}
	for _, l := range langs {
		if !strings.EqualFold(l, tag) {
			out = append(out, l)
		}
	}
	return out
}

// appLocale is Intl's default locale with the app's language tag: tag
// itself when it names a region, else tag with the region of the phone's
// region format (en and de-DE: en-DE), as iOS and Android make an app's
// locale when the user picks a language for it.
func appLocale(tag, phone string) string {
	if tag == "" {
		return phone
	}
	if regionOf(tag) != "" {
		return tag
	}
	if r := regionOf(phone); r != "" {
		return tag + "-" + r
	}
	return tag
}

// regionOf is a tag's region subtag (DE, 419), or "".
func regionOf(tag string) string {
	parts := strings.Split(tag, "-")
	for _, p := range parts[1:] {
		if len(p) == 2 && isLetters(p) || len(p) == 3 && isDigits(p) {
			return strings.ToUpper(p)
		}
	}
	return ""
}

func isLetters(s string) bool {
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return true
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// acceptLanguage is the Accept-Language header for the languages, as a
// browser sends it: "de, en-US;q=0.9, en;q=0.8".
func acceptLanguage(langs []string) string {
	var b strings.Builder
	q := 10
	for _, l := range langs {
		if l == "" || !languageRe.MatchString(l) {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(l)
		if q < 10 {
			fmt.Fprintf(&b, ";q=0.%d", q)
		}
		if q > 1 {
			q--
		}
	}
	return b.String()
}

// languages returns navigator.languages: the app's language first, then
// the phone's; en-US when the host told none.
func (e *env) langs() []string {
	if e == nil {
		return []string{"en-US"}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	langs := e.languages
	if len(langs) == 0 {
		langs = []string{"en-US"}
	}
	return withFirst(e.app, langs)
}
