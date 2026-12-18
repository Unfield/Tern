package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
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

// APNs' provider tokens live an hour; Apple refuses ones refreshed more
// often than every 20 minutes. Refresh after 50.
const apnsTokenLife = 50 * time.Minute

type apnsClient struct {
	key           *ecdsa.PrivateKey
	keyID, teamID string
	topic         string
	base          string // "" for Apple's hosts
	http          *http.Client

	mu     sync.Mutex
	token  string
	issued time.Time
	now    func() time.Time
}

func newAPNs(c APNs, hc *http.Client) (*apnsClient, error) {
	if c.Key == "" || c.KeyID == "" || c.TeamID == "" || c.Topic == "" {
		return nil, errors.New("push: APNs needs the key, its key id, the team id and the topic (the bundle id)")
	}
	key, err := parseP8(c.Key.Reveal())
	if err != nil {
		return nil, err
	}
	return &apnsClient{key: key, keyID: c.KeyID, teamID: c.TeamID, topic: c.Topic, base: strings.TrimSuffix(c.BaseURL, "/"), http: hc, now: time.Now}, nil
}

// parseP8 parses an APNs .p8 key: a PKCS #8 PEM block of a P-256 key.
func parseP8(s string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(s)))
	if block == nil {
		return nil, errors.New("push: the APNs key isn't PEM (paste the whole .p8 file)")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("push: APNs key: %w", err)
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, errors.New("push: the APNs key must be a P-256 key")
	}
	return ec, nil
}

// providerToken returns the cached JWT, or a new one when it is old or
// stale (APNs refused it).
func (a *apnsClient) providerToken(stale string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if a.token != "" && a.token != stale && now.Sub(a.issued) < apnsTokenLife {
		return a.token, nil
	}
	t, err := signJWT(map[string]any{"alg": "ES256", "kid": a.keyID}, map[string]any{"iss": a.teamID, "iat": now.Unix()}, a.key)
	if err != nil {
		return "", err
	}
	a.token, a.issued = t, now
	return t, nil
}

// apnsPayload is the JSON APNs gets for m.
func apnsPayload(m Message) ([]byte, error) {
	aps := map[string]any{}
	if m.Title == "" {
		aps["content-available"] = 1
	} else {
		alert := map[string]string{"title": m.Title}
		if m.Body != "" {
			alert["body"] = m.Body
		}
		aps["alert"] = alert
		switch m.Sound {
		case "":
			aps["sound"] = "default"
		case "none":
		default:
			aps["sound"] = m.Sound
		}
		if m.Tag != "" {
			aps["thread-id"] = m.Tag
		}
	}
	if m.Badge != nil {
		aps["badge"] = *m.Badge
	}
	if m.Title != "" {
		if m.Background {
			aps["content-available"] = 1
		}
		// The service extension registers the actions' category and
		// downloads the image.
		if m.Image != "" || len(m.Actions) > 0 {
			aps["mutable-content"] = 1
		}
		if m.Category != "" {
			aps["category"] = m.Category
		}
	}
	p := map[string]any{"aps": aps}
	tern := map[string]any{}
	if m.Tag != "" {
		tern["tag"] = m.Tag
	}
	if m.URL != "" {
		tern["url"] = m.URL
	}
	if m.Data != nil {
		tern["data"] = m.Data
	}
	if m.Image != "" {
		tern["image"] = m.Image
	}
	if len(m.Actions) > 0 {
		tern["actions"] = m.Actions
	}
	if len(tern) > 0 {
		p["tern"] = tern
	}
	b, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("push: message data: %w", err)
	}
	if len(b) > 4096 {
		return nil, fmt.Errorf("push: an APNs payload is at most 4096 bytes, this one is %d", len(b))
	}
	return b, nil
}

// collapseID fits a tag into apns-collapse-id's 64 bytes.
func collapseID(tag string) string {
	if len(tag) <= 64 {
		return tag
	}
	sum := sha256.Sum256([]byte(tag))
	return hex.EncodeToString(sum[:])
}

func (a *apnsClient) send(ctx context.Context, sub Subscription, m Message) error {
	body, err := apnsPayload(m)
	if err != nil {
		return err
	}
	u, _ := url.Parse(sub.Endpoint) // checked by kind
	target := "https://" + strings.ToLower(u.Host) + u.Path
	if a.base != "" {
		target = a.base + u.Path
	}
	stale := ""
	for attempt := 0; ; attempt++ {
		token, err := a.providerToken(stale)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("apns-topic", a.topic)
		req.Header.Set("apns-expiration", strconv.FormatInt(a.now().Add(m.ttl()).Unix(), 10))
		if m.Title == "" {
			req.Header.Set("apns-push-type", "background")
			req.Header.Set("apns-priority", "5")
		} else {
			req.Header.Set("apns-push-type", "alert")
			if m.Urgency == Low || m.Urgency == VeryLow {
				req.Header.Set("apns-priority", "5")
			} else {
				req.Header.Set("apns-priority", "10")
			}
		}
		if m.Tag != "" {
			req.Header.Set("apns-collapse-id", collapseID(m.Tag))
		}
		res, err := a.http.Do(req)
		if err != nil {
			return fmt.Errorf("push: apns: %w", err)
		}
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4<<10))
		_ = res.Body.Close()
		if res.StatusCode == http.StatusOK {
			return nil
		}
		var reason struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(b, &reason)
		if res.StatusCode == http.StatusForbidden && reason.Reason == "ExpiredProviderToken" && attempt == 0 {
			stale = token
			continue
		}
		e := &Error{Kind: KindAPNs, Status: res.StatusCode, Reason: reason.Reason, RetryAfter: retryAfter(res.Header)}
		switch {
		case res.StatusCode == http.StatusGone, reason.Reason == "Unregistered", reason.Reason == "BadDeviceToken":
			e.gone = true
		}
		return e
	}
}
