package mobile

import (
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/Unfield/Tern/native/js"
)

// randomName is the global crypto.getRandomValues reads its bytes from
// (@ternkit/tern's polyfills), as the server's engines bind it.
const randomName = "__tern_random"

// maxRandom is the most bytes one getRandomValues call may ask for, as
// in browsers.
const maxRandom = 65536

// Random is the host function behind crypto.getRandomValues and
// crypto.randomUUID: n bytes from crypto/rand, as hex. Both engines bind
// it before the bundle runs (SetupRealm, and dev.NewEngine for QuickJS),
// so code at a module's top level can use it.
func Random(args []any) (any, error) {
	n := 0
	if len(args) > 0 {
		switch v := args[0].(type) {
		case int:
			n = v
		case int64:
			n = int(v)
		case float64:
			n = int(v)
		}
	}
	if n < 0 || n > maxRandom {
		return nil, errors.New("getRandomValues: at most 65536 bytes")
	}
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b), nil
}

// SetupRealm prepares a compiled bundle's realm before the bundle runs:
// pass it to the bundle package's New, as the generated host does
// (bundle.New(mobile.SetupRealm)).
func SetupRealm(r *js.Realm) {
	// An app has no engine to fall back to: what the compiled bundle
	// can't do is an exception its code and Svelte handle (and log).
	r.CatchGoPanics = true
	r.HostFunc(randomName, Random)
	// console, which the bundle's modules may use as they run.
	r.HostFunc(logName, logHost)
}
