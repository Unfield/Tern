package accounts

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func s256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func TestHandOff(t *testing.T) {
	h := newHarness(t)
	web := h.client()
	verifier := strings.Repeat("v", 43)
	if _, out := h.post(web, "/handoff", "challenge", s256(verifier)); out["error"] != ErrSignedOut.Error() {
		t.Fatalf("signed out: %v", out)
	}
	h.post(web, "/signup", "email", "a@example.com", "password", "long enough")
	// Two-step on: the app isn't asked again, the web session passed it.
	_, setup := h.post(web, "/2fa/setup")
	key, _ := b32.DecodeString(strings.ReplaceAll(setup["secret"].(string), " ", ""))
	h.post(web, "/2fa/confirm", "code", totp(key, time.Now().Unix()/totpStep))

	if code, _ := h.post(web, "/handoff", "challenge", "plain"); code == 200 {
		t.Fatal("a plain challenge was accepted")
	}
	_, out := h.post(web, "/handoff", "challenge", s256(verifier))
	code, _ := out["code"].(string)
	if code == "" {
		t.Fatalf("handoff: %v", out)
	}
	app := h.client()
	if st, out := h.post(app, "/handoff/take", "code", code, "verifier", verifier); st != 200 || out["email"] != "a@example.com" {
		t.Fatalf("take: %d %v", st, out)
	}
	if st, me := h.post(app, "/me"); st != 200 || me["email"] != "a@example.com" {
		t.Fatalf("app session: %d %v", st, me)
	}
	// The web session stays signed in.
	if st, _ := h.post(web, "/me"); st != 200 {
		t.Fatal("the handing session was signed out")
	}
	// Used once only.
	if _, out := h.post(h.client(), "/handoff/take", "code", code, "verifier", verifier); out["error"] != ErrInvalidCredentials.Error() {
		t.Fatalf("reused: %v", out)
	}
	// A wrong verifier fails and uses the code up.
	_, out = h.post(web, "/handoff", "challenge", s256(verifier))
	code2 := out["code"].(string)
	if _, out := h.post(h.client(), "/handoff/take", "code", code2, "verifier", strings.Repeat("w", 43)); out["error"] != ErrInvalidCredentials.Error() {
		t.Fatalf("wrong verifier: %v", out)
	}
	if _, out := h.post(h.client(), "/handoff/take", "code", code2, "verifier", verifier); out["error"] != ErrInvalidCredentials.Error() {
		t.Fatalf("after a wrong verifier: %v", out)
	}
	entries, err := h.acc.AuditEntries(t.Context(), AuditFilter{Action: "user.signed_in"})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 || entries[0].Data["via"] != "handoff" {
		t.Fatalf("audit: %+v", entries)
	}
}
