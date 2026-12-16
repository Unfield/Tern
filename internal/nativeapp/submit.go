package nativeapp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Unfield/Tern/settings"
)

// tern native submit: uploads a store build. An .ipa goes to App Store
// Connect with Xcode's altool and an App Store Connect API key; an .aab
// goes to Google Play through the Android Publisher API (an edit: insert,
// upload the bundle, put it on a track, commit) with a service account.
// Credentials come from the environment (or the app's .env) only, as
// settings.Secrets, and never show in output. -dry-run checks the file
// and the credentials (it signs a token, but sends nothing) and prints
// what it would upload.

// SubmitOptions configure Submit.
type SubmitOptions struct {
	AppDir string
	// Android submits an .aab to Google Play, else an .ipa to App Store
	// Connect.
	Android bool
	// File is the .ipa or .aab. Default: the store build in
	// dist/ios/release or dist/android/release.
	File string
	// Track is Google Play's track: internal (the default), alpha, beta
	// or production. Status is the release's status: completed (the
	// default) or draft (for an app Play hasn't published yet).
	Track, Status string
	// DryRun checks everything and uploads nothing.
	DryRun bool
	// Lookup reads the credentials: the environment, then the app's .env.
	Lookup func(string) (string, bool)
	Log    io.Writer

	// For tests: Google's and Apple's endpoints, and altool.
	playAPI, playToken, ascAPI string
	runAltool                  func(args, env []string) ([]byte, error)
	httpClient                 *http.Client
}

// ASCKey is an App Store Connect API key (Users and Access › Integrations).
type ASCKey struct {
	IssuerID string `env:"APP_STORE_CONNECT_ISSUER_ID"`
	KeyID    string `env:"APP_STORE_CONNECT_KEY_ID"`
	// Key is the .p8 file's path, or its contents (for CI secrets).
	Key settings.Secret `env:"APP_STORE_CONNECT_KEY"`
}

// PlayAccount is a Google Cloud service account with access to the app in
// Play Console.
type PlayAccount struct {
	// JSON is the service account's key file's path, or its contents.
	JSON settings.Secret `env:"GOOGLE_PLAY_SERVICE_ACCOUNT"`
}

// SubmitResult says what was (or, for a dry run, would be) uploaded.
type SubmitResult struct {
	File    string
	Size    int64
	SHA256  string
	Package string
	Version string
	Build   string
	// Track, for Google Play.
	Track string
	// EditID and VersionCode are Play's answer; Delivery altool's.
	EditID   string
	Delivery string
}

// Submit uploads (or checks, for a dry run) a store build.
func Submit(ctx context.Context, o SubmitOptions) (*SubmitResult, error) {
	abs, err := filepath.Abs(o.AppDir)
	if err != nil {
		return nil, err
	}
	c, err := LoadConfig(abs)
	if err != nil {
		return nil, err
	}
	if o.Lookup == nil {
		o.Lookup = os.LookupEnv
	}
	if o.httpClient == nil {
		o.httpClient = &http.Client{Timeout: 30 * time.Minute}
	}
	if o.File == "" {
		dir, ext := filepath.Join(abs, "dist", "ios", "release"), ".ipa"
		if o.Android {
			dir, ext = filepath.Join(abs, "dist", "android", "release"), ".aab"
		}
		o.File = filepath.Join(dir, c.ProjectName()+ext)
	}
	st, err := os.Stat(o.File)
	if err != nil {
		return nil, fmt.Errorf("%s: %w (build it with tern native build -release%s)", o.File, err, map[bool]string{true: " -android"}[o.Android])
	}
	sum, err := fileSHA256(o.File)
	if err != nil {
		return nil, err
	}
	res := &SubmitResult{File: o.File, Size: st.Size(), SHA256: sum}
	if o.Android {
		return res, submitPlay(ctx, o, c, res)
	}
	return res, submitASC(ctx, o, c, res)
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// secretOrFile is a setting that holds a file's path or its contents.
func secretOrFile(s settings.Secret, looksLike string) ([]byte, error) {
	v := strings.TrimSpace(s.Reveal())
	if strings.HasPrefix(v, looksLike) {
		return []byte(v), nil
	}
	return os.ReadFile(v)
}

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// signJWT makes a JWT with header and claims, signed by sign.
func signJWT(header, claims map[string]any, sign func(digest []byte) ([]byte, error)) (string, error) {
	h, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	c, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	input := b64url(h) + "." + b64url(c)
	d := sha256.Sum256([]byte(input))
	sig, err := sign(d[:])
	if err != nil {
		return "", err
	}
	return input + "." + b64url(sig), nil
}

// App Store Connect.

// loadASCKey reads and checks the API key.
func loadASCKey(lookup func(string) (string, bool)) (ASCKey, *ecdsa.PrivateKey, error) {
	var k ASCKey
	if err := settings.LoadFrom(&k, lookup); err != nil {
		return k, nil, err
	}
	var missing []string
	for name, v := range map[string]string{"APP_STORE_CONNECT_ISSUER_ID": k.IssuerID, "APP_STORE_CONNECT_KEY_ID": k.KeyID, "APP_STORE_CONNECT_KEY": k.Key.Reveal()} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return k, nil, fmt.Errorf("uploading to App Store Connect needs an API key: set %s (in the environment or the app's .env; the key is the .p8 file's path or its contents)",
			strings.Join(sortedStrings(missing), ", "))
	}
	raw, err := secretOrFile(k.Key, "-----BEGIN")
	if err != nil {
		return k, nil, fmt.Errorf("APP_STORE_CONNECT_KEY: %w", err)
	}
	blk, _ := pem.Decode(raw)
	if blk == nil {
		return k, nil, errors.New("APP_STORE_CONNECT_KEY isn't a .p8 key (PEM)")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return k, nil, fmt.Errorf("APP_STORE_CONNECT_KEY: %w", err)
	}
	ec, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || ec.Curve.Params().BitSize != 256 {
		return k, nil, errors.New("APP_STORE_CONNECT_KEY isn't an App Store Connect key (ES256, P-256)")
	}
	return k, ec, nil
}

// ascToken is an App Store Connect API token: ES256, valid 20 minutes.
func ascToken(k ASCKey, key *ecdsa.PrivateKey, now time.Time) (string, error) {
	return signJWT(map[string]any{"alg": "ES256", "kid": k.KeyID, "typ": "JWT"},
		map[string]any{"iss": k.IssuerID, "iat": now.Unix(), "exp": now.Add(20 * time.Minute).Unix(), "aud": "appstoreconnect-v1"},
		func(d []byte) ([]byte, error) {
			r, s, err := ecdsa.Sign(rand.Reader, key, d)
			if err != nil {
				return nil, err
			}
			// JWS wants r and s, 32 bytes each.
			sig := make([]byte, 64)
			r.FillBytes(sig[:32])
			s.FillBytes(sig[32:])
			return sig, nil
		})
}

// verifyES256 checks a JWT's ES256 signature (for -dry-run and tests).
func verifyES256(token string, pub *ecdsa.PublicKey) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errors.New("not a JWT")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != 64 {
		return errors.New("bad ES256 signature")
	}
	d := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(pub, d[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		return errors.New("the ES256 signature doesn't verify")
	}
	return nil
}

// ipaInfo reads an .ipa's app: bundle identifier, version, build, and
// whether it is signed with a provisioning profile for the App Store.
func ipaInfo(ipa string) (id, version, build string, signed bool, err error) {
	r, err := zip.OpenReader(ipa)
	if err != nil {
		return "", "", "", false, fmt.Errorf("%s: %w", ipa, err)
	}
	defer func() { _ = r.Close() }()
	var info []byte
	var profile, codesig bool
	for _, f := range r.File {
		parts := strings.Split(f.Name, "/")
		if len(parts) != 3 || parts[0] != "Payload" || !strings.HasSuffix(parts[1], ".app") {
			if len(parts) == 4 && parts[0] == "Payload" && parts[2] == "_CodeSignature" && parts[3] == "CodeResources" {
				codesig = true
			}
			continue
		}
		switch parts[2] {
		case "Info.plist":
			rc, err := f.Open()
			if err != nil {
				return "", "", "", false, err
			}
			info, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return "", "", "", false, err
			}
		case "embedded.mobileprovision":
			// The profile's plist is in its signature's content, as
			// text: development and ad hoc profiles list devices.
			rc, err := f.Open()
			if err != nil {
				return "", "", "", false, err
			}
			raw, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return "", "", "", false, err
			}
			if bytes.Contains(raw, []byte("<key>ProvisionedDevices</key>")) {
				return "", "", "", false, fmt.Errorf("%s is signed for development or ad hoc (its profile lists devices); App Store Connect takes app-store-connect builds", ipa)
			}
			profile = true
		}
	}
	if info == nil {
		return "", "", "", false, fmt.Errorf("%s has no Payload/*.app/Info.plist: not an .ipa", ipa)
	}
	if bytes.HasPrefix(info, []byte("bplist")) {
		cmd := exec.Command("/usr/bin/plutil", "-convert", "xml1", "-o", "-", "-")
		cmd.Stdin = bytes.NewReader(info)
		if info, err = cmd.Output(); err != nil {
			return "", "", "", false, fmt.Errorf("plutil: %w", err)
		}
	}
	v, err := decodePlist(info)
	if err != nil {
		return "", "", "", false, err
	}
	m, _ := v.(map[string]any)
	return plistString(m, "CFBundleIdentifier"), plistString(m, "CFBundleShortVersionString"), plistString(m, "CFBundleVersion"), profile && codesig, nil
}

func submitASC(ctx context.Context, o SubmitOptions, c Config, res *SubmitResult) error {
	if filepath.Ext(o.File) != ".ipa" {
		return fmt.Errorf("%s: App Store Connect takes an .ipa (tern native build -release)", o.File)
	}
	id, version, build, signed, err := ipaInfo(o.File)
	if err != nil {
		return err
	}
	res.Package, res.Version, res.Build = id, version, build
	if id != c.BundleID {
		return fmt.Errorf("%s is %s, not mobile.bundleId %s", o.File, id, c.BundleID)
	}
	if !signed {
		return fmt.Errorf("%s isn't signed with a provisioning profile; export it with tern native build -release", o.File)
	}
	k, key, err := loadASCKey(o.Lookup)
	if err != nil {
		return err
	}
	token, err := ascToken(k, key, time.Now())
	if err != nil {
		return err
	}
	if err := verifyES256(token, &key.PublicKey); err != nil {
		return err
	}
	if o.DryRun {
		return nil
	}
	api := o.ascAPI
	if api == "" {
		api = "https://api.appstoreconnect.apple.com"
	}
	// The app must exist in App Store Connect before its first build.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/v1/apps?filter%5BbundleId%5D="+url.QueryEscape(id)+"&fields%5Bapps%5D=bundleId,name", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	var apps struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := doJSON(o.httpClient, req, &apps); err != nil {
		return fmt.Errorf("looking up the app in App Store Connect: %w", err)
	}
	if len(apps.Data) == 0 {
		return fmt.Errorf("no app %s in App Store Connect: create it under Apps (+, New App) first", id)
	}
	// altool reads the key from a file; one given as contents goes into
	// a private temporary file for the upload.
	keyPath := strings.TrimSpace(k.Key.Reveal())
	if strings.HasPrefix(keyPath, "-----BEGIN") {
		dir, err := os.MkdirTemp("", "tern-asc-")
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(dir) }()
		keyPath = filepath.Join(dir, "AuthKey_"+k.KeyID+".p8")
		if err := os.WriteFile(keyPath, []byte(k.Key.Reveal()), 0o600); err != nil {
			return err
		}
	}
	run := o.runAltool
	if run == nil {
		run = func(args, env []string) ([]byte, error) {
			cmd := exec.CommandContext(ctx, "xcrun", append([]string{"altool"}, args...)...)
			cmd.Env = append(os.Environ(), env...)
			return cmd.CombinedOutput()
		}
	}
	out, err := run([]string{"--upload-package", o.File, "--api-key", k.KeyID, "--api-issuer", k.IssuerID,
		"--p8-file-path", keyPath, "--output-format", "json"}, nil)
	if err != nil {
		return fmt.Errorf("xcrun altool --upload-package: %w\n%s", err, tail(string(out), "altool"))
	}
	var answer struct {
		Details struct {
			DeliveryUUID string `json:"delivery-uuid"`
		} `json:"details"`
		DeliveryUUID string `json:"delivery-uuid"`
	}
	if i := bytes.IndexByte(out, '{'); i >= 0 {
		_ = json.Unmarshal(out[i:], &answer)
	}
	res.Delivery = answer.Details.DeliveryUUID
	if res.Delivery == "" {
		res.Delivery = answer.DeliveryUUID
	}
	return nil
}

// doJSON sends req and decodes a 2xx answer into v; other answers are
// errors with the service's message.
func doJSON(client *http.Client, req *http.Request, v any) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 600 {
			msg = msg[:600] + "…"
		}
		return fmt.Errorf("%s %s: %s: %s", req.Method, req.URL.Path, resp.Status, msg)
	}
	if v == nil || len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, v)
}

// Google Play.

type serviceAccount struct {
	Type         string `json:"type"`
	ClientEmail  string `json:"client_email"`
	PrivateKey   string `json:"private_key"`
	PrivateKeyID string `json:"private_key_id"`
	TokenURI     string `json:"token_uri"`
}

// playScope is the Android Publisher API's OAuth scope.
const playScope = "https://www.googleapis.com/auth/androidpublisher"

// loadPlayAccount reads and checks the service account.
func loadPlayAccount(lookup func(string) (string, bool)) (*serviceAccount, *rsa.PrivateKey, error) {
	var a PlayAccount
	if err := settings.LoadFrom(&a, lookup); err != nil {
		return nil, nil, err
	}
	if a.JSON == "" {
		return nil, nil, errors.New("uploading to Google Play needs a service account: set GOOGLE_PLAY_SERVICE_ACCOUNT to its JSON key file's path or contents " +
			"(in the environment or the app's .env), and give the account access to the app in Play Console (Users and permissions)")
	}
	raw, err := secretOrFile(a.JSON, "{")
	if err != nil {
		return nil, nil, fmt.Errorf("GOOGLE_PLAY_SERVICE_ACCOUNT: %w", err)
	}
	var sa serviceAccount
	if err := json.Unmarshal(raw, &sa); err != nil {
		return nil, nil, fmt.Errorf("GOOGLE_PLAY_SERVICE_ACCOUNT isn't a service account's JSON key: %w", err)
	}
	if sa.Type != "service_account" || sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, nil, errors.New("GOOGLE_PLAY_SERVICE_ACCOUNT isn't a service account's JSON key (type service_account, client_email, private_key)")
	}
	blk, _ := pem.Decode([]byte(sa.PrivateKey))
	if blk == nil {
		return nil, nil, errors.New("GOOGLE_PLAY_SERVICE_ACCOUNT: private_key isn't PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("GOOGLE_PLAY_SERVICE_ACCOUNT: private_key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, nil, errors.New("GOOGLE_PLAY_SERVICE_ACCOUNT: private_key isn't an RSA key")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	u, err := url.Parse(sa.TokenURI)
	google := err == nil && (u.Host == "accounts.google.com" || strings.HasSuffix(u.Host, ".googleapis.com"))
	if !google || u.Scheme != "https" {
		return nil, nil, fmt.Errorf("GOOGLE_PLAY_SERVICE_ACCOUNT: token_uri %q isn't Google's", sa.TokenURI)
	}
	return &sa, key, nil
}

// playAssertion is the service account's JWT for the token endpoint
// (RS256, an hour).
func playAssertion(sa *serviceAccount, key *rsa.PrivateKey, aud string, now time.Time) (string, error) {
	header := map[string]any{"alg": "RS256", "typ": "JWT"}
	if sa.PrivateKeyID != "" {
		header["kid"] = sa.PrivateKeyID
	}
	return signJWT(header,
		map[string]any{"iss": sa.ClientEmail, "scope": playScope, "aud": aud, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()},
		func(d []byte) ([]byte, error) { return rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, d) })
}

// play is an Android Publisher API client for one app.
type play struct {
	client           *http.Client
	api, pkg, bearer string
}

func (p *play) do(ctx context.Context, method, path string, body io.Reader, contentType string, v any) error {
	req, err := http.NewRequestWithContext(ctx, method, p.api+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.bearer)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return doJSON(p.client, req, v)
}

func (p *play) edits() string {
	return "/androidpublisher/v3/applications/" + url.PathEscape(p.pkg) + "/edits"
}

func submitPlay(ctx context.Context, o SubmitOptions, c Config, res *SubmitResult) error {
	if filepath.Ext(o.File) != ".aab" {
		return fmt.Errorf("%s: Google Play takes an .aab (tern native build -android -release)", o.File)
	}
	b, err := ReadBundle(o.File)
	if err != nil {
		return err
	}
	res.Package, res.Version, res.Build = b.Package, b.VersionName, strconv.Itoa(b.VersionCode)
	if b.Package != c.ApplicationID() {
		return fmt.Errorf("%s is %s, not the app's %s", o.File, b.Package, c.ApplicationID())
	}
	if !b.Signed {
		return fmt.Errorf("%s isn't signed; Google Play takes bundles signed with the upload key (tern native build -android -release)", o.File)
	}
	if b.Debuggable {
		return fmt.Errorf("%s is debuggable, which Google Play refuses", o.File)
	}
	track := o.Track
	if track == "" {
		track = "internal"
	}
	status := o.Status
	if status == "" {
		status = "completed"
	}
	if status != "completed" && status != "draft" {
		return fmt.Errorf("-status %q: use completed or draft", status)
	}
	res.Track = track
	sa, key, err := loadPlayAccount(o.Lookup)
	if err != nil {
		return err
	}
	tokenURL := sa.TokenURI
	if o.playToken != "" {
		tokenURL = o.playToken
	}
	assertion, err := playAssertion(sa, key, sa.TokenURI, time.Now())
	if err != nil {
		return err
	}
	if o.DryRun {
		return nil
	}
	// The access token.
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := doJSON(o.httpClient, req, &tok); err != nil {
		return fmt.Errorf("getting an access token from Google: %w", err)
	}
	if tok.AccessToken == "" {
		return errors.New("the token endpoint answered without an access token")
	}
	api := o.playAPI
	if api == "" {
		api = "https://androidpublisher.googleapis.com"
	}
	p := &play{client: o.httpClient, api: api, pkg: b.Package, bearer: tok.AccessToken}
	var edit struct {
		ID string `json:"id"`
	}
	if err := p.do(ctx, http.MethodPost, p.edits(), strings.NewReader("{}"), "application/json", &edit); err != nil {
		return fmt.Errorf("opening an edit in Google Play: %w", err)
	}
	res.EditID = edit.ID
	editPath := p.edits() + "/" + url.PathEscape(edit.ID)
	abandon := func(err error) error {
		// The edit goes, so that the next submit starts clean.
		_ = p.do(context.WithoutCancel(ctx), http.MethodDelete, editPath, nil, "", nil)
		return err
	}
	f, err := os.Open(o.File)
	if err != nil {
		return abandon(err)
	}
	defer func() { _ = f.Close() }()
	var uploaded struct {
		VersionCode int    `json:"versionCode"`
		SHA256      string `json:"sha256"`
	}
	if err := p.do(ctx, http.MethodPost, "/upload"+editPath+"/bundles?uploadType=media", f, "application/octet-stream", &uploaded); err != nil {
		return abandon(fmt.Errorf("uploading the bundle to Google Play: %w", err))
	}
	if uploaded.VersionCode != 0 && uploaded.VersionCode != b.VersionCode {
		return abandon(fmt.Errorf("the bundle Google Play read has versionCode %d, not %d", uploaded.VersionCode, b.VersionCode))
	}
	release := map[string]any{"versionCodes": []string{strconv.Itoa(b.VersionCode)}, "status": status,
		"name": fmt.Sprintf("%s (%d)", b.VersionName, b.VersionCode)}
	body, _ := json.Marshal(map[string]any{"track": track, "releases": []any{release}})
	if err := p.do(ctx, http.MethodPut, editPath+"/tracks/"+url.PathEscape(track), bytes.NewReader(body), "application/json", nil); err != nil {
		return abandon(fmt.Errorf("setting the %s track in Google Play: %w", track, err))
	}
	if err := p.do(ctx, http.MethodPost, editPath+":commit", nil, "", nil); err != nil {
		return abandon(fmt.Errorf("committing the edit in Google Play: %w", err))
	}
	return nil
}
