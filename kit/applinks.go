package kit

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
)

// AppLinks say which Tern Native apps may open the site's links:
// universal links on iOS and App Links on Android (tern.json:
// mobile.links), and use its passkeys: the same files say the apps share
// the site's credentials (webcredentials on iOS, get_login_creds on
// Android). tern gen fills them in from tern.json, and the app serves
// /.well-known/apple-app-site-association and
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
		// webcredentials lets the apps use the site's passkeys.
		type detail struct {
			AppIDs     []string            `json:"appIDs"`
			Components []map[string]string `json:"components"`
		}
		v = map[string]any{
			"applinks":       map[string]any{"details": []detail{{AppIDs: l.AppleAppIDs, Components: []map[string]string{{"/": "*"}}}}},
			"webcredentials": map[string]any{"apps": l.AppleAppIDs},
		}
	case assetLinks:
		if l.AndroidPackage == "" {
			return false
		}
		v = []map[string]any{{
			// Links, and the site's passkeys and passwords.
			"relation": []string{"delegate_permission/common.handle_all_urls", "delegate_permission/common.get_login_creds"},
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

// NativeOrigins are the origins the site's Android app signs passkey
// requests with: android:apk-key-hash: and the base64url SHA-256 of a
// certificate that signs it (AndroidFingerprints), as Credential Manager
// writes them in clientDataJSON. The iOS app signs with the site's own
// https origin. None without an Android app.
func (l *AppLinks) NativeOrigins() []string {
	if l == nil || l.AndroidPackage == "" {
		return nil
	}
	var out []string
	for _, fp := range l.AndroidFingerprints {
		b, err := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(fp), ":", ""))
		if err != nil || len(b) != 32 {
			continue
		}
		out = append(out, "android:apk-key-hash:"+base64.RawURLEncoding.EncodeToString(b))
	}
	return out
}
