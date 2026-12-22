package nativeapp

import (
	"bytes"
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Unfield/Tern/mobile/module"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// testImage writes a w×h PNG: a blue square with a white disc, and a
// transparent corner.
func testImage(t testing.TB, path string, w, h int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{30, 80, 200, 255}
			dx, dy := float64(x-w/2), float64(y-h/2)
			if dx*dx+dy*dy < float64(w*w)/16 {
				c = color.NRGBA{255, 255, 255, 255}
			}
			if x < w/20 && y < h/20 {
				c = color.NRGBA{}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testModules are a described secure storage and an app's module with a
// permission, Info.plist and manifest entries, as DescribeModules fills
// them.
func testModules() []NativeModule {
	return []NativeModule{
		{Import: SecureStorage, Dir: "/tern/mobile/modules/securestorage", Module: Module{Path: "github.com/Unfield/Tern"},
			Describe: module.Describe{Name: "secureStorage", IOS: module.IOS{Class: "SecureStorageModule"},
				Android: module.Android{Class: "land.tern.modules.SecureStorageModule"},
				Funcs:   []module.DescFunc{{Name: "get", Params: []string{"string"}, Result: "string | null"}}}},
		{Import: "example.com/todos/native/scanner", Dir: "/app/native/scanner", Module: Module{Path: "example.com/todos", Dir: "/app"}, Main: true,
			Describe: module.Describe{Name: "scanner",
				Permissions: []module.Permission{{Name: "bluetooth", Reason: "Finds scanners nearby.", IOS: "NSBluetoothAlwaysUsageDescription",
					Android: []string{"android.permission.BLUETOOTH_SCAN"}}},
				IOS: module.IOS{Class: "ScannerModule", Info: map[string]any{"UIBackgroundModes": []string{"bluetooth-central"}}},
				Android: module.Android{Class: "com.example.ScannerModule", Permissions: []string{"android.permission.BLUETOOTH_CONNECT"},
					Manifest: []string{`<uses-feature android:name="android.hardware.bluetooth_le" android:required="false" />`}},
				Funcs:  []module.DescFunc{{Name: "scan", Params: []string{"number"}, Result: "{ id: string; rssi?: number }[]"}},
				Events: []module.DescEvent{{Name: "found", Type: "{ id: string }"}}}},
	}
}

func testProject(t *testing.T, dev bool) *Project {
	t.Helper()
	app := t.TempDir()
	testImage(t, filepath.Join(app, "assets", "icon.png"), 1024, 1024)
	testImage(t, filepath.Join(app, "assets", "splash.png"), 400, 200)
	err := os.WriteFile(filepath.Join(app, "tern.json"), []byte(`{
		"basePath": "",
		"mobile": {"name": "My Todos", "bundleId": "com.example.todos", "props": {"a": [1, 2]},
			"version": "1.2.0", "build": "7", "orientation": "all",
			"icon": {"image": "assets/icon.png", "background": "#1e50c8"},
			"splash": {"background": "#f4f5f7", "darkBackground": "#101114", "image": "assets/splash.png", "imageWidth": 120},
			"permissions": {"camera": false, "bluetooth": "Verbindet den Scanner."},
			"modules": ["example.com/todos/native/scanner"], "push": true,
			"ios": {"sources": ["ios/Extra"], "team": "ABCDE12345", "info": {"ITSAppUsesNonExemptEncryption": false, "UIBackgroundModes": ["audio"]}},
			"android": {"permissions": ["android.permission.RECORD_AUDIO"],
				"application": ["<meta-data android:name=\"com.example.key\" android:value=\"x\" />"]}}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadConfig(app)
	if err != nil {
		t.Fatal(err)
	}
	p := &Project{Dir: t.TempDir(), Dev: dev, Config: c, AppDir: app,
		Tern:   Module{Path: "github.com/Unfield/Tern", Version: "v1.30.0", Dir: "/Users/me/go/pkg/mod/github.com/!unfield/tern@v1.30.0"},
		Mobile: MobileModule, GoVersion: "1.26.0", DevURL: "http://mac.local:8790", Modules: testModules()}
	if dev {
		p.Config = Config{Name: "Tern Dev", BundleID: "land.tern.devhost", Version: "1.0", Build: "1"}
		p.Config.IOS.DeploymentTarget = "17.0"
		p.Tern.Dir = "/Volumes/My Disk/tern"
		p.Modules = p.Modules[:1]
	}
	return p
}

// stable replaces the app's temporary directory in a generated file.
func stable(p *Project, b []byte) string {
	return strings.ReplaceAll(string(b), p.AppDir, "/app")
}

// TestGenerate checks the generated module, gomobile package and XcodeGen
// project against testdata (go test -update rewrites them).
func TestGenerate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the golden files hold slash paths; iOS projects are only generated and built on macOS")
	}
	for _, dev := range []bool{false, true} {
		p := testProject(t, dev)
		if err := p.Generate(); err != nil {
			t.Fatal(err)
		}
		kind := "release"
		if dev {
			kind = "dev"
		}
		for _, f := range []string{"go.mod", "project.yml", filepath.Join(bindPkg, bindPkg+".go")} {
			raw, err := os.ReadFile(filepath.Join(p.Dir, f))
			if err != nil {
				t.Fatal(err)
			}
			got := stable(p, raw)
			golden := filepath.Join("testdata", kind+"."+filepath.Base(f)+".golden")
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("%s %s differs from %s:\n%s", kind, f, golden, got)
			}
		}
	}
}

// TestNoExplicitModules: every project tern native generates (the app,
// the dev host, and with them each target) builds without explicit
// modules, whose dependency scan crashes Xcode 27.2's build service.
func TestNoExplicitModules(t *testing.T) {
	for _, dev := range []bool{false, true} {
		p := testProject(t, dev)
		if err := p.Generate(); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(p.Dir, "project.yml"))
		if err != nil {
			t.Fatal(err)
		}
		// Project-wide settings, before the targets: every target's.
		head, _, _ := strings.Cut(string(raw), "targets:")
		for _, want := range []string{"\nsettings:\n  base:\n", "    SWIFT_ENABLE_EXPLICIT_MODULES: NO\n", "    CLANG_ENABLE_EXPLICIT_MODULES: NO\n"} {
			if !strings.Contains(head, want) {
				t.Errorf("dev %v: the project's settings lack %q:\n%s", dev, want, head)
			}
		}
	}
}

func TestConfig(t *testing.T) {
	dir := t.TempDir()
	c, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != filepath.Base(dir) || c.Entry != "" || c.IOS.DeploymentTarget != "17.0" {
		t.Fatalf("defaults: %+v", c)
	}
	_ = os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "src", "native.js"), nil, 0o644)
	if c, _ := LoadConfig(dir); c.Entry != "src/native.js" {
		t.Fatalf("entry: %q", c.Entry)
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"server": "http://192.168.1.2:5173/"}}`), 0o644)
	if c, _ := LoadConfig(dir); c.Server != "http://192.168.1.2:5173" {
		t.Fatalf("server: %q", c.Server)
	}
	for _, bad := range []string{`{"mobile": {"bundleId": "no spaces allowed"}}`, `{"mobile": 3}`, `{"mobile": {"server": "ftp://x"}}`,
		`{"mobile": {"tabs": [{"path": "home", "title": "Home"}]}}`, `{"mobile": {"tabs": [{"path": "/"}]}}`} {
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(bad), 0o644)
		if _, err := LoadConfig(dir); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"permissions": {"location": "Zeigt, wo du bist.", "camera": false}}}`), 0o644)
	c, err = LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := &Project{Config: c, Tern: Module{Dir: "/tern"}, AppDir: dir}
	yml, manifest := genBoth(t, p)
	if !strings.Contains(yml, `NSLocationWhenInUseUsageDescription: "Zeigt, wo du bist."`) || strings.Contains(yml, "NSCameraUsageDescription") {
		t.Errorf("Info.plist's usage descriptions:\n%s", yml)
	}
	if !strings.Contains(manifest, "ACCESS_FINE_LOCATION") || strings.Contains(manifest, "CAMERA") {
		t.Errorf("manifest:\n%s", manifest)
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"permissions": {"location": false}}}`), 0o644)
	c, _ = LoadConfig(dir)
	p.Config = c
	if yml, manifest := genBoth(t, p); strings.Contains(yml, "NSLocation") || strings.Contains(manifest, "LOCATION") ||
		!strings.Contains(yml, "NSCameraUsageDescription: \""+defaultCameraReason) {
		t.Errorf("location off:\n%s\n%s", yml, manifest)
	}
	// Push: production for the App Store; notifications off leaves out
	// Android's runtime permission.
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"push": {"environment": "production"}, "permissions": {"notifications": false}}}`), 0o644)
	c, err = LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Config = c
	if yml, manifest := genBoth(t, p); !strings.Contains(yml, `aps-environment: "production"`) || !strings.Contains(yml, `TernPushEnvironment: "production"`) ||
		!strings.Contains(yml, `UIBackgroundModes: ["remote-notification"]`) || strings.Contains(manifest, "POST_NOTIFICATIONS") ||
		!strings.Contains(manifest, "TernPushReceiver") || !strings.Contains(manifest, "distributor.REGISTER") {
		t.Errorf("push in production:\n%s\n%s", yml, manifest)
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {}}`), 0o644)
	c, _ = LoadConfig(dir)
	p.Config = c
	if yml, manifest := genBoth(t, p); strings.Contains(yml, "aps-environment") || strings.Contains(manifest, "TernPushReceiver") ||
		!strings.Contains(manifest, "POST_NOTIFICATIONS") || !strings.Contains(manifest, "TernNotificationReceiver") {
		t.Errorf("without push:\n%s\n%s", yml, manifest)
	}
	for _, bad := range []string{`{"mobile": {"push": {"environment": "staging"}}}`, `{"mobile": {"push": "yes"}}`} {
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(bad), 0o644)
		if _, err := LoadConfig(dir); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"permissions": {"location": 3}}}`), 0o644)
	if _, err := LoadConfig(dir); err == nil {
		t.Error("permissions.location 3: no error")
	}
	// Deep links: the URL scheme on both, universal links' entitlement,
	// App Links' verified filter; the dev host takes the scheme only.
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"bundleId": "com.example.shelf", "scheme": "shelf", "schemes": ["com.example.shelf"], "links": ["example.com", "*.example.org"]}}`), 0o644)
	c, err = LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Config = c
	yml, manifest = genBoth(t, p)
	for _, want := range []string{`CFBundleURLTypes: [{"CFBundleURLName":"com.example.shelf","CFBundleURLSchemes":["shelf","com.example.shelf"]}]`, "com.apple.developer.associated-domains:\n          - \"applinks:example.com\"\n          - \"applinks:*.example.org\"\n          - \"webcredentials:example.com\"\n          - \"webcredentials:*.example.org\""} {
		if !strings.Contains(yml, want) {
			t.Errorf("project.yml lacks %s:\n%s", want, yml)
		}
	}
	for _, want := range []string{`android:launchMode="singleTask"`, `<data android:scheme="shelf" />`, `<data android:scheme="com.example.shelf" />`, `<intent-filter android:autoVerify="true">`, `<data android:host="example.com" />`, `<data android:host="*.example.org" />`} {
		if !strings.Contains(manifest, want) {
			t.Errorf("manifest lacks %s:\n%s", want, manifest)
		}
	}
	p.Dev = true
	if yml, manifest := genBoth(t, p); strings.Contains(yml, "associated-domains") || strings.Contains(manifest, "autoVerify") || !strings.Contains(manifest, `android:scheme="shelf"`) {
		t.Errorf("dev host:\n%s\n%s", yml, manifest)
	}
	p.Dev = false
	for _, bad := range []string{`{"mobile": {"scheme": "https"}}`, `{"mobile": {"scheme": "My App"}}`, `{"mobile": {"links": ["https://example.com"]}}`, `{"mobile": {"links": ["example.com/books"]}}`, `{"mobile": {"schemes": ["Shelf"]}}`, `{"mobile": {"scheme": "shelf", "schemes": ["shelf"]}}`, `{"mobile": {"schemes": ["a", "a"]}}`, `{"mobile": {"schemes": ["http"]}}`} {
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(bad), 0o644)
		if _, err := LoadConfig(dir); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	for name, want := range map[string]string{"My Todos": "MyTodos", "2do": "App2do", "äöü": "App", "Todo-App": "TodoApp"} {
		if got := (Config{Name: name}).ProjectName(); got != want {
			t.Errorf("ProjectName(%q) = %q, want %q", name, got, want)
		}
	}
}

// genBoth returns p's project.yml and Android manifest.
func genBoth(t *testing.T, p *Project) (string, string) {
	t.Helper()
	yml, err := p.projectYML(false, false)
	if err != nil {
		t.Fatal(err)
	}
	m, err := p.androidManifest(false)
	if err != nil {
		t.Fatal(err)
	}
	return yml, m
}

// TestDevPackageBuilds type-checks the dev host's generated package
// against this checkout of Tern.
func TestDevPackageBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a package")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	p := testProject(t, true)
	p.Tern.Dir = root
	p.Tern.Version = "v0.0.0"
	if err := p.Generate(); err != nil {
		t.Fatal(err)
	}
	// The package as part of this module, which has everything it imports.
	dir, err := os.MkdirTemp(filepath.Join(root, "internal", "nativeapp"), "gencheck")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src, err := os.ReadFile(filepath.Join(p.Dir, bindPkg, bindPkg+".go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "vet", "./"+filepath.Base(dir)).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestBuildErrorText(t *testing.T) {
	e := nodeEvent{Message: "Unexpected token", File: "src/App.svelte", Line: 4, Column: 2, Frame: "4 | <p>{</p>\n"}
	if got := e.describe(); got != "src/App.svelte:4:2\nUnexpected token\n\n4 | <p>{</p>" {
		t.Fatalf("%q", got)
	}
	var ev nodeEvent
	var w strings.Builder
	readEvents(strings.NewReader("vite says hi\n"+eventPrefix+`{"type":"built","ms":12}`+"\n"), &w, func(e nodeEvent) { ev = e })
	if ev.Type != "built" || ev.MS != 12 || w.String() != "vite says hi\n" {
		t.Fatalf("%+v %q", ev, w.String())
	}
}
