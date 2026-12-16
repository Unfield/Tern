package webpush

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"testing"
)

func b64(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestRFC8291 checks the example of RFC 8291, section 5.
func TestRFC8291(t *testing.T) {
	plaintext := []byte("When I grow up, I want to be a watermelon")
	asPriv, err := ecdh.P256().NewPrivateKey(b64(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	uaPriv, err := ecdh.P256().NewPrivateKey(b64(t, "q1dXpw3UpT5VOmu_cf_v6ih07Aems3njxI-JWgLcM94"))
	if err != nil {
		t.Fatal(err)
	}
	if got := base64.RawURLEncoding.EncodeToString(uaPriv.PublicKey().Bytes()); got != "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4" {
		t.Fatalf("ua_public %s", got)
	}
	auth := b64(t, "BTBZMqHH6r4Tts7J_aSIgg")
	salt := b64(t, "DGv6ra1nlYgDCS1FRnbzlw")
	want := b64(t, "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN")

	got, err := encrypt(uaPriv.PublicKey().Bytes(), auth, plaintext, salt, asPriv)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("encrypted\n got %s\nwant %s", base64.RawURLEncoding.EncodeToString(got), base64.RawURLEncoding.EncodeToString(want))
	}
	plain, err := Decrypt(uaPriv, auth, want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(plain, plaintext) {
		t.Fatalf("decrypted %q", plain)
	}
}

func TestRoundTrip(t *testing.T) {
	priv, auth, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte(`{"title":"Hallo","body":"Welt"}`)
	body, err := Encrypt(priv.PublicKey().Bytes(), auth, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decrypt(priv, auth, body)
	if err != nil || !bytes.Equal(got, msg) {
		t.Fatalf("got %q %v", got, err)
	}

	// Another receiver's keys, a flipped bit, a short body: ErrDecrypt.
	other, otherAuth, _ := GenerateKeys()
	if _, err := Decrypt(other, otherAuth, body); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("other keys: %v", err)
	}
	bad := bytes.Clone(body)
	bad[len(bad)-1] ^= 1
	if _, err := Decrypt(priv, auth, bad); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("flipped: %v", err)
	}
	if _, err := Decrypt(priv, auth, body[:20]); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("short: %v", err)
	}

	// The largest message fits one record; one byte more doesn't.
	big := bytes.Repeat([]byte("x"), MaxPlaintext)
	body, err = Encrypt(priv.PublicKey().Bytes(), auth, big, nil)
	if err != nil || len(body) > RecordSize {
		t.Fatalf("largest: %d bytes, %v", len(body), err)
	}
	if _, err := Encrypt(priv.PublicKey().Bytes(), auth, append(big, 'x'), nil); err == nil {
		t.Fatal("too large: no error")
	}
	if _, err := Encrypt([]byte{4, 1, 2}, auth, msg, nil); err == nil {
		t.Fatal("bad p256dh: no error")
	}
}
