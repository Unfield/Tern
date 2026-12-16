package nativeapp

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

func testProject(t *testing.T, dev bool) *Project {
	t.Helper()
	app := t.TempDir()
	err := os.WriteFile(filepath.Join(app, "tern.json"), []byte(`{
		"basePath": "",
		"mobile": {"name": "My Todos", "bundleId": "com.example.todos", "props": {"a": [1, 2]},
			"ios": {"sources": ["ios/Extra"], "team": "ABCDE12345"}}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadConfig(app)
	if err != nil {
		t.Fatal(err)
	}
	p := &Project{Dir: t.TempDir(), Dev: dev, Config: c, AppDir: "/app",
		Tern:   Module{Path: "github.com/Unfield/Tern", Version: "v1.30.0", Dir: "/Users/me/go/pkg/mod/github.com/!unfield/tern@v1.30.0"},
		Mobile: MobileModule, GoVersion: "1.26.0", DevURL: "http://mac.local:8790"}
	if dev {
		p.Config = Config{Name: "Tern Dev", BundleID: "land.tern.devhost", Version: "1.0", Build: "1"}
		p.Config.IOS.DeploymentTarget = "17.0"
		p.Tern.Dir = "/Volumes/My Disk/tern"
	}
	return p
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
			got, err := os.ReadFile(filepath.Join(p.Dir, f))
			if err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", kind+"."+filepath.Base(f)+".golden")
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Errorf("%s %s differs from %s:\n%s", kind, f, golden, got)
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
	yml, manifest := p.projectYML(), p.androidManifest()
	if !strings.Contains(yml, `NSLocationWhenInUseUsageDescription: "Zeigt, wo du bist."`) || strings.Contains(yml, "NSCameraUsageDescription") {
		t.Errorf("Info.plist's usage descriptions:\n%s", yml)
	}
	if !strings.Contains(manifest, "ACCESS_FINE_LOCATION") || strings.Contains(manifest, "CAMERA") {
		t.Errorf("manifest:\n%s", manifest)
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"permissions": {"location": false}}}`), 0o644)
	c, _ = LoadConfig(dir)
	p.Config = c
	if yml, manifest := p.projectYML(), p.androidManifest(); strings.Contains(yml, "NSLocation") || strings.Contains(manifest, "LOCATION") ||
		!strings.Contains(yml, "NSCameraUsageDescription: \""+defaultCameraReason) {
		t.Errorf("location off:\n%s\n%s", yml, manifest)
	}
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"permissions": {"location": 3}}}`), 0o644)
	if _, err := LoadConfig(dir); err == nil {
		t.Error("permissions.location 3: no error")
	}
	for name, want := range map[string]string{"My Todos": "MyTodos", "2do": "App2do", "äöü": "App", "Todo-App": "TodoApp"} {
		if got := (Config{Name: name}).ProjectName(); got != want {
			t.Errorf("ProjectName(%q) = %q, want %q", name, got, want)
		}
	}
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
