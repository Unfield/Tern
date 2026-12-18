package nativeapp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const (
	testAPIKey = "AIzaSyA0123456789abcdefghijklmnopqrstuv"
	testAppID  = "1:123456789012:android:0123456789abcdef"
)

func writeConfig(t *testing.T, dir, mobile string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"name": "A", "bundleId": "com.example.a", `+mobile+`}}`), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestLoadConfigFCM reads mobile.android.fcm as values, as a path of
// google-services.json and as {"googleServices": path}, and checks them.
func TestLoadConfigFCM(t *testing.T) {
	values := `{"projectId": "shelf-1a2b3", "appId": "` + testAppID + `", "apiKey": "` + testAPIKey + `", "senderId": "123456789012"}`
	want := FCM{ProjectID: "shelf-1a2b3", AppID: testAppID, APIKey: testAPIKey, SenderID: "123456789012"}
	gs := `{"project_info": {"project_number": "123456789012", "project_id": "shelf-1a2b3"},
		"client": [
			{"client_info": {"mobilesdk_app_id": "1:123456789012:android:ffff", "android_client_info": {"package_name": "com.example.other"}}, "api_key": [{"current_key": "x"}]},
			{"client_info": {"mobilesdk_app_id": "` + testAppID + `", "android_client_info": {"package_name": "com.example.a"}}, "api_key": [{"current_key": "` + testAPIKey + `"}]}
		]}`
	for _, tc := range []struct {
		name, fcm, err string
		noPush         bool
	}{
		{name: "values", fcm: values},
		{name: "path", fcm: `"google-services.json"`},
		{name: "object path", fcm: `{"googleServices": "google-services.json"}`},
		{name: "unknown key", fcm: `{"projectNumber": "123456789012"}`, err: `unknown key "projectNumber"`},
		{name: "number", fcm: `5`, err: "give the path of google-services.json"},
		{name: "both", fcm: `{"googleServices": "google-services.json", "projectId": "shelf-1a2b3"}`, err: "not both"},
		{name: "missing file", fcm: `"nope.json"`, err: "nope.json"},
		{name: "no push", fcm: values, noPush: true, err: "mobile.android.fcm needs mobile.push"},
		{name: "project", fcm: strings.Replace(values, "shelf-1a2b3", "Shelf", 1), err: "projectId"},
		{name: "app id", fcm: strings.Replace(values, testAppID, "1:123456789012:ios:ab", 1), err: "appId"},
		{name: "api key", fcm: strings.Replace(values, testAPIKey, "AIzaShort", 1), err: "apiKey"},
		{name: "sender", fcm: strings.Replace(values, `"senderId": "123456789012"`, `"senderId": "12x"`, 1), err: "senderId"},
		{name: "other project", fcm: strings.Replace(values, `"senderId": "123456789012"`, `"senderId": "999"`, 1), err: "isn't of the project number 999"},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "google-services.json"), []byte(gs), 0o644); err != nil {
			t.Fatal(err)
		}
		push := `"push": true, `
		if tc.noPush {
			push = ""
		}
		writeConfig(t, dir, push+`"android": {"fcm": `+tc.fcm+`}`)
		c, err := LoadConfig(dir)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: err = %v, want %q", tc.name, err, tc.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		got := *c.Android.FCM
		got.GoogleServices = ""
		if got != want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, want)
		}
	}

	// A google-services.json without the app names the apps it has.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "google-services.json"), []byte(strings.ReplaceAll(gs, `"com.example.a"`, `"com.example.b"`)), 0o644); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, dir, `"push": true, "android": {"fcm": "google-services.json"}`)
	if _, err := LoadConfig(dir); err == nil || !strings.Contains(err.Error(), "has no Android app com.example.a (it has com.example.other, com.example.b)") {
		t.Errorf("app not in google-services.json: err = %v", err)
	}
}

// TestFirebaseLock checks the pinned set that ships with Tern: it parses,
// holds the root, and keeps nothing the build leaves out.
func TestFirebaseLock(t *testing.T) {
	arts, err := FirebaseLibraries()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var root bool
	for _, a := range arts {
		if seen[a.Coord.ga()] {
			t.Errorf("%s is pinned twice", a.Coord.ga())
		}
		seen[a.Coord.ga()] = true
		if a.Coord.String() == FirebaseRoot {
			root = true
		}
		if _, ok := firebaseLeftOut[a.Coord.ga()]; ok {
			t.Errorf("%s is pinned but left out", a.Coord)
		}
	}
	if !root {
		t.Errorf("the lock hasn't %s", FirebaseRoot)
	}

	line := "com.google.firebase:firebase-messaging:26.0.3 aar 10 " + strings.Repeat("ab", 32) + " https://dl.google.com/android/maven2/"
	if _, err := parseLock(line); err != nil {
		t.Errorf("a good line: %v", err)
	}
	for _, bad := range []string{
		strings.Replace(line, " aar ", " exe ", 1),
		strings.Replace(line, strings.Repeat("ab", 32), "abcd", 1),
		strings.Replace(line, "https://dl.google.com/android/maven2/", "https://example.com/maven/", 1),
		strings.Replace(line, " 10 ", " ten ", 1),
		"com.google.firebase:firebase-messaging aar 10 x y",
	} {
		if _, err := parseLock(bad); err == nil {
			t.Errorf("parseLock(%q) took it", bad)
		}
	}
}

func pinned(t *testing.T, repo, artifact string, body []byte) pinnedArtifact {
	t.Helper()
	sum := sha256.Sum256(body)
	return pinnedArtifact{Coord: mavenCoord{"com.example", artifact, "1.0"}, Ext: "jar", Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:]), Repo: repo}
}

// TestFetchPinned downloads what the cache lacks, keeps only files that
// match their pins, and reuses what it has without asking again.
func TestFetchPinned(t *testing.T) {
	good, evil := []byte("the real library"), []byte("someone else's code")
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch {
		case strings.HasSuffix(r.URL.Path, "/good-1.0.jar"):
			_, _ = w.Write(good)
		case strings.HasSuffix(r.URL.Path, "/swapped-1.0.jar"):
			_, _ = w.Write(evil)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	repo := srv.URL + "/"
	dir := filepath.Join(t.TempDir(), "cache")
	ctx := context.Background()

	a := pinned(t, repo, "good", good)
	var log bytes.Buffer
	paths, err := fetchPinned(ctx, srv.Client(), dir, []pinnedArtifact{a}, &log)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(paths[0]); !bytes.Equal(b, good) {
		t.Errorf("cached %q", b)
	}
	if !strings.Contains(log.String(), "Downloading the Firebase Cloud Messaging libraries (1 files") {
		t.Errorf("log: %q", log.String())
	}
	n := requests.Load()
	if _, err := fetchPinned(ctx, srv.Client(), dir, []pinnedArtifact{a}, nil); err != nil || requests.Load() != n {
		t.Errorf("a cached file was fetched again (%v)", err)
	}

	// A changed file in the cache is fetched again.
	if err := os.WriteFile(paths[0], evil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := fetchPinned(ctx, srv.Client(), dir, []pinnedArtifact{a}, nil); err != nil || requests.Load() != n+1 {
		t.Errorf("a changed cached file wasn't replaced (%v)", err)
	}

	// A download that isn't the pinned file is refused and not kept.
	s := pinned(t, repo, "swapped", good)
	_, err = fetchPinned(ctx, srv.Client(), dir, []pinnedArtifact{s}, nil)
	if err == nil || !strings.Contains(err.Error(), "isn't the pinned file") {
		t.Errorf("swapped: err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, s.File())); !os.IsNotExist(err) {
		t.Errorf("the swapped file was kept: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".download-") {
			t.Errorf("left %s behind", e.Name())
		}
	}

	// Offline: the error says what's needed and where it goes.
	srv.Close()
	off := pinned(t, repo, "offline", good)
	_, err = fetchPinned(ctx, srv.Client(), dir, []pinnedArtifact{off}, nil)
	if err == nil || !strings.Contains(err.Error(), "mobile.android.fcm") || !strings.Contains(err.Error(), "connect to the internet") || !strings.Contains(err.Error(), dir) {
		t.Errorf("offline: err = %v", err)
	}
}

// pomXML is a POM of the group g.
func pomXML(artifact, version, packaging, deps string) string {
	return fmt.Sprintf(`<project><groupId>g</groupId><artifactId>%s</artifactId><version>%s</version><packaging>%s</packaging><dependencies>%s</dependencies></project>`,
		artifact, version, packaging, deps)
}

func dep(ga, version, extra string) string {
	g, a, _ := strings.Cut(ga, ":")
	return fmt.Sprintf(`<dependency><groupId>%s</groupId><artifactId>%s</artifactId><version>%s</version>%s</dependency>`, g, a, version, extra)
}

// TestResolveMaven resolves a small tree from two repositories: the
// highest version per library wins (and the loser's own dependencies go
// with it), test, provided and optional dependencies and
// dependencyManagement aren't taken, and parents, properties, ranges
// and exclusions are read.
func TestResolveMaven(t *testing.T) {
	google := map[string]string{
		"g/root/1": `<project><parent><groupId>g</groupId><artifactId>parent</artifactId><version>1</version></parent>
			<artifactId>root</artifactId><version>1</version><packaging>aar</packaging>
			<dependencyManagement><dependencies>` + dep("g:managed-only", "9", "") + `</dependencies></dependencyManagement>
			<dependencies>` +
			dep("g:a", "${a.version}", "") +
			dep("g:b", "[2.0]", "") +
			dep("g:old", "1.0", "") +
			dep("g:junit", "4", "<scope>test</scope>") +
			dep("g:compiler", "1", "<scope>provided</scope>") +
			dep("g:extra", "1", "<optional>true</optional>") +
			dep("g:excluding", "1", "<exclusions><exclusion><groupId>g</groupId><artifactId>excluded</artifactId></exclusion></exclusions>") +
			`</dependencies></project>`,
		"g/parent/1":    `<project><groupId>g</groupId><artifactId>parent</artifactId><version>1</version><packaging>pom</packaging><properties><a.version>1.5</a.version></properties></project>`,
		"g/a/1.5":       pomXML("a", "1.5", "jar", dep("g:old", "2.0", "")),
		"g/b/2.0":       pomXML("b", "2.0", "aar", ""),
		"g/old/1.0":     pomXML("old", "1.0", "jar", dep("g:gone", "1", "")),
		"g/excluding/1": pomXML("excluding", "1", "jar", dep("g:excluded", "1", "")),
		// Only old 1.0, which loses to 2.0, asks for gone.
		"g/gone/1": pomXML("gone", "1", "jar", ""),
	}
	central := map[string]string{
		"g/old/2.0": pomXML("old", "2.0", "jar", ""),
	}
	serve := func(poms map[string]string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// /g/a/1.5/a-1.5.pom
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) < 4 {
				http.NotFound(w, r)
				return
			}
			key := strings.Join(parts[:len(parts)-3], ".") + "/" + parts[len(parts)-3] + "/" + parts[len(parts)-2]
			if p, ok := poms[key]; ok && strings.HasSuffix(r.URL.Path, ".pom") {
				_, _ = w.Write([]byte(p))
				return
			}
			http.NotFound(w, r)
		}))
	}
	g, c := serve(google), serve(central)
	defer g.Close()
	defer c.Close()

	arts, fetched, err := resolveMaven(context.Background(), []string{g.URL + "/", c.URL + "/"}, http.DefaultClient, mavenCoord{"g", "root", "1"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range arts {
		repo := "google"
		if a.Repo == c.URL+"/" {
			repo = "central"
		}
		got = append(got, a.Coord.String()+" "+a.Packaging+" "+repo)
	}
	want := []string{
		"g:a:1.5 jar google",
		"g:b:2.0 aar google",
		"g:excluding:1 jar google",
		"g:old:2.0 jar central",
		"g:root:1 aar google",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("resolved:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if fetched == 0 {
		t.Error("no POM bytes counted")
	}
}

func TestCompareMaven(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"1.9.0", "1.10.0", -1},
		{"2.1.21", "2.1.21", 0},
		{"1.0", "1.0.0", 0},
		{"1.0.0-alpha01", "1.0.0", -1},
		{"18.10.0", "18.9.0", 1},
	} {
		if got := compareMaven(c.a, c.b); got != c.want {
			t.Errorf("compareMaven(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
	for in, want := range map[string]string{"1.2": "1.2", "[1.2.3]": "1.2.3", "[1.0,2.0)": "1.0", "(1.5,)": "1.5"} {
		if got, err := pinVersion(in); err != nil || got != want {
			t.Errorf("pinVersion(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := pinVersion("(,2.0]"); err == nil {
		t.Error("a range without a lower bound")
	}
}

// TestMergeLibraryManifests merges the registrars of ComponentDiscoveryService
// from several libraries into one service, fills in ${applicationId},
// keeps each permission once and drops tools: attributes and uses-sdk.
func TestMergeLibraryManifests(t *testing.T) {
	const ns = `xmlns:android="http://schemas.android.com/apk/res/android" xmlns:tools="http://schemas.android.com/tools"`
	common := `<manifest ` + ns + ` package="com.google.firebase">
		<uses-sdk android:minSdkVersion="21" />
		<uses-permission android:name="android.permission.INTERNET" />
		<application>
			<service android:name="com.google.firebase.components.ComponentDiscoveryService" android:directBootAware="true" android:exported="false" tools:targetApi="n">
				<meta-data android:name="com.google.firebase.components:com.google.firebase.FirebaseCommonKtxRegistrar" android:value="com.google.firebase.components.ComponentRegistrar" />
			</service>
			<provider android:name="com.google.firebase.provider.FirebaseInitProvider" android:authorities="${applicationId}.firebaseinitprovider" android:exported="false" />
		</application>
	</manifest>`
	messaging := `<manifest ` + ns + ` package="com.google.firebase.messaging">
		<uses-permission android:name="android.permission.INTERNET" />
		<uses-permission android:name="com.google.android.c2dm.permission.RECEIVE" />
		<application>
			<service android:name="com.google.firebase.components.ComponentDiscoveryService" android:exported="false">
				<meta-data android:name="com.google.firebase.components:com.google.firebase.messaging.FirebaseMessagingRegistrar" android:value="com.google.firebase.components.ComponentRegistrar" />
			</service>
		</application>
	</manifest>`
	m, err := mergeLibraryManifests([][]byte{[]byte(common), []byte(messaging)}, "com.example.a")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"android.permission.INTERNET", "com.google.android.c2dm.permission.RECEIVE"}; strings.Join(m.Permissions, ",") != strings.Join(want, ",") {
		t.Errorf("permissions: %v", m.Permissions)
	}
	if len(m.Application) != 2 {
		t.Fatalf("application entries: %d\n%s", len(m.Application), strings.Join(m.Application, "\n"))
	}
	app := strings.Join(m.Application, "\n")
	if strings.Count(app, "ComponentDiscoveryService") != 1 || !strings.Contains(app, "FirebaseCommonKtxRegistrar") || !strings.Contains(app, "FirebaseMessagingRegistrar") {
		t.Errorf("registrars not merged into one service:\n%s", app)
	}
	if !strings.Contains(app, `android:authorities="com.example.a.firebaseinitprovider"`) {
		t.Errorf("${applicationId} not filled in:\n%s", app)
	}
	if strings.Contains(app, "tools:") || strings.Contains(app, "targetApi") || strings.Contains(app, "uses-sdk") {
		t.Errorf("tools attributes or uses-sdk kept:\n%s", app)
	}
	if got := manifestPackage([]byte(messaging)); got != "com.google.firebase.messaging" {
		t.Errorf("package %q", got)
	}
}

// TestAndroidManifestFCM adds FCM's service, its libraries' entries and
// permissions only to a release build of an app with push and FCM on.
func TestAndroidManifestFCM(t *testing.T) {
	fb := &firebaseBuild{Manifest: libManifest{
		Permissions: []string{"com.google.android.c2dm.permission.RECEIVE"},
		Application: []string{`        <receiver android:name="com.google.firebase.iid.FirebaseInstanceIdReceiver" android:exported="true" />`},
	}}
	for _, c := range []struct {
		name          string
		push, fcm, on bool
		dev           bool
	}{
		{name: "fcm", push: true, fcm: true, on: true},
		{name: "no fcm", push: true},
		{name: "dev host", push: true, fcm: true, dev: true},
	} {
		p := testProject(t, c.dev)
		p.Config.Push.Enabled = c.push
		if c.fcm {
			p.Config.Android.FCM = &FCM{ProjectID: "shelf-1a2b3", AppID: testAppID, APIKey: testAPIKey, SenderID: "123456789012"}
			p.firebase = fb
		}
		m, err := p.androidManifest(false)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{"land.tern.host.TernFcmService", "FirebaseInstanceIdReceiver", "c2dm.permission.RECEIVE", `"firebase_messaging_auto_init_enabled" android:value="false"`, `<package android:name="com.google.android.gms" />`} {
			if strings.Contains(m, s) != c.on {
				t.Errorf("%s: has %s: %t", c.name, s, !c.on)
			}
		}
	}
	if v := firebaseValues(&FCM{ProjectID: "p", AppID: "1:2:android:3", APIKey: "k<&", SenderID: "2"}); !strings.Contains(v, `<string name="google_api_key" translatable="false">k&lt;&amp;</string>`) || !strings.Contains(v, `name="gcm_defaultSenderId"`) {
		t.Errorf("values:\n%s", v)
	}
}

func zipOf(t *testing.T, files map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(body))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "lib.aar")
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestUnpackLibraryAAR takes an AAR's classes, jars, resources and
// ProGuard rules, and refuses entries that leave its directory.
func TestUnpackLibraryAAR(t *testing.T) {
	aar := zipOf(t, map[string]string{
		"AndroidManifest.xml":    `<manifest package="com.example.lib" />`,
		"classes.jar":            "jar",
		"libs/extra.jar":         "jar",
		"res/values/values.xml":  "<resources />",
		"proguard.txt":           "-keep class com.example.**",
		"jni/arm64-v8a/libx.so":  "elf",
		"META-INF/com/x/LICENSE": "text",
	})
	out := t.TempDir()
	m, jars, res, err := unpackLibraryAAR(aar, out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(m), "com.example.lib") || len(jars) != 2 || res != filepath.Join(out, "res") {
		t.Errorf("manifest %q, jars %v, res %q", m, jars, res)
	}
	if !isFile(filepath.Join(out, "proguard.txt")) || isFile(filepath.Join(out, "jni", "arm64-v8a", "libx.so")) {
		t.Error("proguard.txt not taken, or native code taken")
	}
	for _, bad := range []string{"../evil.jar", "res/../../evil.xml", "/abs/res.xml"} {
		aar := zipOf(t, map[string]string{"AndroidManifest.xml": "<manifest />", bad: "x"})
		if _, _, _, err := unpackLibraryAAR(aar, t.TempDir()); err == nil || !strings.Contains(err.Error(), "unsafe path") {
			t.Errorf("%s: err = %v", bad, err)
		}
	}
	if _, _, _, err := unpackLibraryAAR(zipOf(t, map[string]string{"classes.jar": "x"}), t.TempDir()); err == nil {
		t.Error("an AAR without a manifest")
	}
}

// TestEmptyLibrary tells libraries without classes (Kotlin's
// multiplatform roots) from ones with classes.
func TestEmptyLibrary(t *testing.T) {
	jar := func(files map[string]string) string {
		p := zipOf(t, files)
		j := strings.TrimSuffix(p, ".aar") + ".jar"
		if err := os.Rename(p, j); err != nil {
			t.Fatal(err)
		}
		return j
	}
	if empty, err := emptyLibrary(jar(map[string]string{"META-INF/MANIFEST.MF": "x"}), "jar"); err != nil || !empty {
		t.Errorf("a jar without classes: %t, %v", empty, err)
	}
	if empty, err := emptyLibrary(jar(map[string]string{"a/B.class": "x"}), "jar"); err != nil || empty {
		t.Errorf("a jar with classes: %t, %v", empty, err)
	}
	inner := func(files map[string]string) string {
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		for n, b := range files {
			f, _ := w.Create(n)
			_, _ = f.Write([]byte(b))
		}
		_ = w.Close()
		return buf.String()
	}
	if empty, err := emptyLibrary(zipOf(t, map[string]string{"AndroidManifest.xml": "<manifest />", "classes.jar": inner(map[string]string{"META-INF/x": "y"})}), "aar"); err != nil || !empty {
		t.Errorf("an AAR without classes: %t, %v", empty, err)
	}
	if empty, err := emptyLibrary(zipOf(t, map[string]string{"AndroidManifest.xml": "<manifest />", "classes.jar": inner(map[string]string{"a/B.class": "y"})}), "aar"); err != nil || empty {
		t.Errorf("an AAR with classes: %t, %v", empty, err)
	}
}
