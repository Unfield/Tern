package push

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Unfield/Tern/push/webpush"
	"github.com/Unfield/Tern/settings"
)

// verifyJWT checks a JWT's signature with pub (ES256 or RS256) and
// returns its header and claims.
func verifyJWT(t *testing.T, jwt string, pub crypto.PublicKey) (header, claims map[string]any) {
	t.Helper()
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt %q", jwt)
	}
	dec := func(s string) []byte {
		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	sig := dec(parts[2])
	switch k := pub.(type) {
	case *ecdsa.PublicKey:
		if len(sig) != 64 {
			t.Fatalf("ES256 signature of %d bytes", len(sig))
		}
		if !ecdsa.Verify(k, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
			t.Fatal("ES256 signature doesn't verify")
		}
	case *rsa.PublicKey:
		if err := rsa.VerifyPKCS1v15(k, crypto.SHA256, sum[:], sig); err != nil {
			t.Fatal(err)
		}
	}
	if err := json.Unmarshal(dec(parts[0]), &header); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(dec(parts[1]), &claims); err != nil {
		t.Fatal(err)
	}
	return header, claims
}

func p8(t *testing.T) (*ecdsa.PrivateKey, settings.Secret) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return k, settings.Secret(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

const token = "a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90"

func TestParseSubscription(t *testing.T) {
	priv, auth, _ := webpush.GenerateKeys()
	keys := Keys{P256dh: base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes()), Auth: base64.RawURLEncoding.EncodeToString(auth)}
	web, _ := json.Marshal(Subscription{Endpoint: "https://updates.push.services.mozilla.com/wpush/v2/abc", Keys: keys})
	for _, c := range []struct {
		json string
		kind Kind
	}{
		{string(web), KindWebPush},
		{`{"endpoint":"https://api.sandbox.push.apple.com/3/device/` + token + `","expirationTime":null,"keys":{}}`, KindAPNs},
		{`{"endpoint":"https://api.push.apple.com/3/device/` + token + `"}`, KindAPNs},
		{`{"endpoint":"https://fcm.googleapis.com/v1/projects/tern-test/messages:send#dXk1:APA91b"}`, KindFCM},
		{`{"endpoint":"https://fcm.googleapis.com/fcm/send/abc","keys":{"p256dh":"` + keys.P256dh + `","auth":"` + keys.Auth + `"}}`, KindWebPush},
	} {
		s, err := ParseSubscription([]byte(c.json))
		if err != nil || s.Kind() != c.kind {
			t.Errorf("%s: kind %q, %v", c.json, s.Kind(), err)
		}
	}
	for _, bad := range []string{
		`{"endpoint":"http://push.example.com/x","keys":{"p256dh":"` + keys.P256dh + `","auth":"` + keys.Auth + `"}}`,
		`{"endpoint":"https://push.example.com/x"}`,
		`{"endpoint":"https://push.example.com/x","keys":{"p256dh":"AAAA","auth":"` + keys.Auth + `"}}`,
		`{"endpoint":"https://u:p@push.example.com/x","keys":{"p256dh":"` + keys.P256dh + `","auth":"` + keys.Auth + `"}}`,
		`{"endpoint":"https://api.push.apple.com/3/device/nothex"}`,
		`{"endpoint":"https://api.push.apple.com/elsewhere"}`,
		`{"endpoint":"https://fcm.googleapis.com/v1/projects/tern-test/messages:send"}`,
		`{"endpoint":""}`,
		`not json`,
		`{"endpoint":"https://x.example/` + strings.Repeat("a", MaxEndpoint) + `"}`,
	} {
		if _, err := ParseSubscription([]byte(bad)); err == nil {
			t.Errorf("%.80s: no error", bad)
		}
	}
	if _, err := ParseSubscription(make([]byte, MaxSubscription+1)); err == nil {
		t.Error("too large: no error")
	}
}

func TestAPNsPayload(t *testing.T) {
	badge := 3
	b, err := apnsPayload(Message{Title: "Hi", Body: "There", Tag: "t1", URL: "/x", Data: map[string]int{"n": 1}, Badge: &badge})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"aps":{"alert":{"body":"There","title":"Hi"},"badge":3,"sound":"default","thread-id":"t1"},"tern":{"data":{"n":1},"tag":"t1","url":"/x"}}`
	if string(b) != want {
		t.Fatalf("payload\n got %s\nwant %s", b, want)
	}
	b, _ = apnsPayload(Message{Data: "sync"})
	if string(b) != `{"aps":{"content-available":1},"tern":{"data":"sync"}}` {
		t.Fatalf("background payload %s", b)
	}
	b, _ = apnsPayload(Message{Title: "Quiet", Sound: "none"})
	if string(b) != `{"aps":{"alert":{"title":"Quiet"}}}` {
		t.Fatalf("silent payload %s", b)
	}
	if _, err := apnsPayload(Message{Title: "x", Data: strings.Repeat("a", 5000)}); err == nil {
		t.Fatal("too large: no error")
	}
	if len(collapseID(strings.Repeat("t", 100))) != 64 || collapseID("short") != "short" {
		t.Fatal("collapse id")
	}
}

func TestAPNs(t *testing.T) {
	key, pemKey := p8(t)
	var calls atomic.Int32
	var reply atomic.Value // func(w, r)
	reply.Store(func(w http.ResponseWriter, _ *http.Request) {})
	var lastAuth atomic.Value
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.ProtoMajor != 2 {
			t.Errorf("APNs needs HTTP/2, got %s", r.Proto)
		}
		if r.URL.Path != "/3/device/"+token {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Header.Get("apns-topic") != "land.tern.test" {
			t.Errorf("topic %q", r.Header.Get("apns-topic"))
		}
		auth := r.Header.Get("Authorization")
		lastAuth.Store(auth)
		h, c := verifyJWT(t, strings.TrimPrefix(auth, "bearer "), &key.PublicKey)
		if h["alg"] != "ES256" || h["kid"] != "KEYID12345" || c["iss"] != "TEAMID1234" || c["iat"] == nil {
			t.Errorf("jwt %v %v", h, c)
		}
		reply.Load().(func(http.ResponseWriter, *http.Request))(w, r)
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	s, err := New(Config{APNs: &APNs{Key: pemKey, KeyID: "KEYID12345", TeamID: "TEAMID1234", Topic: "land.tern.test", BaseURL: srv.URL}, HTTP: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	sub := Subscription{Endpoint: "https://api.sandbox.push.apple.com/3/device/" + token}
	ctx := context.Background()

	var got map[string]any
	reply.Store(func(_ http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apns-push-type") != "alert" || r.Header.Get("apns-priority") != "10" || r.Header.Get("apns-collapse-id") != "order-42" {
			t.Errorf("headers %v", r.Header)
		}
		exp := r.Header.Get("apns-expiration")
		if exp == "" || exp == "0" {
			t.Errorf("expiration %q", exp)
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
	})
	if err := s.Send(ctx, sub, Message{Title: "Lieferung", Body: "Ist da.", Tag: "order-42", URL: "/orders/42"}); err != nil {
		t.Fatal(err)
	}
	if got["tern"].(map[string]any)["url"] != "/orders/42" {
		t.Fatalf("payload %v", got)
	}

	// Background messages: priority 5, push type background.
	reply.Store(func(_ http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apns-push-type") != "background" || r.Header.Get("apns-priority") != "5" {
			t.Errorf("background headers %v", r.Header)
		}
	})
	if err := s.Send(ctx, sub, Message{Data: map[string]string{"sync": "now"}}); err != nil {
		t.Fatal(err)
	}

	// The provider token is cached.
	first := lastAuth.Load()
	_ = s.Send(ctx, sub, Message{Data: 1})
	if lastAuth.Load() != first {
		t.Fatal("token not cached")
	}
	// ... and renewed after 50 minutes.
	s.apns.now = func() time.Time { return time.Now().Add(51 * time.Minute) }
	_ = s.Send(ctx, sub, Message{Data: 1})
	if lastAuth.Load() == first {
		t.Fatal("token not renewed")
	}
	s.apns.now = time.Now

	// An expired token is renewed and the message sent again, once.
	calls.Store(0)
	var n atomic.Int32
	reply.Store(func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1) == 1 {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"reason":"ExpiredProviderToken"}`))
		}
	})
	if err := s.Send(ctx, sub, Message{Title: "x"}); err != nil || calls.Load() != 2 {
		t.Fatalf("expired token: %v after %d calls", err, calls.Load())
	}

	// Gone: 410, or BadDeviceToken.
	for _, c := range []struct {
		status int
		reason string
		gone   bool
	}{{410, "Unregistered", true}, {400, "BadDeviceToken", true}, {400, "DeviceTokenNotForTopic", false}, {429, "TooManyRequests", false}} {
		reply.Store(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(`{"reason":"` + c.reason + `"}`))
		})
		err := s.Send(ctx, sub, Message{Title: "x"})
		var pe *Error
		if !errors.As(err, &pe) || pe.Reason != c.reason || pe.Status != c.status || errors.Is(err, ErrGone) != c.gone {
			t.Errorf("%d %s: %v", c.status, c.reason, err)
		}
		if c.status == 429 && pe.RetryAfter != 7*time.Second {
			t.Errorf("retry after %v", pe.RetryAfter)
		}
	}

	// Not configured for Web Push.
	priv, auth, _ := webpush.GenerateKeys()
	web := Subscription{Endpoint: "https://push.example.com/x", Keys: Keys{P256dh: base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes()), Auth: base64.RawURLEncoding.EncodeToString(auth)}}
	if err := s.Send(ctx, web, Message{Title: "x"}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("web push without VAPID: %v", err)
	}
}

func TestNewChecksKeys(t *testing.T) {
	if _, err := New(Config{APNs: &APNs{Key: "nope", KeyID: "k", TeamID: "t", Topic: "x"}}); err == nil {
		t.Error("bad APNs key: no error")
	}
	if _, err := New(Config{APNs: &APNs{KeyID: "k"}}); err == nil {
		t.Error("partial APNs: no error")
	}
	if _, err := New(Config{VAPID: &VAPID{PrivateKey: "AAAA", Subject: "mailto:a@b.c"}}); err == nil {
		t.Error("bad VAPID key: no error")
	}
	priv, _, _ := GenerateVAPIDKeys()
	if _, err := New(Config{VAPID: &VAPID{PrivateKey: settings.Secret(priv), Subject: "ops@example.com"}}); err == nil {
		t.Error("VAPID subject without mailto: no error")
	}
	if _, err := FromSettings(Settings{FCMServiceAccount: "{}"}); err == nil {
		t.Error("bad service account: no error")
	}
	s, err := FromSettings(Settings{})
	if err != nil || s.VAPIDPublicKey() != "" {
		t.Errorf("no settings: %v", err)
	}
	s, err = FromSettings(Settings{VAPIDPrivateKey: settings.Secret(priv), VAPIDSubject: "mailto:ops@example.com"})
	if err != nil || len(s.VAPIDPublicKey()) != 87 {
		t.Errorf("VAPID from settings: %q %v", s.VAPIDPublicKey(), err)
	}
}

func TestWebPush(t *testing.T) {
	recv, auth, _ := webpush.GenerateKeys()
	vpriv, vpub, err := GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	pubBytes, _ := base64.RawURLEncoding.DecodeString(vpub)
	vk, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), pubBytes)
	if err != nil {
		t.Fatal(err)
	}
	var status atomic.Int32
	status.Store(201)
	var got Payload
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") != "aes128gcm" || r.Header.Get("TTL") != "3600" || r.Header.Get("Urgency") != "high" {
			t.Errorf("headers %v", r.Header)
		}
		if tp := r.Header.Get("Topic"); tp != "order-42" {
			t.Errorf("topic %q", tp)
		}
		a := r.Header.Get("Authorization")
		tpart, kpart, ok := strings.Cut(strings.TrimPrefix(a, "vapid t="), ", k=")
		if !ok || kpart != vpub {
			t.Errorf("authorization %q", a)
		}
		_, c := verifyJWT(t, tpart, vk)
		u, _ := url.Parse("https://" + r.Host)
		if c["aud"] != u.Scheme+"://"+u.Host || c["sub"] != "mailto:ops@example.com" {
			t.Errorf("claims %v", c)
		}
		if exp := int64(c["exp"].(float64)); exp > time.Now().Add(24*time.Hour).Unix() || exp < time.Now().Unix() {
			t.Errorf("exp %d", exp)
		}
		body, _ := io.ReadAll(r.Body)
		plain, err := webpush.Decrypt(recv, auth, body)
		if err != nil {
			t.Error(err)
		}
		_ = json.Unmarshal(plain, &got)
		w.WriteHeader(int(status.Load()))
	}))
	defer srv.Close()

	s, err := New(Config{VAPID: &VAPID{PrivateKey: settings.Secret(vpriv), Subject: "mailto:ops@example.com"}, WebPushHTTP: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	sub := Subscription{Endpoint: srv.URL + "/push/abc", Keys: Keys{
		P256dh: base64.RawURLEncoding.EncodeToString(recv.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(auth),
	}}
	msg := Message{Title: "Lieferung", Body: "Ist da.", Tag: "order-42", URL: "/orders/42", Data: map[string]any{"id": 42.0}, TTL: time.Hour, Urgency: High}
	if err := s.Send(context.Background(), sub, msg); err != nil {
		t.Fatal(err)
	}
	if got.Title != "Lieferung" || got.URL != "/orders/42" || got.Tag != "order-42" || got.Data.(map[string]any)["id"] != 42.0 {
		t.Fatalf("payload %+v", got)
	}
	for _, c := range []struct {
		status int
		gone   bool
	}{{404, true}, {410, true}, {413, false}, {500, false}} {
		status.Store(int32(c.status))
		err := s.Send(context.Background(), sub, msg)
		if err == nil || errors.Is(err, ErrGone) != c.gone {
			t.Errorf("%d: %v", c.status, err)
		}
	}
	if tp := topic("a tag with spaces"); len(tp) != 32 || !topicRe.MatchString(tp) {
		t.Errorf("topic %q", tp)
	}
}

// TestWebPushRefusesPrivateAddresses checks that the default client, safehttp,
// refuses an endpoint on the app's own network.
func TestWebPushRefusesPrivateAddresses(t *testing.T) {
	recv, auth, _ := webpush.GenerateKeys()
	vpriv, _, _ := GenerateVAPIDKeys()
	s, err := New(Config{VAPID: &VAPID{PrivateKey: settings.Secret(vpriv), Subject: "https://example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	sub := Subscription{Endpoint: "https://127.0.0.1/push", Keys: Keys{
		P256dh: base64.RawURLEncoding.EncodeToString(recv.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(auth),
	}}
	if err := s.Send(context.Background(), sub, Message{Title: "x"}); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("private address: %v", err)
	}
	if err := s.Send(context.Background(), sub, Message{Body: "no title"}); err == nil {
		t.Fatal("body without title: no error")
	}
}

func TestFCM(t *testing.T) {
	rk, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(rk)
	var tokens, sends atomic.Int32
	var tokenURL string
	var got map[string]any
	var status atomic.Int32
	status.Store(200)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			tokens.Add(1)
			_ = r.ParseForm()
			if r.Form.Get("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
				t.Errorf("grant %q", r.Form.Get("grant_type"))
			}
			_, c := verifyJWT(t, r.Form.Get("assertion"), &rk.PublicKey)
			if c["iss"] != "push@tern-test.iam.gserviceaccount.com" || c["scope"] != fcmScope || c["aud"] != tokenURL {
				t.Errorf("claims %v", c)
			}
			_, _ = w.Write([]byte(`{"access_token":"ya29.test","expires_in":3600,"token_type":"Bearer"}`))
		case "/v1/projects/tern-test/messages:send":
			sends.Add(1)
			if r.Header.Get("Authorization") != "Bearer ya29.test" {
				t.Errorf("authorization %q", r.Header.Get("Authorization"))
			}
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &got)
			if s := status.Load(); s != 200 {
				w.WriteHeader(int(s))
				_, _ = w.Write([]byte(`{"error":{"status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`))
			}
		default:
			t.Errorf("path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	tokenURL = srv.URL + "/token"
	sa, _ := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "tern-test", "client_email": "push@tern-test.iam.gserviceaccount.com",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), "token_uri": "https://oauth2.googleapis.com/token",
	})
	s, err := New(Config{FCM: &FCM{ServiceAccount: settings.Secret(sa), TokenURL: tokenURL, BaseURL: srv.URL}, HTTP: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	sub := Subscription{Endpoint: "https://fcm.googleapis.com/v1/projects/tern-test/messages:send#dev-token-1"}
	for range 2 {
		if err := s.Send(context.Background(), sub, Message{Title: "Hi", Body: "There", Tag: "t", URL: "/x"}); err != nil {
			t.Fatal(err)
		}
	}
	if tokens.Load() != 1 || sends.Load() != 2 {
		t.Fatalf("%d tokens for %d sends", tokens.Load(), sends.Load())
	}
	m := got["message"].(map[string]any)
	if m["token"] != "dev-token-1" || m["notification"].(map[string]any)["title"] != "Hi" {
		t.Fatalf("message %v", m)
	}
	var p Payload
	_ = json.Unmarshal([]byte(m["data"].(map[string]any)["tern"].(string)), &p)
	if p.URL != "/x" || p.Body != "There" {
		t.Fatalf("data %v", m["data"])
	}
	status.Store(404)
	if err := s.Send(context.Background(), sub, Message{Title: "x"}); !errors.Is(err, ErrGone) {
		t.Fatalf("unregistered: %v", err)
	}
	other := Subscription{Endpoint: "https://fcm.googleapis.com/v1/projects/someone-else/messages:send#t"}
	if err := s.Send(context.Background(), other, Message{Title: "x"}); err == nil {
		t.Fatal("other project: no error")
	}
}
