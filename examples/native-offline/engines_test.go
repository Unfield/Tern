//go:build nativebundle

package main

import (
	"testing"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/native/js"

	"nativeoffline/internal/nativebundle"
)

// TestNativeCompiled runs TestNative's walk with the bundle compiled to
// Go, as a built app runs it. The compiled bundle needs writing first and
// a build tag:
//
//	go tool tern native bundle -o internal/nativebundle
//	go test -tags nativebundle -run TestNativeCompiled .
func TestNativeCompiled(t *testing.T) {
	nativeWalk(t, start(t, mobile.Options{Bundle: func() *js.Realm { return nativebundle.New(mobile.SetupRealm) }, CSS: nativebundle.CSS}))
}
