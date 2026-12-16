package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Unfield/Tern/push/webpush"
)

// VAPID tokens are valid for 12 hours (RFC 8292 allows 24) and renewed
// when less than one is left.
const vapidLife = 12 * time.Hour

// GenerateVAPIDKeys returns a new VAPID key pair, base64url: keep the
// private key a secret (PUSH_VAPID_PRIVATE_KEY), give the public one to
// the app as applicationServerKey.
func GenerateVAPIDKeys() (private, public string, err error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}
	d, err := k.Bytes()
	if err != nil {
		return "", "", err
	}
	p, err := k.PublicKey.Bytes()
	if err != nil {
		return "", "", err
	}
	return base64.RawURLEncoding.EncodeToString(d), base64.RawURLEncoding.EncodeToString(p), nil
}

type vapidClient struct {
	key     *ecdsa.PrivateKey
	public  string
	subject string
	http    *http.Client
	now     func() time.Time

	mu     sync.Mutex
	tokens map[string]vapidToken // by audience
}

type vapidToken struct {
	jwt string
	exp time.Time
}

func newVAPID(c VAPID, hc *http.Client) (*vapidClient, error) {
	if c.PrivateKey == "" || c.Subject == "" {
		return nil, errors.New("push: VAPID needs the private key and a subject (mailto: or https:)")
	}
	if !strings.HasPrefix(c.Subject, "mailto:") && !strings.HasPrefix(c.Subject, "https://") {
		return nil, fmt.Errorf("push: the VAPID subject %q must be a mailto: or https: URL", c.Subject)
	}
	d, err := b64(strings.TrimSpace(c.PrivateKey.Reveal()))
	if err != nil {
		return nil, errors.New("push: the VAPID private key must be base64url (GenerateVAPIDKeys)")
	}
	k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return nil, fmt.Errorf("push: VAPID private key: %w", err)
	}
	p, err := k.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	return &vapidClient{key: k, public: base64.RawURLEncoding.EncodeToString(p), subject: c.Subject, http: hc, now: time.Now, tokens: map[string]vapidToken{}}, nil
}

func (v *vapidClient) token(aud string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	if t, ok := v.tokens[aud]; ok && t.exp.Sub(now) > time.Hour {
		return t.jwt, nil
	}
	exp := now.Add(vapidLife)
	jwt, err := signJWT(map[string]any{"typ": "JWT", "alg": "ES256"}, map[string]any{"aud": aud, "exp": exp.Unix(), "sub": v.subject}, v.key)
	if err != nil {
		return "", err
	}
	if len(v.tokens) > 1000 {
		clear(v.tokens) // push services are few; don't grow without end
	}
	v.tokens[aud] = vapidToken{jwt, exp}
	return jwt, nil
}

var topicRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// topic fits a tag into the Topic header: at most 32 base64url
// characters (RFC 8030, section 5.4).
func topic(tag string) string {
	if topicRe.MatchString(tag) {
		return tag
	}
	sum := sha256.Sum256([]byte(tag))
	return base64.RawURLEncoding.EncodeToString(sum[:24])
}

func (v *vapidClient) send(ctx context.Context, sub Subscription, m Message) error {
	keys, err := sub.Keys.decode()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(m.Payload())
	if err != nil {
		return fmt.Errorf("push: message data: %w", err)
	}
	body, err := webpush.Encrypt(keys.p256dh, keys.auth, plain, nil)
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	u, _ := url.Parse(sub.Endpoint) // checked by kind
	jwt, err := v.token(u.Scheme + "://" + u.Host)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "vapid t="+jwt+", k="+v.public)
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("TTL", strconv.Itoa(int(m.ttl()/time.Second)))
	urgency := m.Urgency
	if urgency == "" {
		urgency = Normal
	}
	req.Header.Set("Urgency", string(urgency))
	if m.Tag != "" {
		req.Header.Set("Topic", topic(m.Tag))
	}
	res, err := v.http.Do(req)
	if err != nil {
		return fmt.Errorf("push: webpush: %w", err)
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	_ = res.Body.Close()
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}
	e := &Error{Kind: KindWebPush, Status: res.StatusCode, Reason: strings.TrimSpace(string(b)), RetryAfter: retryAfter(res.Header)}
	e.gone = res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone
	return e
}
