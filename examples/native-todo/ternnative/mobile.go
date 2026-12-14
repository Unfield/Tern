// Package ternnative is what the iOS host calls, through gomobile bind.
// The Swift host (mobile/ios/TernNative at the repository's root) imports
// it as the module Ternnative: an app's binding package has this name
// and these functions, each a call into a mobile.Bridge. All calls come
// from the main thread; Go runs on it for the length of a call.
package ternnative

import (
	"github.com/Unfield/Tern/mobile"

	"nativetodo/core"
)

var bridge = mobile.NewBridge(core.Options())

// Fonts is the host's text engine (CoreText): the system font's faces as
// JSON (mobile.FontFace) and the width of text in one of them.
type Fonts interface {
	Faces() string
	Width(key string, size float64, text string) float64
}

// SetFonts makes font-family: system-ui use the host's system font. Call
// it before Start; without it text uses the Go fonts.
func SetFonts(f Fonts) error { return bridge.SetFonts(f.Faces(), f.Width) }

// Start mounts the app in a viewport width by height points with props
// (JSON; "" for the default) and returns the patches that create its
// views.
func Start(width, height float64, props string) (string, error) {
	if props == "" {
		props = core.Props(3, 1000, "")
	}
	return bridge.Start(width, height, props)
}

// Props returns props with n todos, rows rows and a start tab.
func Props(n, rows int, tab string) string { return core.Props(n, rows, tab) }

// Event sends an event (click, input, change, keydown) to node id and
// returns the patches it caused; detail is JSON or "".
func Event(id int, typ, detail string) (string, error) { return bridge.Event(id, typ, detail) }

// Scroll reports that the scroll view of node id (0: the page) is at x, y.
func Scroll(id int, x, y float64) string { return bridge.Scroll(id, x, y) }

// Resize lays the app out for a new viewport.
func Resize(width, height float64) string { return bridge.Resize(width, height) }

// Stats is where the last call's time went, as JSON, in microseconds.
func Stats() string { return bridge.Stats() }

// FontCount, FontKey and FontData list the Go fonts views may name.
func FontCount() int        { return bridge.FontCount() }
func FontKey(i int) string  { return bridge.FontKey(i) }
func FontData(i int) []byte { return bridge.FontData(i) }
