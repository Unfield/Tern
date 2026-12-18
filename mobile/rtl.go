package mobile

import (
	"strings"

	"golang.org/x/net/html"
)

// Right-to-left apps. The layout mirrors what dir="rtl" (or CSS
// direction: rtl) lays out (internal/layout's rtl.go); the host mirrors
// its own chrome, the navigation and tab bars and the back gesture, when
// a dir patch says the app is right to left: when the top screen's <html>
// or <body> has dir="rtl". tern.json's mobile.dir sets every screen's
// <html> dir, from the phone's language with auto; the app can change it
// with document.documentElement.dir.

// rtlLanguages are the languages written right to left, as the primary
// subtags of BCP 47 tags.
var rtlLanguages = map[string]bool{
	"ar": true, "arc": true, "ckb": true, "dv": true, "fa": true, "he": true, "iw": true, "khw": true,
	"ks": true, "ps": true, "sd": true, "syr": true, "ug": true, "ur": true, "yi": true,
}

// rtlLanguage reports whether the language tag is written right to left.
func rtlLanguage(tag string) bool {
	lang, rest, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(tag, "_", "-")), "-")
	if strings.Contains("-"+rest+"-", "-arab-") || strings.Contains("-"+rest+"-", "-hebr-") {
		return true
	}
	if strings.Contains("-"+rest+"-", "-latn-") || strings.Contains("-"+rest+"-", "-cyrl-") {
		return false
	}
	return rtlLanguages[lang]
}

// rtl reports whether screens are right to left unless the app says
// otherwise.
func (o Options) rtl() bool {
	switch o.Dir {
	case "rtl":
		return true
	case "auto":
		return len(o.Languages) > 0 && rtlLanguage(o.Languages[0])
	}
	return false
}

// direction is the top screen's direction, as its <html> or <body>'s dir
// says: ltr or rtl.
func (a *App) direction() string {
	if len(a.order) == 0 {
		return ""
	}
	sc := a.screens[a.order[len(a.order)-1]]
	if sc == nil {
		return ""
	}
	d := ""
	if v, ok := attr(sc.root, "dir"); ok {
		d = strings.ToLower(v)
	}
	for c := sc.root.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "body" {
			if v, ok := attr(c, "dir"); ok && (v == "rtl" || v == "ltr") {
				d = v
			}
		}
	}
	if d == "rtl" {
		return "rtl"
	}
	return "ltr"
}
