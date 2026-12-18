package nativeapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigUnknownKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"name": "Shelf", "bundleIdentifier": "com.example.shelf", "ios": {"team": "ABCDE12345"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadConfig(dir)
	if err == nil || !strings.Contains(err.Error(), `unknown key "bundleIdentifier"`) {
		t.Fatalf("err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"ios": {"teem": "ABCDE12345"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(dir); err == nil || !strings.Contains(err.Error(), `"teem"`) {
		t.Fatalf("nested: err = %v", err)
	}
}
