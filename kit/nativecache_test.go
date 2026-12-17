package kit_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Unfield/Tern/kit"
)

// TestNativeCacheHeader: page data says Tern-Native-Cache: no-store only
// when the route asked for no-store itself, with const CacheControl or
// a load's SetHeader; kit's default no-store for data doesn't count.
func TestNativeCacheHeader(t *testing.T) {
	type data struct {
		N int `json:"n"`
	}
	plain := func(*kit.Ctx) (data, error) { return data{1}, nil }
	header := func(c *kit.Ctx) (data, error) {
		c.SetHeader("Cache-Control", "no-store")
		return data{2}, nil
	}
	m := &kit.Manifest{AppHTML: `<html><head>%tern.head%</head><body>%tern.body%</body></html>`, Routes: []kit.RouteDef{
		{ID: "/", Page: &kit.PageDef{Load: kit.LoadOf(plain)}},
		{ID: "/secret", Page: &kit.PageDef{Load: kit.LoadOf(plain)}, CacheControl: "private, no-store"},
		{ID: "/public", Page: &kit.PageDef{Load: kit.LoadOf(plain)}, CacheControl: "public, max-age=60"},
		{ID: "/load", Page: &kit.PageDef{Load: kit.LoadOf(header)}},
	}}
	app, err := kit.New(m, kit.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	for path, want := range map[string]string{"/": "", "/secret": "no-store", "/public": "", "/load": "no-store"} {
		req := httptest.NewRequest(http.MethodGet, path+"/__data.json", nil)
		if path == "/" {
			req = httptest.NewRequest(http.MethodGet, "/__data.json", nil)
		}
		req.Header.Set("Accept", "application/json")
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		if got := rec.Header().Get("Tern-Native-Cache"); got != want {
			t.Errorf("%s: Tern-Native-Cache %q, want %q (Cache-Control %q)", path, got, want, rec.Header().Get("Cache-Control"))
		}
	}
}
