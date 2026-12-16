package nativeapp

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// submitApp writes an app's tern.json and returns its directory.
func submitApp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "tern.json"), []byte(`{"mobile": {"name": "Todos", "bundleId": "land.example.todos", "version": "1.2.0", "build": "7"}}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// jwtParts decodes a JWT's header and claims.
func jwtParts(t *testing.T, token string) (header, claims map[string]any) {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("not a JWT: %q", token)
	}
	for i, v := range []*map[string]any{&header, &claims} {
		raw, err := base64.RawURLEncoding.DecodeString(parts[i])
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, v); err != nil {
			t.Fatal(err)
		}
	}
	return header, claims
}

// testServiceAccount makes a service account's JSON key with a new RSA
// key; the token endpoint is Google's (the test overrides where the
// request goes).
func testServiceAccount(t *testing.T) (string, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	sa, _ := json.Marshal(map[string]string{"type": "service_account", "client_email": "uploader@example.iam.gserviceaccount.com",
		"private_key_id": "k1", "private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"token_uri": "https://oauth2.googleapis.com/token"})
	return string(sa), key
}

// fakePlay is Google's token endpoint and the Android Publisher API's
// edits, which check what Tern sends.
type fakePlay struct {
	t        *testing.T
	pub      *rsa.PublicKey
	failOn   string
	mu       sync.Mutex
	calls    []string
	track    map[string]any
	uploaded []byte
}

func (f *fakePlay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	f.mu.Unlock()
	t := f.t
	if r.URL.Path == "/token" {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if r.Form.Get("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
			t.Errorf("grant_type %q", r.Form.Get("grant_type"))
		}
		a := r.Form.Get("assertion")
		h, c := jwtParts(t, a)
		parts := strings.Split(a, ".")
		d := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		if err := rsa.VerifyPKCS1v15(f.pub, crypto.SHA256, d[:], sig); err != nil {
			t.Errorf("the assertion's signature: %v", err)
		}
		iat, exp := c["iat"].(float64), c["exp"].(float64)
		if h["alg"] != "RS256" || h["kid"] != "k1" || c["iss"] != "uploader@example.iam.gserviceaccount.com" || c["scope"] != playScope ||
			c["aud"] != "https://oauth2.googleapis.com/token" || exp-iat != 3600 || time.Since(time.Unix(int64(iat), 0)) > time.Minute {
			t.Errorf("assertion: %v %v", h, c)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "ya29.test", "expires_in": 3599, "token_type": "Bearer"})
		return
	}
	if r.Header.Get("Authorization") != "Bearer ya29.test" {
		t.Errorf("%s %s: Authorization %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
	}
	edits := "/androidpublisher/v3/applications/land.example.todos/edits"
	if f.failOn != "" && strings.Contains(r.Method+" "+r.URL.Path, f.failOn) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error": {"code": 403, "message": "The caller does not have permission"}}`)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == edits:
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "edit-1", "expiryTimeSeconds": "1900000000"})
	case r.Method == http.MethodPost && r.URL.Path == "/upload"+edits+"/edit-1/bundles":
		if r.URL.Query().Get("uploadType") != "media" || r.Header.Get("Content-Type") != "application/octet-stream" {
			t.Errorf("upload: %s %s", r.URL.RawQuery, r.Header.Get("Content-Type"))
		}
		f.uploaded, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(map[string]any{"versionCode": 7, "sha256": "x"})
	case r.Method == http.MethodPut && r.URL.Path == edits+"/edit-1/tracks/internal":
		_ = json.NewDecoder(r.Body).Decode(&f.track)
		_, _ = io.WriteString(w, `{}`)
	case r.Method == http.MethodPost && r.URL.Path == edits+"/edit-1:commit":
		_, _ = io.WriteString(w, `{"id": "edit-1"}`)
	case r.Method == http.MethodDelete && r.URL.Path == edits+"/edit-1":
		w.WriteHeader(http.StatusNoContent)
	default:
		t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}
}

// signedBundle writes a bundle for land.example.todos, versionCode 7,
// with a JAR signature's files (ReadBundle only looks for them).
func signedBundle(t *testing.T, dir string, signed bool) string {
	t.Helper()
	files := map[string][]byte{
		"BundleConfig.pb":                   bundleConfig(),
		"base/manifest/AndroidManifest.xml": protoManifest("land.example.todos", "7", "1.2.0", false),
		"base/dex/classes.dex":              []byte("dex"),
		"base/lib/arm64-v8a/libgojni.so":    []byte("elf"),
	}
	if signed {
		files["META-INF/UPLOAD.SF"] = []byte("sf")
		files["META-INF/UPLOAD.RSA"] = []byte("rsa")
	}
	path := filepath.Join(dir, "Todos.aab")
	writeZip(t, path, files)
	return path
}

func TestSubmitPlay(t *testing.T) {
	app := submitApp(t)
	aab := signedBundle(t, app, true)
	sa, key := testServiceAccount(t)
	fake := &fakePlay{t: t, pub: &key.PublicKey}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	env := map[string]string{"GOOGLE_PLAY_SERVICE_ACCOUNT": sa}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	opts := SubmitOptions{AppDir: app, Android: true, File: aab, Lookup: lookup, playAPI: srv.URL, playToken: srv.URL + "/token", httpClient: srv.Client()}

	// A dry run checks and sends nothing.
	dry := opts
	dry.DryRun = true
	res, err := Submit(context.Background(), dry)
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 0 || res.Package != "land.example.todos" || res.Build != "7" || res.Track != "internal" || len(res.SHA256) != 64 {
		t.Fatalf("dry run: %+v, calls %v", res, fake.calls)
	}

	res, err = Submit(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	want := "POST /token, POST /androidpublisher/v3/applications/land.example.todos/edits, " +
		"POST /upload/androidpublisher/v3/applications/land.example.todos/edits/edit-1/bundles, " +
		"PUT /androidpublisher/v3/applications/land.example.todos/edits/edit-1/tracks/internal, " +
		"POST /androidpublisher/v3/applications/land.example.todos/edits/edit-1:commit"
	if got := strings.Join(fake.calls, ", "); got != want {
		t.Fatalf("calls:\n%s\nwant\n%s", got, want)
	}
	raw, _ := os.ReadFile(aab)
	if string(fake.uploaded) != string(raw) || res.EditID != "edit-1" {
		t.Errorf("uploaded %d bytes of %d; edit %q", len(fake.uploaded), len(raw), res.EditID)
	}
	rel := fake.track["releases"].([]any)[0].(map[string]any)
	if fake.track["track"] != "internal" || rel["status"] != "completed" || rel["versionCodes"].([]any)[0] != "7" || rel["name"] != "1.2.0 (7)" {
		t.Errorf("track: %v", fake.track)
	}

	// A refused track update abandons the edit, and says why.
	fake.calls, fake.failOn = nil, "PUT"
	_, err = Submit(context.Background(), opts)
	if err == nil || !strings.Contains(err.Error(), "does not have permission") || !strings.Contains(err.Error(), "internal track in Google Play") {
		t.Fatalf("refused: %v", err)
	}
	if last := fake.calls[len(fake.calls)-1]; last != "DELETE /androidpublisher/v3/applications/land.example.todos/edits/edit-1" {
		t.Errorf("the edit wasn't deleted: %v", fake.calls)
	}

	// What's checked before anything is sent.
	fake.calls = nil
	for _, tc := range []struct {
		name   string
		change func(o *SubmitOptions)
		want   string
	}{
		{"unsigned", func(o *SubmitOptions) { o.File = signedBundle(t, t.TempDir(), false) }, "isn't signed"},
		{"no account", func(o *SubmitOptions) { o.Lookup = func(string) (string, bool) { return "", false } }, "GOOGLE_PLAY_SERVICE_ACCOUNT"},
		{"not JSON", func(o *SubmitOptions) {
			o.Lookup = func(string) (string, bool) { return "{nope", true }
		}, "isn't a service account"},
		{"an APK", func(o *SubmitOptions) {
			o.File = filepath.Join(t.TempDir(), "Todos.apk")
			_ = os.WriteFile(o.File, []byte("x"), 0o644)
		}, "takes an .aab"},
		{"other token host", func(o *SubmitOptions) {
			o.Lookup = func(string) (string, bool) {
				return strings.Replace(sa, "oauth2.googleapis.com", "evil.example", 1), true
			}
		}, "isn't Google's"},
		{"status", func(o *SubmitOptions) { o.Status = "halted" }, "use completed or draft"},
	} {
		o := opts
		tc.change(&o)
		_, err := Submit(context.Background(), o)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, err)
		}
		if err != nil && strings.Contains(err.Error(), "PRIVATE KEY") {
			t.Errorf("%s: the error shows the key", tc.name)
		}
	}
	if len(fake.calls) != 0 {
		t.Errorf("checks sent requests: %v", fake.calls)
	}
}

// testIPA writes an .ipa of land.example.todos, signed for the store or,
// with devices, for development.
func testIPA(t *testing.T, dir string, devices bool) string {
	t.Helper()
	info, err := encodePlist(map[string]any{"CFBundleIdentifier": "land.example.todos", "CFBundleShortVersionString": "1.2.0", "CFBundleVersion": "7"})
	if err != nil {
		t.Fatal(err)
	}
	profile := "<plist><dict><key>Name</key><string>Todos App Store</string></dict></plist>"
	if devices {
		profile = "<plist><dict><key>ProvisionedDevices</key><array><string>x</string></array></dict></plist>"
	}
	path := filepath.Join(dir, "Todos.ipa")
	writeZip(t, path, map[string][]byte{
		"Payload/Todos.app/Info.plist":                   info,
		"Payload/Todos.app/Todos":                        []byte("binary"),
		"Payload/Todos.app/embedded.mobileprovision":     []byte("cms" + profile),
		"Payload/Todos.app/_CodeSignature/CodeResources": []byte("sig"),
	})
	return path
}

func TestSubmitASC(t *testing.T) {
	app := submitApp(t)
	ipa := testIPA(t, app, false)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	p8 := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	keyFile := filepath.Join(t.TempDir(), "AuthKey_ABC123.p8")
	_ = os.WriteFile(keyFile, []byte(p8), 0o600)
	env := map[string]string{"APP_STORE_CONNECT_ISSUER_ID": "69a6de7e-0000-47e3-e053-5b8c7c11a4d1", "APP_STORE_CONNECT_KEY_ID": "ABC123",
		"APP_STORE_CONNECT_KEY": keyFile}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }

	var apiCalls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiCalls = append(apiCalls, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if err := verifyES256(token, &key.PublicKey); err != nil {
			t.Error(err)
		}
		h, c := jwtParts(t, token)
		if h["alg"] != "ES256" || h["kid"] != "ABC123" || c["iss"] != env["APP_STORE_CONNECT_ISSUER_ID"] || c["aud"] != "appstoreconnect-v1" ||
			c["exp"].(float64)-c["iat"].(float64) != 1200 {
			t.Errorf("token: %v %v", h, c)
		}
		if q, _ := url.QueryUnescape(r.URL.RawQuery); !strings.Contains(q, "filter[bundleId]=land.example.todos") {
			t.Errorf("query %q", q)
		}
		_, _ = io.WriteString(w, `{"data": [{"type": "apps", "id": "1234567890"}]}`)
	}))
	defer srv.Close()
	var altool [][]string
	var keySeen string
	run := func(args, _ []string) ([]byte, error) {
		altool = append(altool, args)
		for i, a := range args {
			if a == "--p8-file-path" {
				b, err := os.ReadFile(args[i+1])
				if err != nil {
					t.Errorf("altool's key: %v", err)
				}
				keySeen = string(b)
			}
		}
		return []byte(`Running altool…` + "\n" + `{"os-version":"27","details":{"delivery-uuid":"d-1"},"success-message":"No errors uploading"}`), nil
	}
	opts := SubmitOptions{AppDir: app, File: ipa, Lookup: lookup, ascAPI: srv.URL, runAltool: run, httpClient: srv.Client()}

	dry := opts
	dry.DryRun = true
	res, err := Submit(context.Background(), dry)
	if err != nil {
		t.Fatal(err)
	}
	if len(apiCalls) != 0 || len(altool) != 0 || res.Package != "land.example.todos" || res.Version != "1.2.0" || res.Build != "7" {
		t.Fatalf("dry run: %+v %v %v", res, apiCalls, altool)
	}

	res, err = Submit(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(apiCalls) != 1 || len(altool) != 1 || res.Delivery != "d-1" {
		t.Fatalf("upload: %+v %v %v", res, apiCalls, altool)
	}
	args := strings.Join(altool[0], " ")
	if !strings.HasPrefix(args, "--upload-package "+ipa+" --api-key ABC123 --api-issuer "+env["APP_STORE_CONNECT_ISSUER_ID"]+" --p8-file-path "+keyFile) ||
		strings.Contains(args, "BEGIN") || keySeen != p8 {
		t.Errorf("altool %s", args)
	}

	// A key given as its contents goes to altool in a temporary file that
	// is gone afterwards.
	env["APP_STORE_CONNECT_KEY"] = p8
	altool = nil
	if _, err := Submit(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	tmpKey := altool[0][7]
	if keySeen != p8 || filepath.Base(tmpKey) != "AuthKey_ABC123.p8" || strings.Contains(strings.Join(altool[0], " "), "BEGIN") {
		t.Errorf("inline key: %v", altool[0])
	}
	if _, err := os.Stat(tmpKey); err == nil {
		t.Error("the temporary key is still there")
	}

	for _, tc := range []struct {
		name   string
		change func(o *SubmitOptions)
		want   string
	}{
		{"development build", func(o *SubmitOptions) { o.File = testIPA(t, t.TempDir(), true) }, "development or ad hoc"},
		{"no key", func(o *SubmitOptions) {
			o.Lookup = func(k string) (string, bool) { return "", false }
		}, "APP_STORE_CONNECT_ISSUER_ID, APP_STORE_CONNECT_KEY, APP_STORE_CONNECT_KEY_ID"},
		{"an RSA key", func(o *SubmitOptions) {
			sa, _ := testServiceAccount(t)
			var m map[string]string
			_ = json.Unmarshal([]byte(sa), &m)
			o.Lookup = func(k string) (string, bool) {
				if k == "APP_STORE_CONNECT_KEY" {
					return m["private_key"], true
				}
				return lookup(k)
			}
		}, "isn't an App Store Connect key"},
		{"an .aab", func(o *SubmitOptions) { o.File = signedBundle(t, t.TempDir(), true) }, "takes an .ipa"},
	} {
		o := opts
		apiCalls, altool = nil, nil
		tc.change(&o)
		_, err := Submit(context.Background(), o)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, err)
		}
		if len(apiCalls) != 0 || len(altool) != 0 {
			t.Errorf("%s: sent %v %v", tc.name, apiCalls, altool)
		}
	}
}
