package kit

import (
	"encoding/json"
	"testing"
)

// TestAppLinks serves the files that let the native apps open the site's
// links, at the domain's root even under a base path.
func TestAppLinks(t *testing.T) {
	m := testManifest()
	m.BasePath = "/app"
	m.AppLinks = &AppLinks{AppleAppIDs: []string{"ABCDE12345.com.example.shelf"}, AndroidPackage: "com.example.shelf", AndroidFingerprints: []string{"14:6D:E9"}}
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
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &aasa); err != nil || len(aasa.Applinks.Details) != 1 || aasa.Applinks.Details[0].AppIDs[0] != "ABCDE12345.com.example.shelf" || aasa.Applinks.Details[0].Components[0]["/"] != "*" {
		t.Fatalf("apple-app-site-association: %s", rec.Body)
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
	if err := json.Unmarshal(rec.Body.Bytes(), &links); err != nil || rec.Code != 200 || len(links) != 1 || links[0].Target.Package != "com.example.shelf" || links[0].Target.Fingerprints[0] != "14:6D:E9" || links[0].Relation[0] != "delegate_permission/common.handle_all_urls" {
		t.Fatalf("assetlinks.json: %d %s", rec.Code, rec.Body)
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
