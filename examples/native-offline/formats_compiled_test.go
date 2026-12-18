//go:build nativebundle

package main

import (
	"testing"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/native/js"

	"nativeoffline/internal/nativebundle"
)

// TestFormatsCompiled runs TestFormats with the bundle compiled to Go, as
// a built app runs it (see TestNativeCompiled).
func TestFormatsCompiled(t *testing.T) {
	formatsWalk(t, func() mobile.Options {
		return mobile.Options{Bundle: func() *js.Realm { return nativebundle.New(mobile.SetupRealm) }, CSS: nativebundle.CSS}
	})
}
