package mobile

import (
	"encoding/json"
	"errors"
	"time"
)

// Bridge is one App behind calls that take and return strings and
// numbers, as gomobile binds them. An app's binding package (named
// ternnative, which the Swift host in mobile/ios imports) wraps a Bridge
// in a few functions; see examples/native-todo/ternnative.
type Bridge struct {
	opts  Options
	app   *App
	total time.Duration
	fonts []FontFile
}

// NewBridge returns a bridge that starts apps with opts.
func NewBridge(opts Options) *Bridge { return &Bridge{opts: opts} }

// SetFonts sets the host's system font, before Start: faces is a JSON
// list of FontFace, width measures text in them.
func (b *Bridge) SetFonts(faces string, width func(key string, size float64, text string) float64) error {
	var fs []FontFace
	if err := json.Unmarshal([]byte(faces), &fs); err != nil {
		return err
	}
	b.opts.Fonts = hostFonts{fs, width}
	return nil
}

type hostFonts struct {
	faces []FontFace
	width func(key string, size float64, text string) float64
}

func (h hostFonts) Faces() []FontFace { return h.faces }
func (h hostFonts) Width(key string, size float64, text string) float64 {
	return h.width(key, size, text)
}

// Start mounts the app in a viewport width by height points with props
// (JSON) and returns the patches that create its views, as JSON.
func (b *Bridge) Start(width, height float64, props string) (string, error) {
	t := time.Now()
	o := b.opts
	o.Width, o.Height = width, height
	a, err := New(o)
	if err != nil {
		return "", err
	}
	b.app = a
	b.fonts = a.FontFiles()
	p, err := a.Mount(props)
	if err != nil {
		return "", err
	}
	b.total = time.Since(t)
	return encode(p)
}

// Event sends an event to node id and returns the patches it caused.
func (b *Bridge) Event(id int, typ, detail string) (string, error) {
	if b.app == nil {
		return "", errors.New("mobile: not started")
	}
	t := time.Now()
	p, err := b.app.Event(id, typ, detail)
	if err != nil {
		return "", err
	}
	b.total = time.Since(t)
	return encode(p)
}

// Scroll reports a scroll view's offset (node 0: the page) and returns
// the patches for views that come into view or leave it.
func (b *Bridge) Scroll(id int, x, y float64) string {
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.Scroll(id, x, y)
	b.total = time.Since(t)
	s, _ := encode(p)
	return s
}

// Resize lays the app out for a new viewport.
func (b *Bridge) Resize(width, height float64) string {
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.Resize(width, height)
	b.total = time.Since(t)
	s, _ := encode(p)
	return s
}

// Stats is where the last call's time went, as JSON, in microseconds.
func (b *Bridge) Stats() string {
	if b.app == nil {
		return "{}"
	}
	l := b.app.Last
	out, _ := json.Marshal(map[string]any{
		"total": b.total.Microseconds(), "js": l.JS.Microseconds(), "apply": l.Apply.Microseconds(),
		"layout": l.Layout.Microseconds(), "diff": l.Diff.Microseconds(), "ops": l.Ops, "patches": l.Patches,
	})
	return string(out)
}

// FontCount returns how many Go fonts views may name; the host registers
// them (FontKey, FontData) before it applies patches.
func (b *Bridge) FontCount() int { return len(b.fonts) }

// FontKey returns the key views name the ith Go font by.
func (b *Bridge) FontKey(i int) string { return b.fonts[i].Key }

// FontData returns the ith Go font's TrueType file.
func (b *Bridge) FontData(i int) []byte { return b.fonts[i].Data }

// App returns the running app, or nil.
func (b *Bridge) App() *App { return b.app }

func encode(p []Patch) (string, error) {
	if len(p) == 0 {
		return "[]", nil
	}
	out, err := json.Marshal(p)
	return string(out), err
}
