package nativeapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConfigErrors: each mistake in tern.json's mobile section is an error
// that names the key.
func TestConfigErrors(t *testing.T) {
	dir := t.TempDir()
	testImage(t, filepath.Join(dir, "small.png"), 256, 256)
	for bad, want := range map[string]string{
		`{"mobile": {"version": "1.0-beta"}}`:                        "mobile.version",
		`{"mobile": {"build": "x"}}`:                                 "mobile.build",
		`{"mobile": {"build": "1.2"}}`:                               "android.versionCode",
		`{"mobile": {"orientation": "sideways"}}`:                    "mobile.orientation",
		`{"mobile": {"dir": "right"}}`:                               "mobile.dir",
		`{"mobile": {"icon": "small.png"}}`:                          "mobile.icon",
		`{"mobile": {"icon": 3}}`:                                    "give a path",
		`{"mobile": {"icon": {"image": "", "background": "blue"}}}`:  "mobile.icon.background",
		`{"mobile": {"splash": {"background": "#12345"}}}`:           "mobile.splash.background",
		`{"mobile": {"splash": {"image": "nope.png"}}}`:              "mobile.splash.image",
		`{"mobile": {"permissions": {"my-perm": "x"}}}`:              "mobile.permissions",
		`{"mobile": {"modules": ["./native/battery"]}}`:              "mobile.modules[0]",
		`{"mobile": {"ios": {"info": {"CFBundleIdentifier": "x"}}}}`: "use mobile.bundleId",
		`{"mobile": {"android": {"permissions": ["CAMERA"]}}}`:       "android.permission.RECORD_AUDIO",
		`{"mobile": {"android": {"manifest": ["<uses-feature"]}}}`:   "mobile.android.manifest[0]",
		`{"mobile": {"android": {"application": ["plain text"]}}}`:   "mobile.android.application[0]",
		`{"mobile": {"android": {"applicationId": "com.2do.app"}}}`:  "mobile.android.applicationId",
		`{"mobile": {"bundleId": "com.example.2do"}}`:                "set mobile.android.applicationId",
		`{"mobile": {"name": 3}}`:                                    "mobile.name",
		`{"mobile": {"ios": {"deploymentTarget": "16.4"}}}`:          "needs iOS 17.0 or newer",
		`{"mobile": {"ios": {"deploymentTarget": "iOS 18"}}}`:        "mobile.ios.deploymentTarget",
	} {
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(bad), 0o644)
		_, err := LoadConfig(dir)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want an error with %q", bad, err, want)
		}
	}
	// Backwards compatible: what tern.json had before stays valid.
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"name": "Todos", "bundleId": "land.tern.spike.nativetodo",
		"version": "1.0", "build": "1", "permissions": {"location": "x", "camera": false}, "ios": {"sources": ["ios"]}, "android": {"sources": ["android"]}}}`), 0o644)
	c, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Orientation != "portrait" || c.VersionCode() != 1 || c.Splash.ImageWidth != 200 {
		t.Errorf("defaults: %+v", c)
	}
	// A string icon is its image.
	testImage(t, filepath.Join(dir, "icon.png"), 1024, 1024)
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"icon": "icon.png", "android": {"versionCode": 12}, "build": "1.2"}}`), 0o644)
	if c, err := LoadConfig(dir); err != nil || c.Icon.Image != "icon.png" || c.VersionCode() != 12 {
		t.Errorf("icon %+v, versionCode %d: %v", c.Icon, c.VersionCode(), err)
	}
	// A deployment target above the floor raises it.
	for _, v := range []string{"17", "17.0", "17.4", "18.2", "26"} {
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"ios": {"deploymentTarget": "`+v+`"}}}`), 0o644)
		if c, err := LoadConfig(dir); err != nil || c.IOS.DeploymentTarget != v {
			t.Errorf("deploymentTarget %s: %q, %v", v, c.IOS.DeploymentTarget, err)
		}
	}
}

// TestPermissions: modules add permissions; tern.json can change their
// reasons or turn them off, and an unknown one lists the known.
func TestPermissions(t *testing.T) {
	p := testProject(t, false)
	gs, err := p.grants()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, g := range gs {
		names = append(names, g.Name+"="+g.Reason)
	}
	if got := strings.Join(names, ","); got != "location="+defaultLocationReason+",notifications="+defaultNotificationsReason+",bluetooth=Verbindet den Scanner." {
		t.Errorf("grants: %s", got)
	}
	p.Config.Permissions["nfc"] = Permission{Reason: "x"}
	_, err = p.grants()
	if err == nil || !strings.Contains(err.Error(), "no permission nfc; the app's are bluetooth, camera, location, microphone, notifications") {
		t.Errorf("unknown permission: %v", err)
	}
}

// TestModuleTypes: the modules' TypeScript types augment
// @ternkit/tern/device's NativeModules.
func TestModuleTypes(t *testing.T) {
	got := moduleTypes(testModules())
	for _, want := range []string{
		"declare module '@ternkit/tern/device' {",
		"secureStorage: NativeModuleBase<{  }> & {",
		"get(arg1: string): Promise<string | null>;",
		"scanner: NativeModuleBase<{ found: { id: string } }> & {",
		"scan(arg1: number): Promise<{ id: string; rssi?: number }[]>;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("types lack %q:\n%s", want, got)
		}
	}
}

// TestResolveModules resolves native-todo's modules: secure storage and
// biometrics, in Tern, and its own battery module, in the app's module.
func TestResolveModules(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go list")
	}
	app, _ := filepath.Abs("../../examples/native-todo")
	c, err := LoadConfig(app)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := ResolveModules(app, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 5 || ms[0].Import != SecureStorage || !strings.HasSuffix(ms[0].Dir, filepath.Join("mobile", "modules", "securestorage")) || ms[1].Import != Biometrics || ms[2].Import != AuthSession || ms[3].Import != QRScanner {
		t.Fatalf("modules: %+v", ms)
	}
	if ms[4].Import != "nativetodo/native/battery" || !ms[4].Main || ms[4].Module.Dir != app {
		t.Fatalf("the app's module: %+v", ms[4])
	}
	p := &Project{Tern: Module{Path: "github.com/Unfield/Tern"}, Modules: ms}
	if r := p.moduleRequires(); len(r) != 1 || r[0].Path != "nativetodo" || r[0].Version != "v0.0.0" || r[0].Dir != app {
		t.Fatalf("requires: %+v", r)
	}
	c.Modules = append(c.Modules, "nativetodo/native/nothere")
	if _, err := ResolveModules(app, c); err == nil || !strings.Contains(err.Error(), "nativetodo/native/nothere") {
		t.Errorf("a missing package: %v", err)
	}
}
