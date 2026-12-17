package kit

import (
	"encoding/json"
	"net/http"
)

// AppLinks say which Tern Native apps may open the site's links:
// universal links on iOS and App Links on Android (tern.json:
// mobile.links). tern gen fills them in from tern.json, and the app
// serves /.well-known/apple-app-site-association and
// /.well-known/assetlinks.json from them, at the domain's root.
type AppLinks struct {
	// AppleAppIDs are the iOS apps, as TEAMID.bundle.id.
	AppleAppIDs []string
	// AndroidPackage is the Android app's application ID, and
	// AndroidFingerprints the SHA-256 fingerprints of the certificates
	// that sign it.
	AndroidPackage      string
	AndroidFingerprints []string
}

// Paths of the files that prove the apps are the site's.
const (
	appleAppSiteAssociation = "/.well-known/apple-app-site-association"
	assetLinks              = "/.well-known/assetlinks.json"
)

// serve answers the two files, and reports whether it did.
func (l *AppLinks) serve(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	var v any
	switch r.URL.Path {
	case appleAppSiteAssociation:
		if len(l.AppleAppIDs) == 0 {
			return false
		}
		// Every path opens in the app; iOS 13 and newer read components.
		type detail struct {
			AppIDs     []string            `json:"appIDs"`
			Components []map[string]string `json:"components"`
		}
		v = map[string]any{"applinks": map[string]any{"details": []detail{{AppIDs: l.AppleAppIDs, Components: []map[string]string{{"/": "*"}}}}}}
	case assetLinks:
		if l.AndroidPackage == "" {
			return false
		}
		v = []map[string]any{{
			"relation": []string{"delegate_permission/common.handle_all_urls"},
			"target":   map[string]any{"namespace": "android_app", "package_name": l.AndroidPackage, "sha256_cert_fingerprints": l.AndroidFingerprints},
		}}
	default:
		return false
	}
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if r.Method == http.MethodGet {
		_, _ = w.Write(b)
	}
	return true
}
