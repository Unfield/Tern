package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackAssets(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "client")
	for name, data := range map[string]string{
		"a.js": "a", "a.js.gz": "gz", "a.js.br": "br",
		"b.png":               "png",
		"docs/index.html":     "html",
		"docs/index.html.gz":  "gz",
		".vite/manifest.json": "{}", ".vite/manifest.json.gz": "gz",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte(data), 0o644)
	}
	restore, err := packAssets(dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"a.js": false, "docs/index.html": false, "b.png": true, "a.js.gz": true, ".vite/manifest.json": true} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); (err == nil) != want {
			t.Errorf("%s present = %v, want %v", name, err == nil, want)
		}
	}
	list, _ := os.ReadFile(filepath.Join(dir, ".vite", "tern-packed.txt"))
	if string(list) != "a.js\ndocs/index.html\n" {
		t.Errorf("list %q", list)
	}
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "docs", "index.html")); string(b) != "html" {
		t.Errorf("not restored: %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, ".vite", "tern-packed.txt")); err == nil {
		t.Error("the list is left behind")
	}
	if _, err := os.Stat(dir + "-raw"); err == nil {
		t.Error("the files' place aside is left behind")
	}
}
