// Package push sends push notifications to browsers and to Tern Native
// apps with one API: a subscription, as the app's pushManager.subscribe
// gives it, and a message.
//
//	sender, err := push.FromSettings(s.Push) // keys from the environment
//
//	sub, err := push.ParseSubscription(body) // what the app posted
//	err = sender.Send(ctx, sub, push.Message{Title: "Lieferung", Body: "Ist da.", URL: "/orders/42"})
//	if errors.Is(err, push.ErrGone) {
//		// The subscription ended (the app was removed, permission revoked):
//		// delete it.
//	}
//
// A subscription's endpoint decides how a message goes:
//
//   - APNs: https://api.push.apple.com/3/device/<token>, or
//     api.sandbox.push.apple.com for development builds, which the iOS app
//     gives. Sent over HTTP/2 with token authentication (a .p8 key, its key
//     id and the team id; JWTs signed with ES256).
//   - FCM: https://fcm.googleapis.com/v1/projects/<project>/messages:send#<token>,
//     the FCM HTTP v1 API with the registration token in the fragment,
//     which Tern Native's Android host gives when the app is built with
//     mobile.android.fcm and Google Play services is on the phone (else
//     it uses UnifiedPush, whose endpoints are Web Push). Sent with a
//     service account's OAuth token.
//   - Web Push, any other https endpoint: browsers' push services and
//     UnifiedPush distributors (RFC 8030), with VAPID (RFC 8292) and the
//     message encrypted for the subscription's keys (RFC 8291).
//
// A message's payload is Tern's notification payload, JSON:
//
//	{"title": "…", "body": "…", "tag": "…", "url": "/…", "data": …,
//	 "image": "https://…", "icon": "https://…", "badge": 3, "background": true,
//	 "actions": [{"action": "done", "title": "Done"}, {"action": "reply", "title": "Reply", "type": "text"}]}
//
// Web Push encrypts exactly that. APNs gets
//
//	{"aps": {"alert": {"title", "body"}, "thread-id": tag, "sound": "default",
//	         "badge": 3, "mutable-content": 1, "content-available": 1},
//	 "tern": {"tag", "url", "data", "image", "actions"}}
//
// and Tern Native's iOS host turns it back into the payload above.
// mutable-content, set for a message with Actions or an Image, has the
// app's notification service extension register the actions and download
// the image before iOS shows the push. A message without a Title is a
// data-only (background) message: APNs gets content-available with
// apns-push-type background and priority 5, and the app's push listeners
// run, also when the app isn't running; the system shows nothing.
// Background does the same for a message that shows. FCM gets the payload
// as a data message, data {"tern": payload}, with no FCM notification:
// Tern's Android host shows it, as it shows a UnifiedPush message.
//
// Endpoints come from browsers, so they are untrusted: Web Push requests go
// through safehttp, which connects only to public addresses.
package push

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ErrGone is returned, wrapped, when a subscription no longer exists: the
// push service answered 404 or 410, APNs said the device token is
// unregistered or invalid, FCM that the token is unregistered. Delete the
// subscription; sending again won't work.
var ErrGone = errors.New("push: subscription is gone")

// ErrNotConfigured is returned, wrapped, for a subscription of a kind the
// sender has no keys for, such as an APNs endpoint without APNs settings.
var ErrNotConfigured = errors.New("push: not configured")

// Kind is how a subscription's messages are sent.
type Kind string

// The kinds of subscriptions.
const (
	KindWebPush Kind = "webpush"
	KindAPNs    Kind = "apns"
	KindFCM     Kind = "fcm"
)

// Keys are a Web Push subscription's keys, base64url as browsers give them.
type Keys struct {
	// P256dh is the receiver's P-256 public key, uncompressed.
	P256dh string `json:"p256dh"`
	// Auth is the 16-byte authentication secret.
	Auth string `json:"auth"`
}

// Subscription is a push subscription: what PushSubscription.toJSON()
// gives in a browser and in a Tern Native app.
type Subscription struct {
	Endpoint       string `json:"endpoint"`
	ExpirationTime *int64 `json:"expirationTime"`
	Keys           Keys   `json:"keys"`
}

// Limits of ParseSubscription: browsers' endpoints are a few hundred bytes.
const (
	MaxSubscription = 4 << 10
	MaxEndpoint     = 2048
)

var (
	apnsPath = regexp.MustCompile(`^/3/device/[0-9a-fA-F]{32,200}$`)
	fcmPath  = regexp.MustCompile(`^/v1/projects/([a-z][a-z0-9-]{3,62})/messages:send$`)
)

// ParseSubscription parses and checks a subscription an app posted: an
// https endpoint of at most MaxEndpoint bytes, and for Web Push valid
// keys. Use it on anything from a request before storing it.
func ParseSubscription(b []byte) (Subscription, error) {
	var s Subscription
	if len(b) > MaxSubscription {
		return s, fmt.Errorf("push: a subscription is at most %d bytes", MaxSubscription)
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("push: subscription: %w", err)
	}
	if err := s.Check(); err != nil {
		return Subscription{}, err
	}
	return s, nil
}

// Check reports whether s is a subscription Send can use.
func (s Subscription) Check() error {
	_, err := s.kind()
	return err
}

// Kind returns how messages to s are sent ("" if s is invalid).
func (s Subscription) Kind() Kind {
	k, _ := s.kind()
	return k
}

func (s Subscription) kind() (Kind, error) {
	if s.Endpoint == "" || len(s.Endpoint) > MaxEndpoint {
		return "", fmt.Errorf("push: the endpoint must be set and at most %d bytes", MaxEndpoint)
	}
	u, err := url.Parse(s.Endpoint)
	if err != nil {
		return "", fmt.Errorf("push: endpoint: %w", err)
	}
	if u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", errors.New("push: the endpoint must be an https URL without user info")
	}
	host := strings.ToLower(u.Host)
	switch host {
	case "api.push.apple.com", "api.sandbox.push.apple.com":
		if !apnsPath.MatchString(u.Path) || u.RawQuery != "" || u.Fragment != "" {
			return "", errors.New("push: an APNs endpoint is https://api.push.apple.com/3/device/<hex token>")
		}
		return KindAPNs, nil
	case "fcm.googleapis.com":
		if strings.HasPrefix(u.Path, "/v1/") {
			if !fcmPath.MatchString(u.Path) || u.Fragment == "" || len(u.Fragment) > 4096 || u.RawQuery != "" {
				return "", errors.New("push: an FCM endpoint is https://fcm.googleapis.com/v1/projects/<project>/messages:send#<token>")
			}
			return KindFCM, nil
		}
		// fcm.googleapis.com/fcm/send/… and /wp/… are Chrome's Web Push.
	}
	if u.Fragment != "" {
		return "", errors.New("push: a Web Push endpoint has no fragment")
	}
	if _, err := s.Keys.decode(); err != nil {
		return "", err
	}
	return KindWebPush, nil
}

type rawKeys struct{ p256dh, auth []byte }

func (k Keys) decode() (rawKeys, error) {
	p, err := b64(k.P256dh)
	if err != nil || len(p) != 65 || p[0] != 4 {
		return rawKeys{}, errors.New("push: keys.p256dh must be an uncompressed P-256 public key, base64url")
	}
	a, err := b64(k.Auth)
	if err != nil || len(a) != 16 {
		return rawKeys{}, errors.New("push: keys.auth must be 16 bytes, base64url")
	}
	return rawKeys{p, a}, nil
}

// b64 decodes base64url with or without padding (and standard base64,
// which some libraries send).
func b64(s string) ([]byte, error) {
	s = strings.TrimRight(s, "=")
	if strings.ContainsAny(s, "+/") {
		return base64.RawStdEncoding.DecodeString(s)
	}
	return base64.RawURLEncoding.DecodeString(s)
}

// Urgency is a message's urgency (RFC 8030, section 5.3): push services
// may hold back low ones to save battery.
type Urgency string

// The urgencies.
const (
	VeryLow Urgency = "very-low"
	Low     Urgency = "low"
	Normal  Urgency = "normal"
	High    Urgency = "high"
)

// DefaultTTL is how long a push service keeps an undelivered message when
// the message doesn't say.
const DefaultTTL = 24 * time.Hour

// Message is a push notification.
type Message struct {
	// Title and Body are what the notification shows. A message without a
	// Title is data-only: nothing shows, and only a running app sees it.
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	// Tag groups notifications: a new one replaces the shown one with the
	// same tag (Web Push's Topic and the notification's tag, APNs'
	// apns-collapse-id and thread-id).
	Tag string `json:"tag,omitempty"`
	// URL is where a tap on the notification opens the app, such as
	// /orders/42.
	URL string `json:"url,omitempty"`
	// Data is anything else the app gets, as JSON.
	Data any `json:"data,omitempty"`
	// TTL is how long the push service keeps the message for a device that
	// is offline; 0 is DefaultTTL.
	TTL time.Duration `json:"ttl,omitempty"`
	// Urgency is normal when empty.
	Urgency Urgency `json:"urgency,omitempty"`
	// Badge sets the app icon's badge (0 removes it): the number on iOS,
	// the notifications' number on Android, navigator.setAppBadge in a
	// browser's service worker.
	Badge *int `json:"badge,omitempty"`
	// Sound is the sound iOS plays: "" is the default sound, "none" none.
	Sound string `json:"sound,omitempty"`
	// Image is a picture the notification shows, a URL (https; a data:
	// URL fits only small pictures, as a message is at most 4 KB). On iOS
	// the app's notification service extension downloads it.
	Image string `json:"image,omitempty"`
	// Icon is the notification's large icon on Android and in browsers,
	// a URL; iOS always shows the app's icon.
	Icon string `json:"icon,omitempty"`
	// Actions are the notification's buttons, at most three: a tap on one
	// is a notificationclick with its Action id.
	Actions []Action `json:"actions,omitempty"`
	// Category is an iOS notification category the app registered itself
	// (aps.category), for a push without Actions. Tern's own categories
	// come from Actions.
	Category string `json:"category,omitempty"`
	// Background runs the app's push listeners, also when the app isn't
	// running, for a message that shows (one without a Title always
	// does). iOS throttles these; see docs/native/notifications.md.
	Background bool `json:"background,omitempty"`
}

// MaxActions is how many actions a message may have: as many as Tern
// Native shows.
const MaxActions = 3

// Action is a notification's button, as the Notifications API's
// NotificationAction.
type Action struct {
	// Action is the id the app's notificationclick gets; Title the label.
	Action string `json:"action"`
	Title  string `json:"title"`
	// Type is "button" (the default) or "text": a text field, whose text
	// the notificationclick gets as reply.
	Type string `json:"type,omitempty"`
	// Placeholder is the text field's placeholder.
	Placeholder string `json:"placeholder,omitempty"`
	// Foreground opens the app, as a tap on the notification does; by
	// default the app handles the action in the background.
	Foreground bool `json:"foreground,omitempty"`
	// Destructive shows the button as destructive (red on iOS).
	Destructive bool `json:"destructive,omitempty"`
}

// Payload is Tern's notification payload: what Web Push encrypts and what
// the app's push event gets.
type Payload struct {
	Title      string   `json:"title,omitempty"`
	Body       string   `json:"body,omitempty"`
	Tag        string   `json:"tag,omitempty"`
	URL        string   `json:"url,omitempty"`
	Data       any      `json:"data,omitempty"`
	Image      string   `json:"image,omitempty"`
	Icon       string   `json:"icon,omitempty"`
	Badge      *int     `json:"badge,omitempty"`
	Actions    []Action `json:"actions,omitempty"`
	Background bool     `json:"background,omitempty"`
}

// Payload returns m's payload.
func (m Message) Payload() Payload {
	return Payload{
		Title: m.Title, Body: m.Body, Tag: m.Tag, URL: m.URL, Data: m.Data,
		Image: m.Image, Icon: m.Icon, Badge: m.Badge, Actions: m.Actions,
		Background: m.Background && m.Title != "",
	}
}

func (m Message) ttl() time.Duration {
	if m.TTL <= 0 {
		return DefaultTTL
	}
	return m.TTL
}

func (m Message) check() error {
	switch m.Urgency {
	case "", VeryLow, Low, Normal, High:
	default:
		return fmt.Errorf("push: urgency %q: use very-low, low, normal or high", m.Urgency)
	}
	if m.Title == "" {
		switch {
		case m.Body != "":
			return errors.New("push: a message with a body needs a title")
		case m.Image != "" || m.Icon != "" || len(m.Actions) > 0 || m.Category != "":
			return errors.New("push: a message with an image, icon, actions or a category needs a title: one without is data-only")
		}
	}
	if m.Badge != nil && *m.Badge < 0 {
		return errors.New("push: a badge is 0 or more")
	}
	if len(m.Actions) > MaxActions {
		return fmt.Errorf("push: %d actions: at most %d", len(m.Actions), MaxActions)
	}
	for _, a := range m.Actions {
		if a.Action == "" || a.Title == "" {
			return errors.New("push: each action needs an Action id and a Title")
		}
		if a.Type != "" && a.Type != "button" && a.Type != "text" {
			return fmt.Errorf("push: action %s: type %q: use button or text", a.Action, a.Type)
		}
	}
	return nil
}

// Error is a push service's refusal.
type Error struct {
	Kind   Kind
	Status int
	// Reason is the service's reason, such as APNs' BadDeviceToken or
	// FCM's UNREGISTERED, or the start of its response.
	Reason string
	// RetryAfter is how long the service asked to wait (429, 503), if it
	// said.
	RetryAfter time.Duration
	gone       bool
}

func (e *Error) Error() string {
	s := fmt.Sprintf("push: %s answered %d", e.Kind, e.Status)
	if e.Reason != "" {
		s += ": " + e.Reason
	}
	return s
}

// Is makes errors.Is(err, ErrGone) true for a subscription that is gone.
func (e *Error) Is(target error) bool { return target == ErrGone && e.gone }

func retryAfter(h http.Header) time.Duration {
	v := h.Get("Retry-After")
	if v == "" {
		return 0
	}
	var secs int
	if _, err := fmt.Sscanf(v, "%d", &secs); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(0, time.Until(t))
	}
	return 0
}

// Send sends m to sub. An error wrapping ErrGone means the subscription
// is gone; delete it.
func (s *Sender) Send(ctx context.Context, sub Subscription, m Message) error {
	kind, err := sub.kind()
	if err != nil {
		return err
	}
	if err := m.check(); err != nil {
		return err
	}
	switch kind {
	case KindAPNs:
		if s.apns == nil {
			return fmt.Errorf("%w: an APNs subscription needs APNs keys (PUSH_APNS_*)", ErrNotConfigured)
		}
		return s.apns.send(ctx, sub, m)
	case KindFCM:
		if s.fcm == nil {
			return fmt.Errorf("%w: an FCM subscription needs a service account (PUSH_FCM_SERVICE_ACCOUNT)", ErrNotConfigured)
		}
		return s.fcm.send(ctx, sub, m)
	default:
		if s.vapid == nil {
			return fmt.Errorf("%w: a Web Push subscription needs VAPID keys (PUSH_VAPID_*)", ErrNotConfigured)
		}
		return s.vapid.send(ctx, sub, m)
	}
}
