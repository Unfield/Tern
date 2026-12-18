package nativeapp

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestGenerateAndroid checks the Android manifest against testdata (go
// test -update rewrites it), and that an Android project has no XcodeGen
// project.
func TestGenerateAndroid(t *testing.T) {
	for _, dev := range []bool{false, true} {
		p := testProject(t, dev)
		p.Android = true
		if !dev {
			p.Config.Server = "http://127.0.0.1:5173"
		}
		if err := p.Generate(); err != nil {
			t.Fatal(err)
		}
		kind := "release"
		if dev {
			kind = "dev"
		}
		if _, err := os.Stat(filepath.Join(p.Dir, "project.yml")); err == nil {
			t.Errorf("%s: an Android project has a project.yml", kind)
		}
		raw, err := os.ReadFile(filepath.Join(p.Dir, "AndroidManifest.xml"))
		if err != nil {
			t.Fatal(err)
		}
		got := stable(p, raw)
		golden := filepath.Join("testdata", kind+".AndroidManifest.xml.golden")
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
			t.Errorf("%s manifest differs from %s:\n%s", kind, golden, got)
		}
	}
}

func TestAndroidManifestEscapes(t *testing.T) {
	p := testProject(t, false)
	p.Config.Name = `Tom & Jerry's "Todos"`
	p.Config.Server = "https://example.com"
	m, err := p.androidManifest(false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m, `android:label="Tom &amp; Jerry&#39;s &#34;Todos&#34;"`) {
		t.Errorf("label not escaped:\n%s", m)
	}
	if !strings.Contains(m, `android:usesCleartextTraffic="false"`) {
		t.Errorf("an https server allows plain HTTP:\n%s", m)
	}
}

func TestAndroidExactAlarms(t *testing.T) {
	const (
		schedule = `<uses-permission android:name="android.permission.SCHEDULE_EXACT_ALARM" />`
		use      = `<uses-permission android:name="android.permission.USE_EXACT_ALARM" />`
		before13 = `<uses-permission android:name="android.permission.SCHEDULE_EXACT_ALARM" android:maxSdkVersion="32" />`
		boot     = `<uses-permission android:name="android.permission.RECEIVE_BOOT_COMPLETED" />`
	)
	for _, c := range []struct {
		exact  string
		off    bool // mobile.permissions.notifications: false
		has    []string
		hasNot []string
	}{
		{"schedule", false, []string{schedule, boot}, []string{use}},
		{"use", false, []string{use, before13, boot}, []string{schedule}},
		{"none", false, []string{boot}, []string{"permission.SCHEDULE_EXACT_ALARM", "permission.USE_EXACT_ALARM"}},
		{"schedule", true, nil, []string{"permission.SCHEDULE_EXACT_ALARM", "permission.USE_EXACT_ALARM", "permission.RECEIVE_BOOT_COMPLETED"}},
	} {
		p := testProject(t, false)
		p.Config.Android.ExactAlarms = c.exact
		if c.off {
			p.Config.Permissions = map[string]Permission{"notifications": {Off: true}}
		}
		m, err := p.androidManifest(false)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range c.has {
			if !strings.Contains(m, s) {
				t.Errorf("exactAlarms %q (notifications off: %t): no %s", c.exact, c.off, s)
			}
		}
		for _, s := range c.hasNot {
			if strings.Contains(m, s) {
				t.Errorf("exactAlarms %q (notifications off: %t): has %s", c.exact, c.off, s)
			}
		}
	}

	app := t.TempDir()
	if err := os.WriteFile(filepath.Join(app, "tern.json"), []byte(`{"mobile": {"name": "A", "bundleId": "com.example.a", "android": {"exactAlarms": "always"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(app); err == nil || !strings.Contains(err.Error(), "exactAlarms") {
		t.Errorf("exactAlarms always: err %v", err)
	}
}

func TestApplicationID(t *testing.T) {
	for in, want := range map[string]string{
		"land.tern.spike.nativetodo": "land.tern.spike.nativetodo",
		"com.example.my-app":         "com.example.my_app",
	} {
		if got := (Config{BundleID: in}).ApplicationID(); got != want {
			t.Errorf("ApplicationID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAndroidConfig(t *testing.T) {
	app := t.TempDir()
	err := os.WriteFile(filepath.Join(app, "tern.json"), []byte(`{"mobile": {"name": "A", "bundleId": "com.example.a",
		"android": {"sources": ["android", "more/Extra.java"]}}}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadConfig(app)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"android", "more/Extra.java"}; !reflect.DeepEqual(c.Android.Sources, want) {
		t.Errorf("android sources: %v, want %v", c.Android.Sources, want)
	}
}

func TestVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		less bool
	}{
		{"9.0.0", "27.1.12297006", true},
		{"27.1.12297006", "9.0.0", false},
		{"android-36", "android-36.1", true},
		{"android-36.1", "android-37.0", true},
		{"36.1.0", "37.0.0", true},
		{"37.0.0", "37.0.0", false},
	} {
		if got := versionLess(c.a, c.b); got != c.less {
			t.Errorf("versionLess(%q, %q) = %t", c.a, c.b, got)
		}
	}
	for name, want := range map[string]int{"android-30": 30, "android-36.1": 36, "android-TiramisuPrivacySandbox": 0} {
		if got := apiLevel(name); got != want {
			t.Errorf("apiLevel(%q) = %d, want %d", name, got, want)
		}
	}
	dir := t.TempDir()
	for _, d := range []string{"30.0.3", "37.0.0", "36.1.0", "38.0.0-rc1"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Only directories ok accepts: here, not the release candidate.
	got := newest(dir, func(p string) bool { return !strings.Contains(p, "rc") })
	if filepath.Base(got) != "37.0.0" {
		t.Errorf("newest = %q", got)
	}
	if newest(filepath.Join(dir, "missing"), isDir) != "" {
		t.Error("newest in a missing directory")
	}
}

func TestParseADBDevices(t *testing.T) {
	out := "List of devices attached\nemulator-5554\tdevice\n0A1B2C\tunauthorized\nemulator-5556\toffline\nR5CT\tdevice\n\n"
	if got, want := parseADBDevices(out), []string{"emulator-5554", "R5CT"}; !reflect.DeepEqual(got, want) {
		t.Errorf("devices: %v, want %v", got, want)
	}
	if got := parseADBDevices("List of devices attached\n\n"); len(got) != 0 {
		t.Errorf("no devices: %v", got)
	}
}

func TestDeviceURL(t *testing.T) {
	var forwarded []int
	forward := func(port int) error {
		forwarded = append(forwarded, port)
		return nil
	}
	for _, c := range []struct {
		in       string
		emulator bool
		want     string
		port     int
	}{
		{"http://127.0.0.1:5173", true, "http://10.0.2.2:5173", 0},
		{"http://localhost:5173/app", true, "http://10.0.2.2:5173/app", 0},
		{"http://localhost", true, "http://10.0.2.2:80", 0},
		{"https://example.com", true, "https://example.com", 0},
		{"http://192.168.1.4:5173", true, "http://192.168.1.4:5173", 0},
		{"http://127.0.0.1:5173", false, "http://127.0.0.1:5173", 5173},
		{"https://example.com", false, "https://example.com", 0},
	} {
		forwarded = nil
		got, err := deviceURL(c.in, c.emulator, forward)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("deviceURL(%q, %t) = %q, want %q", c.in, c.emulator, got, c.want)
		}
		if c.port != 0 && !reflect.DeepEqual(forwarded, []int{c.port}) || c.port == 0 && len(forwarded) != 0 {
			t.Errorf("deviceURL(%q, %t) forwarded %v", c.in, c.emulator, forwarded)
		}
	}
}

func TestHostOS(t *testing.T) {
	if goos := hostOS(Target{Android: true}); goos != "android" {
		t.Errorf("android: %s", goos)
	}
	if goos := hostOS(Target{}); goos != "ios" {
		t.Errorf("ios: %s", goos)
	}
}

// TestNDKWithSpace checks that an NDK in a folder with a space reaches
// gomobile by a path without one: gomobile puts the NDK's clang in CC,
// which the go command splits at spaces.
func TestNDKWithSpace(t *testing.T) {
	if strings.Contains(os.TempDir(), " ") {
		t.Skip("the temporary directory has a space")
	}
	ndk := filepath.Join(t.TempDir(), "Data 1TB", "Android", "sdk", "ndk", "27.1.12297006")
	if err := os.MkdirAll(filepath.Join(ndk, "toolchains"), 0o755); err != nil {
		t.Fatal(err)
	}
	sdk := &AndroidSDK{Home: filepath.Dir(filepath.Dir(ndk)), NDK: ndk, JavaHome: "/jdk"}
	var got string
	for _, kv := range sdk.env() {
		if v, ok := strings.CutPrefix(kv, "ANDROID_NDK_HOME="); ok {
			got = v
		}
	}
	if got == "" || strings.ContainsAny(got, " \t") {
		t.Fatalf("ANDROID_NDK_HOME = %q, want a path without spaces", got)
	}
	t.Cleanup(func() { _ = os.Remove(got) })
	if _, err := os.Stat(filepath.Join(got, "toolchains")); err != nil {
		t.Errorf("%s doesn't lead to the NDK: %v", got, err)
	}
	// Twice: the link is kept.
	again, err := spaceFree(ndk, "tern-ndk-")
	if err != nil || again != got {
		t.Errorf("spaceFree again = %q, %v; want %q", again, err, got)
	}
	// A path without spaces is used as it is.
	if p, _ := spaceFree("/opt/android/ndk", "tern-ndk-"); p != "/opt/android/ndk" {
		t.Errorf("spaceFree = %q", p)
	}
}

// TestAppearanceOutputs: mobile.appearance dark or light is in the
// Info.plist (UIUserInterfaceStyle) and the Android manifest, and dark
// starts Android's window dark; system adds nothing.
func TestAppearanceOutputs(t *testing.T) {
	for _, tc := range []struct{ appearance, plist, meta string }{
		{"dark", "Dark", `<meta-data android:name="land.tern.appearance" android:value="dark" />`},
		{"light", "Light", `<meta-data android:name="land.tern.appearance" android:value="light" />`},
		{"system", "", ""},
	} {
		p := testProject(t, false)
		p.Config.Appearance = tc.appearance
		info, err := p.info(false)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := info.vals["UIUserInterfaceStyle"].(string); got != tc.plist {
			t.Errorf("%s: UIUserInterfaceStyle %q", tc.appearance, got)
		}
		m, err := p.androidManifest(false)
		if err != nil {
			t.Fatal(err)
		}
		if tc.meta != "" && !strings.Contains(m, tc.meta) || tc.meta == "" && strings.Contains(m, "land.tern.appearance") {
			t.Errorf("%s: manifest:\n%s", tc.appearance, m)
		}
		dir := t.TempDir()
		if err := p.androidRes(dir); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "res", "values", "themes.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if dark := strings.Contains(string(b), `parent="@android:style/Theme.DeviceDefault.NoActionBar"`); dark != (tc.appearance == "dark") {
			t.Errorf("%s: theme:\n%s", tc.appearance, b)
		}
	}
}

// TestTintTheme: mobile.tint is the accent of the Android theme and of
// the host's dialog and menu themes, in both schemes; without a tint the
// theme keeps the platform's.
func TestTintTheme(t *testing.T) {
	for _, tint := range []string{"#8b7cff", ""} {
		p := testProject(t, false)
		p.Config.Tint = tint
		dir := t.TempDir()
		if err := p.androidRes(dir); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"values", "values-v31"} {
			b, err := os.ReadFile(filepath.Join(dir, "res", f, "themes.xml"))
			if err != nil {
				t.Fatal(err)
			}
			s := string(b)
			accent := strings.Contains(s, `<item name="android:colorAccent">#FF8B7CFF</item>`)
			if accent != (tint != "") {
				t.Errorf("tint %q, %s:\n%s", tint, f, s)
			}
			if f == "values" {
				for _, style := range []string{"TernDialog", "TernDialogDark", "TernThemed", "TernThemedDark"} {
					if strings.Contains(s, `<style name="`+style+`"`) != (tint != "") {
						t.Errorf("tint %q: style %s:\n%s", tint, style, s)
					}
				}
			}
		}
	}
}
