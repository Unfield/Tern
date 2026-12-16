package nativeapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// findings formats findings one per line, for matching.
func findings(fs []Finding) string {
	var b strings.Builder
	for _, f := range fs {
		b.WriteString(f.String() + "\n")
	}
	return b.String()
}

func TestStoreChecks(t *testing.T) {
	p := testProject(t, false)
	app := p.AppDir
	// The app uses geolocation and the camera, which tern.json turns off.
	_ = os.MkdirAll(filepath.Join(app, "src"), 0o755)
	_ = os.WriteFile(filepath.Join(app, "src", "App.svelte"), []byte(`<script>navigator.geolocation.getCurrentPosition(show)</script>
<input type="file" accept="image/*" capture="environment">`), 0o644)
	// Its own Swift reads the disk's free space, undeclared.
	_ = os.MkdirAll(filepath.Join(app, "ios", "Extra"), 0o755)
	_ = os.WriteFile(filepath.Join(app, "ios", "Extra", "Disk.swift"), []byte(`let v = try url.resourceValues(forKeys: [.volumeAvailableCapacityKey]).volumeAvailableCapacity`), 0o644)
	p.Config.Permissions["location"] = Permission{Off: true}
	p.Config.Server = "http://192.168.1.2:5173"
	p.Config.IOS.Info["NSMicrophoneUsageDescription"] = " "
	p.Config.IOS.Info["NSAppTransportSecurity"] = map[string]any{"NSAllowsArbitraryLoads": true}
	delete(p.Config.IOS.Info, "ITSAppUsesNonExemptEncryption")
	if err := p.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	// The last store build had the same build number.
	out := t.TempDir()
	arch := filepath.Join(out, "Todos.xcarchive")
	_ = os.MkdirAll(arch, 0o755)
	info, _ := encodePlist(map[string]any{"ApplicationProperties": map[string]any{"CFBundleIdentifier": "com.example.todos",
		"CFBundleShortVersionString": "1.2.0", "CFBundleVersion": "7"}})
	_ = os.WriteFile(filepath.Join(arch, "Info.plist"), info, 0o644)

	got := findings(p.storeChecks(false, true, doctorEnv{method: "app-store-connect", out: out}))
	for _, want := range []string{
		"error bundle-id: com.example.todos: the stores don't take com.example identifiers",
		"error permissions: the app uses location (navigator.geolocation), but mobile.permissions turns it off",
		"error permissions: the app uses camera (<input capture> or getUserMedia), but mobile.permissions turns it off",
		"error ios permissions: mobile.ios.info.NSMicrophoneUsageDescription is empty",
		"error ios push: mobile.push is APNs' development environment, but app-store-connect builds",
		"error ios privacy: " + filepath.Join("ios", "Extra", "Disk.swift") + " uses NSPrivacyAccessedAPICategoryDiskSpace",
		"warning ios permissions: mobile.permissions.location is false, but Tern's iOS host links the API",
		"warning ios ats: NSAllowsArbitraryLoads turns App Transport Security off",
		"warning ios version: the last store build (Todos.xcarchive) is 1.2.0 (7) too",
		"warning ats: mobile.server is plain HTTP",
		"info ios encryption:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.LastIndex(got, "\nerror ") > strings.Index(got, "\nwarning ") || strings.LastIndex(got, "\nwarning ") > strings.Index(got, "\ninfo ") {
		t.Errorf("not by level:\n%s", got)
	}
	// Declared, and the push for production: those go.
	p.Config.IOS.Privacy.AccessedAPIs = map[string][]string{"NSPrivacyAccessedAPICategoryDiskSpace": {"E174.1"}}
	p.Config.Push.Environment = "production"
	got = findings(p.storeChecks(false, true, doctorEnv{method: "app-store-connect"}))
	if strings.Contains(got, "ios privacy") || strings.Contains(got, "ios push") {
		t.Errorf("after the fixes:\n%s", got)
	}
	// Development builds may use APNs' sandbox.
	p.Config.Push.Environment = "development"
	if got := findings(p.storeChecks(false, true, doctorEnv{method: "debugging"})); strings.Contains(got, "ios push") {
		t.Errorf("development:\n%s", got)
	}
}

func TestStoreChecksAndroid(t *testing.T) {
	p := testProject(t, false)
	p.Android = true
	p.Config.BundleID = "land.example.todos"
	if err := p.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	signedBundle(t, out, true) // versionCode 7, as tern.json's build
	got := findings(p.storeChecks(true, false, doctorEnv{out: out}))
	if !strings.Contains(got, "warning android version: the last store build (Todos.aab) has versionCode 7; this one has 7") {
		t.Errorf("version:\n%s", got)
	}
	if strings.Contains(got, "error") {
		t.Errorf("errors:\n%s", got)
	}
	// A debuggable manifest and a missing icon.
	m := filepath.Join(p.Dir, "AndroidManifest.xml")
	b, _ := os.ReadFile(m)
	_ = os.WriteFile(m, []byte(strings.Replace(string(b), "<application", `<application android:debuggable="true"`, 1)), 0o644)
	_ = os.Remove(filepath.Join(p.Dir, "res", "mipmap-xxhdpi", "ic_launcher.png"))
	p.Config.Build, p.Config.Android.VersionCode = "8", 0
	got = findings(p.storeChecks(true, false, doctorEnv{out: out}))
	for _, want := range []string{`error android debug: the manifest has android:debuggable="true"`, "error android icon: mipmap-xxhdpi: missing"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "android version") {
		t.Errorf("versionCode 8 after 7:\n%s", got)
	}
	// No icon at all.
	p.Config.Icon.Image = ""
	if got := findings(p.storeChecks(true, true, doctorEnv{})); !strings.Contains(got, "error ios icon: no app icon") ||
		!strings.Contains(got, "warning android icon: no app icon") {
		t.Errorf("no icon:\n%s", got)
	}
}

func TestIconChecks(t *testing.T) {
	p := testProject(t, false)
	if err := p.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	if got := findings(p.storeChecks(false, true, doctorEnv{})); strings.Contains(got, "icon") {
		t.Errorf("generated icons:\n%s", got)
	}
	// A transparent App Store icon, and one of the wrong size.
	set := filepath.Join(p.Dir, "Assets.xcassets", "AppIcon.appiconset")
	testImage(t, filepath.Join(set, "icon-1024.png"), 1024, 1024)
	testImage(t, filepath.Join(set, "icon-120.png"), 100, 100)
	got := findings(p.storeChecks(false, true, doctorEnv{}))
	for _, want := range []string{"ios-marketing 1024pt@1x: icon-1024.png has transparency", "iphone 60pt@2x: 100×100 pixels, not 120×120"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestBuildNumber(t *testing.T) {
	c := Config{Build: "3"}
	if err := c.setBuildNumber("42"); err != nil || c.Build != "42" || c.VersionCode() != 42 {
		t.Errorf("42: %+v %v", c, err)
	}
	if err := c.setBuildNumber("1.2"); err != nil || c.Build != "1.2" || c.VersionCode() != 42 {
		t.Errorf("1.2: %+v %v", c, err)
	}
	if err := c.setBuildNumber("x"); err == nil {
		t.Error("x: no error")
	}
}
