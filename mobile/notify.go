package mobile

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Unfield/Tern/push/webpush"
)

// Notifications and push (ADR 0035, milestone 4): what @ternkit/tern/native
// implements as the web's Notification and, in @ternkit/tern/device, as
// pushManager and the notificationclick and push events.
//
// The app's requests are device patches, as for the other device APIs
// (device.go), answered through Answer:
//
//	notify.request                    ask for the permission: {"value": "granted" | "denied" | "default"}
//	notify.show  {id, title, body, tag, icon, image, silent, data, url, at, actions}
//	                                  show a notification (at: a time in ms,
//	                                  for notifications.schedule); {"value": null}
//	notify.close {id, tag}            take it away (no answer)
//	notify.pending                    the scheduled ones: {"value": [{tag, title, body, at}]}
//	notify.cancel {tag}               cancel a scheduled one ("" all); {"value": null}
//	notify.exact                      whether schedule's alarms are exact: {"value": bool}
//	notify.requestExact               ask for exact alarms (Android's setting): {"value": bool}
//	notify.badge {count}              the app icon's badge (-1: a flag); {"value": null}
//	notify.done {wait}                the listeners of a notice the host
//	                                  waits for are done (no answer)
//	push.subscribe {applicationServerKey, userVisibleOnly}
//	                                  {"value": {endpoint, expirationTime, keys}}
//	push.get                          {"value": subscription or null}
//	push.unsubscribe                  {"value": true | false}
//
// data is the notification's data as JSON text: the host keeps it as a
// string, and gives it back with a click.
//
// What happens to notifications comes from the host through Notify, with
// the platform's description of it, which Go turns into the event
// JavaScript gets:
//
//	"click", {title, body, action, reply, userInfo, wait}
//	          a tap on a notification or one of its actions (reply: the
//	          text of a text action): userInfo is iOS's (aps and tern
//	          keys) or the host's extras in the same shape, tern being
//	          {id, tag, url, data (an object) or dataJSON (text)}
//	"push",  {userInfo, shown, wait} or {payload, shown, wait}
//	          a push the app received: APNs' userInfo, or the decrypted
//	          Web Push payload {title, body, tag, url, data, …}; shown
//	          says whether the system shows it
//
//	"pushsubscriptionchange", {oldSubscription, newSubscription, wait}
//	          a new APNs token, UnifiedPush endpoint or FCM token
//
// wait, when not 0, is the host's id for a run it waits for: an action
// handled in the background, a push or an FCM token that woke the app.
// JavaScript answers with notify.done once the listeners' waitUntil
// promises have settled, and the host then lets the system suspend the
// app.
//
// The permission is synchronous in the web's API (Notification.permission),
// so the host tells Go whenever it may have changed
// (SetNotificationPermission), and JavaScript reads it through the host
// function ("notify", "permission").

// notifyEvent is the kind of a hostEvent with a notification's event.
const notifyEvent = "notify"

// Payload is a notification as Tern's push messages carry it (package
// push's Payload, field for field): what a push event's data is, as JSON.
type Payload struct {
	Title string          `json:"title,omitempty"`
	Body  string          `json:"body,omitempty"`
	Tag   string          `json:"tag,omitempty"`
	URL   string          `json:"url,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
	// Image is a picture the notification shows, Icon (Android) its
	// large icon; URLs.
	Image string `json:"image,omitempty"`
	Icon  string `json:"icon,omitempty"`
	// Badge sets the app icon's badge (0 clears it).
	Badge *int `json:"badge,omitempty"`
	// Actions are the notification's buttons, [{action, title, type?,
	// placeholder?}], as JSON.
	Actions json.RawMessage `json:"actions,omitempty"`
	// Background runs the app's push listeners even when the app isn't
	// running, as a push without a title always does.
	Background bool `json:"background,omitempty"`
}

// notice is the event JavaScript gets: {k: "notify", body: notice}.
type notice struct {
	Kind   string          `json:"kind"`
	ID     int             `json:"id,omitempty"`
	Action string          `json:"action,omitempty"`
	Reply  *string         `json:"reply,omitempty"`
	Wait   int             `json:"wait,omitempty"`
	Title  string          `json:"title,omitempty"`
	Body   string          `json:"body,omitempty"`
	Tag    string          `json:"tag,omitempty"`
	URL    string          `json:"url,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
	// Payload is a push's data, as JSON text; Shown whether the system
	// showed it.
	Payload string `json:"payload,omitempty"`
	Shown   bool   `json:"shown,omitempty"`
	// Old and New are a pushsubscriptionchange's subscriptions.
	Old json.RawMessage `json:"oldSubscription,omitempty"`
	New json.RawMessage `json:"newSubscription,omitempty"`
}

// hostNotice is what a host sends to Notify.
type hostNotice struct {
	Title    string                     `json:"title"`
	Body     string                     `json:"body"`
	Action   string                     `json:"action"`
	Reply    *string                    `json:"reply"`
	Wait     int                        `json:"wait"`
	UserInfo map[string]json.RawMessage `json:"userInfo"`
	Payload  json.RawMessage            `json:"payload"`
	Shown    bool                       `json:"shown"`
	Old      json.RawMessage            `json:"oldSubscription"`
	New      json.RawMessage            `json:"newSubscription"`
}

// ternInfo is the tern key of a notification's userInfo (or the Android
// host's extras): what Tern adds to the platform's notification.
type ternInfo struct {
	ID       int             `json:"id"`
	Tag      string          `json:"tag"`
	URL      string          `json:"url"`
	Data     json.RawMessage `json:"data"`
	DataJSON string          `json:"dataJSON"`
	Image    string          `json:"image"`
	Actions  json.RawMessage `json:"actions"`
}

// makeNotice turns a host's description of what happened into the
// event JavaScript gets.
func makeNotice(kind, body string) (notice, error) {
	var h hostNotice
	if body != "" {
		if err := json.Unmarshal([]byte(body), &h); err != nil {
			return notice{}, fmt.Errorf("notification %s: %w", kind, err)
		}
	}
	switch kind {
	case "click":
		p, id := fromUserInfo(h.UserInfo)
		if h.Title != "" {
			p.Title = h.Title
		}
		if h.Body != "" {
			p.Body = h.Body
		}
		n := notice{Kind: kind, ID: id, Action: h.Action, Reply: h.Reply, Wait: h.Wait, Title: p.Title, Body: p.Body, Tag: p.Tag, URL: p.URL, Data: p.Data}
		if h.Action == "com.apple.UNNotificationDefaultActionIdentifier" {
			n.Action = ""
		}
		return n, nil
	case "push":
		var p Payload
		if len(h.Payload) > 0 && string(h.Payload) != "null" {
			if err := json.Unmarshal(h.Payload, &p); err != nil {
				return notice{}, fmt.Errorf("push: payload: %w", err)
			}
		} else {
			p, _ = fromUserInfo(h.UserInfo)
		}
		b, _ := json.Marshal(p)
		return notice{Kind: kind, Payload: string(b), Shown: h.Shown, Wait: h.Wait}, nil
	case "pushsubscriptionchange":
		return notice{Kind: kind, Old: h.Old, New: h.New, Wait: h.Wait}, nil
	}
	return notice{}, fmt.Errorf("notification: unknown event %q", kind)
}

// fromUserInfo reads a notification's userInfo: aps (APNs) and tern.
func fromUserInfo(ui map[string]json.RawMessage) (Payload, int) {
	var p Payload
	var aps struct {
		Alert            json.RawMessage `json:"alert"`
		ThreadID         string          `json:"thread-id"`
		Badge            *int            `json:"badge"`
		ContentAvailable int             `json:"content-available"`
	}
	if raw, ok := ui["aps"]; ok {
		_ = json.Unmarshal(raw, &aps)
		var alert struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		}
		var text string
		if json.Unmarshal(aps.Alert, &text) == nil {
			p.Body = text
		} else if json.Unmarshal(aps.Alert, &alert) == nil {
			p.Title, p.Body = alert.Title, alert.Body
		}
		p.Tag = aps.ThreadID
		p.Badge = aps.Badge
		p.Background = aps.ContentAvailable == 1 && p.Title != ""
	}
	var t ternInfo
	if raw, ok := ui["tern"]; ok {
		_ = json.Unmarshal(raw, &t)
	}
	if t.Tag != "" {
		p.Tag = t.Tag
	}
	p.URL = t.URL
	p.Image = t.Image
	if len(t.Actions) > 0 && string(t.Actions) != "null" {
		p.Actions = t.Actions
	}
	switch {
	case t.DataJSON != "" && json.Valid([]byte(t.DataJSON)):
		p.Data = json.RawMessage(t.DataJSON)
	case len(t.Data) > 0 && string(t.Data) != "null":
		p.Data = t.Data
	}
	return p, t.ID
}

// Notify delivers what happened to a notification (see above) at the next
// Tick.
func (a *App) Notify(kind, body string) error {
	n, err := makeNotice(kind, body)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(n)
	a.rt.push(hostEvent{Kind: notifyEvent, Body: string(b)})
	return nil
}

// SetNotificationPermission sets what Notification.permission says:
// granted, denied or default.
func (a *App) SetNotificationPermission(state string) { a.rt.env.setNotifications(state) }

func permissionState(s string) string {
	switch s {
	case "granted", "denied":
		return s
	}
	return "default"
}

func (e *env) setNotifications(state string) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.notifications = permissionState(state)
	e.mu.Unlock()
}

func (e *env) notificationState() string {
	if e == nil {
		return "default"
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return permissionState(e.notifications)
}

// SetNotificationPermission tells the app what Notification.permission
// is (granted, denied or default): before Start, and whenever it may have
// changed, such as when the app comes back to the foreground.
func (b *Bridge) SetNotificationPermission(state string) {
	b.opts.Notifications = permissionState(state)
	if b.app != nil {
		b.app.SetNotificationPermission(state)
	}
}

// Notify delivers what happened to a notification (kind click, push or
// pushsubscriptionchange; body as package mobile's notify.go describes):
// at the next Tick, or, before the app started (a tap that launched it),
// once it has.
func (b *Bridge) Notify(kind, body string) error {
	if b.app == nil {
		if _, err := makeNotice(kind, body); err != nil {
			return err
		}
		b.notices = append(b.notices, [2]string{kind, body})
		return nil
	}
	return b.app.Notify(kind, body)
}

// deliverNotices hands the app what came before it started.
func (b *Bridge) deliverNotices() {
	if b.app == nil {
		return
	}
	for _, n := range b.notices {
		_ = b.app.Notify(n[0], n[1])
	}
	b.notices = nil
}

// Web Push keys, for a host that receives Web Push itself (Android, with
// UnifiedPush): the app's key pair and authentication secret, which its
// subscription's keys carry, kept in the app's data directory.

// pushKeysFile is where the keys are, in the app's data directory.
const pushKeysFile = "webpush.json"

var pushKeysMu sync.Mutex

type pushKeys struct {
	Private string `json:"private"` // base64url, the P-256 scalar
	Auth    string `json:"auth"`    // base64url
}

func loadPushKeys(dir string, create bool) (*ecdh.PrivateKey, []byte, error) {
	if dir == "" {
		return nil, nil, errors.New("push: the app has no data directory")
	}
	path := filepath.Join(dir, pushKeysFile)
	b, err := os.ReadFile(path)
	if err == nil {
		var k pushKeys
		if err := json.Unmarshal(b, &k); err != nil {
			return nil, nil, fmt.Errorf("push: %s: %w", pushKeysFile, err)
		}
		raw, err1 := base64.RawURLEncoding.DecodeString(k.Private)
		auth, err2 := base64.RawURLEncoding.DecodeString(k.Auth)
		if err1 != nil || err2 != nil || len(auth) != 16 {
			return nil, nil, fmt.Errorf("push: %s: bad keys", pushKeysFile)
		}
		priv, err := ecdh.P256().NewPrivateKey(raw)
		if err != nil {
			return nil, nil, fmt.Errorf("push: %s: %w", pushKeysFile, err)
		}
		return priv, auth, nil
	}
	if !errors.Is(err, os.ErrNotExist) || !create {
		return nil, nil, err
	}
	priv, auth, err := webpush.GenerateKeys()
	if err != nil {
		return nil, nil, err
	}
	out, _ := json.Marshal(pushKeys{
		Private: base64.RawURLEncoding.EncodeToString(priv.Bytes()),
		Auth:    base64.RawURLEncoding.EncodeToString(auth),
	})
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return nil, nil, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return nil, nil, err
	}
	return priv, auth, nil
}

// PushKeys returns the app's Web Push keys as a subscription's keys,
// {"p256dh", "auth"} in base64url, making them the first time; dir is
// the app's data directory.
func PushKeys(dir string) (string, error) {
	pushKeysMu.Lock()
	defer pushKeysMu.Unlock()
	priv, auth, err := loadPushKeys(dir, true)
	if err != nil {
		return "", err
	}
	b, _ := json.Marshal(map[string]string{
		"p256dh": base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes()),
		"auth":   base64.RawURLEncoding.EncodeToString(auth),
	})
	return string(b), nil
}

// DeletePushKeys forgets the app's Web Push keys (an unsubscribe): the
// next subscription gets new ones.
func DeletePushKeys(dir string) error {
	pushKeysMu.Lock()
	defer pushKeysMu.Unlock()
	err := os.Remove(filepath.Join(dir, pushKeysFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// maxPushBody bounds a Web Push message: push services take 4 KB.
const maxPushBody = 8 << 10

// DecryptPush decrypts a Web Push message (aes128gcm, base64 of the
// bytes the push service delivered) with the app's keys and returns its
// payload as JSON {title, body, tag, url, data}. A message that isn't
// Tern's JSON payload comes back as {"data": its text}.
func DecryptPush(dir, body string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(body))
	if err != nil {
		return "", fmt.Errorf("push: message: %w", err)
	}
	if len(raw) > maxPushBody {
		return "", errors.New("push: message too large")
	}
	pushKeysMu.Lock()
	priv, auth, err := loadPushKeys(dir, false)
	pushKeysMu.Unlock()
	if err != nil {
		return "", fmt.Errorf("push: no keys (not subscribed): %w", err)
	}
	msg, err := webpush.Decrypt(priv, auth, raw)
	if err != nil {
		return "", err
	}
	var p Payload
	if json.Unmarshal(msg, &p) != nil {
		text, _ := json.Marshal(string(msg))
		p = Payload{Data: text}
	}
	out, _ := json.Marshal(p)
	return string(out), nil
}
