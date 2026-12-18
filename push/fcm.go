package push

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const fcmScope = "https://www.googleapis.com/auth/firebase.messaging"

type fcmClient struct {
	key      *rsa.PrivateKey
	email    string
	project  string
	tokenURL string
	base     string
	http     *http.Client
	now      func() time.Time

	mu     sync.Mutex
	access string
	exp    time.Time
}

func newFCM(c FCM, hc *http.Client) (*fcmClient, error) {
	var sa struct {
		Type        string `json:"type"`
		ProjectID   string `json:"project_id"`
		PrivateKey  string `json:"private_key"`
		ClientEmail string `json:"client_email"`
		TokenURI    string `json:"token_uri"`
	}
	if err := json.Unmarshal([]byte(c.ServiceAccount.Reveal()), &sa); err != nil {
		return nil, errors.New("push: the FCM service account isn't JSON (paste the whole key file)")
	}
	if sa.Type != "service_account" || sa.ProjectID == "" || sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, errors.New("push: the FCM service account needs type service_account, project_id, client_email and private_key")
	}
	block, _ := pem.Decode([]byte(sa.PrivateKey))
	if block == nil {
		return nil, errors.New("push: the FCM service account's private_key isn't PEM")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("push: FCM private key: %w", err)
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("push: the FCM private key must be RSA")
	}
	tokenURL := sa.TokenURI
	if c.TokenURL != "" {
		tokenURL = c.TokenURL
	}
	if tokenURL == "" {
		tokenURL = "https://oauth2.googleapis.com/token"
	}
	if u, err := url.Parse(tokenURL); err != nil || u.Scheme != "https" {
		return nil, fmt.Errorf("push: the FCM token URL %q must be https", tokenURL)
	}
	base := strings.TrimSuffix(c.BaseURL, "/")
	if base == "" {
		base = "https://fcm.googleapis.com"
	}
	return &fcmClient{key: rk, email: sa.ClientEmail, project: sa.ProjectID, tokenURL: tokenURL, base: base, http: hc, now: time.Now}, nil
}

// accessToken returns an OAuth access token for the service account,
// cached until a minute before it expires.
func (f *fcmClient) accessToken(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	if f.access != "" && now.Before(f.exp.Add(-time.Minute)) {
		return f.access, nil
	}
	assertion, err := signJWT(map[string]any{"alg": "RS256", "typ": "JWT"}, map[string]any{
		"iss": f.email, "scope": fcmScope, "aud": f.tokenURL, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}, f.key)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := f.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("push: fcm token: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}
	_ = json.Unmarshal(b, &tok)
	if res.StatusCode != http.StatusOK || tok.AccessToken == "" {
		return "", &Error{Kind: KindFCM, Status: res.StatusCode, Reason: "token: " + tok.Error}
	}
	f.access, f.exp = tok.AccessToken, now.Add(time.Duration(tok.ExpiresIn)*time.Second)
	return f.access, nil
}

// fcmMessage is the FCM HTTP v1 request body for m to the registration
// token: a data message whose data field "tern" is Tern's payload, with
// no FCM notification. FCM hands a data message to the app's code
// whether or not the app is running, and Tern's Android host shows it,
// with its actions, image, tag and badge, as it shows a UnifiedPush
// message (a notification message would be shown by FCM itself while the
// app is in the background, without them). A message with a title goes
// with high priority, which Android delivers at once, also in Doze; a
// data-only one (or Urgency Low) with normal priority, which Android may
// hold back while the phone is idle.
func fcmMessage(token string, m Message) ([]byte, error) {
	payload, err := json.Marshal(m.Payload())
	if err != nil {
		return nil, fmt.Errorf("push: message data: %w", err)
	}
	android := map[string]any{"ttl": strconv.Itoa(int(m.ttl()/time.Second)) + "s", "priority": "high"}
	if m.Urgency == Low || m.Urgency == VeryLow || m.Title == "" {
		android["priority"] = "normal"
	}
	if m.Tag != "" {
		android["collapse_key"] = m.Tag
	}
	msg := map[string]any{
		"token":   token,
		"data":    map[string]string{"tern": string(payload)},
		"android": android,
	}
	body, err := json.Marshal(map[string]any{"message": msg})
	if err != nil {
		return nil, err
	}
	return body, nil
}

func (f *fcmClient) send(ctx context.Context, sub Subscription, m Message) error {
	u, _ := url.Parse(sub.Endpoint) // checked by kind
	project := fcmPath.FindStringSubmatch(u.Path)[1]
	if project != f.project {
		return fmt.Errorf("push: the subscription is for FCM project %s, the service account's is %s", project, f.project)
	}
	body, err := fcmMessage(u.Fragment, m)
	if err != nil {
		return err
	}
	if len(body) > 8<<10 {
		return fmt.Errorf("push: an FCM message is at most 8 KB, this one is %d bytes", len(body))
	}
	token, err := f.accessToken(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.base+u.Path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := f.http.Do(req)
	if err != nil {
		return fmt.Errorf("push: fcm: %w", err)
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 16<<10))
	_ = res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	if res.StatusCode == http.StatusUnauthorized {
		f.mu.Lock()
		f.access = "" // fetch a new token next time
		f.mu.Unlock()
	}
	var fe struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(b, &fe)
	reason := fe.Error.Status
	for _, d := range fe.Error.Details {
		if d.ErrorCode != "" {
			reason = d.ErrorCode
		}
	}
	e := &Error{Kind: KindFCM, Status: res.StatusCode, Reason: reason, RetryAfter: retryAfter(res.Header)}
	e.gone = res.StatusCode == http.StatusNotFound || reason == "UNREGISTERED"
	return e
}
