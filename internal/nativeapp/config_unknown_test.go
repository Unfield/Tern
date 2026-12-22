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

// TestLoadConfigPush reads mobile.push: true, false and an object, whose
// unknown keys are errors too.
func TestLoadConfigPush(t *testing.T) {
	for _, tc := range []struct {
		push string
		want Push
		err  string
	}{
		{`true`, Push{Enabled: true, Environment: "development", ServiceExtension: true}, ""},
		{`false`, Push{}, ""},
		{`{"environment": "production"}`, Push{Enabled: true, Environment: "production", ServiceExtension: true}, ""},
		{`{"serviceExtension": false}`, Push{Enabled: true, Environment: "development"}, ""},
		{`{"environmnt": "production"}`, Push{}, `unknown key "environmnt"`},
		{`"yes"`, Push{}, "give true"},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"bundleId": "com.example.a", "push": `+tc.push+`}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		c, err := LoadConfig(dir)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: err = %v, want %q", tc.push, err, tc.err)
			}
			continue
		}
		if err != nil || c.Push != tc.want {
			t.Errorf("%s: %+v, %v; want %+v", tc.push, c.Push, err, tc.want)
		}
	}
}

// TestLoadConfigAppearance reads mobile.appearance and mobile.tint, with
// their defaults and checks.
func TestLoadConfigAppearance(t *testing.T) {
	for _, tc := range []struct {
		mobile, appearance, tint, err string
	}{
		{`{}`, "system", "", ""},
		{`{"appearance": "dark", "tint": "#8B7CFF"}`, "dark", "#8B7CFF", ""},
		{`{"appearance": "light", "tint": "#abcd"}`, "light", "#abcd", ""},
		{`{"appearance": "night"}`, "", "", "use system, dark or light"},
		{`{"tint": "violet"}`, "", "", "mobile.tint"},
		{`{"tint": "#12345"}`, "", "", "mobile.tint"},
		{`{"navbar": "none"}`, "", "", "use visible, inline, hidden or transparent"},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": `+tc.mobile+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		c, err := LoadConfig(dir)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: err = %v", tc.mobile, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", tc.mobile, err)
		}
		if c.Navbar != "visible" {
			t.Errorf("%s: navbar %q", tc.mobile, c.Navbar)
		}
		if c.Appearance != tc.appearance || c.Tint != tc.tint {
			t.Errorf("%s: appearance %q, tint %q", tc.mobile, c.Appearance, c.Tint)
		}
	}
}
