package dev

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Unfield/Tern/mobile"
)

// Host is the Go side of the dev host app: a mobile.Bridge whose app
// runs in QuickJS, with the bundle from tern native dev. The dev host's
// binding package (package ternnative, as tern native dev generates it)
// wraps one.
//
// Start, Reload and the Bridge's methods are called on the host's main
// thread; Watch's callback comes from another goroutine.
type Host struct {
	client *Client
	bridge *mobile.Bridge

	dataDir string
	server  string // the app server the bridge has

	mu      sync.Mutex
	version int    // of the bundle running
	props   string // the host app's, "" for tern.json's
	pending *pendingReload
	stop    context.CancelFunc
}

type pendingReload struct {
	started time.Time
	fetch   time.Duration
	mount   time.Duration
	version int
}

// NewHost returns a host for the dev server at url that runs apps with
// bridge (its fonts stay), or a new bridge if it is nil.
func NewHost(url string, bridge *mobile.Bridge) *Host {
	if bridge == nil {
		bridge = mobile.NewBridge(mobile.Options{})
	}
	h := &Host{client: NewClient(url), bridge: bridge}
	// What the app reports and goes on after (an exception in a handler
	// or an effect, an unhandled rejection) goes to the terminal too; the
	// host shows it from the error patch.
	bridge.SetErrorHook(func(what string, err error) {
		h.client.Log(LogEntry{Level: "error", Message: "Error in " + what + ": " + Format(err)})
	})
	return h
}

// SetDataDir sets the directory the app keeps its cookies in.
func (h *Host) SetDataDir(dir string) { h.dataDir = dir }

// server points the bridge at the bundle's app server, if it changed.
func (h *Host) setServer(b *Bundle) error {
	if b.Name != "" {
		h.bridge.SetAppName(b.Name)
	}
	if b.Server == h.server && h.bridge.Server() == b.Server {
		return nil
	}
	h.server = b.Server
	return h.bridge.SetServer(b.Server, h.dataDir)
}

// Bridge returns the bridge that runs the app.
func (h *Host) Bridge() *mobile.Bridge { return h.bridge }

// URL returns the dev server's URL.
func (h *Host) URL() string { return h.client.URL }

// Start fetches the bundle and mounts it in a viewport width by height,
// with props, or tern.json's props when props is "". If that fails, Reload
// starts the app later.
func (h *Host) Start(width, height float64, props string) (string, error) {
	h.props = props
	h.bridge.SetViewport(width, height, props)
	b, err := h.client.Bundle(context.Background())
	if err != nil {
		return "", err
	}
	if b.Error != "" {
		return "", errors.New(b.Error)
	}
	if err := h.setServer(b); err != nil {
		return "", err
	}
	h.bridge.SetViewport(width, height, h.propsFor(b))
	h.bridge.SetBundle(h.options(b))
	out, err := h.bridge.Start(width, height, h.propsFor(b))
	if err != nil {
		return "", h.fail(err)
	}
	h.version = b.Version
	return out, nil
}

// propsFor returns the props to start b with.
func (h *Host) propsFor(b *Bundle) string {
	if h.props == "" && len(b.Props) > 0 {
		return string(b.Props)
	}
	return h.props
}

// options are the bridge's options for a bundle.
func (h *Host) options(b *Bundle) mobile.Options {
	return mobile.Options{CSS: b.CSS, Appearance: b.Appearance, Tint: b.Tint, Navbar: b.Navbar, Engine: func() (mobile.Engine, error) {
		e, err := NewEngine(b.JS, b.Map, func(level, msg string) {
			mobile.Log(level, msg) // the device's log, as in a release build
			h.client.Log(LogEntry{Level: level, Message: msg})
		})
		if err != nil {
			return nil, err
		}
		return e, nil
	}}
}

// Reload fetches the bundle and replaces the running app with it (see
// mobile.Bridge.Reload). On an error the old app keeps running; the error
// is the build's or the new app's, for the error screen.
func (h *Host) Reload() (string, error) {
	t := time.Now()
	b, err := h.client.Bundle(context.Background())
	if err != nil {
		return "", err
	}
	if b.Error != "" {
		return "", errors.New(b.Error)
	}
	if b.Version == h.version && h.bridge.App() != nil {
		return "[]", nil // already running
	}
	fetched := time.Now()
	if err := h.setServer(b); err != nil {
		return "", err
	}
	if h.props == "" {
		h.bridge.SetProps(h.propsFor(b))
	}
	out, err := h.bridge.Reload(h.options(b))
	if err != nil {
		return "", h.fail(err)
	}
	h.mu.Lock()
	h.version = b.Version
	h.pending = &pendingReload{started: t, fetch: fetched.Sub(t), mount: time.Since(fetched), version: b.Version}
	h.mu.Unlock()
	return out, nil
}

// Shown tells the host that the host app's last Reload, with applying its
// patches, took ms milliseconds; it reports the reload's time to the
// terminal.
func (h *Host) Shown(ms float64) {
	h.mu.Lock()
	p := h.pending
	h.pending = nil
	h.mu.Unlock()
	if p == nil {
		return
	}
	// ms is the host's time for the whole reload: Reload and applying
	// its patches.
	h.client.Log(LogEntry{Level: "reload", Version: p.version, Millis: map[string]float64{
		"fetch": msOf(p.fetch), "mount": msOf(p.mount), "apply": max(0, ms-msOf(p.fetch)-msOf(p.mount)), "total": ms,
	}})
}

func msOf(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// Event is the bridge's Event; an error goes to the terminal too.
func (h *Host) Event(id int, typ, detail string) (string, error) {
	out, err := h.bridge.Event(id, typ, detail)
	if err != nil {
		return "", h.fail(err)
	}
	return out, nil
}

// Tick is the bridge's Tick; an error goes to the terminal too.
func (h *Host) Tick() (string, error) {
	out, err := h.bridge.Tick()
	if err != nil {
		return "", h.fail(err)
	}
	return out, nil
}

// Back is the bridge's Back; an error goes to the terminal too.
func (h *Host) Back(id int) (string, error) {
	out, err := h.bridge.Back(id)
	if err != nil {
		return "", h.fail(err)
	}
	return out, nil
}

// fail sends an error to the terminal and returns it, formatted for the
// error screen.
func (h *Host) fail(err error) error {
	msg := Format(err)
	h.client.Log(LogEntry{Level: "error", Message: msg})
	return errors.New(msg)
}

// Watch calls changed, from another goroutine, when the dev server has a
// new bundle (or a failed build), or when it comes back after it was
// gone; the host app then calls Reload on its main thread.
func (h *Host) Watch(changed func()) {
	ctx, cancel := context.WithCancel(context.Background())
	h.mu.Lock()
	if h.stop != nil {
		h.stop()
	}
	h.stop = cancel
	h.mu.Unlock()
	go h.client.Watch(ctx, func(int) { changed() }, nil)
}

// Close stops watching and the running app's engine.
func (h *Host) Close() {
	h.mu.Lock()
	if h.stop != nil {
		h.stop()
		h.stop = nil
	}
	h.mu.Unlock()
	if a := h.bridge.App(); a != nil {
		a.Close()
	}
}
