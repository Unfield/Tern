package mobile

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Unfield/Tern/push"
	"github.com/Unfield/Tern/push/webpush"
)

// TestNotice turns what the hosts send into the events JavaScript gets.
func TestNotice(t *testing.T) {
	for _, tc := range []struct {
		name, kind, body, want string
	}{
		{"a local notification's tap (iOS)", "click",
			`{"title":"Hallo","body":"Welt","action":"com.apple.UNNotificationDefaultActionIdentifier","userInfo":{"tern":{"id":3,"tag":"t1","url":"/x","dataJSON":"{\"n\":1}"}}}`,
			`{"kind":"click","id":3,"title":"Hallo","body":"Welt","tag":"t1","url":"/x","data":{"n":1}}`},
		{"a remote notification's tap", "click",
			`{"title":"Neu","body":"Text","userInfo":{"aps":{"alert":{"title":"Neu","body":"Text"},"thread-id":"th"},"tern":{"url":"/todos/2","data":{"id":2}}}}`,
			`{"kind":"click","title":"Neu","body":"Text","tag":"th","url":"/todos/2","data":{"id":2}}`},
		{"an action", "click", `{"action":"reply","userInfo":{"aps":{"alert":"nur Text"}}}`,
			`{"kind":"click","action":"reply","body":"nur Text"}`},
		{"a text action in the background", "click",
			`{"action":"reply","reply":"Bin gleich da","wait":4,"userInfo":{"tern":{"id":0,"tag":"chat","dataJSON":"{\"room\":7}"}}}`,
			`{"kind":"click","action":"reply","reply":"Bin gleich da","wait":4,"tag":"chat","data":{"room":7}}`},
		{"an empty reply", "click", `{"action":"reply","reply":""}`,
			`{"kind":"click","action":"reply","reply":""}`},
		{"a push that woke the app", "push", `{"wait":9,"userInfo":{"aps":{"content-available":1},"tern":{"data":1}}}`,
			`{"kind":"push","wait":9,"payload":"{\"data\":1}"}`},
		{"an APNs push", "push", `{"shown":true,"userInfo":{"aps":{"alert":{"title":"T","body":"B"}},"tern":{"tag":"g","url":"/u","data":[1]}}}`,
			`{"kind":"push","payload":"{\"title\":\"T\",\"body\":\"B\",\"tag\":\"g\",\"url\":\"/u\",\"data\":[1]}","shown":true}`},
		{"a background push", "push", `{"userInfo":{"aps":{"content-available":1},"tern":{"data":{"sync":true}}}}`,
			`{"kind":"push","payload":"{\"data\":{\"sync\":true}}"}`},
		{"an APNs push with everything", "push", `{"shown":true,"userInfo":{"aps":{"alert":{"title":"T"},"badge":2,"content-available":1,"mutable-content":1},"tern":{"image":"https://x.test/a.jpg","actions":[{"action":"done","title":"Done"}]}}}`,
			`{"kind":"push","payload":"{\"title\":\"T\",\"image\":\"https://x.test/a.jpg\",\"badge\":2,\"actions\":[{\"action\":\"done\",\"title\":\"Done\"}],\"background\":true}","shown":true}`},
		{"a Web Push payload", "push", `{"payload":{"title":"W","url":"/w"},"shown":true}`,
			`{"kind":"push","payload":"{\"title\":\"W\",\"url\":\"/w\"}","shown":true}`},
		{"a new subscription", "pushsubscriptionchange", `{"oldSubscription":null,"newSubscription":{"endpoint":"https://e"}}`,
			`{"kind":"pushsubscriptionchange","oldSubscription":null,"newSubscription":{"endpoint":"https://e"}}`},
		{"a new FCM token that woke the app", "pushsubscriptionchange", `{"oldSubscription":{"endpoint":"https://a"},"newSubscription":{"endpoint":"https://b"},"wait":4}`,
			`{"kind":"pushsubscriptionchange","wait":4,"oldSubscription":{"endpoint":"https://a"},"newSubscription":{"endpoint":"https://b"}}`},
	} {
		n, err := makeNotice(tc.kind, tc.body)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		b, _ := json.Marshal(n)
		if string(b) != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, b, tc.want)
		}
	}
	if _, err := makeNotice("click", "{"); err == nil {
		t.Error("bad JSON: no error")
	}
	if _, err := makeNotice("ring", "{}"); err == nil {
		t.Error("an unknown kind: no error")
	}
}

// TestNotificationPermission is what Notification.permission reads.
func TestNotificationPermission(t *testing.T) {
	r, _ := newTestRuntime(t, nil, "")
	r.env = &env{}
	get := func() any {
		v, err := r.call([]any{"notify", "permission"})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if p := get(); p != "default" {
		t.Fatalf("at first: %v", p)
	}
	r.env.setNotifications("granted")
	if p := get(); p != "granted" {
		t.Fatalf("granted: %v", p)
	}
	r.env.setNotifications("bogus")
	if p := get(); p != "default" {
		t.Fatalf("bogus: %v", p)
	}
}

// TestBridgeNotices keeps a tap that launched the app until it runs.
func TestBridgeNotices(t *testing.T) {
	closed := 0
	tr, body, _ := listTree(0, 2)
	b := NewBridge(Options{CSS: testCSS, Engine: func() (Engine, error) {
		return &fakeEngine{root: body, ops: tr.ops, closed: &closed}, nil
	}})
	b.SetNotificationPermission("denied")
	if err := b.Notify("click", `{"title":"Start","userInfo":{"tern":{"url":"/a"}}}`); err != nil {
		t.Fatal(err)
	}
	if err := b.Notify("click", "nope"); err == nil {
		t.Fatal("bad JSON before the start: no error")
	}
	if _, err := b.Start(390, 600, "{}"); err != nil {
		t.Fatal(err)
	}
	var evs []hostEvent
	for _, e := range b.App().rt.drain() {
		if e.Kind == notifyEvent {
			evs = append(evs, e)
		}
	}
	if len(evs) != 1 || !strings.Contains(evs[0].Body, `"url":"/a"`) {
		t.Fatalf("after the start: %+v", evs)
	}
	if p := b.App().rt.env.notificationState(); p != "denied" {
		t.Fatalf("permission %s", p)
	}
	b.SetNotificationPermission("granted")
	if p := b.App().rt.env.notificationState(); p != "granted" {
		t.Fatalf("permission %s after a change", p)
	}
	if err := b.Notify("push", `{"payload":{"title":"x"}}`); err != nil {
		t.Fatal(err)
	}
	if evs := b.App().rt.drain(); len(evs) != 1 || !strings.Contains(evs[0].Body, `"kind":"push"`) {
		t.Fatalf("a push: %+v", evs)
	}
}

// TestWebPushReceive is the Android host's side of UnifiedPush: keys
// kept in the data directory, and a message a server encrypted for them.
func TestWebPushReceive(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	if _, err := DecryptPush(dir, "AAAA"); err == nil {
		t.Fatal("decrypted without keys")
	}
	k1, err := PushKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	k2, _ := PushKeys(dir)
	if k1 != k2 {
		t.Fatalf("keys changed: %s, %s", k1, k2)
	}
	if fi, err := os.Stat(filepath.Join(dir, pushKeysFile)); err != nil || (fi.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/') {
		t.Fatalf("keys file: %v %v", fi, err)
	}
	var keys struct{ P256dh, Auth string }
	if err := json.Unmarshal([]byte(k1), &keys); err != nil {
		t.Fatal(err)
	}
	pub, _ := base64.RawURLEncoding.DecodeString(keys.P256dh)
	auth, _ := base64.RawURLEncoding.DecodeString(keys.Auth)
	if _, err := ecdh.P256().NewPublicKey(pub); err != nil || len(auth) != 16 {
		t.Fatalf("p256dh %d bytes (%v), auth %d", len(pub), err, len(auth))
	}
	seal := func(msg string) string {
		body, err := webpush.Encrypt(pub, auth, []byte(msg), nil)
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(body)
	}
	out, err := DecryptPush(dir, seal(`{"title":"Hallo","body":"Welt","url":"/todos/2","data":{"id":2}}`))
	if err != nil {
		t.Fatal(err)
	}
	if out != `{"title":"Hallo","body":"Welt","url":"/todos/2","data":{"id":2}}` {
		t.Fatalf("payload %s", out)
	}
	full := `{"title":"T","image":"https://x.test/a.jpg","icon":"/i.png","actions":[{"action":"done","title":"Done"}],"badge":0,"background":true,"unknown":1}`
	if out, _ := DecryptPush(dir, seal(full)); out != `{"title":"T","image":"https://x.test/a.jpg","icon":"/i.png","badge":0,"actions":[{"action":"done","title":"Done"}],"background":true}` {
		t.Errorf("DecryptPush with every field = %s", out)
	}
	// What package push sends arrives whole.
	badge := 2
	sent := push.Message{
		Title: "T", Body: "B", Tag: "g", URL: "/u", Data: map[string]int{"id": 1}, Image: "https://x.test/a.jpg", Icon: "https://x.test/i.png",
		Badge: &badge, Background: true, Actions: []push.Action{{Action: "reply", Title: "Reply", Type: "text", Placeholder: "…", Foreground: true}},
	}.Payload()
	plain, _ := json.Marshal(sent)
	if out, _ := DecryptPush(dir, seal(string(plain))); out != string(plain) {
		t.Errorf("package push's payload\n sent %s\n got  %s", plain, out)
	}
	if out, _ := DecryptPush(dir, seal("just text")); out != `{"data":"just text"}` {
		t.Fatalf("text payload %s", out)
	}
	// Someone else's message doesn't decrypt.
	other, otherAuth, _ := webpush.GenerateKeys()
	body, _ := webpush.Encrypt(other.PublicKey().Bytes(), otherAuth, []byte(`{"title":"x"}`), nil)
	if _, err := DecryptPush(dir, base64.StdEncoding.EncodeToString(body)); err == nil {
		t.Fatal("decrypted a message for other keys")
	}
	// Unsubscribed: new keys next time.
	if err := DeletePushKeys(dir); err != nil {
		t.Fatal(err)
	}
	if err := DeletePushKeys(dir); err != nil {
		t.Fatal(err)
	}
	if k3, _ := PushKeys(dir); k3 == k1 {
		t.Fatal("the same keys after an unsubscribe")
	}
}
