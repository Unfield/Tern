package nativeapp

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/settings"
)

// golden compares got with testdata/name (go test -update rewrites it).
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs:\n%s", path, got)
	}
}

func TestPlistRoundTrip(t *testing.T) {
	when := time.Date(2027, 12, 3, 17, 50, 16, 0, time.UTC)
	in := map[string]any{"a": "x < y & z", "b": true, "c": 42, "d": []any{"p", false}, "e": map[string]any{"f": []byte{1, 2, 3}}, "g": when}
	b, err := encodePlist(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := decodePlist(b)
	if err != nil {
		t.Fatal(err)
	}
	m := out.(map[string]any)
	if m["a"] != "x < y & z" || m["b"] != true || m["c"] != 42 || m["d"].([]any)[1] != false ||
		!bytes.Equal(m["e"].(map[string]any)["f"].([]byte), []byte{1, 2, 3}) || !m["g"].(time.Time).Equal(when) {
		t.Fatalf("round trip: %#v\n%s", m, b)
	}
}

// TestPrivacyManifest checks PrivacyInfo.xcprivacy: Tern's APIs, a
// module's and the app's, merged and sorted, and the app's data types.
func TestPrivacyManifest(t *testing.T) {
	p := testProject(t, false)
	p.Modules[1].Describe.IOS.PrivacyAPIs = map[string][]string{"NSPrivacyAccessedAPICategoryDiskSpace": {"E174.1"}, "NSPrivacyAccessedAPICategoryUserDefaults": {"1C8F.1"}}
	p.Config.IOS.Privacy = Privacy{
		AccessedAPIs: map[string][]string{"NSPrivacyAccessedAPICategoryUserDefaults": {"CA92.1"}},
		CollectedDataTypes: []map[string]any{{"NSPrivacyCollectedDataType": "NSPrivacyCollectedDataTypeEmailAddress",
			"NSPrivacyCollectedDataTypeLinked": true, "NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []any{"NSPrivacyCollectedDataTypePurposeAppFunctionality"}}},
	}
	b, err := p.privacyManifest()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "PrivacyInfo.xcprivacy.golden", b)
	if err := p.Generate(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.Dir, PrivacyManifest)); err != nil {
		t.Fatal("Generate wrote no privacy manifest:", err)
	}
	dev := testProject(t, true)
	if err := dev.Generate(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dev.Dir, PrivacyManifest)); err == nil {
		t.Error("the dev host got a privacy manifest")
	}
	for _, bad := range []string{
		`{"mobile": {"ios": {"privacy": {"accessedAPIs": {"UserDefaults": ["CA92.1"]}}}}}`,
		`{"mobile": {"ios": {"privacy": {"accessedAPIs": {"NSPrivacyAccessedAPICategoryUserDefaults": ["because"]}}}}}`,
		`{"mobile": {"ios": {"privacy": {"collectedDataTypes": [{"linked": true}]}}}}`,
	} {
		dir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(bad), 0o644)
		if _, err := LoadConfig(dir); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	if got := privacyUses("let d = UserDefaults.standard; let t = ProcessInfo.processInfo.systemUptime"); strings.Join(got, ",") !=
		"NSPrivacyAccessedAPICategorySystemBootTime,NSPrivacyAccessedAPICategoryUserDefaults" {
		t.Errorf("privacyUses: %v", got)
	}
}

func TestExportMethod(t *testing.T) {
	for in, want := range map[string]string{"": "app-store-connect", "app-store": "app-store-connect", "ad-hoc": "release-testing",
		"development": "debugging", "enterprise": "enterprise", "release-testing": "release-testing"} {
		if got, err := ExportMethod(in); err != nil || got != want {
			t.Errorf("ExportMethod(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ExportMethod("testflight"); err == nil {
		t.Error("testflight: no error")
	}
}

// Identities and profiles for the signing checks.
const (
	distHash = "1111111111111111111111111111111111111111"
	devHash  = "2222222222222222222222222222222222222222"
	idHash   = "3333333333333333333333333333333333333333"
)

func testIdentities() []Identity {
	return []Identity{
		{Hash: distHash, Name: "Apple Distribution: Jane Doe (ABCDE12345)", Team: "ABCDE12345", Expires: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Hash: devHash, Name: "Apple Development: Jane Doe (QWERTY1234)", Team: "ABCDE12345", Expires: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Hash: idHash, Name: "Developer ID Application: Jane Doe (ABCDE12345)", Team: "ABCDE12345"},
	}
}

func testProfiles() []*Profile {
	exp := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	return []*Profile{
		{UUID: "AAAA-STORE", Name: "Todos App Store", Team: "ABCDE12345", AppID: "ABCDE12345.com.example.todos", Kind: "app-store",
			Expires: exp, Certs: []string{distHash}, Entitlements: map[string]any{"aps-environment": "production"}},
		{UUID: "BBBB-DEV", Name: "iOS Team Provisioning Profile: *", Team: "ABCDE12345", AppID: "ABCDE12345.*", Kind: "development",
			Expires: exp, Certs: []string{devHash}, Entitlements: map[string]any{"get-task-allow": true}},
		{UUID: "CCCC-OLD", Name: "Todos Ad Hoc", Team: "ABCDE12345", AppID: "ABCDE12345.com.example.todos", Kind: "ad-hoc",
			Expires: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), Certs: []string{distHash}},
	}
}

func testSigningEnv(ids []Identity, profiles []*Profile) signingEnv {
	return signingEnv{
		identities: func() ([]Identity, error) { return ids, nil },
		profiles:   func() []*Profile { return profiles },
		readFile:   func(string) (*Profile, error) { return profiles[0], nil },
		now:        time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
	}
}

func TestCheckIOSSigning(t *testing.T) {
	c := Config{BundleID: "com.example.todos"}
	env := testSigningEnv(testIdentities(), testProfiles())

	// Manual: the distribution identity and the App Store profile.
	s, err := checkIOSSigning(c, IOSRelease{Identity: "Apple Distribution: Jane Doe (ABCDE12345)", Profile: "AAAA-STORE"}, "", env)
	if err != nil {
		t.Fatal(err)
	}
	if s.Team != "ABCDE12345" || s.Profile.UUID != "AAAA-STORE" || s.Method != "app-store-connect" {
		t.Fatalf("manual: %+v", s)
	}
	opts, err := s.ExportOptions(c)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "ExportOptions.manual.plist.golden", opts)
	if args := strings.Join(s.archiveArgs("Todos", "/out/Todos.xcarchive", "/d"), " "); !strings.Contains(args, "CODE_SIGN_STYLE=Manual") ||
		!strings.Contains(args, "PROVISIONING_PROFILE_SPECIFIER=AAAA-STORE") || !strings.Contains(args, "ENABLE_BITCODE=NO") ||
		!strings.Contains(args, "DEBUG_INFORMATION_FORMAT=dwarf-with-dsym") || strings.Contains(args, "allowProvisioningUpdates") {
		t.Errorf("manual archive: %s", args)
	}

	// Automatic, development: the wildcard development profile does.
	s, err = checkIOSSigning(c, IOSRelease{Method: "development"}, "ABCDE12345", env)
	if err != nil {
		t.Fatal(err)
	}
	opts, err = s.ExportOptions(c)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "ExportOptions.automatic.plist.golden", opts)

	// The errors say what is there.
	for _, tc := range []struct {
		name string
		c    Config
		r    IOSRelease
		team string
		env  signingEnv
		want []string
	}{
		{"no team", c, IOSRelease{}, "", env, []string{"needs a team"}},
		{"identity alone", c, IOSRelease{Identity: "x"}, "", env, []string{"both -identity and -profile"}},
		{"unknown identity", c, IOSRelease{Identity: "Apple Distribution: Bob", Profile: "AAAA-STORE"}, "", env,
			[]string{`no codesigning identity "Apple Distribution: Bob"`, "Apple Development: Jane Doe (QWERTY1234) (team ABCDE12345)"}},
		{"development identity for the store", c, IOSRelease{Identity: devHash, Profile: "AAAA-STORE"}, "", env, []string{"is a development identity", "needs a distribution one"}},
		{"unknown profile", c, IOSRelease{Identity: distHash, Profile: "nope"}, "", env, []string{`no provisioning profile "nope"`, "Todos App Store (AAAA-STORE, app-store"}},
		{"expired profile", c, IOSRelease{Method: "ad-hoc", Identity: distHash, Profile: "CCCC-OLD"}, "", env, []string{"expired on 2020-01-01"}},
		{"profile kind", c, IOSRelease{Method: "ad-hoc", Identity: distHash, Profile: "AAAA-STORE"}, "", env, []string{"is a app-store profile", "needs an ad-hoc one"}},
		{"other bundle", Config{BundleID: "com.other.app"}, IOSRelease{Identity: distHash, Profile: "AAAA-STORE"}, "", env, []string{"is for ABCDE12345.com.example.todos"}},
		{"push without entitlement", Config{BundleID: "com.example.todos", Push: Push{Enabled: true, Environment: "production"}},
			IOSRelease{Method: "development", Identity: devHash, Profile: "BBBB-DEV"}, "", env, []string{"no push entitlement"}},
		{"no distribution certificate", c, IOSRelease{}, "ABCDE12345", testSigningEnv(testIdentities()[1:], testProfiles()),
			[]string{"no distribution certificate of team ABCDE12345", "Developer ID Application"}},
		{"no store profile", c, IOSRelease{}, "ABCDE12345", testSigningEnv(testIdentities(), testProfiles()[1:]),
			[]string{"needs an app-store profile", "-allow-provisioning-updates", "iOS Team Provisioning Profile: *"}},
		{"empty keychain", c, IOSRelease{}, "ABCDE12345", testSigningEnv(nil, nil), []string{"no codesigning identities"}},
	} {
		_, err := checkIOSSigning(tc.c, tc.r, tc.team, tc.env)
		if err == nil {
			t.Errorf("%s: no error", tc.name)
			continue
		}
		for _, w := range tc.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q lacks %q", tc.name, err, w)
			}
		}
	}

	// Unsigned needs nothing; provisioning updates skip the profile check.
	if s, err := checkIOSSigning(c, IOSRelease{Unsigned: true}, "", testSigningEnv(nil, nil)); err != nil || !s.Unsigned ||
		!strings.Contains(strings.Join(s.archiveArgs("T", "a", "d"), " "), "CODE_SIGNING_ALLOWED=NO") {
		t.Errorf("unsigned: %+v %v", s, err)
	}
	s, err = checkIOSSigning(c, IOSRelease{ProvisioningUpdates: true}, "ABCDE12345", testSigningEnv(testIdentities(), nil))
	if err != nil || !strings.Contains(strings.Join(s.archiveArgs("T", "a", "d"), " "), "-allowProvisioningUpdates") {
		t.Errorf("provisioning updates: %v", err)
	}
}

// TestCheckIOSSigningExtension signs an app with push, whose
// notification service extension needs its own profile.
func TestCheckIOSSigningExtension(t *testing.T) {
	c := Config{BundleID: "com.example.todos", Push: Push{Enabled: true, Environment: "production", ServiceExtension: true}}
	exp := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	ext := &Profile{UUID: "DDDD-EXT", Name: "Todos Service App Store", Team: "ABCDE12345", AppID: "ABCDE12345.com.example.todos.NotificationService",
		Kind: "app-store", Expires: exp, Certs: []string{distHash}}
	devPush := &Profile{UUID: "EEEE-DEV", Name: "Todos Development", Team: "ABCDE12345", AppID: "ABCDE12345.com.example.todos",
		Kind: "development", Expires: exp, Certs: []string{devHash}, Entitlements: map[string]any{"aps-environment": "development"}}
	env := testSigningEnv(testIdentities(), append(testProfiles(), ext, devPush))
	dist := "Apple Distribution: Jane Doe (ABCDE12345)"

	if _, err := checkIOSSigning(c, IOSRelease{Identity: dist, Profile: "AAAA-STORE"}, "", env); err == nil ||
		!strings.Contains(err.Error(), "-extension-profile") || !strings.Contains(err.Error(), "com.example.todos.NotificationService") {
		t.Errorf("no extension profile: %v", err)
	}
	if _, err := checkIOSSigning(c, IOSRelease{Identity: dist, Profile: "AAAA-STORE", ExtensionProfile: "AAAA-STORE"}, "", env); err == nil ||
		!strings.Contains(err.Error(), "notification service extension: profile Todos App Store is for ABCDE12345.com.example.todos") {
		t.Errorf("the app's profile for the extension: %v", err)
	}
	if _, err := checkIOSSigning(Config{BundleID: "com.example.todos"}, IOSRelease{Identity: dist, Profile: "AAAA-STORE", ExtensionProfile: "DDDD-EXT"}, "", env); err == nil {
		t.Error("-extension-profile without the extension: no error")
	}
	s, err := checkIOSSigning(c, IOSRelease{Identity: dist, Profile: "AAAA-STORE", ExtensionProfile: "DDDD-EXT"}, "", env)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(s.archiveArgs("Todos", "a", "d"), " ")
	if !strings.Contains(args, "TERN_APP_PROFILE=AAAA-STORE") || !strings.Contains(args, "TERN_EXTENSION_PROFILE=DDDD-EXT") ||
		strings.Contains(args, "PROVISIONING_PROFILE_SPECIFIER") {
		t.Errorf("manual archive with the extension: %s", args)
	}
	opts, err := s.ExportOptions(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(opts), "<key>com.example.todos.NotificationService</key>") || !strings.Contains(string(opts), "<string>DDDD-EXT</string>") {
		t.Errorf("export options without the extension's profile:\n%s", opts)
	}

	// Automatic: the extension needs a store profile too.
	if _, err := checkIOSSigning(c, IOSRelease{}, "ABCDE12345", testSigningEnv(testIdentities(), append(testProfiles(), devPush))); err == nil ||
		!strings.Contains(err.Error(), "notification service extension") || !strings.Contains(err.Error(), "com.example.todos.NotificationService") {
		t.Errorf("automatic without the extension's profile: %v", err)
	}
	if _, err := checkIOSSigning(c, IOSRelease{}, "ABCDE12345", env); err != nil {
		t.Errorf("automatic: %v", err)
	}
	// Without the extension, only the app's profile.
	off := c
	off.Push.ServiceExtension = false
	if _, err := checkIOSSigning(off, IOSRelease{}, "ABCDE12345", testSigningEnv(testIdentities(), append(testProfiles(), devPush))); err != nil {
		t.Errorf("serviceExtension false: %v", err)
	}
}

func TestParseProfile(t *testing.T) {
	der := []byte("not really a certificate")
	b, err := encodePlist(map[string]any{
		"UUID": "AAAA", "Name": "Todos Dev", "TeamIdentifier": []any{"ABCDE12345"},
		"ExpirationDate":        time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		"DeveloperCertificates": []any{der},
		"ProvisionedDevices":    []any{"00008130-0001"},
		"Entitlements":          map[string]any{"application-identifier": "ABCDE12345.com.example.*", "get-task-allow": true, "aps-environment": "development"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseProfile(b)
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != "development" || p.Team != "ABCDE12345" || len(p.Certs) != 1 || len(p.Certs[0]) != 40 ||
		!p.Matches("com.example.todos") || p.Matches("com.other.todos") || p.Expires.Year() != 2027 {
		t.Fatalf("%+v", p)
	}
	ids := parseIdentities(`  1) ` + distHash + ` "Apple Distribution: Jane Doe (ABCDE12345)"
  2) ` + devHash + ` "Apple Development: Jane Doe (QWERTY1234)"
     2 valid identities found`)
	if len(ids) != 2 || ids[0].Kind() != "distribution" || ids[1].Kind() != "development" || ids[1].Hash != devHash {
		t.Fatalf("identities: %+v", ids)
	}
}

// protoManifest is a proto-format manifest, as aapt2 --proto-format
// writes it: <manifest package versionCode versionName><application
// debuggable/></manifest>.
func protoManifest(pkg, code, name string, debuggable bool) []byte {
	attr := func(n, v string) []byte { return pbBytes(pbBytes(nil, 2, []byte(n)), 3, []byte(v)) }
	app := pbBytes(nil, 3, []byte("application"))
	if debuggable {
		app = pbBytes(app, 4, attr("debuggable", "true"))
	}
	el := pbBytes(nil, 3, []byte("manifest"))
	el = pbBytes(el, 4, attr("package", pkg))
	el = pbBytes(el, 4, attr("versionCode", code))
	el = pbBytes(el, 4, attr("versionName", name))
	el = pbBytes(el, 5, pbBytes(nil, 1, app))
	return pbBytes(nil, 1, el)
}

func writeZip(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, name := range sortedKeys(files) {
		fw, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write(files[name])
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestAAB checks the bundle's layout, its protobuf files and that
// ReadBundle reads it back.
func TestAAB(t *testing.T) {
	dir := t.TempDir()
	proto := filepath.Join(dir, "proto.apk")
	writeZip(t, proto, map[string][]byte{
		"AndroidManifest.xml":                   protoManifest("com.example.todos", "7", "1.2.0", false),
		"resources.pb":                          []byte("table"),
		"res/mipmap-xxxhdpi-v4/ic_launcher.png": []byte("png"),
		"res/drawable/launch.xml":               []byte("xml"),
	})
	dex := filepath.Join(dir, "classes.dex")
	lib := filepath.Join(dir, "libgojni.so")
	_ = os.WriteFile(dex, []byte("dex"), 0o644)
	_ = os.WriteFile(lib, []byte("elf"), 0o644)
	aab := filepath.Join(dir, "Todos.aab")
	if err := writeAAB(aab, proto, []string{dex}, map[string]string{"arm64-v8a": lib}, nil); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(aab)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	content := map[string][]byte{}
	for _, f := range r.File {
		names = append(names, f.Name)
		rc, _ := f.Open()
		var b bytes.Buffer
		_, _ = b.ReadFrom(rc)
		_ = rc.Close()
		content[f.Name] = b.Bytes()
	}
	_ = r.Close()
	want := "BundleConfig.pb base/manifest/AndroidManifest.xml base/res/drawable/launch.xml base/res/mipmap-xxxhdpi-v4/ic_launcher.png base/resources.pb base/dex/classes.dex base/lib/arm64-v8a/libgojni.so base/native.pb"
	if got := strings.Join(names, " "); got != want {
		t.Fatalf("entries:\n%s\nwant\n%s", got, want)
	}
	// BundleConfig{bundletool{version: "1.18.1"}}; NativeLibraries{directory{path, targeting{abi{alias: ARM64_V8A}}}}.
	if !bytes.Equal(content["BundleConfig.pb"], []byte("\x0a\x08\x12\x061.18.1")) {
		t.Errorf("BundleConfig.pb: % x", content["BundleConfig.pb"])
	}
	if !bytes.Equal(content["base/native.pb"], []byte("\x0a\x15\x0a\x0dlib/arm64-v8a\x12\x04\x0a\x02\x08\x03")) {
		t.Errorf("native.pb: % x", content["base/native.pb"])
	}
	info, err := ReadBundle(aab)
	if err != nil {
		t.Fatal(err)
	}
	if info.Package != "com.example.todos" || info.VersionCode != 7 || info.VersionName != "1.2.0" || info.Signed || info.Debuggable ||
		strings.Join(info.ABIs, ",") != "arm64-v8a" {
		t.Fatalf("%+v", info)
	}
	// Not a bundle: an APK.
	writeZip(t, filepath.Join(dir, "x.apk"), map[string][]byte{"AndroidManifest.xml": nil})
	if _, err := ReadBundle(filepath.Join(dir, "x.apk")); err == nil || !strings.Contains(err.Error(), "BundleConfig.pb") {
		t.Errorf("an APK: %v", err)
	}
	if err := writeAAB(filepath.Join(dir, "bad.aab"), filepath.Join(dir, "x.apk"), []string{dex}, map[string]string{"mips": lib}, nil); err == nil {
		t.Error("an unknown ABI: no error")
	}
}

// TestAABWithSDK links a manifest with the Android SDK's aapt2 in proto
// format, bundles it, signs it with a keystore made with keytool and
// checks it with ReadBundle and jarsigner's verification. It needs the
// SDK and a JDK.
func TestAABWithSDK(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Android SDK's tools")
	}
	if runtime.GOOS == "windows" {
		t.Skip("the Android release build runs on macOS and Linux")
	}
	sdk, err := FindAndroidSDK()
	if err != nil {
		t.Skip("no Android SDK:", err)
	}
	dir := t.TempDir()
	p := testProject(t, false)
	p.Android, p.Dir = true, filepath.Join(dir, "project")
	if err := p.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	tools := &Tools{Log: os.Stderr}
	b := &androidBuild{work: dir, res: filepath.Join(dir, "res.zip")}
	if err := tools.runEnv(sdk.env(), dir, sdk.Tool("aapt2"), "compile", "--dir", filepath.Join(p.Dir, "res"), "-o", b.res); err != nil {
		t.Fatal(err)
	}
	proto := filepath.Join(dir, "proto.apk")
	if err := tools.link(p, sdk, b, true, proto); err != nil {
		t.Fatal(err)
	}
	dex, lib := filepath.Join(dir, "classes.dex"), filepath.Join(dir, "libgojni.so")
	_ = os.WriteFile(dex, []byte("dex"), 0o644)
	_ = os.WriteFile(lib, []byte("elf"), 0o644)
	aab := filepath.Join(dir, "Todos.aab")
	if err := writeAAB(aab, proto, []string{dex}, map[string]string{"arm64-v8a": lib}, nil); err != nil {
		t.Fatal(err)
	}
	pass := settings.Secret("test-only-" + strings.Repeat("x", 8))
	ks := filepath.Join(dir, "keys", "upload.p12")
	if err := GenerateKeystore(sdk, KeystoreOptions{Path: ks, Password: pass}); err != nil {
		t.Fatal(err)
	}
	if err := GenerateKeystore(sdk, KeystoreOptions{Path: ks, Password: pass}); err == nil || !strings.Contains(err.Error(), "doesn't overwrite") {
		t.Errorf("a second keystore at the same path: %v", err)
	}
	s := AndroidSigning{Keystore: ks, Alias: "upload", StorePassword: pass, KeyPassword: pass}
	if err := tools.CheckKeystore(sdk, s); err != nil {
		t.Fatal(err)
	}
	wrong := s
	wrong.StorePassword = "wrong-password"
	if err := tools.CheckKeystore(sdk, wrong); err == nil || strings.Contains(err.Error(), "wrong-password") {
		t.Errorf("a wrong password: %v", err)
	}
	noAlias := s
	noAlias.Alias = "release"
	if err := tools.CheckKeystore(sdk, noAlias); err == nil || !strings.Contains(err.Error(), `no key "release"`) {
		t.Errorf("a wrong alias: %v", err)
	}
	if err := tools.signAAB(sdk, s, aab); err != nil {
		t.Fatal(err)
	}
	info, err := ReadBundle(aab)
	if err != nil {
		t.Fatal(err)
	}
	if info.Package != "com.example.todos" || info.VersionCode != 7 || info.VersionName != "1.2.0" || !info.Signed {
		t.Fatalf("%+v", info)
	}
	if err := tools.runEnv(sdk.env(), dir, filepath.Join(sdk.JavaHome, "bin", "jarsigner"), "-verify", "-strict", aab); err != nil &&
		!strings.Contains(err.Error(), "self-signed") {
		t.Fatal(err)
	}
}

func TestAndroidSigningSettings(t *testing.T) {
	dir := t.TempDir()
	ks := filepath.Join(dir, "upload.p12")
	_ = os.WriteFile(ks, []byte("ks"), 0o600)
	env := map[string]string{"TERN_ANDROID_KEYSTORE": ks, "TERN_ANDROID_KEYSTORE_PASSWORD": "hunter2-secret"}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	s, err := LoadAndroidSigning(lookup, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Alias != "upload" || s.KeyPassword.Reveal() != "hunter2-secret" {
		t.Fatalf("%+v", s)
	}
	for _, shown := range []string{fmtValue(s), fmtValue(&s)} {
		if strings.Contains(shown, "hunter2") {
			t.Errorf("the password shows: %s", shown)
		}
	}
	if !strings.Contains(strings.Join(s.env(nil), " "), envStorePass+"=hunter2-secret") {
		t.Error("the tools' environment lacks the password")
	}
	if s, _ := LoadAndroidSigning(lookup, ks, "release"); s.Alias != "release" {
		t.Errorf("-key-alias: %q", s.Alias)
	}
	delete(env, "TERN_ANDROID_KEYSTORE_PASSWORD")
	if _, err := LoadAndroidSigning(lookup, "", ""); err == nil || !strings.Contains(err.Error(), "TERN_ANDROID_KEYSTORE_PASSWORD") {
		t.Errorf("no password: %v", err)
	}
	delete(env, "TERN_ANDROID_KEYSTORE")
	if _, err := LoadAndroidSigning(lookup, "", ""); err == nil || !strings.Contains(err.Error(), "tern native keystore") {
		t.Errorf("no keystore: %v", err)
	}
	if _, err := LoadAndroidSigning(lookup, filepath.Join(dir, "missing.p12"), ""); err == nil || !strings.Contains(err.Error(), "doesn't exist") {
		t.Errorf("a missing keystore: %v", err)
	}
}

// writeELF writes a minimal 64-bit ELF with one LOAD segment aligned to
// align.
func writeELF(t *testing.T, path string, align uint64) {
	t.Helper()
	var b bytes.Buffer
	ident := [16]byte{0x7f, 'E', 'L', 'F', 2, 1, 1}
	b.Write(ident[:])
	le := binary.LittleEndian
	_ = binary.Write(&b, le, struct {
		Type, Machine                                        uint16
		Version                                              uint32
		Entry, Phoff, Shoff                                  uint64
		Flags                                                uint32
		Ehsize, Phentsize, Phnum, Shentsize, Shnum, Shstrndx uint16
	}{Type: 3, Machine: 183, Version: 1, Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: 1})
	_ = binary.Write(&b, le, struct {
		Type, Flags                             uint32
		Off, Vaddr, Paddr, Filesz, Memsz, Align uint64
	}{Type: 1, Flags: 5, Filesz: 120, Memsz: 120, Align: align})
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseBinaryChecks(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib.so")
	writeELF(t, lib, 0x4000)
	if err := CheckPageSize(lib); err != nil {
		t.Error(err)
	}
	writeELF(t, lib, 0x1000)
	if err := CheckPageSize(lib); err == nil || !strings.Contains(err.Error(), "16 KB") {
		t.Errorf("4 KB pages: %v", err)
	}
	bin := filepath.Join(dir, "App")
	_ = os.WriteFile(bin, []byte("\x00github.com/Unfield/Tern/mobile.(*Bridge).Start\x00"), 0o644)
	if err := CheckNoDevCode(bin); err != nil {
		t.Error(err)
	}
	_ = os.WriteFile(bin, []byte("\x00modernc.org/quickjs.(*VM).Eval\x00"), 0o644)
	if err := CheckNoDevCode(bin); err == nil || !strings.Contains(err.Error(), "quickjs") {
		t.Errorf("QuickJS: %v", err)
	}
}

// fmtValue formats v as %v and %+v do.
func fmtValue(v any) string { return fmt.Sprintf("%v %+v %#v", v, v, v) }
