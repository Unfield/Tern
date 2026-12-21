package nativeapp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Unfield/Tern/mobile/module"
)

// TestBinaryConfig: mobile.ios.frameworks and mobile.android.libraries
// take a path or {"url", "sha256"}; each mistake is an error that names
// the entry.
func TestBinaryConfig(t *testing.T) {
	dir := t.TempDir()
	sum := strings.Repeat("ab", 32)
	ok := `{"mobile": {"ios": {"frameworks": ["libs/A.xcframework", {"url": "https://example.com/B.xcframework.zip", "sha256": "` + sum + `", "swift": ["b.swift"]}]},
		"android": {"libraries": ["libs/a.aar", "libs/b.jar", {"path": "libs/c.aar"}]}}}`
	_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(ok), 0o644)
	c, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.IOS.Frameworks) != 2 || c.IOS.Frameworks[1].SHA256 != sum || c.IOS.Frameworks[1].Swift[0] != "b.swift" || len(c.Android.Libraries) != 3 || c.Android.Libraries[2].Path != "libs/c.aar" {
		t.Fatalf("parsed: %+v %+v", c.IOS.Frameworks, c.Android.Libraries)
	}
	for bad, want := range map[string]string{
		`{"mobile": {"ios": {"frameworks": ["libs/A.framework"]}}}`:                                           "mobile.ios.frameworks[0]: path \"libs/A.framework\": give a .xcframework",
		`{"mobile": {"ios": {"frameworks": ["/abs/A.xcframework"]}}}`:                                         "give a path relative",
		`{"mobile": {"ios": {"frameworks": [{"path": "A.xcframework", "url": "https://x/a.zip"}]}}}`:          "not both",
		`{"mobile": {"ios": {"frameworks": [{"url": "http://example.com/a.zip", "sha256": "` + sum + `"}]}}}`: "give an https URL",
		`{"mobile": {"ios": {"frameworks": [{"url": "https://example.com/a.zip", "sha256": "abc"}]}}}`:        "64 hex digits",
		`{"mobile": {"ios": {"frameworks": [{"url": "https://example.com/a.zip"}]}}}`:                         "64 hex digits",
		`{"mobile": {"ios": {"frameworks": [{"path": "A.xcframework", "sha": "x"}]}}}`:                        "unknown key \"sha\"",
		`{"mobile": {"ios": {"frameworks": [{"path": "A.xcframework", "swift": ["../x.h"]}]}}}`:               "Swift file",
		`{"mobile": {"ios": {"frameworks": [{}]}}}`:                                                           "give the library's path",
		`{"mobile": {"android": {"libraries": ["libs/a.so"]}}}`:                                               "mobile.android.libraries[0]: path \"libs/a.so\": give a .aar or .jar",
		`{"mobile": {"android": {"libraries": [{"path": "a.aar", "swift": ["a.swift"]}]}}}`:                   "swift is for iOS",
		`{"mobile": {"android": {"libraries": [{"path": "a.aar", "sha256": "` + sum + `"}]}}}`:                "pins a URL",
		`{"mobile": {"android": {"libraries": [3]}}}`:                                                         "give a path",
	} {
		_ = os.WriteFile(filepath.Join(dir, "tern.json"), []byte(bad), 0o644)
		if _, err := LoadConfig(dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want an error with %q", bad, err, want)
		}
	}
}

// TestModuleBinaryCheck: a module's frameworks and libraries are checked
// when it is described.
func TestModuleBinaryCheck(t *testing.T) {
	_, err := module.DescribeModule(&module.Module{Name: "fixture", IOS: module.IOS{Frameworks: []module.Binary{{Path: "x.zip"}}}})
	if err == nil || !strings.Contains(err.Error(), "native module fixture: IOS.Frameworks[0]") {
		t.Errorf("a wrong framework: %v", err)
	}
	_, err = module.DescribeModule(&module.Module{Name: "fixture", Android: module.Android{Libraries: []module.Binary{{Path: "libs/x.aar", Swift: []string{"x.swift"}}}}})
	if err == nil || !strings.Contains(err.Error(), "Swift is for iOS") {
		t.Errorf("Swift on Android: %v", err)
	}
	d, err := module.DescribeModule(&module.Module{Name: "fixture", IOS: module.IOS{Frameworks: []module.Binary{{Path: "frameworks/X.xcframework", Swift: []string{"x.swift"}}}},
		Android: module.Android{Libraries: []module.Binary{{Path: "libs/x.aar"}}}})
	if err != nil || len(d.IOS.Frameworks) != 1 || len(d.Android.Libraries) != 1 {
		t.Errorf("describe: %+v, %v", d, err)
	}
}

// machHeader is the start of a thin arm64 Mach-O file of type ft.
func machHeader(ft uint32) []byte {
	b := make([]byte, 32)
	copy(b, []byte{0xcf, 0xfa, 0xed, 0xfe})
	binary.LittleEndian.PutUint32(b[4:], 0x0100000c)
	binary.LittleEndian.PutUint32(b[12:], ft)
	return b
}

// fatOf is a universal file with one slice, b.
func fatOf(b []byte) []byte {
	out := make([]byte, 4096)
	copy(out, []byte{0xca, 0xfe, 0xba, 0xbe})
	binary.BigEndian.PutUint32(out[4:], 1)
	binary.BigEndian.PutUint32(out[8:], 0x0100000c)
	binary.BigEndian.PutUint32(out[16:], 4096)
	binary.BigEndian.PutUint32(out[20:], uint32(len(b)))
	return append(out, b...)
}

type slice struct {
	id, platform, variant, libPath, headers string
	archs                                   []string
	binary                                  []byte
	module                                  bool // a module map
}

// writeXCFramework writes a fake .xcframework with slices into dir.
func writeXCFramework(t *testing.T, dir string, slices ...slice) string {
	t.Helper()
	var libs []any
	for _, s := range slices {
		m := map[string]any{"LibraryIdentifier": s.id, "LibraryPath": s.libPath, "SupportedPlatform": s.platform}
		if s.variant != "" {
			m["SupportedPlatformVariant"] = s.variant
		}
		archs := []any{}
		for _, a := range s.archs {
			archs = append(archs, a)
		}
		m["SupportedArchitectures"] = archs
		root := filepath.Join(dir, s.id)
		switch {
		case strings.HasSuffix(s.libPath, ".framework"):
			fw := filepath.Join(root, s.libPath)
			writeFile(t, filepath.Join(fw, strings.TrimSuffix(s.libPath, ".framework")), s.binary)
			if s.module {
				writeFile(t, filepath.Join(fw, "Modules", "module.modulemap"), []byte("framework module X {}\n"))
			}
		default:
			writeFile(t, filepath.Join(root, s.libPath), s.binary)
			if s.headers != "" {
				m["HeadersPath"] = s.headers
				writeFile(t, filepath.Join(root, s.headers, "x.h"), []byte("int x(void);\n"))
				if s.module {
					writeFile(t, filepath.Join(root, s.headers, "XFFI", "module.modulemap"), []byte("module XFFI { header \"../x.h\" }\n"))
				}
			}
		}
		libs = append(libs, m)
	}
	pl, err := encodePlist(map[string]any{"AvailableLibraries": libs, "CFBundlePackageType": "XFWK", "XCFrameworkFormatVersion": "1.0"})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "Info.plist"), pl)
	return dir
}

func writeFile(t *testing.T, p string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestCheckXCFramework: the slice for the build is found and checked;
// each mistake says what the framework has.
func TestCheckXCFramework(t *testing.T) {
	static := []byte("!<arch>\n")
	uniffi := writeXCFramework(t, filepath.Join(t.TempDir(), "XFFI.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "libx.a", headers: "Headers", archs: []string{"arm64"}, binary: static, module: true},
		slice{id: "ios-arm64_x86_64-simulator", platform: "ios", variant: "simulator", libPath: "libx.a", headers: "Headers", archs: []string{"arm64", "x86_64"}, binary: fatOf(static), module: true})
	for _, variant := range []string{"", "simulator"} {
		if dyn, err := checkXCFramework(uniffi, variant, "arm64"); err != nil || dyn {
			t.Errorf("UniFFI-style static, variant %q: %v, %v", variant, dyn, err)
		}
	}
	if _, err := checkXCFramework(uniffi, "maccatalyst", "arm64"); err == nil || !strings.Contains(err.Error(), "no slice for Mac Catalyst on arm64 (ios-arm64-maccatalyst)") {
		t.Errorf("no Mac Catalyst slice: %v", err)
	}
	catalyst := writeXCFramework(t, filepath.Join(t.TempDir(), "C.xcframework"),
		slice{id: "ios-arm64-simulator", platform: "ios", variant: "simulator", libPath: "libc.a", headers: "Headers", archs: []string{"arm64"}, binary: static, module: true},
		slice{id: "ios-arm64_x86_64-maccatalyst", platform: "ios", variant: "maccatalyst", libPath: "libc.a", headers: "Headers", archs: []string{"arm64", "x86_64"}, binary: fatOf(static), module: true})
	if dyn, err := checkXCFramework(catalyst, "maccatalyst", "arm64"); err != nil || dyn {
		t.Errorf("Mac Catalyst slice: %v, %v", dyn, err)
	}
	if _, err := checkXCFramework(catalyst, "", "arm64"); err == nil || !strings.Contains(err.Error(), "no slice for the iPhone") {
		t.Errorf("a Mac Catalyst slice isn't the iPhone's: %v", err)
	}
	dynamic := writeXCFramework(t, filepath.Join(t.TempDir(), "Kit.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "Kit.framework", archs: []string{"arm64"}, binary: machHeader(6), module: true},
		slice{id: "ios-arm64-simulator", platform: "ios", variant: "simulator", libPath: "Kit.framework", archs: []string{"arm64"}, binary: fatOf(machHeader(6)), module: true})
	if dyn, err := checkXCFramework(dynamic, "simulator", "arm64"); err != nil || !dyn {
		t.Errorf("a dynamic framework: %v, %v", dyn, err)
	}
	staticFW := writeXCFramework(t, filepath.Join(t.TempDir(), "SKit.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "SKit.framework", archs: []string{"arm64"}, binary: machHeader(1), module: true})
	if dyn, err := checkXCFramework(staticFW, "", "arm64"); err != nil || dyn {
		t.Errorf("a static framework (an object file): %v, %v", dyn, err)
	}
	if _, err := checkXCFramework(dynamic, "simulator", "x86_64"); err == nil || !strings.Contains(err.Error(), "no slice for the iOS Simulator on x86_64") || !strings.Contains(err.Error(), "has arm64 only") {
		t.Errorf("a missing arch: %v", err)
	}
	deviceOnly := writeXCFramework(t, filepath.Join(t.TempDir(), "D.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "libd.a", headers: "Headers", archs: []string{"arm64"}, binary: static, module: true},
		slice{id: "macos-arm64_x86_64", platform: "macos", libPath: "libd.a", headers: "Headers", archs: []string{"arm64", "x86_64"}, binary: static, module: true})
	if _, err := checkXCFramework(deviceOnly, "simulator", "arm64"); err == nil || !strings.Contains(err.Error(), "D.xcframework has no slice for the iOS Simulator on arm64") || !strings.Contains(err.Error(), "it has ios-arm64, macos-arm64_x86_64") {
		t.Errorf("no simulator slice: %v", err)
	}
	simOnly := writeXCFramework(t, filepath.Join(t.TempDir(), "S.xcframework"),
		slice{id: "ios-arm64-simulator", platform: "ios", variant: "simulator", libPath: "libs.a", headers: "Headers", archs: []string{"arm64"}, binary: static, module: true})
	if _, err := checkXCFramework(simOnly, "", "arm64"); err == nil || !strings.Contains(err.Error(), "no slice for the iPhone") {
		t.Errorf("no device slice: %v", err)
	}
	noMap := writeXCFramework(t, filepath.Join(t.TempDir(), "N.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "libn.a", headers: "Headers", archs: []string{"arm64"}, binary: static})
	if _, err := checkXCFramework(noMap, "", "arm64"); err == nil || !strings.Contains(err.Error(), "no module map") {
		t.Errorf("a static library without a module map: %v", err)
	}
	swiftNoModule := writeXCFramework(t, filepath.Join(t.TempDir(), "W.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "W.framework", archs: []string{"arm64"}, binary: machHeader(6)})
	if _, err := checkXCFramework(swiftNoModule, "", "arm64"); err == nil || !strings.Contains(err.Error(), "no Swift module") {
		t.Errorf("a framework without a module: %v", err)
	}
	dylib := writeXCFramework(t, filepath.Join(t.TempDir(), "L.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "libl.dylib", archs: []string{"arm64"}, binary: machHeader(6)})
	if _, err := checkXCFramework(dylib, "", "arm64"); err == nil || !strings.Contains(err.Error(), "only as frameworks") {
		t.Errorf("a bare dylib: %v", err)
	}
	notMacho := writeXCFramework(t, filepath.Join(t.TempDir(), "J.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "J.framework", archs: []string{"arm64"}, binary: []byte("not a library at all"), module: true})
	if _, err := checkXCFramework(notMacho, "", "arm64"); err == nil || !strings.Contains(err.Error(), "isn't a Mach-O") {
		t.Errorf("not Mach-O: %v", err)
	}
	if _, err := checkXCFramework(t.TempDir(), "", "arm64"); err == nil || !strings.Contains(err.Error(), "no Info.plist") {
		t.Errorf("no Info.plist: %v", err)
	}
}

// zipOf is a zip of files (name: content); a name ending in @ is a link
// to its content.
func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range sortedKeys(files) {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if n, ok := strings.CutSuffix(name, "@"); ok {
			h.Name = n
			h.SetMode(os.ModeSymlink | 0o777)
		}
		fw, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte(files[name]))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sumOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// TestFetchBinary downloads libraries from a local server into a cache:
// once, checked against the pin; a download that doesn't match is
// refused, a cached file that doesn't match is downloaded again.
func TestFetchBinary(t *testing.T) {
	aar := zipBytes(t, map[string]string{"AndroidManifest.xml": `<manifest package="x.y" />`})
	plist, _ := encodePlist(map[string]any{"AvailableLibraries": []any{}})
	xcf := zipBytes(t, map[string]string{"X.xcframework/Info.plist": string(plist), "x.swift": "// bindings\n", "__MACOSX/._x": "junk"})
	two := zipBytes(t, map[string]string{"A.xcframework/Info.plist": "", "B.xcframework/Info.plist": ""})
	evil := zipBytes(t, map[string]string{"../escape.txt": "x"})
	files := map[string][]byte{"/lib/x.aar": aar, "/lib/X.xcframework.zip": xcf, "/lib/two.zip": two, "/lib/evil.zip": evil}
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/lib/swapped.aar" {
			_, _ = w.Write([]byte("not what was pinned"))
			return
		}
		b, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	defer srv.Close()
	cache := t.TempDir()
	f := &binaryFetcher{ctx: context.Background(), http: srv.Client(), cache: cache}
	decl := func(path, sum string) binaryDecl {
		return binaryDecl{owner: "native module fixture", b: module.Binary{URL: srv.URL + path, SHA256: sum}}
	}

	got, err := f.resolve(decl("/lib/x.aar", sumOf(aar)), false)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(got); !bytes.Equal(b, aar) || filepath.Base(got) != "x.aar" || !strings.HasPrefix(got, cache) {
		t.Fatalf("downloaded to %s", got)
	}
	if _, err := f.resolve(decl("/lib/x.aar", sumOf(aar)), false); err != nil || hits.Load() != 1 {
		t.Fatalf("the second build downloaded again (%d requests): %v", hits.Load(), err)
	}
	// A cached file that changed is downloaded again.
	_ = os.WriteFile(got, []byte("changed"), 0o644)
	if _, err := f.resolve(decl("/lib/x.aar", sumOf(aar)), false); err != nil || hits.Load() != 2 {
		t.Fatalf("a changed cache file (%d requests): %v", hits.Load(), err)
	}
	if b, _ := os.ReadFile(got); !bytes.Equal(b, aar) {
		t.Fatal("the cache wasn't repaired")
	}

	// A download that isn't the pinned file is refused and not kept.
	pin := sumOf([]byte("what the module pinned"))
	_, err = f.resolve(decl("/lib/swapped.aar", pin), false)
	if err == nil || !strings.Contains(err.Error(), "isn't the pinned file") || !strings.Contains(err.Error(), pin) {
		t.Fatalf("a swapped file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cache, pin[:16], "swapped.aar")); err == nil {
		t.Error("the swapped file was kept")
	}
	if _, err := f.resolve(decl("/lib/missing.aar", pin), false); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("a missing file: %v", err)
	}
	if _, err := f.resolve(decl("/lib/x.zip", sumOf(aar)), false); err == nil || !strings.Contains(err.Error(), "isn't an .aar or a .jar") {
		t.Errorf("a zip for Android: %v", err)
	}

	// iOS: a .zip with an .xcframework, unpacked next to it.
	dir, err := f.resolve(decl("/lib/X.xcframework.zip", sumOf(xcf)), true)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) != "X.xcframework" || !isFile(filepath.Join(dir, "Info.plist")) || !isFile(filepath.Join(filepath.Dir(dir), "x.swift")) {
		t.Fatalf("unpacked to %s", dir)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "__MACOSX")); err == nil {
		t.Error("__MACOSX was unpacked")
	}
	if _, err := f.resolve(decl("/lib/two.zip", sumOf(two)), true); err == nil || !strings.Contains(err.Error(), "holds 2 .xcframework folders") {
		t.Errorf("two frameworks: %v", err)
	}
	if _, err := f.resolve(decl("/lib/evil.zip", sumOf(evil)), true); err == nil || !strings.Contains(err.Error(), "unsafe path") {
		t.Errorf("an entry out of the archive: %v", err)
	}
	if _, err := f.resolve(decl("/lib/x.aar", sumOf(aar)), true); err == nil || !strings.Contains(err.Error(), "isn't a .zip") {
		t.Errorf("an aar for iOS: %v", err)
	}
}

// TestUnzipLinks: links inside the archive are kept, links out of it
// refused.
func TestUnzipLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need privileges on Windows")
	}
	dir := t.TempDir()
	ok := filepath.Join(dir, "ok.zip")
	_ = os.WriteFile(ok, zipBytes(t, map[string]string{"A.framework/Versions/A/A": "x", "A.framework/A@": "Versions/A/A"}), 0o644)
	if err := unzipSafe(ok, filepath.Join(dir, "ok")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "ok", "A.framework", "A")); err != nil || string(b) != "x" {
		t.Errorf("a link in the archive: %q, %v", b, err)
	}
	bad := filepath.Join(dir, "bad.zip")
	_ = os.WriteFile(bad, zipBytes(t, map[string]string{"A.framework/A@": "../../../etc/passwd"}), 0o644)
	if err := unzipSafe(bad, filepath.Join(dir, "bad")); err == nil || !strings.Contains(err.Error(), "out of the archive") {
		t.Errorf("a link out of the archive: %v", err)
	}
}

// testAAR writes an .aar with files into dir.
func testAAR(t *testing.T, dir, name string, files map[string]string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	writeFile(t, p, zipBytes(t, files))
	return p
}

// classRef is a jar with a class that reads pkg's R class.
func classRef(t *testing.T, pkg string) string {
	return string(zipBytes(t, map[string]string{strings.ReplaceAll(pkg, ".", "/") + "/Lib.class": "\xca\xfe\xba\xbe " + strings.ReplaceAll(pkg, ".", "/") + "/R$string"}))
}

// TestUnpackLibraries: AARs are unpacked for the build's ABIs with their
// resources, assets and manifest entries; jars are used as they are.
func TestUnpackLibraries(t *testing.T) {
	src := t.TempDir()
	a := testAAR(t, src, "fixture.aar", map[string]string{
		"AndroidManifest.xml": `<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="land.tern.fixture">
			<uses-sdk android:minSdkVersion="21" />
			<uses-permission android:name="android.permission.WAKE_LOCK" />
			<application><meta-data android:name="land.tern.fixture.version" android:value="${applicationId}" /></application></manifest>`,
		"classes.jar":                   classRef(t, "land.tern.fixture"),
		"libs/extra.jar":                string(zipBytes(t, map[string]string{"x/Y.class": "\xca\xfe\xba\xbe"})),
		"res/values/values.xml":         `<resources><string name="fixture_greeting">Hi</string></resources>`,
		"assets/fixture/data.txt":       "data",
		"jni/arm64-v8a/libfixture.so":   "arm",
		"jni/x86_64/libfixture.so":      "x86",
		"jni/armeabi-v7a/libfixture.so": "arm32",
		"R.txt":                         "int string fixture_greeting 0x0",
	})
	jar := filepath.Join(src, "util.jar")
	writeFile(t, jar, zipBytes(t, map[string]string{"u/V.class": "\xca\xfe\xba\xbe"}))
	out := t.TempDir()
	lb, err := unpackLibraries([]androidLibFile{{"native module fixture", a}, {"tern.json: mobile.android.libraries[0]", jar}}, out, "com.example.app", []string{"arm64-v8a", "x86_64"})
	if err != nil {
		t.Fatal(err)
	}
	if len(lb.Jars) != 3 || lb.Jars[2] != jar {
		t.Errorf("jars: %v", lb.Jars)
	}
	if len(lb.Native) != 2 || lb.Native["lib/arm64-v8a/libfixture.so"] == "" || lb.Native["lib/x86_64/libfixture.so"] == "" {
		t.Errorf("native libraries: %v", lb.Native)
	}
	if b, err := os.ReadFile(filepath.Join(lb.Assets, "fixture", "data.txt")); err != nil || string(b) != "data" {
		t.Errorf("assets: %q, %v", b, err)
	}
	if len(lb.Res) != 1 || len(lb.RPackages) != 1 || lb.RPackages[0] != "land.tern.fixture" {
		t.Errorf("resources: %v, R of %v", lb.Res, lb.RPackages)
	}
	if strings.Join(lb.Manifest.Permissions, ",") != "android.permission.WAKE_LOCK" || len(lb.Manifest.Application) != 1 || !strings.Contains(lb.Manifest.Application[0], `android:value="com.example.app"`) {
		t.Errorf("manifest: %+v", lb.Manifest)
	}
	if len(lb.Sources) != 2 {
		t.Errorf("sources: %v", lb.Sources)
	}

	// The APK's manifest has the AAR's entries.
	p := testProject(t, false)
	p.Android = true
	p.libraries = lb
	m, err := p.androidManifest(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<uses-permission android:name="android.permission.WAKE_LOCK" />`, `<meta-data android:name="land.tern.fixture.version" android:value="com.example.app" />`} {
		if !strings.Contains(m, want) {
			t.Errorf("the manifest lacks %s", want)
		}
	}

	for name, c := range map[string]struct {
		files map[string]string
		abis  []string
		want  string
	}{
		"missing ABI": {map[string]string{"AndroidManifest.xml": `<manifest package="a" />`, "jni/arm64-v8a/liba.so": "x"}, []string{"arm64-v8a", "x86_64"}, "native libraries are for arm64-v8a, not for x86_64"},
		"newer API":   {map[string]string{"AndroidManifest.xml": `<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="a"><uses-sdk android:minSdkVersion="99" /></manifest>`}, nil, "needs Android API 99"},
		"no manifest": {map[string]string{"classes.jar": "x"}, nil, "no AndroidManifest.xml"},
		"unsafe":      {map[string]string{"AndroidManifest.xml": `<manifest package="a" />`, "res/../../x": "x"}, nil, "unsafe path"},
		"gojni":       {map[string]string{"AndroidManifest.xml": `<manifest package="a" />`, "jni/arm64-v8a/libgojni.so": "x"}, nil, "the app's Go code"},
	} {
		aar := testAAR(t, src, "bad.aar", c.files)
		abis := c.abis
		if abis == nil {
			abis = []string{"arm64-v8a"}
		}
		if _, err := unpackLibraries([]androidLibFile{{"native module x", aar}}, t.TempDir(), "a.b", abis); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	// Two libraries with the same native library or asset.
	b1 := testAAR(t, src, "b1.aar", map[string]string{"AndroidManifest.xml": `<manifest package="b1" />`, "jni/arm64-v8a/libsame.so": "1", "assets/a.txt": "1"})
	b2 := testAAR(t, src, "b2.aar", map[string]string{"AndroidManifest.xml": `<manifest package="b2" />`, "jni/arm64-v8a/libsame.so": "2"})
	b3 := testAAR(t, src, "b3.aar", map[string]string{"AndroidManifest.xml": `<manifest package="b3" />`, "assets/a.txt": "3"})
	if _, err := unpackLibraries([]androidLibFile{{"m1", b1}, {"m2", b2}}, t.TempDir(), "a.b", []string{"arm64-v8a"}); err == nil || !strings.Contains(err.Error(), "lib/arm64-v8a/libsame.so, which b1.aar has too") {
		t.Errorf("the same native library: %v", err)
	}
	if _, err := unpackLibraries([]androidLibFile{{"m1", b1}, {"m3", b3}}, t.TempDir(), "a.b", []string{"arm64-v8a"}); err == nil || !strings.Contains(err.Error(), "the asset a.txt, which b1.aar has too") {
		t.Errorf("the same asset: %v", err)
	}
}

// TestPrepareBinaries: local paths are resolved against the module's
// package or the app, missing ones named, and the frameworks go into
// project.yml: linked, a dynamic one embedded and signed, their Swift
// compiled.
func TestPrepareBinaries(t *testing.T) {
	p := testProject(t, false)
	pkg := t.TempDir()
	static := []byte("!<arch>\n")
	writeXCFramework(t, filepath.Join(pkg, "frameworks", "XFFI.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "libx.a", headers: "Headers", archs: []string{"arm64"}, binary: static, module: true},
		slice{id: "ios-arm64_x86_64-simulator", platform: "ios", variant: "simulator", libPath: "libx.a", headers: "Headers", archs: []string{"arm64", "x86_64"}, binary: static, module: true})
	writeFile(t, filepath.Join(pkg, "frameworks", "x.swift"), []byte("import XFFI\n"))
	writeXCFramework(t, filepath.Join(p.AppDir, "libs", "Kit.xcframework"),
		slice{id: "ios-arm64", platform: "ios", libPath: "Kit.framework", archs: []string{"arm64"}, binary: machHeader(6), module: true},
		slice{id: "ios-arm64_x86_64-simulator", platform: "ios", variant: "simulator", libPath: "Kit.framework", archs: []string{"arm64", "x86_64"}, binary: machHeader(6), module: true})
	p.Modules[1].Dir = pkg
	p.Modules[1].Describe.IOS.Frameworks = []module.Binary{{Path: "frameworks/XFFI.xcframework", Swift: []string{"x.swift"}}}
	p.Config.IOS.Frameworks = []Binary{{Path: "libs/Kit.xcframework"}}
	f := &binaryFetcher{ctx: context.Background(), http: http.DefaultClient, cache: t.TempDir()}
	if err := p.prepareBinaries(f, p.binaryDecls(), Target{}); err != nil {
		t.Fatal(err)
	}
	if len(p.frameworks) != 2 || p.frameworks[0].Dynamic || !p.frameworks[1].Dynamic || len(p.frameworks[0].Swift) != 1 {
		t.Fatalf("frameworks: %+v", p.frameworks)
	}
	yml, err := p.projectYML(true, true)
	if err != nil {
		t.Fatal(err)
	}
	q := func(s string) string { return fmt.Sprintf("%q", s) }
	for _, want := range []string{
		"      - path: " + q(filepath.Join(pkg, "frameworks", "x.swift")) + "\n",
		"      - framework: " + q(filepath.Join(pkg, "frameworks", "XFFI.xcframework")) + "\n        embed: false\n",
		"      - framework: " + q(filepath.Join(p.AppDir, "libs", "Kit.xcframework")) + "\n        embed: true\n        codeSign: true\n",
		"excludes: [\"**/*.xcframework\"]",
	} {
		if !strings.Contains(yml, want) {
			t.Errorf("project.yml lacks %q:\n%s", want, yml)
		}
	}
	stamp, err := p.binariesStamp()
	if err != nil || stamp == "" {
		t.Errorf("stamp %q: %v", stamp, err)
	}

	// The dev host takes the modules' only.
	dev := *p
	dev.Dev = true
	if ds := dev.binaryDecls(); len(ds) != 1 || !strings.Contains(ds[0].owner, "native module scanner") {
		t.Errorf("the dev host's: %+v", ds)
	}

	// A path that isn't there names the module and the directory.
	p.Config.IOS.Frameworks = []Binary{{Path: "libs/Missing.xcframework"}}
	err = p.prepareBinaries(f, p.binaryDecls(), Target{})
	if err == nil || !strings.Contains(err.Error(), "tern.json: mobile.ios.frameworks[0]") || !strings.Contains(err.Error(), "isn't there") {
		t.Errorf("a missing framework: %v", err)
	}
	// Two frameworks with the same name.
	p.Config.IOS.Frameworks = []Binary{{Path: "../" + filepath.Base(pkg) + "/frameworks/XFFI.xcframework"}}
	err = p.prepareBinaries(f, p.binaryDecls(), Target{})
	if err == nil || !strings.Contains(err.Error(), "XFFI.xcframework is linked already") {
		t.Errorf("a framework twice: %v", err)
	}
	// A Swift file that isn't there.
	p.Config.IOS.Frameworks = nil
	p.Modules[1].Describe.IOS.Frameworks[0].Swift = []string{"nope.swift"}
	if err := p.prepareBinaries(f, p.binaryDecls(), Target{}); err == nil || !strings.Contains(err.Error(), "nope.swift isn't there") {
		t.Errorf("a missing Swift file: %v", err)
	}
}
