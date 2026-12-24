package i18n

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestUsedKeysExist checks that every tb('tern.…') key in the client
// package's source is in builtin.json, so no component shows a raw key.
// TestBuiltinTranslations checks each locale has every key of builtin.json.
func TestUsedKeysExist(t *testing.T) {
	_, here, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(here), "..", "..", "packages", "tern", "src")
	if _, err := os.Stat(src); err != nil {
		t.Skip("no packages/tern/src")
	}
	key := regexp.MustCompile(`\btb\(\s*'(tern\.[A-Za-z0-9_.]+)'`)
	seen := 0
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !(strings.HasSuffix(path, ".svelte") || strings.HasSuffix(path, ".ts")) {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range key.FindAllSubmatch(b, -1) {
			seen++
			if _, ok := Builtin[string(m[1])]; !ok {
				rel, _ := filepath.Rel(src, path)
				t.Errorf("%s uses %s, which builtin.json lacks", rel, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("found no tb() calls")
	}
}
