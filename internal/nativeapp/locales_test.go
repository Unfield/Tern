package nativeapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLocales: the app's languages, from src/locales or mobile.locales,
// become iOS's CFBundleLocalizations and CFBundleDevelopmentRegion with an
// .lproj folder each, and Android's locales_config; the dev host has none.
func TestLocales(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Without src/locales or mobile.locales: none.
	write("tern.json", `{"mobile": {"name": "Chat", "bundleId": "com.example.chat"}}`)
	c, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Locales) != 0 || c.DefaultLocale != "" {
		t.Fatalf("no locales: %v %q", c.Locales, c.DefaultLocale)
	}
	p := &Project{Config: c, Tern: Module{Dir: "/tern"}, AppDir: dir, Dir: t.TempDir()}
	if yml, manifest := genBoth(t, p); strings.Contains(yml, "CFBundleLocalizations") || strings.Contains(yml, localizationsDir) || strings.Contains(manifest, "localeConfig") {
		t.Errorf("an app without languages:\n%s\n%s", yml, manifest)
	}

	// src/locales, with i18n.defaultLocale.
	write("src/locales/en.json", `{"hi": "Hi"}`)
	write("src/locales/de.json", `{"hi": "Hallo"}`)
	write("src/locales/pt-BR.json", `{"hi": "Oi"}`)
	write("tern.json", `{"i18n": {"defaultLocale": "de"}, "mobile": {"name": "Chat \"Plus\"", "bundleId": "com.example.chat"}}`)
	c, err = LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Locales, ",") != "de,en,pt-BR" || c.DefaultLocale != "de" {
		t.Fatalf("src/locales: %v %q", c.Locales, c.DefaultLocale)
	}
	p.Config = c
	yml, manifest := genBoth(t, p)
	for _, want := range []string{`CFBundleDevelopmentRegion: "de"`, `CFBundleLocalizations: ["de","en","pt-BR"]`, "- path: Localizations\n        buildPhase: resources"} {
		if !strings.Contains(yml, want) {
			t.Errorf("project.yml lacks %s:\n%s", want, yml)
		}
	}
	if !strings.Contains(manifest, `android:localeConfig="@xml/locales_config"`) || !strings.Contains(manifest, "|locale|layoutDirection") {
		t.Errorf("manifest:\n%s", manifest)
	}
	if err := p.iosLocalizations(); err != nil {
		t.Fatal(err)
	}
	for _, l := range c.Locales {
		b, err := os.ReadFile(filepath.Join(p.Dir, localizationsDir, l+".lproj", "InfoPlist.strings"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"CFBundleDisplayName" = "Chat \"Plus\"";`) {
			t.Errorf("%s.lproj: %s", l, b)
		}
	}
	lc := p.localeConfig()
	for _, want := range []string{`<locale android:name="de" />`, `<locale android:name="en" />`, `<locale android:name="pt-BR" />`, "<locale-config xmlns:android"} {
		if !strings.Contains(lc, want) {
			t.Errorf("locales_config lacks %s:\n%s", want, lc)
		}
	}
	if err := p.androidRes(p.Dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(p.Dir, "res", "xml", "locales_config.xml")); err != nil || string(b) != lc {
		t.Errorf("res/xml/locales_config.xml: %v\n%s", err, b)
	}

	// Without i18n.defaultLocale, src/locales' default: en.
	write("tern.json", `{"mobile": {"name": "Chat", "bundleId": "com.example.chat"}}`)
	if c, _ := LoadConfig(dir); c.DefaultLocale != "en" {
		t.Errorf("default %q, want en", c.DefaultLocale)
	}

	// mobile.locales, for an app with i18n of its own: its first is the
	// default; a language that goes away loses its .lproj folder.
	write("tern.json", `{"mobile": {"name": "Chat", "bundleId": "com.example.chat", "locales": ["fr", "de"]}}`)
	c, err = LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Locales, ",") != "fr,de" || c.DefaultLocale != "fr" {
		t.Fatalf("mobile.locales: %v %q", c.Locales, c.DefaultLocale)
	}
	p.Config = c
	if err := p.iosLocalizations(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.Dir, localizationsDir, "en.lproj")); !os.IsNotExist(err) {
		t.Errorf("en.lproj is left: %v", err)
	}

	// The dev host serves every app: no languages of one.
	p.Dev = true
	if yml, manifest := genBoth(t, p); strings.Contains(yml, "CFBundleLocalizations") || strings.Contains(manifest, "localeConfig") {
		t.Errorf("dev host:\n%s\n%s", yml, manifest)
	}

	for _, bad := range []string{`{"mobile": {"locales": ["de_DE"]}}`, `{"mobile": {"locales": ["de", "DE"]}}`, `{"mobile": {"locales": ["english"]}}`, `{"mobile": {"locales": "de"}}`} {
		write("tern.json", bad)
		if _, err := LoadConfig(dir); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

// TestNavbarConfig: mobile.navbar takes inline, a bar with a small title.
func TestNavbarConfig(t *testing.T) {
	dir := t.TempDir()
	for v, ok := range map[string]bool{"visible": true, "inline": true, "hidden": true, "transparent": true, "large": false} {
		if err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"navbar": "`+v+`"}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		c, err := LoadConfig(dir)
		if (err == nil) != ok {
			t.Errorf("navbar %q: %v", v, err)
		}
		if ok && c.Navbar != v {
			t.Errorf("navbar %q read as %q", v, c.Navbar)
		}
	}
}
