package nativeapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

// The gomobile package's name: the Swift host imports it as Ternnative.
const bindPkg = "ternnative"

// PrivacyManifest is the privacy manifest's file in the Xcode project.
const PrivacyManifest = "PrivacyInfo.xcprivacy"

// MobileModule is the golang.org/x/mobile version generated modules use
// when the app's go.mod doesn't name one.
const MobileModule = "v0.0.0-20261210021432-8278c22f72ca"

// Project describes a generated build directory: a Go module with the
// gomobile package and an XcodeGen project.
type Project struct {
	// Dir is the directory, which Generate fills.
	Dir string
	// Dev makes the dev host: no bundle, QuickJS and tern native dev.
	Dev bool
	// Android makes an Android project (AndroidManifest.xml) instead of
	// an Xcode project.
	Android bool
	// Config is the app's (for the dev host: its name and bundle id).
	Config Config
	// AppDir is the app's directory, for Config.IOS.Sources.
	AppDir string
	// Tern is the Tern module the app uses.
	Tern Module
	// Mobile is the golang.org/x/mobile version.
	Mobile string
	// GoVersion is the go directive, such as 1.26.0.
	GoVersion string
	// DevURL, for the dev host, is the dev server's URL it uses when it
	// isn't launched with -TernDevURL (from the home screen).
	DevURL string
	// Modules are the app's native modules (secure storage and
	// mobile.modules), as ResolveModules and DescribeModules found them.
	Modules []NativeModule
	// ABIs are the Android ABIs to build (androidABIs); none is
	// arm64-v8a.
	ABIs []string
	// Mac makes the Xcode project build for Mac Catalyst too
	// (experimental): the Mac idiom, and none of what a run-locally
	// signature can't carry (push, associated domains, the notification
	// service extension).
	Mac bool
	// MacSign, for a signed Mac build, adds the App Sandbox's
	// entitlements (mac_sign.go).
	MacSign *MacSign
	// Store makes a store build (tern native build -release): the host
	// runs no -TernScript steps.
	Store bool
	// firebase is what an FCM build takes from the Firebase libraries
	// (PrepareFirebase).
	firebase *firebaseBuild
	// frameworks and libraries are the prebuilt libraries the app and its
	// modules name (PrepareBinaries): the iOS build's .xcframeworks, the
	// Android build's .aars and .jars.
	frameworks []xcframework
	libraries  *libraryBuild
}

// Module is a Go module as go list -m reports it.
type Module struct {
	Path, Version, Dir string
}

// Generate writes the module, the gomobile package and project.yml with
// the asset catalog, or for Android AndroidManifest.xml with the
// resources. A release project's bundle package (bundle/) is written by
// Bundle; the modules must be described first (DescribeModules), as
// their manifests go into Info.plist and the manifest.
func (p *Project) Generate() error {
	if err := p.GenerateGo(); err != nil {
		return err
	}
	return p.GenerateNative()
}

// GenerateNative writes project.yml and the asset catalog, or the
// manifest and the resources: what Generate writes besides the Go module,
// which go mod tidy changes.
func (p *Project) GenerateNative() error {
	if p.Android {
		if err := p.androidRes(p.Dir); err != nil {
			return err
		}
		m, err := p.androidManifest(p.Config.Icon.Image != "")
		if err != nil {
			return err
		}
		return writeIfChanged(filepath.Join(p.Dir, "AndroidManifest.xml"), []byte(m))
	}
	icon, launch, err := p.iosAssets(p.Dir)
	if err != nil {
		return err
	}
	if !p.Dev {
		pm, err := p.privacyManifest()
		if err != nil {
			return err
		}
		if err := writeIfChanged(filepath.Join(p.Dir, PrivacyManifest), pm); err != nil {
			return err
		}
	}
	if err := p.iosLocalizations(); err != nil {
		return err
	}
	yml, err := p.projectYML(icon, launch)
	if err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(p.Dir, "project.yml"), []byte(yml))
}

// GenerateGo writes the Go module and the gomobile package, which
// imports and registers the modules.
func (p *Project) GenerateGo() error {
	if err := os.MkdirAll(filepath.Join(p.Dir, bindPkg), 0o755); err != nil {
		return err
	}
	files := map[string][]byte{}
	files["go.mod"] = []byte(p.goMod())
	src, err := p.bindSource()
	if err != nil {
		return err
	}
	files[filepath.Join(bindPkg, bindPkg+".go")] = src
	if len(p.Modules) > 0 {
		files[filepath.Join("describe", "main.go")] = p.describeMain()
	}
	for name, b := range files {
		path := filepath.Join(p.Dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := writeIfChanged(path, b); err != nil {
			return err
		}
	}
	return nil
}

// writeIfChanged writes a file unless it already has b, so that tools
// that look at modification times don't redo work.
func writeIfChanged(path string, b []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return nil
	}
	return os.WriteFile(path, b, 0o644)
}

// ModulePath is the generated module's path.
func (p *Project) ModulePath() string {
	if p.Dev {
		return "terndevhost"
	}
	return "ternnativeapp"
}

func (p *Project) goMod() string {
	var b strings.Builder
	b.WriteString("// Generated by tern native. DO NOT EDIT.\n\n")
	fmt.Fprintf(&b, "module %s\n\ngo %s\n\n", p.ModulePath(), p.GoVersion)
	ver := p.Tern.Version
	if ver == "" {
		ver = "v0.0.0"
	}
	fmt.Fprintf(&b, "require (\n\t%s %s\n\tgolang.org/x/mobile %s\n", p.Tern.Path, ver, p.Mobile)
	reqs := p.moduleRequires()
	for _, r := range reqs {
		fmt.Fprintf(&b, "\t%s %s\n", r.Path, r.Version)
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "replace %s => %s\n\n", p.Tern.Path, quoteModPath(p.Tern.Dir))
	for _, r := range reqs {
		if r.Dir != "" {
			fmt.Fprintf(&b, "replace %s => %s\n\n", r.Path, quoteModPath(r.Dir))
		}
	}
	b.WriteString("tool (\n\tgolang.org/x/mobile/cmd/gobind\n\tgolang.org/x/mobile/cmd/gomobile\n)\n")
	return b.String()
}

// quoteModPath quotes a path in go.mod when it needs it (a space).
func quoteModPath(s string) string {
	if strings.ContainsAny(s, " \t\"'`") {
		return strconv.Quote(s)
	}
	return s
}

var bindTmpl = template.Must(template.New("bind").Parse(`// Code generated by tern native. DO NOT EDIT.

// Package ternnative is what Tern Native's Swift host calls, through
// gomobile bind: each function is a call into a mobile.Bridge. All calls
// but Watch's callback come from the main thread.
{{- if .Dev}}
//
// This is the dev host's: the app's bundle runs in QuickJS and comes from
// tern native dev (package mobile/dev).
{{- end}}
package ternnative

import (
{{- if not .Dev}}
	"github.com/Unfield/Tern/mobile"
{{- if .Modules}}
	"github.com/Unfield/Tern/mobile/module"
{{- end}}
	"github.com/Unfield/Tern/native/js"

	"{{.Module}}/bundle"
{{- else}}
	"errors"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
{{- if .Modules}}
	"github.com/Unfield/Tern/mobile/module"
{{- end}}
{{- end}}
{{- if .Modules}}
{{range $i, $m := .Modules}}
	m{{$i}} {{printf "%q" $m.Import}}
{{- end}}
{{- end}}
)
{{if .Modules}}
// The app's native modules: secure storage and tern.json's mobile.modules.
func init() {
{{- range $i, $m := .Modules}}
	module.MustRegister(m{{$i}}.Module)
{{- end}}
}
{{end}}{{if not .Dev}}
// props are tern.json's mobile.props.
const props = {{.Props}}

// server is tern.json's mobile.server: the app's server, which the host's
// -TernServer launch argument overrides (SetServer).
var server = {{.Server}}

var bridge = mobile.NewBridge(mobile.Options{Bundle: func() *js.Realm { return bundle.New(mobile.SetupRealm) }, CSS: bundle.CSS, AppName: {{.Name}}, Dir: {{.Dir}}, Appearance: {{.Appearance}}, Tint: {{.Tint}}, Navbar: {{.Navbar}}, CrashReports: {{.CrashReports}}})

var dataDir string

// SetDataDir sets the directory the app keeps its cookies in. Call it
// before Start.
func SetDataDir(dir string) { dataDir = dir }

// SetCacheDir sets the directory the app keeps its pages' last data in,
// for when the server can't be reached. Call it before Start.
func SetCacheDir(dir string) { bridge.SetCacheDir(dir) }

// SetTimeZone sets the phone's time zone (its IANA name and its offset
// from UTC in seconds), which the app's local dates use.
func SetTimeZone(name string, offset int) { mobile.SetTimeZone(name, offset) }

// SetServer sets the app's server, instead of tern.json's. Call it
// before Start.
func SetServer(url string) { server = url }

// IsDevHost reports whether this is the dev host.
func IsDevHost() bool { return false }

// Configure does nothing in an app (see the dev host).
func Configure(url string) {}

// Watch does nothing in an app (see the dev host).
func Watch(l Listener) {}

// Reload does nothing in an app (see the dev host).
func Reload() (string, error) { return "[]", nil }

// Shown does nothing in an app (see the dev host).
func Shown(ms float64) {}

// Server returns the app's server: tern.json's, or SetServer's.
func Server() string { return server }

// Prepare runs the app's JavaScript modules on another thread, for
// Start. Call it as early as possible, on the thread that calls Start.
func Prepare() { bridge.Prepare() }

// Start mounts the app in a viewport width by height points with props
// (JSON; "" for tern.json's) and returns the patches that create its
// views.
func Start(width, height float64, p string) (string, error) {
	if p == "" {
		p = props
	}
	if err := bridge.SetServer(server, dataDir); err != nil {
		return "", err
	}
	return bridge.Start(width, height, p)
}

// Event sends an event (click, input, change, keydown) to node id and
// returns the patches it caused; detail is JSON or "".
func Event(id int, typ, detail string) (string, error) { return bridge.Event(id, typ, detail) }

// Tick delivers timers that fired and responses that came, after the
// Waker's Wake, and returns the patches.
func Tick() (string, error) { return bridge.Tick() }

// Back tells the app that the user went back to screen id.
func Back(id int) (string, error) { return bridge.Back(id) }
{{else}}
var (
	host    *dev.Host
	bridge  = mobile.NewBridge(mobile.Options{Dir: {{.Dir}}})
	dataDir string
)

// IsDevHost reports whether this is the dev host.
func IsDevHost() bool { return true }

// Configure sets tern native dev's URL. Call it first.
func Configure(url string) {
	// The bridge keeps the fonts SetFonts gave it.
	host = dev.NewHost(url, bridge)
	host.SetDataDir(dataDir)
}

// SetDataDir sets the directory the app keeps its cookies in.
func SetDataDir(dir string) {
	dataDir = dir
	if host != nil {
		host.SetDataDir(dir)
	}
}

// SetCacheDir sets the directory the app keeps its pages' last data in,
// for when the server can't be reached.
func SetCacheDir(dir string) { bridge.SetCacheDir(dir) }

// SetTimeZone sets the phone's time zone (its IANA name and its offset
// from UTC in seconds), which the app's local dates use.
func SetTimeZone(name string, offset int) { mobile.SetTimeZone(name, offset) }

// SetServer does nothing in the dev host: tern native dev says which
// server the app uses.
func SetServer(url string) {}

// Server returns the server the running app uses ("" before it runs).
func Server() string { return bridge.Server() }

// Watch calls l.Changed, from another thread, when tern native dev has a
// new bundle; the host then calls Reload on the main thread.
func Watch(l Listener) {
	if host != nil {
		host.Watch(l.Changed)
	}
}

// Reload loads the bundle again and returns the patches that replace
// the views; on an error the app keeps running as it was.
func Reload() (string, error) {
	if host == nil {
		return "", errors.New("the dev host has no dev server: launch it with tern native dev")
	}
	return host.Reload()
}

// Shown reports how long the host took to apply Start's or Reload's
// patches, in milliseconds, to tern native dev.
func Shown(ms float64) {
	if host != nil {
		host.Shown(ms)
	}
}

// Prepare does nothing in the dev host: Start fetches the bundle.
func Prepare() {}

// Start fetches the bundle and mounts it in a viewport width by height
// points with props (JSON; "" for tern.json's), and returns the patches
// that create its views.
func Start(width, height float64, props string) (string, error) {
	if host == nil {
		return "", errors.New("the dev host has no dev server: launch it with tern native dev")
	}
	return host.Start(width, height, props)
}

// Event sends an event (click, input, change, keydown) to node id and
// returns the patches it caused; detail is JSON or "".
func Event(id int, typ, detail string) (string, error) {
	if host == nil {
		return "", errors.New("not started")
	}
	return host.Event(id, typ, detail)
}

// Tick delivers timers that fired and responses that came, after the
// Waker's Wake, and returns the patches.
func Tick() (string, error) {
	if host == nil {
		return "[]", nil
	}
	return host.Tick()
}

// Back tells the app that the user went back to screen id.
func Back(id int) (string, error) {
	if host == nil {
		return "[]", nil
	}
	return host.Back(id)
}
{{end}}
// Scripts reports whether the host runs the steps of a -TernScript
// launch argument (tern native test): not in a store build.
func Scripts() bool { return {{.Scripts}} }

// CrashReports turns the crash files of earlier runs into reports and
// makes a Go panic or fatal error in this run leave one. Call it once,
// after SetDataDir, with the app's version and build number and the
// phone's system and model.
func CrashReports(version, build, osName, device string) error {
	return mobile.StartCrashReports(mobile.CrashDir(dataDir), mobile.CrashInfo{App: {{.Name}}, Version: version, Build: build, OS: osName, Device: device})
}

// Crash panics with message: the crash:go script step.
func Crash(message string) { mobile.Crash(message) }

// Listener hears that the dev host's bundle changed.
type Listener interface {
	Changed()
}

// Waker hears, on another thread, that the app has timers or responses
// for Tick.
type Waker interface {
	Wake()
}

// SetWaker sets the Waker. Call it before Start.
func SetWaker(w Waker) { bridge.SetWake(w.Wake) }

// Logger writes the app's log to the system's: console output from its
// JavaScript and the errors calls return, with their stack. level is
// debug, info, warn or error.
type Logger interface {
	Log(level, msg string)
}

// SetLogger sends the app's log to l. Call it first: until then it goes
// to standard error.
func SetLogger(l Logger) { mobile.SetLog(l.Log) }

// Fonts is the host's text engine (CoreText): the system font's faces as
// JSON (mobile.FontFace) and the width of text in one of them.
type Fonts interface {
	Faces() string
	Width(key string, size float64, text string) float64
}

// SetFonts makes font-family: system-ui use the host's system font. Call
// it before Start; without it text uses the Go fonts.
func SetFonts(f Fonts) error { return bridge.SetFonts(f.Faces(), f.Width) }

// Scroll reports that the scroll view of node id (0: the top screen's
// page) is at x, y.
func Scroll(id int, x, y float64) string { return bridge.Scroll(id, x, y) }

// ScrollScreen reports that the scroll view of node id (0: the page) on
// a screen is at x, y.
func ScrollScreen(screen, id int, x, y float64) string { return bridge.ScrollScreen(screen, id, x, y) }

// Resize lays the app out for a new viewport.
func Resize(width, height float64) string { return bridge.Resize(width, height) }

// Keyboard says that the keyboard covers the bottom h points of the
// page (0: it closed). It returns the patches.
func Keyboard(h float64) string { return bridge.Keyboard(h) }

// ImageCookies returns the Cookie header for an image at url: the app's
// cookies when url is on the app's server, else "". Any thread may call it.
func ImageCookies(url string) string { return bridge.ImageCookies(url) }

// SetDark says whether the phone is in dark mode: before Start, and
// when it changes. It returns the patches.
func SetDark(dark bool) string { return bridge.SetDark(dark) }

// SetStatusBar sets env(safe-area-inset-top) on screens without a
// navigation bar, whose page runs under the status bar: its height, in
// points. Call it before Start and when it changes; it returns the
// patches.
func SetStatusBar(top float64) string { return bridge.SetStatusBar(top) }

// SetSafeArea sets env(safe-area-inset-top, -right, -bottom, -left) on
// screens whose page runs under a transparent navigation bar: what the
// status bar and the bar cover, in points. Call it before Start and when
// it changes; it returns the patches.
func SetSafeArea(top, right, bottom, left float64) string {
	return bridge.SetSafeArea(top, right, bottom, left)
}

// SetLanguages sets the phone's preferred languages, BCP 47 tags separated
// by commas (navigator.languages). Call it before Start.
func SetLanguages(tags string) { bridge.SetLanguages(tags) }

// SetLocale sets the phone's region format, a BCP 47 tag or a platform
// identifier such as de_DE: Intl's default locale. Call it before Start.
func SetLocale(tag string) { bridge.SetLocale(tag) }

// SetPasskeys says that the host can make and use passkeys
// (navigator.credentials). Call it before Start.
func SetPasskeys(on bool) { bridge.SetPasskeys(on) }

// SetDevice tells the app the device it runs on (deviceInfo()): the
// platform, the model's readable name, the system's name and version,
// and the app's version and build. Call it before Start.
func SetDevice(platform, model, systemName, systemVersion, appVersion, appBuild string) {
	bridge.SetDevice(platform, model, systemName, systemVersion, appVersion, appBuild)
}

// SetDesktop says that the app runs on a desktop (a Mac): a pointer that
// hovers and a keyboard. Before Start.
func SetDesktop(on bool) { bridge.SetDesktop(on) }

// SetReducedMotion says that the user asked for less motion. Call it
// before Start.
func SetReducedMotion(on bool) { bridge.SetReducedMotion(on) }

// SetPreferences tells the app the phone's accessibility settings: the
// text size as a factor of the default (Dynamic Type, font scale),
// reduced motion and more contrast. Call it before Start, and when one
// changes; it returns the patches.
func SetPreferences(textScale float64, reducedMotion, moreContrast bool) string {
	return bridge.SetPreferences(textScale, reducedMotion, moreContrast)
}

// SetOnline says whether the phone has a network: before Start, and when
// it changes (navigator.onLine, the online and offline events).
func SetOnline(online bool) { bridge.SetOnline(online) }

// Answer answers device request id (a device patch) with JSON: the
// position, the clipboard's text, the picked files, a native module's
// answer, or an error.
func Answer(id int, answer string) { bridge.Answer(id, answer) }

// Emit delivers an event of native module mod's glue: value is JSON.
func Emit(mod, event, value string) { bridge.Emit(mod, event, value) }

// SetNotificationPermission says what Notification.permission is
// (granted, denied or default): before Start, and when it may have
// changed.
func SetNotificationPermission(state string) { bridge.SetNotificationPermission(state) }

// Notice delivers what happened to a notification: kind click, push or
// pushsubscriptionchange, body JSON (package mobile's notify.go). Before
// Start, the app gets it when it starts.
func Notice(kind, body string) error { return bridge.Notify(kind, body) }

// OpenURL delivers a link that opened the app: its URL scheme, a
// universal link or an App Link. Before Start, the app gets it when it
// starts.
func OpenURL(url string) error { return bridge.OpenURL(url) }

// PushKeys returns the app's Web Push keys ({"p256dh", "auth"}), kept
// in dir, making them the first time.
func PushKeys(dir string) (string, error) { return mobile.PushKeys(dir) }

// DeletePushKeys forgets the app's Web Push keys in dir.
func DeletePushKeys(dir string) error { return mobile.DeletePushKeys(dir) }

// DecryptPush decrypts a Web Push message (base64) with the keys in dir
// and returns its payload, {title, body, tag, url, data}, as JSON. It
// needs no running app.
func DecryptPush(dir, body string) (string, error) { return mobile.DecryptPush(dir, body) }

// SelectTab says that the user chose tab i of the tab bar.
func SelectTab(i int) (string, error) { return bridge.SelectTab(i) }

// Stats is where the last call's time went, as JSON, in microseconds.
func Stats() string { return bridge.Stats() }

// Memory reports the Go heap, as JSON, in megabytes.
func Memory() string { return bridge.Memory() }

// TrimMemory returns the memory the Go heap doesn't use to the system;
// the host calls it when the system asks the app for memory.
func TrimMemory() { bridge.TrimMemory() }

// FontCount returns how many Go fonts views may name.
func FontCount() int { return bridge.FontCount() }

// FontKey returns the key of the ith Go font.
func FontKey(i int) string { return bridge.FontKey(i) }

// FontData returns the ith Go font's file.
func FontData(i int) []byte { return bridge.FontData(i) }
`))

func (p *Project) bindSource() ([]byte, error) {
	var buf bytes.Buffer
	props := p.Config.PropsJSON()
	if props != "" {
		var compact bytes.Buffer
		if err := json.Compact(&compact, []byte(props)); err == nil {
			props = compact.String()
		}
	}
	err := bindTmpl.Execute(&buf, map[string]any{
		"Dev": p.Dev, "Module": p.ModulePath(), "Props": strconv.Quote(props),
		"Server": strconv.Quote(p.Config.Server), "Name": strconv.Quote(p.Config.Name), "Modules": p.Modules,
		"Dir": strconv.Quote(p.Config.Dir), "Appearance": strconv.Quote(p.Config.Appearance), "Tint": strconv.Quote(p.Config.Tint), "Navbar": strconv.Quote(p.Config.Navbar), "Scripts": !p.Store, "CrashReports": strconv.Quote(p.Config.CrashReports),
	})
	if err != nil {
		return nil, err
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("nativeapp: the generated package doesn't parse: %w", err)
	}
	return src, nil
}

// plist is Info.plist's properties in the order they were set; a key set
// again keeps its place.
type plist struct {
	keys []string
	vals map[string]any
}

func (l *plist) set(k string, v any) {
	if l.vals == nil {
		l.vals = map[string]any{}
	}
	if _, ok := l.vals[k]; !ok {
		l.keys = append(l.keys, k)
	}
	l.vals[k] = v
}

// addList adds v to the list at k, keeping what modules put there.
func (l *plist) addList(k string, v string) {
	var list []string
	switch old := l.vals[k].(type) {
	case []string:
		list = append(list, old...)
	case []any:
		for _, x := range old {
			if s, ok := x.(string); ok {
				list = append(list, s)
			}
		}
	}
	for _, x := range list {
		if x == v {
			return
		}
	}
	l.set(k, append(list, v))
}

// iosOrientations are UISupportedInterfaceOrientations for mobile.orientation.
var iosOrientations = map[string][]string{
	"portrait":  {"UIInterfaceOrientationPortrait"},
	"landscape": {"UIInterfaceOrientationLandscapeLeft", "UIInterfaceOrientationLandscapeRight"},
	"all":       {"UIInterfaceOrientationPortrait", "UIInterfaceOrientationLandscapeLeft", "UIInterfaceOrientationLandscapeRight"},
}

// info is the app's Info.plist: what the host needs, the launch screen,
// orientation, the permissions' reasons, the modules' glue and entries,
// and last mobile.ios.info. icon and launch say whether the asset catalog
// has them.
func (p *Project) info(launch bool) (*plist, error) {
	c := p.Config
	l := &plist{}
	l.set("CFBundleDisplayName", c.Name)
	l.set("CFBundleShortVersionString", "$(MARKETING_VERSION)")
	l.set("CFBundleVersion", "$(CURRENT_PROJECT_VERSION)")
	ls := map[string]any{"UIColorName": "LaunchBackground"}
	if launch {
		ls["UIImageName"] = "LaunchImage"
		ls["UIImageRespectsSafeAreaInsets"] = true
	}
	l.set("UILaunchScreen", ls)
	// 120 Hz on ProMotion iPhones.
	l.set("CADisableMinimumFrameDurationOnPhone", true)
	o := c.Orientation
	if o == "" {
		o = "portrait"
	}
	l.set("UISupportedInterfaceOrientations", iosOrientations[o])
	if locs := p.localizations(); len(locs) > 0 {
		// The app's languages (mobile.locales, src/locales): without them
		// iOS takes the app for English only, and shows its own sheets
		// (the photo library, the camera, the document picker) in English
		// and no language choice in the app's settings.
		l.set("CFBundleDevelopmentRegion", c.DefaultLocale)
		l.set("CFBundleLocalizations", locs)
	}
	// mobile.appearance: the whole app, launch screen, keyboard and
	// alerts included, in one style.
	switch c.Appearance {
	case "dark":
		l.set("UIUserInterfaceStyle", "Dark")
	case "light":
		l.set("UIUserInterfaceStyle", "Light")
	}
	l.set("TernSetup", "$(PRODUCT_MODULE_NAME).TernSetup")
	if p.Mac {
		// The window's sizes and the store's category (mobile.mac).
		if m := c.Mac; len(m.WindowSize) == 2 {
			l.set("TernMacWindowSize", sizeString(m.WindowSize))
		}
		if m := c.Mac; len(m.MinWindowSize) == 2 {
			l.set("TernMacMinWindowSize", sizeString(m.MinWindowSize))
		}
		if c.Mac.Category != "" {
			l.set("LSApplicationCategoryType", c.Mac.Category)
		}
	}
	l.set("UIApplicationSceneManifest", map[string]any{
		"UIApplicationSupportsMultipleScenes": false,
		"UISceneConfigurations": map[string]any{"UIWindowSceneSessionRoleApplication": []map[string]string{{
			"UISceneConfigurationName": "Default", "UISceneDelegateClassName": "$(PRODUCT_MODULE_NAME).TernSceneDelegate"}}},
	})
	// The permissions' prompts (mobile.permissions): the host links Core
	// Location and the camera, so their reasons are there unless an app
	// turns a permission off; modules add theirs.
	grants, err := p.grants()
	if err != nil {
		return nil, err
	}
	for _, g := range grants {
		if g.IOS != "" {
			l.set(g.IOS, g.Reason)
		}
	}
	// The modules' glue, which the host makes by name (TernModules.swift).
	glue := map[string]string{}
	for _, m := range p.Modules {
		if m.Describe.IOS.Class != "" {
			glue[m.Describe.Name] = "$(PRODUCT_MODULE_NAME)." + m.Describe.IOS.Class
		}
		for _, k := range sortedKeys(m.Describe.IOS.Info) {
			l.set(k, m.Describe.IOS.Info[k])
		}
	}
	if len(glue) > 0 {
		l.set("TernModules", glue)
	}
	if schemes := c.URLSchemes(); len(schemes) > 0 {
		// The app's URL schemes (mobile.scheme, mobile.schemes): their
		// links open the app.
		l.set("CFBundleURLTypes", []map[string]any{{"CFBundleURLName": c.BundleID, "CFBundleURLSchemes": schemes}})
	}
	if c.Push.Enabled {
		// Push (mobile.push): background pushes wake the app, and the host
		// builds the subscription's endpoint for APNs' environment.
		l.addList("UIBackgroundModes", "remote-notification")
		l.set("TernPushEnvironment", c.Push.Environment)
	}
	if !p.Dev && strings.HasPrefix(c.Server, "http://") {
		// The app's server is plain HTTP (tern.json: mobile.server), on
		// the local network: images load through URLSession.
		l.set("NSAppTransportSecurity", map[string]any{"NSAllowsLocalNetworking": true})
		l.set("NSLocalNetworkUsageDescription", "The app loads its data from a server on your local network.")
	}
	if p.Dev {
		l.set("TernDevURL", p.DevURL)
		// The dev server is on the local network, over HTTP.
		l.set("NSAppTransportSecurity", map[string]any{"NSAllowsArbitraryLoads": true, "NSAllowsLocalNetworking": true})
		l.set("NSLocalNetworkUsageDescription", "The Tern dev host loads your app from tern native dev on your Mac.")
	}
	if !p.Dev {
		for _, k := range sortedKeys(c.IOS.Info) {
			if modes, ok := c.IOS.Info[k].([]any); ok && k == "UIBackgroundModes" {
				for _, m := range modes {
					if s, ok := m.(string); ok {
						l.addList(k, s)
					}
				}
				continue
			}
			l.set(k, c.IOS.Info[k])
		}
	}
	return l, nil
}

// localizationsDir is the folder of the .lproj folders in the Xcode project.
const localizationsDir = "Localizations"

// localizations are the app's languages for iOS: mobile.locales, none
// for the dev host, which serves every app.
func (p *Project) localizations() []string {
	if p.Dev {
		return nil
	}
	return p.Config.Locales
}

// iosLocalizations writes an .lproj folder for each of the app's
// languages, with the app's name in InfoPlist.strings: iOS lists an app's
// localizations from these folders, and CFBundleLocalizations alone
// doesn't make the system's sheets follow the app's language.
func (p *Project) iosLocalizations() error {
	dir := filepath.Join(p.Dir, localizationsDir)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	for _, l := range p.localizations() {
		d := filepath.Join(dir, l+".lproj")
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		body := "/* Generated by tern native. DO NOT EDIT. */\n\"CFBundleDisplayName\" = \"" + esc.Replace(p.Config.Name) + "\";\n"
		if err := os.WriteFile(filepath.Join(d, "InfoPlist.strings"), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// noExplicitModules turns off explicit module builds for every target of
// the project: Xcode 27.2's build service (SWBBuildService) crashes in
// the explicit-module dependency scan (a null pointer in
// lib_InternalSwiftScan's ReadAST during the batch Clang module lookup).
// Drop these settings once Xcode fixes the scan.
const noExplicitModules = "settings:\n  base:\n    SWIFT_ENABLE_EXPLICIT_MODULES: NO\n    CLANG_ENABLE_EXPLICIT_MODULES: NO\n"

// projectYML is the XcodeGen project: the app is Tern's Swift host and
// app entry, the modules' and the app's own Swift sources, the asset
// catalog and the gomobile framework. Strings are JSON, which YAML reads.
// icon and launch say whether the asset catalog has an icon and a launch
// image (iosAssets).
func (p *Project) projectYML(icon, launch bool) (string, error) {
	q := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	info, err := p.info(launch)
	if err != nil {
		return "", err
	}
	name := p.Config.ProjectName()
	var b strings.Builder
	b.WriteString("# Generated by tern native. DO NOT EDIT.\n")
	fmt.Fprintf(&b, "name: %s\n", name)
	fmt.Fprintf(&b, "options:\n  deploymentTarget:\n    iOS: %s\n", q(p.Config.IOS.DeploymentTarget))
	b.WriteString(noExplicitModules)
	fmt.Fprintf(&b, "targets:\n  %s:\n    type: application\n    platform: iOS\n    sources:\n", name)
	fmt.Fprintf(&b, "      - path: %s\n", q(filepath.Join(p.Tern.Dir, "mobile", "ios", "TernNative")))
	fmt.Fprintf(&b, "      - path: %s\n", q(filepath.Join(p.Tern.Dir, "mobile", "ios", "TernApp")))
	// Notification categories and images, which the service extension shares.
	for _, f := range []string{"TernCategories.swift", "TernAttachments.swift"} {
		fmt.Fprintf(&b, "      - path: %s\n", q(filepath.Join(p.Tern.Dir, "mobile", "ios", "TernNotificationService", f)))
	}
	for _, m := range p.Modules {
		if d := filepath.Join(m.Dir, "ios"); m.Describe.IOS.Class != "" || isDir(d) {
			// A framework in the glue's folder is linked as a dependency
			// (IOS.Frameworks), not as a source.
			fmt.Fprintf(&b, "      - path: %s\n        excludes: [\"**/*.xcframework\"]\n", q(d))
		}
	}
	// The prebuilt frameworks' Swift (UniFFI's bindings).
	for _, f := range p.frameworks {
		for _, s := range f.Swift {
			fmt.Fprintf(&b, "      - path: %s\n", q(s))
		}
	}
	if !p.Dev {
		for _, s := range p.Config.IOS.Sources {
			fmt.Fprintf(&b, "      - path: %s\n", q(filepath.Join(p.AppDir, s)))
		}
	}
	b.WriteString("      - path: Assets.xcassets\n")
	if len(p.localizations()) > 0 {
		// An .lproj folder for each language (iosLocalizations), which is
		// what iOS counts as the app's localizations.
		fmt.Fprintf(&b, "      - path: %s\n        buildPhase: resources\n", localizationsDir)
	}
	if !p.Dev {
		// The privacy manifest (privacy.go), a resource of the app.
		fmt.Fprintf(&b, "      - path: %s\n        buildPhase: resources\n", PrivacyManifest)
	}
	ext := p.Config.HasServiceExtension() && !p.Dev && !p.Mac
	b.WriteString("    dependencies:\n      - framework: Ternnative.xcframework\n")
	// Prebuilt frameworks (binaries.go): linked; a dynamic one embedded
	// in the app and signed with it.
	for _, f := range p.frameworks {
		fmt.Fprintf(&b, "      - framework: %s\n        embed: %t\n", q(f.Path), f.Dynamic)
		if f.Dynamic {
			b.WriteString("        codeSign: true\n")
		}
	}
	if ext {
		b.WriteString("      - target: NotificationService\n")
	}
	b.WriteString("    settings:\n      base:\n")
	fmt.Fprintf(&b, "        PRODUCT_BUNDLE_IDENTIFIER: %s\n", q(p.Config.BundleID))
	if ext {
		// Manual signing names each target's profile (archiveArgs): one
		// PROVISIONING_PROFILE_SPECIFIER on the command line would be both's.
		b.WriteString("        PROVISIONING_PROFILE_SPECIFIER: \"$(TERN_APP_PROFILE)\"\n")
	}
	fmt.Fprintf(&b, "        MARKETING_VERSION: %s\n", q(p.Config.Version))
	fmt.Fprintf(&b, "        CURRENT_PROJECT_VERSION: %s\n", q(p.Config.Build))
	if p.Mac {
		// Mac Catalyst with the Mac idiom (6, "Optimize Interface for
		// Mac"): controls at the Mac's size, unscaled, rather than an
		// iPad's scaled to 77%. Catalyst needs a family besides the
		// iPhone's; the bundle id stays the app's.
		b.WriteString("        SWIFT_VERSION: \"5.0\"\n        TARGETED_DEVICE_FAMILY: \"1,2,6\"\n")
		b.WriteString("        SUPPORTS_MACCATALYST: YES\n        SUPPORTS_MAC_DESIGNED_FOR_IPHONE_IPAD: NO\n")
		b.WriteString("        DERIVE_MACCATALYST_PRODUCT_BUNDLE_IDENTIFIER: NO\n")
	} else {
		b.WriteString("        SWIFT_VERSION: \"5.0\"\n        TARGETED_DEVICE_FAMILY: \"1\"\n")
	}
	// XcodeGen's preset names AppIcon; without an icon the catalog has
	// none, and actool would fail on the name.
	if icon {
		b.WriteString("        ASSETCATALOG_COMPILER_APPICON_NAME: AppIcon\n")
	} else {
		b.WriteString("        ASSETCATALOG_COMPILER_APPICON_NAME: \"\"\n")
	}
	// A Mac build is signed to run locally, without a provisioning
	// profile: macOS refuses to launch an app whose signature claims
	// push or associated domains without one.
	push, links := p.Config.Push.Enabled && !p.Mac, len(p.Config.Links) > 0 && !p.Dev && !p.Mac
	if p.Mac && p.MacSign != nil {
		grants, err := p.grants()
		if err != nil {
			return "", err
		}
		b.WriteString("    entitlements:\n      path: App.entitlements\n      properties:\n")
		for _, e := range p.macEntitlements(grants) {
			switch v := e.val.(type) {
			case []string:
				fmt.Fprintf(&b, "        %s:\n", e.key)
				for _, s := range v {
					fmt.Fprintf(&b, "          - %s\n", q(s))
				}
			default:
				fmt.Fprintf(&b, "        %s: %s\n", e.key, q(v))
			}
		}
	}
	if push || links {
		b.WriteString("    entitlements:\n      path: App.entitlements\n      properties:\n")
	}
	if push {
		// APNs: the provisioning profile must have the Push Notifications
		// capability (automatic signing adds it).
		fmt.Fprintf(&b, "        aps-environment: %s\n", q(p.Config.Push.Environment))
	}
	if links {
		// Universal links (mobile.links), and the domains' passkeys
		// (webcredentials): the profile must have the Associated Domains
		// capability.
		b.WriteString("        com.apple.developer.associated-domains:\n")
		for _, d := range p.Config.Links {
			fmt.Fprintf(&b, "          - %s\n", q("applinks:"+d))
		}
		for _, d := range p.Config.Links {
			fmt.Fprintf(&b, "          - %s\n", q("webcredentials:"+d))
		}
	}
	b.WriteString("    info:\n      path: Info.plist\n      properties:\n")
	for _, k := range info.keys {
		fmt.Fprintf(&b, "        %s: %s\n", k, q(info.vals[k]))
	}
	if ext {
		p.serviceExtensionYML(&b, q)
	}
	return b.String(), nil
}

// serviceExtensionYML is the notification service extension's target
// (mobile.push): it registers a push's actions as a category and
// downloads its image before iOS shows it. Its version is the app's, as
// the App Store wants; it links no Go.
func (p *Project) serviceExtensionYML(b *strings.Builder, q func(any) string) {
	c := p.Config
	b.WriteString("  NotificationService:\n    type: app-extension\n    platform: iOS\n    sources:\n")
	fmt.Fprintf(b, "      - path: %s\n", q(filepath.Join(p.Tern.Dir, "mobile", "ios", "TernNotificationService")))
	b.WriteString("    settings:\n      base:\n")
	fmt.Fprintf(b, "        PRODUCT_BUNDLE_IDENTIFIER: %s\n", q(c.ServiceExtensionID()))
	fmt.Fprintf(b, "        MARKETING_VERSION: %s\n", q(c.Version))
	fmt.Fprintf(b, "        CURRENT_PROJECT_VERSION: %s\n", q(c.Build))
	b.WriteString("        SWIFT_VERSION: \"5.0\"\n        TARGETED_DEVICE_FAMILY: \"1\"\n")
	b.WriteString("        PROVISIONING_PROFILE_SPECIFIER: \"$(TERN_EXTENSION_PROFILE)\"\n")
	b.WriteString("    info:\n      path: NotificationService-Info.plist\n      properties:\n")
	fmt.Fprintf(b, "        CFBundleDisplayName: %s\n", q(c.Name))
	b.WriteString("        CFBundleShortVersionString: \"$(MARKETING_VERSION)\"\n        CFBundleVersion: \"$(CURRENT_PROJECT_VERSION)\"\n")
	b.WriteString("        NSExtension:\n          NSExtensionPointIdentifier: \"com.apple.usernotifications.service\"\n")
	b.WriteString("          NSExtensionPrincipalClass: \"$(PRODUCT_MODULE_NAME).NotificationService\"\n")
	if c.Server != "" {
		// A push's image may be a path on the app's server.
		fmt.Fprintf(b, "        TernServer: %s\n", q(c.Server))
	}
	// Images from a server on the local network (a dev server) over http;
	// anything else needs https, as ATS wants.
	b.WriteString("        NSAppTransportSecurity:\n          NSAllowsLocalNetworking: true\n")
}
