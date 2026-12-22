package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestAppLanguage: the "language" call makes a tag the app's language:
// first in navigator.languages, Intl's default locale with the phone's
// region, kept in the data directory for the next launch; "" goes back to
// the phone's.
func TestAppLanguage(t *testing.T) {
	dir := t.TempDir()
	r := newRuntime(nil, "", nil)
	r.dataDir = dir
	r.env = &env{languages: []string{"en-US", "de-DE"}, locale: "en-DE"}
	env := func(v any) (langs []string, locale string) {
		t.Helper()
		var e struct {
			Languages []string `json:"languages"`
			Locale    string   `json:"locale"`
		}
		if err := json.Unmarshal([]byte(v.(string)), &e); err != nil {
			t.Fatal(err)
		}
		return e.Languages, e.Locale
	}
	v, err := r.call([]any{"language", "de"})
	if err != nil {
		t.Fatal(err)
	}
	if langs, locale := env(v); len(langs) != 3 || langs[0] != "de" || langs[1] != "en-US" || locale != "de-DE" {
		t.Fatalf("after de: %v %q", langs, locale)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, languageFile)); string(b) != "de\n" {
		t.Fatalf("kept %q", b)
	}
	// The next launch reads it.
	if got := readAppLanguage(dir); got != "de" {
		t.Fatalf("readAppLanguage %q", got)
	}
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, DataDir: dir, Languages: []string{"ar", "en"}, Dir: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if langs, _ := env(a.rt.env.json()); langs[0] != "de" {
		t.Fatalf("next launch: %v", langs)
	}
	if a.opts.rtl() {
		t.Fatal("mobile.dir auto follows the phone's Arabic, not the app's German")
	}
	// A tag with a region is the locale itself.
	v, _ = r.call([]any{"language", "pt_BR"})
	if langs, locale := env(v); langs[0] != "pt-BR" || locale != "pt-BR" {
		t.Fatalf("after pt_BR: %v %q", langs, locale)
	}
	if _, err := r.call([]any{"language", "not a tag"}); err == nil {
		t.Fatal("a bad tag")
	}
	v, _ = r.call([]any{"language", ""})
	if langs, locale := env(v); len(langs) != 2 || langs[0] != "en-US" || locale != "en-DE" {
		t.Fatalf("back to the phone's: %v %q", langs, locale)
	}
	if _, err := os.Stat(filepath.Join(dir, languageFile)); !os.IsNotExist(err) {
		t.Fatalf("still kept: %v", err)
	}
}

func TestAppLocale(t *testing.T) {
	for _, c := range [][3]string{
		{"", "de-DE", "de-DE"},
		{"de", "en-US", "de-US"},
		{"en", "de-DE", "en-DE"},
		{"en-GB", "de-DE", "en-GB"},
		{"zh-Hant", "zh-TW", "zh-Hant-TW"},
		{"es", "es-419", "es-419"},
		{"fr", "", "fr"},
	} {
		if got := appLocale(c[0], c[1]); got != c[2] {
			t.Errorf("appLocale(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestAcceptLanguage(t *testing.T) {
	if got := acceptLanguage([]string{"de", "en-US", "en"}); got != "de, en-US;q=0.9, en;q=0.8" {
		t.Fatalf("got %q", got)
	}
	if got := acceptLanguage(nil); got != "" {
		t.Fatalf("none: %q", got)
	}
}

// TestFetchAcceptLanguage: page data and fetch ask the server for the
// app's language first.
func TestFetchAcceptLanguage(t *testing.T) {
	got := make(chan string, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		got <- req.Header.Get("Accept-Language")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	r := newRuntime(srv.Client(), srv.URL, func() {})
	r.env = &env{languages: []string{"en-US"}, app: "de"}
	if err := r.request(httpRequest{ID: 1, URL: srv.URL + "/x", Method: "GET"}); err != nil {
		t.Fatal(err)
	}
	select {
	case h := <-got:
		if h != "de, en-US;q=0.9" {
			t.Fatalf("fetch Accept-Language %q", h)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no request")
	}
}
