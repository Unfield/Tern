package push

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Unfield/Tern/jobs"
	"github.com/Unfield/Tern/safehttp"
	"github.com/Unfield/Tern/settings"
)

// Config configures a Sender. A provider left nil isn't used: sending to
// its subscriptions fails with ErrNotConfigured.
type Config struct {
	APNs  *APNs
	VAPID *VAPID
	FCM   *FCM
	// HTTP is the client for APNs and FCM, whose hosts are fixed. The
	// default speaks HTTP/2 and times out after 30 seconds.
	HTTP *http.Client
	// WebPushHTTP is the client for Web Push endpoints, which come from
	// browsers: the default is safehttp's, which connects only to public
	// addresses. Replace it only in tests.
	WebPushHTTP *http.Client
}

// APNs are the keys for Apple's push service (token authentication).
type APNs struct {
	// Key is the .p8 file's contents (a PKCS #8 PEM block), from the
	// Apple Developer account's Keys page.
	Key settings.Secret
	// KeyID is the key's ten-character id, TeamID the team's.
	KeyID, TeamID string
	// Topic is the app's bundle id, such as com.example.todos.
	Topic string
	// BaseURL replaces both https://api.push.apple.com and the sandbox, for
	// tests.
	BaseURL string
}

// VAPID is the application server's key pair for Web Push (RFC 8292).
type VAPID struct {
	// PrivateKey is the P-256 private key, 32 bytes, base64url, as
	// GenerateVAPIDKeys returns it.
	PrivateKey settings.Secret
	// Subject is a contact for the push services: mailto:ops@example.com
	// or an https URL.
	Subject string
}

// FCM is a Firebase service account for the FCM HTTP v1 API.
type FCM struct {
	// ServiceAccount is the service account's JSON key file's contents.
	ServiceAccount settings.Secret
	// TokenURL and BaseURL replace the service account's token_uri and
	// https://fcm.googleapis.com, for tests.
	TokenURL, BaseURL string
}

// Settings are a Sender's settings from the environment, for an app's
// settings struct (package settings): every key is a Secret.
//
//	type Settings struct {
//		Push push.Settings
//	}
//	sender, err := push.FromSettings(s.Push)
type Settings struct {
	APNsKey           settings.Secret `env:"PUSH_APNS_KEY"`
	APNsKeyID         string          `env:"PUSH_APNS_KEY_ID"`
	APNsTeamID        string          `env:"PUSH_APNS_TEAM_ID"`
	APNsTopic         string          `env:"PUSH_APNS_TOPIC"`
	VAPIDPrivateKey   settings.Secret `env:"PUSH_VAPID_PRIVATE_KEY"`
	VAPIDSubject      string          `env:"PUSH_VAPID_SUBJECT"`
	FCMServiceAccount settings.Secret `env:"PUSH_FCM_SERVICE_ACCOUNT"`
}

// FromSettings returns a sender for the providers s has keys for. A
// provider with some of its settings but not all is an error.
func FromSettings(s Settings) (*Sender, error) {
	var c Config
	if s.APNsKey != "" || s.APNsKeyID != "" || s.APNsTeamID != "" || s.APNsTopic != "" {
		c.APNs = &APNs{Key: s.APNsKey, KeyID: s.APNsKeyID, TeamID: s.APNsTeamID, Topic: s.APNsTopic}
	}
	if s.VAPIDPrivateKey != "" || s.VAPIDSubject != "" {
		c.VAPID = &VAPID{PrivateKey: s.VAPIDPrivateKey, Subject: s.VAPIDSubject}
	}
	if s.FCMServiceAccount != "" {
		c.FCM = &FCM{ServiceAccount: s.FCMServiceAccount}
	}
	return New(c)
}

// Sender sends push messages. It is safe for concurrent use.
type Sender struct {
	apns  *apnsClient
	vapid *vapidClient
	fcm   *fcmClient
}

// New returns a sender for c's providers. Keys are checked here, so a bad
// key fails at startup rather than at the first message.
func New(c Config) (*Sender, error) {
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{ForceAttemptHTTP2: true, TLSHandshakeTimeout: 10 * time.Second}}
	}
	s := &Sender{}
	var err error
	if c.APNs != nil {
		if s.apns, err = newAPNs(*c.APNs, hc); err != nil {
			return nil, err
		}
	}
	if c.VAPID != nil {
		wc := c.WebPushHTTP
		if wc == nil {
			wc = safehttp.New(safehttp.Options{Timeout: 30 * time.Second, MaxBody: 64 << 10, MaxRedirects: -1, Ports: []string{"443"}})
		}
		if s.vapid, err = newVAPID(*c.VAPID, wc); err != nil {
			return nil, err
		}
	}
	if c.FCM != nil {
		if s.fcm, err = newFCM(*c.FCM, hc); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// VAPIDPublicKey returns the VAPID public key, base64url: the app's
// applicationServerKey for pushManager.subscribe. "" without VAPID keys.
func (s *Sender) VAPIDPublicKey() string {
	if s.vapid == nil {
		return ""
	}
	return s.vapid.public
}

// Delivery is a message to one subscription, a job's payload.
type Delivery struct {
	Subscription Subscription `json:"subscription"`
	Message      Message      `json:"message"`
}

// Job registers the "push.send" job kind, which sends deliveries with s
// and retries failures (five attempts by default). gone, if not nil, is
// called for a subscription that is gone, to delete it; such a delivery
// isn't retried.
func Job(q *jobs.Queue, s *Sender, gone func(ctx context.Context, sub Subscription) error, opts ...jobs.HandleOption) *jobs.Kind[Delivery] {
	opts = append([]jobs.HandleOption{jobs.MaxAttempts(5), jobs.Timeout(time.Minute)}, opts...)
	return jobs.Handle(q, "push.send", func(ctx context.Context, d Delivery) error {
		err := s.Send(ctx, d.Subscription, d.Message)
		if errors.Is(err, ErrGone) {
			if gone == nil {
				return nil
			}
			if gerr := gone(ctx, d.Subscription); gerr != nil {
				return fmt.Errorf("push: deleting a gone subscription: %w", gerr)
			}
			return nil
		}
		return err
	}, opts...)
}
