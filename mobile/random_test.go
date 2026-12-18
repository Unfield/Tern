package mobile

import (
	"encoding/hex"
	"testing"

	"github.com/Unfield/Tern/native/js"
)

func TestRandom(t *testing.T) {
	a, err := Random([]any{float64(16)})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Random([]any{16})
	if s, _ := a.(string); len(s) != 32 || s == b {
		t.Fatalf("16 bytes: %v, %v", a, b)
	}
	if _, err := hex.DecodeString(a.(string)); err != nil {
		t.Fatal(err)
	}
	if v, err := Random([]any{float64(maxRandom)}); err != nil || len(v.(string)) != 2*maxRandom {
		t.Fatalf("65536 bytes: %v", err)
	}
	if _, err := Random([]any{float64(maxRandom + 1)}); err == nil {
		t.Fatal("65537 bytes: no error")
	}
}

// TestSetupRealm: a compiled bundle's realm has the random source before
// the bundle runs.
func TestSetupRealm(t *testing.T) {
	r := js.NewRealm()
	SetupRealm(r)
	if got := r.TypeofGlobal(randomName); got != "function" {
		t.Fatalf("typeof %s = %s", randomName, got)
	}
}
