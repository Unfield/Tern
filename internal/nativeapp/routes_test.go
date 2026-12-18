package nativeapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeApp(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckServer(t *testing.T) {
	offline := writeApp(t, map[string]string{
		"src/routes/+page.svelte":                  "",
		"src/routes/notes/id.param/+page.svelte":   "",
		"src/routes/notes/id.param/page.server.go": "package note\n\nimport \"github.com/Unfield/Tern/kit\"\n\nvar Access = kit.Public\n",
		"src/routes/api/ping/server.go":            "package ping\n\nimport \"github.com/Unfield/Tern/kit\"\n\nvar Access = kit.Public\n\nfunc GET(ctx *kit.Ctx) error { return nil }\n",
	})
	if pages, err := serverPages(offline); err != nil || len(pages) != 0 {
		t.Fatalf("an app of device pages: %v %v", pages, err)
	}
	if err := checkServer(offline, Config{}); err != nil {
		t.Fatal(err)
	}

	online := writeApp(t, map[string]string{
		"src/routes/+page.svelte":                    "",
		"src/routes/feed/+page.svelte":               "",
		"src/routes/feed/page.server.go":             "package feed\n\nimport \"github.com/Unfield/Tern/kit\"\n\nvar Access = kit.Public\n\nfunc Load(ctx *kit.Ctx) (struct{}, error) { return struct{}{}, nil }\n",
		"src/routes/app.group/access.go":             "package app\n\nimport \"github.com/Unfield/Tern/kit\"\n\nvar Access = kit.SignedIn\n",
		"src/routes/app.group/settings/+page.svelte": "",
	})
	err := checkServer(online, Config{})
	if err == nil || !strings.Contains(err.Error(), "these pages /feed, /settings load data") {
		t.Fatalf("pages that need the server: %v", err)
	}
	if err := checkServer(online, Config{Server: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := checkServer(t.TempDir(), Config{}); err != nil {
		t.Fatalf("no pages: %v", err)
	}
}
