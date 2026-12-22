package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"time"

	"github.com/Unfield/Tern/native/js"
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
	// The viewport and props of the last Start, which Reload keeps.
	width, height float64
	props         string
	trim          *trimmer
	// pre is the realm Prepare is making, for the first Start.
	pre chan *js.Realm
	// notices are notifications' events that came before the app started
	// (notify.go).
	notices [][2]string
	// links are deep links that came before the app started (links.go).
	links []string
	// images is the server and cookie jar ImageCookies answers from,
	// which the host may ask from any thread.
	images imageCookies
	// onError hears the errors the app reported (SetErrorHook).
	onError func(what string, err error)
}

// SetErrorHook makes f hear every error the app reports (see Reported),
// with what the app was doing, such as "click handler (node 3)", after
// the bridge logged it: tern native dev's dev host sends them to the
// terminal.
func (b *Bridge) SetErrorHook(f func(what string, err error)) { b.onError = f }

// done encodes the patches of a call into the app made for what, after
// the errors the app reported meanwhile: each is logged, and the first
// becomes an error patch (title "Error in " + what, p the message), which
// the dev host shows on its error screen and a release build ignores.
func (b *Bridge) done(what string, p []Patch) (string, error) {
	if b.app != nil {
		if rep := b.app.TakeReported(); len(rep) > 0 {
			for _, err := range rep {
				logError(what, err)
				if b.onError != nil {
					b.onError(what, err)
				}
			}
			p = append(p, Patch{Op: "error", Title: "Error in " + what, P: FormatError(rep[0])})
		}
	}
	return encode(p)
}

// NewBridge returns a bridge that starts apps with opts. It sets the Go
// heap up for a phone: see memory.go.
func NewBridge(opts Options) *Bridge { return &Bridge{opts: opts, trim: newTrimmer()} }

// Prepare makes the bundle's realm (runs its modules) on another
// goroutine, for Start, which then only mounts: a host calls it as soon
// as it can, so that the work overlaps its own setup, such as UIKit
// making the window, which Start waits for, as it needs the viewport.
// Call it from the thread that calls Start, at most once, before it.
func (b *Bridge) Prepare() {
	if b.opts.Bundle == nil || b.pre != nil || b.app != nil {
		return
	}
	ch := make(chan *js.Realm, 1)
	b.pre = ch
	bundle := b.opts.Bundle
	go func() {
		defer func() {
			if recover() != nil {
				ch <- nil // Start makes the realm again, and reports the error
			}
		}()
		ch <- bundle()
	}()
}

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

// SetServer sets the app's server, which fetch and a router app's pages
// use, and where to keep its cookies: dataDir is a directory only the app
// reads ("" keeps no cookies between launches). Call it before Start.
func (b *Bridge) SetServer(baseURL, dataDir string) error {
	path := ""
	if dataDir != "" {
		path = filepath.Join(dataDir, "cookies.json")
	}
	jar, err := NewCookieJar(path)
	if err != nil {
		return err
	}
	b.opts.BaseURL = baseURL
	b.opts.HTTP = &http.Client{Jar: jar, Timeout: 60 * time.Second}
	b.opts.DataDir = dataDir
	b.images.set(baseURL, jar)
	return nil
}

// SetCacheDir sets the app's cache directory, where it keeps the last
// data of the pages it showed, for when the server can't be reached (see
// docs/native/data.md): Caches on iOS, the cache directory on Android.
// "" keeps it in memory, for the run. Call it before Start.
func (b *Bridge) SetCacheDir(dir string) { b.opts.CacheDir = dir }

// ImageCookies returns the Cookie header for an image the host loads
// from rawURL: the app's cookies for that URL when it is on the app's
// server (the same scheme, host and port), and "" for any other URL, so
// that the session never goes to another host. The host asks again for
// each redirect. It is safe to call from any thread.
func (b *Bridge) ImageCookies(rawURL string) string { return b.images.header(rawURL) }

// SetLanguages sets the phone's preferred languages (navigator.languages),
// as BCP 47 tags separated by commas, such as "de-DE,en-US". Call it
// before Start.
func (b *Bridge) SetLanguages(tags string) {
	b.opts.Languages = nil
	for t := range strings.SplitSeq(tags, ",") {
		if t = strings.TrimSpace(t); t != "" {
			b.opts.Languages = append(b.opts.Languages, t)
		}
	}
}

// SetLocale sets the phone's region format, the default locale of the
// app's Intl, as a BCP 47 tag or a platform identifier: de-DE, de_DE,
// en_DE@calendar=gregorian. The format can differ from the first of the
// languages (English with German dates and numbers). Call it before
// Start.
func (b *Bridge) SetLocale(tag string) { b.opts.Locale = localeTag(tag) }

// SetPasskeys says that the host can make and use passkeys
// (navigator.credentials): iOS 16 and Android 14 and later. Call it
// before Start.
func (b *Bridge) SetPasskeys(on bool) { b.opts.Passkeys = on }

// SetDevice tells the app what device it runs on (deviceInfo() in
// @ternkit/tern/device): the platform (ios, android or mac), the model
// (an Apple machine identifier such as iPhone16,1 becomes "iPhone 15
// Pro"; on Android the manufacturer and model, "Google Pixel 8"), the
// system's name and version (iOS 18.2, Android 15), and the app's
// version and build ("" when unknown). Call it before Start.
func (b *Bridge) SetDevice(platform, model, systemName, systemVersion, appVersion, appBuild string) {
	b.opts.Device = Device{Platform: platform, Model: modelName(platform, model), SystemName: systemName, SystemVersion: systemVersion, AppVersion: appVersion, AppBuild: appBuild}
}

// SetDesktop says that the app runs on a desktop (a Mac): a mouse or
// trackpad that hovers, and a keyboard (Options.Desktop). Before Start.
func (b *Bridge) SetDesktop(on bool) { b.opts.Desktop = on }

// SetReducedMotion says that the user asked for less motion
// (prefers-reduced-motion: reduce). Call it before Start.
func (b *Bridge) SetReducedMotion(on bool) { b.opts.ReducedMotion = on }

// SetPreferences tells the app the phone's accessibility settings: the
// text size as a factor of the default, reduced motion and more
// contrast. Call it before Start, and when one changes; it returns the
// patches.
func (b *Bridge) SetPreferences(textScale float64, reducedMotion, moreContrast bool) string {
	b.opts.TextScale, b.opts.ReducedMotion, b.opts.MoreContrast = clampScale(textScale), reducedMotion, moreContrast
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.SetPreferences(Preferences{textScale, reducedMotion, moreContrast})
	b.total = time.Since(t)
	b.trim.after()
	s, _ := encode(p)
	return s
}

// SetOnline says whether the phone has a network: before Start, and when
// it changes. The app gets the online or offline event at the next Tick.
func (b *Bridge) SetOnline(online bool) {
	b.opts.Offline = !online
	if b.app != nil {
		b.app.SetOnline(online)
	}
}

// Answer delivers the host's answer to device request id, which a device
// patch asked for (see device.go); the app gets it at the next Tick. An
// answer for an app that a reload replaced is dropped by the host.
func (b *Bridge) Answer(id int, answer string) {
	if b.app != nil {
		b.app.Answer(id, answer)
	}
}

// Emit delivers an event from a native module's glue: module and event
// are names, value is JSON. The module's Go handler for the event, or the
// app's listeners, get it at the next Tick. Call it on the main thread.
func (b *Bridge) Emit(module, event, value string) {
	if b.app != nil {
		b.app.Emit(module, event, value)
	}
}

// SetWake sets what is called, from any goroutine, when the app has
// something for Tick: the host then calls Tick on its main thread.
func (b *Bridge) SetWake(wake func()) { b.opts.Wake = wake }

// SetAppName sets the app's name, which page titles drop at their end.
func (b *Bridge) SetAppName(name string) { b.opts.AppName = name }

// Server returns the app's server ("" if none).
func (b *Bridge) Server() string { return b.opts.BaseURL }

// SetBundle sets the bundle (o's Bundle, Engine, CSS, Appearance, Tint and Navbar) the next Start
// runs; the fonts and the margin stay.
func (b *Bridge) SetBundle(o Options) {
	b.opts.Bundle, b.opts.Engine, b.opts.CSS = o.Bundle, o.Engine, o.CSS
	b.opts.Appearance, b.opts.Tint, b.opts.Navbar = o.Appearance, o.Tint, o.Navbar
}

// SetViewport sets the viewport and props Reload starts an app with when
// none is running, as when Start failed.
func (b *Bridge) SetViewport(width, height float64, props string) {
	b.width, b.height, b.props = width, height, props
}

// SetProps sets the props the next Reload mounts the app with.
func (b *Bridge) SetProps(props string) { b.props = props }

// Start mounts the app in a viewport width by height points with props
// (JSON) and returns the patches that create its views, as JSON.
func (b *Bridge) Start(width, height float64, props string) (string, error) {
	t := time.Now()
	b.width, b.height, b.props = width, height, props
	p, err := b.mount(nil, "")
	if err != nil {
		logError("start", err)
		return "", err
	}
	b.total = time.Since(t)
	b.trim.after()
	if b.opts.CrashReports != "" {
		go sendCrashes(context.Background(), b.opts.HTTP, b.opts.BaseURL, b.opts.CrashReports, CrashDir(b.opts.DataDir))
	}
	return b.done("start", p)
}

// mount makes and mounts a new app with b's options, viewport and props,
// and replaces the running one with it (only if that works); keep is
// what to restore of the old app's scroll offsets, state the old app's
// navigation (a router app opens its screens again).
func (b *Bridge) mount(keep []ScrollPos, state string) ([]Patch, error) {
	o := b.opts
	o.Width, o.Height = b.width, b.height
	if b.pre != nil {
		if r := <-b.pre; r != nil {
			o.Bundle = func() *js.Realm { return r }
		}
		b.pre = nil
	}
	a, err := New(o)
	if err != nil {
		return nil, err
	}
	p, err := a.MountState(b.props, state)
	if err != nil {
		a.Close()
		return nil, err
	}
	if b.app != nil {
		b.app.Close()
	}
	b.app = a
	b.fonts = a.FontFiles()
	b.deliverNotices()
	b.deliverLinks()
	return append(p, a.RestoreScroll(keep)...), nil
}

// Reload replaces the running app with one made with o's Bundle, Engine
// and CSS (fonts and margin stay), in the same viewport and with the
// same props, and returns the patches: a reset, which removes all views,
// and the new app's views. Scroll views keep their offsets where the
// new app has a scroll view at the same place. Component state starts
// over. If the new app fails to start, the old one keeps running.
func (b *Bridge) Reload(o Options) (string, error) {
	if b.width <= 0 {
		return "", errors.New("mobile: not started")
	}
	t := time.Now()
	old := b.opts
	b.SetBundle(o)
	var keep []ScrollPos
	state := ""
	if b.app != nil {
		keep = b.app.ScrollState()
		state = b.app.NavState()
	}
	p, err := b.mount(keep, state)
	if err != nil {
		logError("reload", err)
		b.opts = old
		return "", err
	}
	b.total = time.Since(t)
	b.trim.after()
	return b.done("reload", append([]Patch{{Op: "reset"}}, p...))
}

// Event sends an event to node id and returns the patches it caused.
func (b *Bridge) Event(id int, typ, detail string) (string, error) {
	if b.app == nil {
		return "", errors.New("mobile: not started")
	}
	t := time.Now()
	what := fmt.Sprintf("%s handler (node %d)", typ, id)
	p, err := b.app.Event(id, typ, detail)
	if err != nil {
		logError(what, err)
		return "", err
	}
	b.total = time.Since(t)
	b.trim.after()
	return b.done(what, p)
}

// Scroll reports a scroll view's offset (node 0: the top screen's
// page) and returns the patches for views that come into view or leave
// it.
func (b *Bridge) Scroll(id int, x, y float64) string {
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.Scroll(id, x, y)
	b.total = time.Since(t)
	b.trim.after()
	s, _ := encode(p)
	return s
}

// ScrollScreen is Scroll on a screen: node 0 is that screen's page.
func (b *Bridge) ScrollScreen(screen, id int, x, y float64) string {
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.ScrollScreen(screen, id, x, y)
	b.total = time.Since(t)
	b.trim.after()
	s, _ := encode(p)
	return s
}

// Tick delivers timers that fired and responses that came, after Wake,
// and returns the patches.
func (b *Bridge) Tick() (string, error) {
	if b.app == nil {
		return "[]", nil
	}
	t := time.Now()
	p, err := b.app.Tick()
	if err != nil {
		logError("timer or response", err)
		return "", err
	}
	b.total = time.Since(t)
	b.trim.after()
	return b.done("timer or response", p)
}

// Back tells the app the user went back to screen id.
func (b *Bridge) Back(id int) (string, error) {
	if b.app == nil {
		return "[]", nil
	}
	t := time.Now()
	p, err := b.app.Back(id)
	if err != nil {
		logError("back", err)
		return "", err
	}
	b.total = time.Since(t)
	b.trim.after()
	return b.done("back", p)
}

// SetDark tells the app whether the phone is in dark mode, before
// Start or when it changes, and returns the patches: an app with dark
// styles is laid out again, with a scheme patch for the host's bars.
func (b *Bridge) SetDark(dark bool) string {
	b.opts.Dark = dark
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.SetDark(dark)
	b.total = time.Since(t)
	b.trim.after()
	s, _ := encode(p)
	return s
}

// SetStatusBar sets env(safe-area-inset-top) for screens without a
// navigation bar, whose page runs under the status bar from the top of
// the display: the status bar's height, in points. Call it before Start
// and when it changes; it returns the patches.
func (b *Bridge) SetStatusBar(top float64) string {
	b.opts.StatusBar = top
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.SetStatusBar(top)
	b.total = time.Since(t)
	s, _ := encode(p)
	return s
}

// SetSafeArea sets env(safe-area-inset-top, -right, -bottom, -left) for
// screens whose page runs under a transparent navigation bar: what the
// status bar and the bar cover, in points. Call it before Start and when
// it changes; it returns the patches.
func (b *Bridge) SetSafeArea(top, right, bottom, left float64) string {
	b.opts.SafeArea = [4]float64{top, right, bottom, left}
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.SetSafeArea(top, right, bottom, left)
	b.total = time.Since(t)
	s, _ := encode(p)
	return s
}

// SelectTab tells the app that the user chose tab i of its tab bar.
func (b *Bridge) SelectTab(i int) (string, error) {
	if b.app == nil {
		return "[]", nil
	}
	t := time.Now()
	p, err := b.app.SelectTab(i)
	if err != nil {
		logError("tab", err)
		return "", err
	}
	b.total = time.Since(t)
	b.trim.after()
	return b.done("tab", p)
}

// Resize lays the app out for a new viewport.
func (b *Bridge) Resize(width, height float64) string {
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	b.width, b.height = width, height
	p := b.app.Resize(width, height)
	b.total = time.Since(t)
	b.trim.after()
	s, _ := encode(p)
	return s
}

// Keyboard tells the app that the keyboard covers the bottom h points of
// the top screen's page (0: it closed): the page is laid out above it,
// and the focused field scrolls into view.
func (b *Bridge) Keyboard(h float64) string {
	if b.app == nil {
		return "[]"
	}
	t := time.Now()
	p := b.app.Keyboard(h)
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

// Memory reports the Go heap, as JSON, in megabytes: what is live, what
// the heap holds (live and free slots in its spans), and what it took from
// the system and hasn't given back.
func (b *Bridge) Memory() string {
	var m goruntime.MemStats
	goruntime.ReadMemStats(&m)
	mb := func(v uint64) float64 { return math.Round(float64(v)/(1<<20)*10) / 10 }
	out, _ := json.Marshal(map[string]any{
		"live": mb(m.HeapAlloc), "heap": mb(m.HeapInuse), "kept": mb(m.Sys - m.HeapReleased), "gcs": m.NumGC,
	})
	return string(out)
}

// TrimMemory returns the memory the Go heap doesn't use to the system
// now: the host calls it when the system runs low on memory or the app
// goes to the background.
func (b *Bridge) TrimMemory() { b.trim.trim() }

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
