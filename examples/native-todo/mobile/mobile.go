// Package ternnative is what the iOS host (ios/) calls, through gomobile
// bind: start the app at the screen's width, send events, read fonts.
// Patches come back as JSON (core.Patch). All calls come from the main
// thread; Go runs on it for the length of a call.
package ternnative

import (
	"encoding/json"
	"errors"
	"time"

	"nativetodo/core"
)

var (
	app   *core.App
	fonts []fontFile
	total time.Duration
)

type fontFile struct {
	key  string
	data []byte
}

// Start mounts App.svelte at width points with todos todos and returns
// the patches that create its views.
func Start(width float64, todos int) (string, error) {
	t := time.Now()
	a, err := core.New(width)
	if err != nil {
		return "", err
	}
	app = a
	for _, f := range a.Fonts() {
		fonts = append(fonts, fontFile{f.Key, f.Data})
	}
	p, err := a.Mount(core.Seed(todos))
	if err != nil {
		return "", err
	}
	total = time.Since(t)
	return encode(p)
}

// Event sends an event (click, input, keydown) to node id and returns the
// patches it caused; detail is JSON or "".
func Event(id int, typ, detail string) (string, error) {
	if app == nil {
		return "", errors.New("ternnative: not started")
	}
	t := time.Now()
	p, err := app.Event(id, typ, detail)
	if err != nil {
		return "", err
	}
	total = time.Since(t)
	return encode(p)
}

// Stats is where the last call's time went, as JSON, in microseconds.
func Stats() string {
	if app == nil {
		return "{}"
	}
	l := app.Last
	b, _ := json.Marshal(map[string]any{
		"total": total.Microseconds(), "js": l.JS.Microseconds(), "apply": l.Apply.Microseconds(),
		"layout": l.Layout.Microseconds(), "diff": l.Diff.Microseconds(), "ops": l.Ops, "patches": l.Patches,
	})
	return string(b)
}

// FontCount, FontKey and FontData list the fonts the views name, for the
// host to register before it applies patches.
func FontCount() int        { return len(fonts) }
func FontKey(i int) string  { return fonts[i].key }
func FontData(i int) []byte { return fonts[i].data }

func encode(p []core.Patch) (string, error) {
	if p == nil {
		return "[]", nil
	}
	b, err := json.Marshal(p)
	return string(b), err
}
