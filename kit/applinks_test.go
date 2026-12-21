package kit

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestAppLinks serves the files that let the native apps open the site's
// links, at the domain's root even under a base path.
func TestAppLinks(t *testing.T) {
	m := testManifest()
	m.BasePath = "/app"
	fp := "14:6D:E9:83:C5:73:C6:63:B8:AB:F6:4A:4E:8B:D1:31:57:C0:A2:CA:96:45:F0:83:A8:8F:2B:2B:8F:3A:27:E6"
	m.AppLinks = &AppLinks{AppleAppIDs: []string{"ABCDE12345.com.example.shelf"}, AndroidPackage: "com.example.shelf", AndroidFingerprints: []string{fp}}
	a, _ := newTestApp(t, m)

	rec := do(t, a, "GET", "/.well-known/apple-app-site-association", nil)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("apple-app-site-association: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	var aasa struct {
		Applinks struct {
			Details []struct {
				AppIDs     []string            `json:"appIDs"`
				Components []map[string]string `json:"components"`
			} `json:"details"`
		} `json:"applinks"`
		Webcredentials struct {
			Apps []string `json:"apps"`
		} `json:"webcredentials"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &aasa); err != nil || len(aasa.Applinks.Details) != 1 || aasa.Applinks.Details[0].AppIDs[0] != "ABCDE12345.com.example.shelf" || aasa.Applinks.Details[0].Components[0]["/"] != "*" {
		t.Fatalf("apple-app-site-association: %s", rec.Body)
	}
	// Every path with any query opens in the app: an invite link such as
	// /?server=... or /join/<token> keeps its query (no "?" component
	// limits it).
	if c := aasa.Applinks.Details[0].Components; len(c) != 1 || len(c[0]) != 1 {
		t.Errorf("components limit the links: %v", c)
	}
	if w := aasa.Webcredentials.Apps; len(w) != 1 || w[0] != "ABCDE12345.com.example.shelf" {
		t.Errorf("webcredentials for passkeys: %s", rec.Body)
	}

	rec = do(t, a, "GET", "/.well-known/assetlinks.json", nil)
	var links []struct {
		Relation []string `json:"relation"`
		Target   struct {
			Namespace    string   `json:"namespace"`
			Package      string   `json:"package_name"`
			Fingerprints []string `json:"sha256_cert_fingerprints"`
		} `json:"target"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &links); err != nil || rec.Code != 200 || len(links) != 1 || links[0].Target.Package != "com.example.shelf" || links[0].Target.Fingerprints[0] != fp ||
		strings.Join(links[0].Relation, " ") != "delegate_permission/common.handle_all_urls delegate_permission/common.get_login_creds" {
		t.Fatalf("assetlinks.json: %d %s", rec.Code, rec.Body)
	}

	// The Android app's passkey origin: the certificate's SHA-256 in
	// base64url.
	if o := m.AppLinks.NativeOrigins(); len(o) != 1 || o[0] != "android:apk-key-hash:FG3pg8VzxmO4q_ZKTovRMVfAosqWRfCDqI8rK486J-Y" {
		t.Errorf("native origins %v", o)
	}
	if o := (&AppLinks{AndroidPackage: "x", AndroidFingerprints: []string{"14:6D"}}).NativeOrigins(); len(o) != 0 {
		t.Errorf("a short fingerprint: %v", o)
	}

	// Only what's configured.
	m.AppLinks = &AppLinks{AppleAppIDs: []string{"ABCDE12345.com.example.shelf"}}
	a, _ = newTestApp(t, m)
	if rec := do(t, a, "GET", "/.well-known/assetlinks.json", nil); rec.Code != 404 {
		t.Errorf("assetlinks.json without an Android app: %d", rec.Code)
	}
	if rec := do(t, a, "POST", "/.well-known/apple-app-site-association", nil); rec.Code == 200 {
		t.Errorf("POST: %d", rec.Code)
	}
}
