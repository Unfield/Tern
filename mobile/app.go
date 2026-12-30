package mobile

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/Unfield/Tern/internal/layout"
	"github.com/Unfield/Tern/native/js"
)

// nativeUA is what a browser's defaults add for form controls, which
// documents hide and an app shows, and the system font as the default.
const nativeUA = `
html { font-size: 100%; line-height: normal; font-family: system-ui, -apple-system, sans-serif }
button { display: inline-block; box-sizing: border-box; text-align: center; padding: 1px 6px; border: 2px solid #767676; background-color: #e9e9ed }
input, textarea, select { display: inline-block; padding: 1px 2px; border: 2px solid #767676; background-color: white }
input { white-space: pre; max-width: 100% }
input[type=checkbox], input[type=radio] { width: 13px; height: 13px; padding: 0; margin: 3px 3px 3px 4px; border: 1px solid #767676 }
input[type=radio] { border-radius: 50% }
textarea { white-space: pre-wrap }
tern-head, input[type=hidden], [hidden] { display: none }
img { display: inline-block }
iframe { display: inline-block; border: 2px inset #767676 }
a[href] { display: inline-block }
textarea { min-height: 2.4em }
option, optgroup { display: none }
select { box-sizing: border-box; padding: 1px 22px 1px 4px; border-radius: 4px }
input[type=range] { width: 129px; height: 28px; margin: 2px; padding: 0; border: 0; background-color: transparent }
input[type=checkbox][switch], input[type=checkbox][role=switch] { width: 64px; height: 31px; margin: 0; padding: 0; border: 0; border-radius: 0; background-color: transparent }
input[type=date], input[type=time], input[type=datetime-local] { min-height: 34px; border: 0; background-color: transparent }
input[type=file] { padding: 0; border: 0; background-color: transparent }
input[type=color] { box-sizing: border-box; width: 50px; height: 27px; padding: 4px; border: 1px solid #767676; border-radius: 4px; background-color: #efefef }
[data-native-bar], [data-native-search], h1[data-tern-title], [data-native-swipe], [data-native-contextmenu], [data-native-menu] { display: none !important }
`

// nativeUADark is what a browser's defaults become in dark mode, for a
// page that declares color-scheme: dark: light text, dark controls, and
// dialogs and popovers in the dark Canvas color (the sheet, from a modal
// dialog, takes its background).
const nativeUADark = `
html { color: #fff }
button { background-color: #3b3b3b; border-color: #6b6b6b; color: #fff }
input, textarea, select { background-color: #3b3b3b; border-color: #858585; color: #fff }
dialog, [popover] { background-color: #121212; color: #fff }
`

// Options configure an App.
type Options struct {
	// Bundle makes the realm of the compiled bundle (the package Tern's
	// JS→Go compiler wrote), whose global __tern_app has mount and event.
	Bundle func() *js.Realm
	// Engine, if not nil, is used instead of Bundle: it starts another
	// engine for the bundle, such as QuickJS in tern native dev.
	Engine func() (Engine, error)
	// CSS is the app's stylesheet: the components' scoped CSS.
	CSS string
	// Width and Height are the viewport in CSS pixels (points on iOS).
	Width, Height float64
	// Fonts, if not nil, measures the host's system font, which
	// font-family: system-ui (and -apple-system) then names. Without it
	// text uses the Go fonts, which hosts register (App.FontFiles).
	Fonts HostFonts
	// Margin is how far beyond a scroll view's visible area views are
	// made, in CSS pixels; the default is one viewport height.
	Margin float64
	// BaseURL is the app's server, such as https://example.com: fetch
	// resolves relative URLs against it, and a router app loads its pages'
	// data and posts its forms there.
	BaseURL string
	// HTTP sends the app's requests; nil is http.DefaultClient. Give it a
	// cookie jar (NewCookieJar) for sessions.
	HTTP *http.Client
	// Wake is called, from any goroutine, when a timer fired or a response
	// came: the host then calls Tick on its main thread.
	Wake func()
	// AppName is the app's name: a page title that ends with it, such as
	// "Sign in · Shelf", shows without it in the navigation bar.
	AppName string
	// DataDir is a directory only the app reads, where localStorage is
	// kept ("": in memory, for the process).
	DataDir string
	// CacheDir is the app's cache directory, where the last data of the
	// pages it showed is kept for when the server can't be reached ("":
	// in memory, for the app's run).
	CacheDir string
	// Languages are the phone's preferred languages, as BCP 47 tags
	// (navigator.languages); none is en-US.
	Languages []string
	// Locale is the phone's region format, as a BCP 47 tag: the default
	// locale of Intl, toLocaleString and the like ("": Languages[0]).
	Locale string
	// Passkeys says that the host can make and use passkeys
	// (navigator.credentials): iOS 16, Android 14 and later.
	Passkeys bool
	// Device is what deviceInfo() in @ternkit/tern/device returns: the
	// platform, the model and the system, and the app's version.
	Device Device
	// Desktop says that the app runs on a desktop (a Mac): a mouse or
	// trackpad that hovers (hover: hover, pointer: fine, :hover and
	// pointer events, hover.go) and a keyboard; navigator.platform is
	// MacIntel.
	Desktop bool
	// Dir is the app's direction (tern.json's mobile.dir): "" or ltr,
	// rtl, or auto (right to left when Languages[0] is written right to
	// left). Every screen's <html> gets dir="rtl" unless the app sets
	// document.documentElement.dir.
	Dir string
	// Offline says that the phone has no network (navigator.onLine).
	Offline bool
	// ReducedMotion says that the user asked for less motion
	// (prefers-reduced-motion: reduce).
	ReducedMotion bool
	// MoreContrast says that the user asked for more contrast
	// (prefers-contrast: more).
	MoreContrast bool
	// TextScale is the phone's text size setting, as a factor of the
	// default size (0 is 1): rem, em and percentage sizes scale with it
	// (see Preferences).
	TextScale float64
	// Dark says that the phone is in dark mode. The app is laid out
	// dark (prefers-color-scheme: dark matches) if its CSS has a
	// prefers-color-scheme: dark query; an app without one stays light,
	// as a page without dark styles does in a browser.
	Dark bool
	// Appearance is tern.json's mobile.appearance: "" or system follows
	// the phone (Dark); dark or light keep the app in that scheme,
	// whatever the phone's and whether or not its CSS has dark styles.
	// prefers-color-scheme then always matches it, and the user agent's
	// styles are dark ones in dark, as for a page with color-scheme:
	// dark in a browser.
	Appearance string
	// Tint is tern.json's mobile.tint, a CSS hex color, or "": the color
	// of the host's bar buttons, back arrow, selected tab and controls'
	// accent (a look patch).
	Tint string
	// Navbar is tern.json's mobile.navbar, every screen's navigation bar
	// unless an element data-native-navbar says otherwise: "" or visible
	// (a bar with the title), inline (a small title on every screen),
	// hidden or transparent (chrome.go).
	Navbar string
	// SafeArea is env(safe-area-inset-top, -right, -bottom, -left) on a
	// screen whose page runs under a transparent navigation bar
	// (data-native-navbar="transparent"): what the status bar and the
	// bar cover, in CSS pixels. Other screens' pages are inside the safe
	// area: 0 there.
	SafeArea [4]float64
	// StatusBar is env(safe-area-inset-top) on a screen without a
	// navigation bar (data-native-navbar="hidden"), whose page runs
	// under the status bar from the top of the display: the status bar's
	// height (with the Dynamic Island's area), in CSS pixels.
	StatusBar float64
	// Notifications is the notification permission
	// (Notification.permission): granted, denied or default ("").
	Notifications string
	// CrashReports is a path on the app's server, such as
	// /native/crashes, that Bridge.Start posts the reports of earlier
	// crashes to (tern.json's mobile.crashReports; crash.go). "" sends
	// none: the app reads them with crashes.pending().
	CrashReports string
}

// HostFonts is a host's text engine: the faces of its system font and a
// way to measure text in them.
type HostFonts interface {
	// Faces describes the system font's faces.
	Faces() []FontFace
	// Width returns the width of text in a face (FontFace.Key) at a size,
	// in CSS pixels.
	Width(key string, size float64, text string) float64
}

// FontFace is a face of one of the host's fonts. Metrics are in ems.
type FontFace struct {
	// Family is the font: "" (or system-ui) the system font,
	// ui-monospace the monospaced system font (SF Mono, Android's
	// monospace), or a font the host has by that name, such as Menlo.
	Family                       string
	Weight                       int
	Italic                       bool
	Ascent, Descent, LineGap     float64
	CapHeight                    float64
	UnderlinePos, UnderlineThick float64
}

// Key is how views name the face: "system-ui/600/normal".
func (f FontFace) Key() string {
	s := "normal"
	if f.Italic {
		s = "italic"
	}
	return fmt.Sprintf("%s/%d/%s", f.family(), f.Weight, s)
}

func (f FontFace) family() string {
	if f.Family == "" {
		return "system-ui"
	}
	return f.Family
}

// systemFamilies are the font-family names of the system font.
var systemFamilies = []string{"-apple-system", "BlinkMacSystemFont", "SF Pro", "SF Pro Text", "SF Pro Display", "ui-sans-serif"}

// monoFamilies are the font-family names of the monospaced system font
// (ui-monospace), and Menlo where the host has no Menlo of its own.
var monoFamilies = []string{"monospace", "SF Mono", "SFMono-Regular"}

// hostAliases are the font-family names of the host's fonts.
func hostAliases(faces []FontFace) map[string][]string {
	has := map[string]bool{}
	for _, f := range faces {
		has[strings.ToLower(f.family())] = true
	}
	mono := monoFamilies
	if !has["menlo"] {
		mono = append(slices.Clip(mono), "Menlo")
	}
	return map[string][]string{"system-ui": systemFamilies, "ui-monospace": mono}
}

// Timing is where the time of the last call went.
type Timing struct {
	JS, Apply, Layout, Diff time.Duration
	Ops, Patches            int
}

// App is a mounted Svelte app and its views. An app has one or more
// screens, each a tree of elements with its own layout and views: a
// router app (@ternkit/tern/native's createNativeRouter) opens a screen
// for each page it pushes, which the host shows in a navigation stack.
type App struct {
	// motion is the elements' transitions (motion.go).
	motion *motion
	// reported holds the errors the app reported, for the bridge.
	reported []error

	js      Engine
	rt      *runtime
	fonts   *layout.FontSet
	css     string
	opts    Options
	width   float64
	height  float64
	margin  float64
	appName string

	nodes     map[int]*html.Node
	ids       map[*html.Node]int
	fragments map[int]bool
	listens   map[int]map[string]bool
	inputs    map[*html.Node]bool
	titles    map[*html.Node]bool
	heads     map[*html.Node]bool // <h1>s: a screen's large title
	bars      map[*html.Node]bool // elements with data-native-bar
	// menus are elements with data-native-menu (menus.go), menuSent the
	// menus last sent, as JSON.
	menus     map[*html.Node]bool
	menuSent  string
	tabHiders map[*html.Node]bool // elements with data-native-tabs
	navbars   map[*html.Node]bool // elements with data-native-navbar
	searches  map[*html.Node]bool // elements with data-native-search
	searchSet bool                // a screen had a search field, as last sent
	noTabs    bool                // a screen hid the tab bar, as last sent
	navbarSet bool                // a screen had a data-native-navbar, as last sent
	// modals are the stacks presented over the tab shown, bottom first:
	// a sheet or full-screen modal each, by stack index (a screen's tab).
	modals []int
	// gestures are elements with data-native-swipe or
	// data-native-contextmenu, refreshers elements that listen to
	// refresh, and refreshOf the refresher of each scroll view's node
	// (gestures.go).
	gestures   map[*html.Node]bool
	refreshers map[*html.Node]bool
	// reorders are the lists in reorder mode (reorder.go).
	reorders  map[*html.Node]bool
	refreshOf map[int]int
	names     map[string]string // intern
	// layered are the elements in the top layer (layers.go), and
	// layerOrder them in the order they opened.
	layered    map[*html.Node]bool
	layerOrder []*html.Node
	// dismissing are the popovers the host asked to close in this
	// event (a tap outside), and keptOpen those the app kept open.
	dismissing map[int]bool
	keptOpen   map[int]bool
	// byID and labels index elements by id and <label>s by for (a11y.go),
	// live the live regions and what they last said (live.go), and
	// lastTap the node the user last clicked.
	byID map[string]*html.Node
	// refs are the elements that name others by id, by that id
	// (aria-labelledby, aria-describedby; a11y.go's followRefs).
	refs    map[string][]*html.Node
	labels  map[string]*html.Node
	live    map[*html.Node]*liveRegion
	lastTap int
	// focusing: this update gives an element focus (the app's focus()),
	// so the top layer's doesn't move it (layers.go).
	focusing bool
	// docEl is document.documentElement, which no screen holds: its
	// attributes (data-theme, lang) are every screen's <html>'s.
	docEl *html.Node

	screens map[int]*screen
	order   []int // the screens, bottom of the stack first
	byRoot  map[*html.Node]*screen
	// loose are the tops of detached subtrees that changed while
	// detached: inserting them marks them changed in their screen.
	loose map[*html.Node]bool
	out   []Patch // navigation patches of the current call
	// restore are scroll offsets for screens yet to open, by their
	// place in the stack (a reload).
	restore map[int][]ScrollPos
	full    bool
	noFlush bool
	// tabs are the tab bar's tabs (none: one stack), active the one
	// shown, and tabOf the tab of screens about to open.
	tabs   []Tab
	active int
	tabOf  map[int]int
	// darkCSS: the app's CSS has a prefers-color-scheme: dark query.
	darkCSS bool
	// scheme is the scheme the host was last told ("light", "dark").
	scheme string
	// look is the appearance and tint the host was last told (a look
	// patch), "" before the first.
	look string
	// dir is the direction the host was last told (a dir patch); "" is ltr.
	dir string
	// keyboard is how much of the page the keyboard covers (Keyboard),
	// focus the element the host last said has focus, and scrollReqs
	// the scrolls the next update resolves (scroll.go).
	keyboard   float64
	focus      int
	scrollReqs []scrollReq
	// scrollOut are offset patches a measurement resolved, for the next
	// update.
	scrollOut []Patch
	// styleActive and styleFocus say the CSS styles :active and :focus
	// (states.go); pressed and focused are the elements marked so.
	styleActive, styleFocus, styleHover bool
	pressed, focused                    int
	// hovered is the element under the mouse pointer (hover.go).
	hovered int
	// scriptFocus is the element script focused last, until it blurs.
	scriptFocus int
	// selections are text fields' selections, by element (keyboard.go).
	selections map[int][2]int
	// observed are the elements ResizeObserver and IntersectionObserver
	// observe, by the app's key (observe.go).
	observed map[int]*observation

	Last Timing
}

// screen is one screen of an app: its tree, layout and views.
type screen struct {
	id    int
	url   string
	title string
	root  *html.Node // <html>, holding the renderer's root
	live  *layout.Live
	frame *layout.Frame
	views *views
	dirty bool
	fresh bool // opened in this call
	tab   int  // the tab whose stack it is in
	h1    *html.Node
	bar   string // the bar's items as last sent, JSON
	items []BarItem
	// noTabs: the screen hides the tab bar (data-native-tabs="hidden"),
	// as last sent.
	noTabs bool
	// navbar is the screen's navigation bar as last sent
	// (data-native-navbar): "", hidden or transparent.
	navbar string
	// search is the screen's search field as the host has it, JSON
	// (Search), or "" for none.
	search string
}

// New makes an App: the bundle's realm and the layouter.
func New(o Options) (*App, error) {
	if o.Bundle == nil && o.Engine == nil {
		return nil, errors.New("mobile: Options.Bundle is nil")
	}
	a, err := build(o)
	if err != nil {
		return nil, err
	}
	if o.Engine != nil {
		a.js, err = o.Engine()
	} else {
		a.js, err = RealmEngine(o.Bundle())
	}
	if err != nil {
		a.rt.close()
		return nil, err
	}
	if b, ok := a.js.(HostBinder); ok {
		if err := b.Bind(hostName, a.rt.call); err != nil {
			a.Close()
			return nil, err
		}
	}
	return a, nil
}

// HostBinder is an Engine that can give the app's JavaScript a host
// function: a global that calls Go. Both engines are; New binds the
// app's timers and HTTP (__tern_host) through it.
type HostBinder interface {
	Bind(name string, fn HostFunc) error
}

// build makes an App without its realm.
func build(o Options) (*App, error) {
	if o.Width <= 0 || o.Height <= 0 {
		return nil, errors.New("mobile: the viewport has no size")
	}
	fonts, err := layout.NewFontSet(cssFonts(o.CSS))
	if err != nil {
		return nil, err
	}
	if o.Fonts != nil {
		var faces []layout.HostFace
		for _, f := range o.Fonts.Faces() {
			faces = append(faces, layout.HostFace{Family: f.family(), Weight: f.Weight, Italic: f.Italic,
				Ascent: f.Ascent, Descent: f.Descent, LineGap: f.LineGap, CapHeight: f.CapHeight,
				UnderlinePos: f.UnderlinePos, UnderlineThick: f.UnderlineThick})
		}
		fonts.AddHost(faces, hostAliases(o.Fonts.Faces()), o.Fonts.Width)
	}
	margin := o.Margin
	if margin <= 0 {
		margin = o.Height
	}
	a := &App{
		fonts: fonts, css: o.CSS, opts: o, appName: o.AppName,
		width: o.Width, height: o.Height, margin: margin,
		nodes: map[int]*html.Node{}, ids: map[*html.Node]int{}, fragments: map[int]bool{},
		listens: map[int]map[string]bool{}, names: map[string]string{}, inputs: map[*html.Node]bool{}, titles: map[*html.Node]bool{},
		heads: map[*html.Node]bool{}, bars: map[*html.Node]bool{}, menus: map[*html.Node]bool{}, tabHiders: map[*html.Node]bool{}, navbars: map[*html.Node]bool{}, searches: map[*html.Node]bool{}, tabOf: map[int]int{},
		gestures: map[*html.Node]bool{}, reorders: map[*html.Node]bool{}, refreshers: map[*html.Node]bool{}, refreshOf: map[int]int{}, layered: map[*html.Node]bool{},
		dismissing: map[int]bool{}, keptOpen: map[int]bool{}, observed: map[int]*observation{},
		screens: map[int]*screen{}, byRoot: map[*html.Node]*screen{}, loose: map[*html.Node]bool{},
		rt: newRuntime(o.HTTP, o.BaseURL, o.Wake), motion: newMotion(),
	}
	a.darkCSS = hasDarkQuery(o.CSS)
	a.stateStyles(o.CSS)
	a.rt.local = localStore(o.DataDir)
	a.rt.dataDir = o.DataDir
	a.rt.cache = openPageCache(o.CacheDir)
	a.rt.cacheDir = o.CacheDir
	a.rt.env = &env{languages: o.Languages, locale: o.Locale, app: readAppLanguage(o.DataDir), offline: o.Offline, reduced: o.ReducedMotion, notifications: o.Notifications, passkeys: o.Passkeys, desktop: o.Desktop, device: o.Device}
	// The app's own language, which setLocale kept, comes first, for
	// mobile.dir auto too.
	a.opts.Languages = withFirst(a.rt.env.app, o.Languages)
	a.rt.media = a.matchMedia
	a.rt.measure = a.measure
	a.rt.observe = a.observeCall
	a.rt.selection = a.selectionOf
	return a, nil
}

// FontFiles returns the Go fonts text may use, for the host to register
// (CoreText) under FontFile.Key, so that it draws text as it was measured.
func (a *App) FontFiles() []FontFile {
	var out []FontFile
	for _, f := range a.fonts.Files() {
		out = append(out, FontFile{Key: f.Key(), Data: f.Data})
	}
	return out
}

// cssFonts are the fonts of the CSS's @font-face rules with data: URLs
// (the native build inlines the app's own font files), kept for the
// next app with the same CSS: a reload doesn't decode them again.
func cssFonts(css string) []layout.Font {
	fontCache.Lock()
	defer fontCache.Unlock()
	if fontCache.css != css || fontCache.fonts == nil {
		fontCache.fonts, _ = layout.FontFaces(css)
		fontCache.css = css
	}
	return fontCache.fonts
}

var fontCache struct {
	sync.Mutex
	css   string
	fonts []layout.Font
}

// FontFile is a font for the host to register.
type FontFile struct {
	Key  string
	Data []byte
}

// call calls the app's name. Errors the app reported meanwhile (see
// Reported) wait in a.reported for the bridge, and the call's result
// counts.
func (a *App) call(name string, args ...any) (string, error) {
	out, err := a.js.Call(name, args...)
	var rep Reported
	if errors.As(err, &rep) {
		a.reported = append(a.reported, rep...)
		err = nil
	}
	return out, err
}

// TakeReported returns the errors the app reported since the last call
// (see Reported), and forgets them.
func (a *App) TakeReported() []error {
	r := a.reported
	a.reported = nil
	return r
}

// Close frees the app's engine and stops its timers and requests.
func (a *App) Close() {
	a.rt.local.persist()
	a.rt.local.wait()
	a.rt.close()
	if a.js != nil {
		a.js.Close()
		a.js = nil
	}
}

// Mount mounts the app with props (JSON) and returns the patches that
// create its views.
func (a *App) Mount(props string) ([]Patch, error) { return a.MountState(props, "") }

// MountState is Mount with the navigation of the app it replaces (a
// reload), from NavState: a router app opens the same screens.
func (a *App) MountState(props, state string) ([]Patch, error) {
	t := time.Now()
	args := []any{props}
	if state != "" {
		args = append(args, state)
	}
	out, err := a.call("mount", args...)
	if err != nil {
		return nil, err
	}
	var res struct {
		Root int             `json:"root"`
		Ops  json.RawMessage `json:"ops"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		return nil, err
	}
	ops, err := parseOps(string(res.Ops))
	if err != nil {
		return nil, err
	}
	more, err := a.flush()
	if err != nil {
		return nil, err
	}
	a.Last = Timing{JS: time.Since(t)}
	return a.mount(res.Root, append(ops, more...))
}

// mount builds the tree from the operations that mounted it. An app
// whose operations open no screen (an older bundle, tests) gets one
// screen, with root.
func (a *App) mount(root int, ops []op) ([]Patch, error) {
	if err := a.apply(ops); err != nil {
		return nil, err
	}
	if len(a.screens) == 0 && root != 0 {
		if a.nodes[root] == nil {
			return nil, errors.New("mobile: mount returned no root")
		}
		a.open(1, root, "")
	}
	return a.update(), nil
}

// Event dispatches an event to node id and returns the patches it
// caused. typ is click, input, change or keydown; detail is JSON or "":
// {"value": ...} for input, {"checked": ...} for change, {"key": ...}
// for keydown.
func (a *App) Event(id int, typ, detail string) ([]Patch, error) {
	t := time.Now()
	if a.reorderDrops(id, typ) {
		// A row being reordered: a tap or press does nothing.
		return nil, nil
	}
	if typ == reorderEvent {
		out, ok, err := a.reorder(id, detail)
		if err != nil || !ok {
			return nil, err
		}
		return a.after(t, out)
	}
	if (typ == "keydown" || typ == "keyup") && a.nodes[id] == nil {
		// A key pressed with no field focused (a Mac's keyboard): the
		// focused element's, else the top screen's, as a browser sends
		// it to the body.
		id = a.keyTarget()
	}
	if n := a.nodes[id]; n != nil && detail != "" {
		var d struct {
			Value   *string
			Checked *bool
		}
		if json.Unmarshal([]byte(detail), &d) == nil {
			if d.Value != nil {
				setAttr(n, "value", *d.Value)
				a.changed(n)
				a.searchTyped(id, *d.Value)
			}
			if d.Checked != nil {
				if *d.Checked {
					setAttr(n, "checked", "")
				} else {
					removeAttr(n, "checked")
				}
				a.changed(n)
			}
		}
	}
	if typ == "load" && detail != "" {
		if n := a.nodes[id]; n != nil && n.Data == "img" {
			a.natural(n, detail)
		}
	}
	switch typ {
	case selectionEvent:
		// The user's selection: kept for selectionStart, the app isn't
		// called.
		var d struct{ Start, End int }
		if json.Unmarshal([]byte(detail), &d) == nil && d.Start >= 0 && d.End >= d.Start {
			a.setSelection(id, d.Start, d.End)
		}
		return nil, nil
	case awayEvent:
		return a.tapAway(id), nil
	case hoverEvent:
		return a.hover(t, id, detail)
	case activeEvent:
		// A finger went down on a tappable element, or up: the styles
		// change, and a link's page starts loading its data (the router's
		// preloading, as a press does on the web).
		var d struct{ On bool }
		_ = json.Unmarshal([]byte(detail), &d)
		if d.On && a.inLink(id) {
			out, err := a.call("event", id, pressEvent)
			if err != nil {
				return nil, err
			}
			if a.styleActive {
				a.setActive(id, true)
			}
			return a.after(t, out)
		}
		if !a.styleActive {
			return nil, nil
		}
		a.setActive(id, d.On)
		return a.update(), nil
	case "click":
		a.lastTap = id
		a.setActive(id, false)
	case "focus":
		a.setFocus(id, a.scriptFocus == id)
		a.focus = id
		if a.keyboard > 0 {
			// Another field while the keyboard is up: it shows above it.
			a.revealFocus()
		}
	case "blur", "focusout":
		a.blurNode(id)
	}
	if typ == "dismiss" {
		// The host closed the layer: the next sync shows it again if it
		// stays open.
		for _, sc := range a.screens {
			sc.views.dropLayer(id)
		}
	}
	if typ == "click" {
		// A tap on an alert's button closed the alert (the system's
		// alerts close on a tap): the same.
		for _, sc := range a.screens {
			sc.views.dropAlertOf(id)
		}
	}
	args := []any{id, typ}
	if detail != "" {
		args = append(args, detail)
	}
	out, err := a.call("event", args...)
	if err != nil {
		return nil, err
	}
	return a.after(t, out)
}

// keepOpen notes the popovers the host asked to close that the app's
// handlers kept open.
func (a *App) keepOpen() {
	for id := range a.dismissing {
		delete(a.dismissing, id)
		if n := a.nodes[id]; n != nil && hasAttr(n, popoverAttr) {
			a.keptOpen[id] = true
			for _, sc := range a.screens {
				sc.views.layered = nil // sync the layer again
			}
		}
	}
}

// after applies the operations a call into the app returned, and those
// of the promise callbacks that ran after it (flush), and lays out what
// changed.
func (a *App) after(t time.Time, out string) ([]Patch, error) {
	ops, err := parseOps(out)
	if err != nil {
		return nil, err
	}
	more, err := a.flush()
	if err != nil {
		return nil, err
	}
	ops = append(ops, more...)
	a.Last = Timing{JS: time.Since(t)}
	// a.out keeps what a measurement in the call applied (scroll.go).
	if err := a.apply(ops); err != nil {
		return nil, err
	}
	if len(a.dismissing) > 0 {
		a.keepOpen()
	}
	return a.update(), nil
}

// flush collects the operations of promise callbacks: the engines run
// them after each call, after the call returned its operations. A
// bundle without app.flush (older ones) has none to give.
func (a *App) flush() ([]op, error) {
	// localStorage's changes, once the JavaScript of this turn ran.
	defer a.rt.local.persist()
	if a.noFlush {
		return nil, nil
	}
	out, err := a.call("flush")
	if err != nil {
		var se *ScriptError
		if errors.As(err, &se) && !strings.Contains(se.Message, "flush") {
			return nil, err
		}
		a.noFlush = true
		return nil, nil
	}
	return parseOps(out)
}

// Tick delivers what happened outside the app's JavaScript since the
// last Tick (timers that fired, responses that came) and returns the
// patches it caused. The host calls it on its main thread after Wake.
func (a *App) Tick() ([]Patch, error) {
	var evs []hostEvent
	var native []Patch // calls of native modules' glue, for the host
	views := false
	for _, e := range a.rt.drain() {
		switch e.Kind {
		case viewsEvent:
			views = true
		case leaveEvent:
			a.leave(e.ID)
			views = true
		case nativeEvent, listenEvent:
			native = append(native, nativePatch(e))
		default:
			evs = append(evs, e)
		}
	}
	if len(evs) == 0 {
		if !views {
			return native, nil
		}
		// Only the views a first sync left for later (see views.more).
		a.Last = Timing{}
		a.out = a.out[:0]
		return withNative(native, a.update()), nil
	}
	b, err := json.Marshal(evs)
	if err != nil {
		return nil, err
	}
	t := time.Now()
	out, err := a.call("tick", string(b))
	if err != nil {
		return nil, err
	}
	p, err := a.after(t, out)
	return withNative(native, p), err
}

// withNative puts the glue calls before the patches, without a copy when
// there are none (nearly always).
func withNative(native, p []Patch) []Patch {
	if len(native) == 0 {
		return p
	}
	return append(native, p...)
}

// Pending reports whether Tick has something to deliver.
func (a *App) Pending() bool { return a.rt.pending() }

// Settle runs Tick until no timer is armed and nothing is pending, for
// at most max, and returns the patches: what a host's run loop would
// apply over the next frames, such as the rest of a long list (see
// @ternkit/tern/native's each). For tests and headless runs.
func (a *App) Settle(max time.Duration) ([]Patch, error) {
	var out []Patch
	end := time.Now().Add(max)
	for {
		if a.rt.pending() {
			p, err := a.Tick()
			if err != nil {
				return out, err
			}
			out = append(out, p...)
			continue
		}
		if !a.rt.armed() || time.Now().After(end) {
			return out, nil
		}
		time.Sleep(100 * time.Microsecond)
	}
}

// Back tells a router app that the user went back to screen id (the
// host's back button or swipe): the screens above it are gone. It
// returns the patches.
func (a *App) Back(id int) ([]Patch, error) {
	t := time.Now()
	out, err := a.call("back", id)
	if err != nil {
		return nil, err
	}
	return a.after(t, out)
}

// Scroll tells the app that the host scrolled the scroll view of node id
// (0: the page of the top screen) to x, y, and returns the patches that
// bring views into the visible area, and take away those far from it.
func (a *App) Scroll(id int, x, y float64) []Patch {
	sc := a.top()
	if id != 0 {
		sc = a.screenOf(a.nodes[id])
	}
	if sc == nil {
		return nil
	}
	return a.ScrollScreen(sc.id, id, x, y)
}

// ScrollScreen is Scroll for a screen: node 0 is that screen's page.
func (a *App) ScrollScreen(screenID, id int, x, y float64) []Patch {
	t := time.Now()
	a.Last = Timing{}
	sc := a.screens[screenID]
	if sc == nil {
		return nil
	}
	if old := sc.views.scrolls[id]; old != [2]float64{x, y} {
		a.scrollEvent(id)
	}
	sc.views.scrolled(id, x, y)
	p := a.sync(sc)
	a.checkObservers(true)
	a.Last.Diff, a.Last.Patches = time.Since(t), len(p)
	return p
}

// Resize lays the app out for a new viewport, such as after a rotation.
func (a *App) Resize(width, height float64) []Patch {
	a.width, a.height = width, height
	a.Last = Timing{}
	a.out = a.out[:0]
	for _, sc := range a.screens {
		sc.dirty = true
	}
	return a.update()
}

// top is the screen on top of the stack, or nil.
func (a *App) top() *screen {
	if len(a.modals) > 0 {
		m := a.modals[len(a.modals)-1]
		for i := len(a.order) - 1; i >= 0; i-- {
			if sc := a.screens[a.order[i]]; sc.tab == m {
				return sc
			}
		}
	}
	for i := len(a.order) - 1; i >= 0; i-- {
		if sc := a.screens[a.order[i]]; sc.tab == a.active || len(a.tabs) == 0 {
			return sc
		}
	}
	if len(a.order) == 0 {
		return nil
	}
	return a.screens[a.order[len(a.order)-1]]
}

// NavState is the app's navigation, for MountState: the URLs of its
// screens, bottom first, as JSON ("" if it has none).
//
// An app with tabs has a stack for each: {"tabs": [[urls]], "tab": i}.
func (a *App) NavState() string {
	if len(a.tabs) > 0 {
		stacks := make([][]string, len(a.tabs))
		found := false
		for _, id := range a.order {
			sc := a.screens[id]
			if sc.url != "" && sc.tab >= 0 && sc.tab < len(stacks) {
				stacks[sc.tab] = append(stacks[sc.tab], sc.url)
				found = true
			}
		}
		if !found {
			return ""
		}
		b, _ := json.Marshal(map[string]any{"tabs": stacks, "tab": a.active})
		return string(b)
	}
	var urls []string
	for _, id := range a.order {
		// Not a presented stack's: a reload opens the app's stack only.
		if sc := a.screens[id]; sc.url != "" && sc.tab == 0 {
			urls = append(urls, sc.url)
		}
	}
	if len(urls) == 0 {
		return ""
	}
	b, _ := json.Marshal(map[string]any{"stack": urls})
	return string(b)
}

// Screens returns the screens' ids, bottom of the stack first.
func (a *App) Screens() []int { return append([]int(nil), a.order...) }

// ScreenTitle returns a screen's title, from its <title>.
func (a *App) ScreenTitle(id int) string {
	if sc := a.screens[id]; sc != nil {
		return sc.title
	}
	return ""
}

// ScreenURL returns the URL a router app opened a screen for.
func (a *App) ScreenURL(id int) string {
	if sc := a.screens[id]; sc != nil {
		return sc.url
	}
	return ""
}

// open opens screen id with root (an element) as its body.
func (a *App) open(id, root int, url string) {
	body := a.nodes[root]
	if body == nil || a.screens[id] != nil {
		return
	}
	if body.Parent != nil {
		body.Parent.RemoveChild(body)
	}
	html0 := &html.Node{Type: html.ElementNode, Data: "html", DataAtom: atom.Html}
	html0.AppendChild(body)
	sc := &screen{id: id, url: url, root: html0, live: a.newLive(nil), dirty: true, fresh: true, tab: a.tabOf[id]}
	delete(a.tabOf, id)
	sc.views = newViews(a, a.margin)
	sc.views.sc = sc
	if a.docEl != nil {
		html0.Attr = append(html0.Attr, a.docEl.Attr...)
	}
	if _, ok := attr(html0, "dir"); !ok && a.opts.rtl() {
		setAttr(html0, "dir", "rtl")
	}
	a.screens[id] = sc
	a.byRoot[html0] = sc
	a.order = append(a.order, id)
	delete(a.loose, body)
	a.out = append(a.out, Patch{Op: "screen", S: id, URL: url, Tab: sc.tab})
}

// close closes screen id, which the router left.
func (a *App) close(id int) {
	sc := a.screens[id]
	if sc == nil {
		return
	}
	delete(a.screens, id)
	delete(a.byRoot, sc.root)
	if i := indexOf(a.order, id); i >= 0 {
		a.order = append(a.order[:i], a.order[i+1:]...)
	}
	a.out = append(a.out, Patch{Op: "close", S: id})
}

func indexOf(s []int, v int) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// newLive makes a screen's layout (sc nil: a new screen's).
func (a *App) newLive(sc *screen) *layout.Live {
	ua := nativeUA + layerUA
	if a.dark() {
		ua += nativeUADark
	}
	m := a.media(a.dark())
	if sc != nil {
		// The page runs under the bar or the status bar:
		// env(safe-area-inset-*) says how much of it they cover.
		m.SafeArea = a.safeArea(sc.navbar)
	}
	lv := layout.NewLiveMedia(a.css, ua, a.fonts, m)
	lv.Full = a.full
	return lv
}

// dark reports whether the app is laid out in dark mode: the app's
// appearance is dark, or it follows the phone, which is in dark mode,
// and its CSS has dark styles.
func (a *App) dark() bool {
	switch a.opts.Appearance {
	case "dark":
		return true
	case "light":
		return false
	}
	return a.opts.Dark && a.darkCSS
}

// prefersDark is what prefers-color-scheme: dark answers in matchMedia:
// the app's appearance, or the phone's.
func (a *App) prefersDark() bool {
	switch a.opts.Appearance {
	case "dark":
		return true
	case "light":
		return false
	}
	return a.opts.Dark
}

// forced reports whether the app keeps one appearance (mobile.appearance
// dark or light) rather than following the phone.
func (o Options) forced() bool { return o.Appearance == "dark" || o.Appearance == "light" }

// lookPatch is the look patch: the app's appearance (Type: dark, light
// or system) and its tint (Title: #rrggbbaa, or "" for the platform's).
func (a *App) lookPatch() Patch {
	ap := "system"
	if a.opts.forced() {
		ap = a.opts.Appearance
	}
	return Patch{Op: "look", Type: ap, Title: normalizeHex(a.opts.Tint)}
}

// normalizeHex turns a CSS hex color (#rgb, #rgba, #rrggbb, #rrggbbaa)
// into #rrggbbaa in lower case, and anything else into "".
func normalizeHex(c string) string {
	h, ok := strings.CutPrefix(strings.TrimSpace(c), "#")
	if !ok {
		return ""
	}
	for _, r := range h {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return ""
		}
	}
	h = strings.ToLower(h)
	switch len(h) {
	case 3, 4:
		var b strings.Builder
		for i := range len(h) {
			b.WriteByte(h[i])
			b.WriteByte(h[i])
		}
		h = b.String()
	}
	switch len(h) {
	case 6:
		return "#" + h + "ff"
	case 8:
		return "#" + h
	}
	return ""
}

// Scheme is the color scheme the app is laid out in: "light" or "dark".
func (a *App) Scheme() string {
	if a.dark() {
		return "dark"
	}
	return "light"
}

// hasDarkQuery reports whether css has a prefers-color-scheme: dark
// media query.
func hasDarkQuery(css string) bool {
	for i := 0; ; {
		j := strings.Index(css[i:], "prefers-color-scheme")
		if j < 0 {
			return false
		}
		i += j + len("prefers-color-scheme")
		rest := strings.TrimLeft(css[i:], " \t\n\r")
		if r, ok := strings.CutPrefix(rest, ":"); ok && strings.HasPrefix(strings.TrimLeft(r, " \t\n\r"), "dark") {
			return true
		}
	}
}

// SetDark tells the app whether the phone is in dark mode, and returns
// the patches: an app with dark styles is laid out again in the other
// scheme, with a scheme patch, so that the host's bars match.
func (a *App) SetDark(dark bool) []Patch {
	was := a.dark()
	if a.opts.Dark != dark && !a.opts.forced() {
		// matchMedia's lists of prefers-color-scheme change.
		a.rt.push(hostEvent{Kind: "media"})
	}
	a.opts.Dark = dark
	a.Last = Timing{}
	a.out = a.out[:0]
	if a.dark() != was {
		for _, sc := range a.screens {
			// The style sheets matched their media queries when they
			// were parsed: the screen gets a new layout, from scratch.
			sc.live = a.newLive(sc)
			sc.dirty = true
		}
	}
	return a.update()
}

// top returns the top of n's tree: a screen's <html> or a detached
// subtree's root.
func topOf(n *html.Node) *html.Node {
	for n.Parent != nil {
		n = n.Parent
	}
	return n
}

// screenOf returns the screen n is in, or nil.
func (a *App) screenOf(n *html.Node) *screen {
	if n == nil {
		return nil
	}
	return a.byRoot[topOf(n)]
}

// changed marks a node whose attributes or text changed in its screen's
// layout, or, detached, for when it is inserted.
func (a *App) changed(n *html.Node) {
	if n.Type == html.TextNode && n.Parent != nil {
		n = n.Parent
	}
	if len(a.refs) > 0 {
		a.followRefs(n)
	}
	t := topOf(n)
	if sc := a.byRoot[t]; sc != nil {
		sc.live.Changed(n)
		sc.dirty = true
		return
	}
	a.loose[t] = true
}

// childrenChanged marks an element that gained or lost children.
func (a *App) childrenChanged(n *html.Node) {
	if a.reorders[n] {
		// The rows' places changed: what each can move to.
		a.reorderRowsChanged(n)
	}
	if len(a.refs) > 0 {
		a.followRefs(n)
	}
	t := topOf(n)
	if sc := a.byRoot[t]; sc != nil {
		sc.live.ChildrenChanged(n)
		sc.dirty = true
		return
	}
	a.loose[t] = true
}

// apply replays the renderer's operations (@ternkit/tern/native) on the
// tree and marks what layout has to redo.
func (a *App) apply(ops []op) error {
	t := time.Now()
	defer func() { a.Last.Apply, a.Last.Ops = time.Since(t), len(ops) }()
	for i := range ops {
		o := &ops[i]
		num := func(i int) int { return o.num[i] }
		str := func(i int) string { return o.str[i] }
		id := num(1)
		switch num(0) {
		case 0:
			if old := a.nodes[id]; old != nil && a.motion.leavingOf[old] != 0 {
				// Made again (revived) while its outro played.
				a.endLeave(old, true)
			}
			n := &html.Node{Type: html.ElementNode, Data: a.intern(str(2)), DataAtom: atom.Lookup([]byte(str(2)))}
			a.add(id, n)
			switch n.Data {
			case "input", "textarea", "select":
				a.inputs[n] = true
				n.AppendChild(&html.Node{Type: html.TextNode, Data: " "})
			case "title":
				a.titles[n] = true
			case "h1":
				a.heads[n] = true
			case "html":
				if a.docEl == nil {
					a.docEl = n
				}
			}
		case 1:
			a.add(id, &html.Node{Type: html.TextNode, Data: strings.Clone(str(2))})
		case 2:
			a.add(id, &html.Node{Type: html.CommentNode})
		case 3:
			a.add(id, &html.Node{Type: html.DocumentNode})
			a.fragments[id] = true
		case 4:
			parent, n := a.node(id), a.node(num(2))
			var anchor *html.Node
			if num(3) != 0 {
				anchor = a.nodes[num(3)]
			}
			if parent == nil || n == nil {
				return fmt.Errorf("mobile: insert of unknown node %v", o.num)
			}
			moved := []*html.Node{n}
			wasLoose := a.loose[n]
			if a.fragments[num(2)] {
				moved = nil
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					moved = append(moved, c)
				}
			}
			for _, c := range moved {
				if old := c.Parent; old != nil {
					a.childrenChanged(old)
					old.RemoveChild(c)
					a.dropEmptyFragment(old)
				}
				parent.InsertBefore(c, anchor)
				if wasLoose || a.loose[c] {
					delete(a.loose, c)
					a.changed(c)
				}
				a.inserting(c)
			}
			delete(a.loose, n)
			a.childrenChanged(parent)
			a.dropEmptyFragment(n)
		case 5:
			if n := a.nodes[id]; n != nil && n.Parent != nil && a.removing(n) {
				if sc := a.screenOf(n); sc != nil {
					sc.live.ChildrenChanged(n.Parent)
					sc.live.Removed(n)
					sc.dirty = true
				}
				n.Parent.RemoveChild(n)
				a.forget(n)
			}
		case 6:
			if n := a.nodes[id]; n != nil {
				n.Data = strings.Clone(str(2))
				a.changed(n)
			}
		case 7:
			if n := a.nodes[id]; n != nil {
				k := a.intern(str(2))
				setAttr(n, k, strings.Clone(str(3)))
				switch k {
				case "value":
					delete(a.selections, id)
				case "id", "for":
					a.indexID(n, k, str(3))
				case "aria-labelledby", "aria-describedby", "aria-errormessage":
					a.indexRefs(n, str(3))
				case "role", "aria-live":
					a.noteLive(n)
				case barAttr:
					a.bars[n] = true
				case menuBarAttr:
					a.menus[n] = true
				case tabsAttr:
					a.tabHiders[n] = true
				case navbarAttr:
					a.navbars[n] = true
				case searchAttr:
					a.searches[n] = true
				case swipeAttr, menuAttr:
					a.gestures[n] = true
				case reorderAttr, reorderLabelsAttr:
					a.reorderChanged(n)
				case modalAttr, popoverAttr:
					a.layer(n)
				case anchorAttr:
					a.matchWidth(n)
				}
				a.changed(n)
				if n == a.docEl {
					a.docAttr(k)
				}
			}
		case 8:
			if n := a.nodes[id]; n != nil {
				removeAttr(n, str(2))
				switch str(2) {
				case "role", "aria-live":
					a.noteLive(n)
				case barAttr:
					delete(a.bars, n)
				case menuBarAttr:
					delete(a.menus, n)
				case tabsAttr:
					delete(a.tabHiders, n)
					delete(a.navbars, n)
				case navbarAttr:
					delete(a.navbars, n)
				case searchAttr:
					delete(a.searches, n)
				case swipeAttr, menuAttr:
					if !hasGestureAttr(n) {
						delete(a.gestures, n)
					}
				case reorderAttr, reorderLabelsAttr:
					a.reorderChanged(n)
				case modalAttr, popoverAttr:
					a.layer(n)
				}
				a.changed(n)
				if n == a.docEl {
					a.docAttr(str(2))
				}
			}
		case 9:
			if a.listens[id] == nil {
				a.listens[id] = map[string]bool{}
			}
			a.listens[id][a.intern(str(2))] = true
			if n := a.nodes[id]; n != nil {
				if str(2) == "refresh" {
					a.refreshers[n] = true
				}
				a.changed(n)
			}
		case 10:
			delete(a.listens[id], str(2))
			if n := a.nodes[id]; n != nil {
				if str(2) == "refresh" {
					delete(a.refreshers, n)
				}
				a.changed(n)
			}
		case 11:
			a.open(id, num(2), strings.Clone(str(3)))
		case 12:
			a.close(id)
		case 13:
			if sc := a.screens[id]; sc != nil && sc.url != str(2) {
				sc.url = strings.Clone(str(2))
				a.out = append(a.out, Patch{Op: "url", S: id, URL: sc.url})
			}
		case 14:
			if n := a.nodes[id]; n != nil {
				// Focus from script shows (:focus-visible).
				a.scriptFocus = id
				a.setFocus(id, true)
				if sc := a.screenOf(n); sc != nil {
					a.out = append(a.out, Patch{Op: "focus", S: sc.id, Key: elemKey(id)})
				}
			}
		case 15:
			a.out = append(a.out, Patch{Op: "open", URL: str(2)})
		case 16:
			if err := a.setTabs(str(2)); err != nil {
				return err
			}
		case 17:
			a.tabOf[id] = num(2)
		case 18:
			if id >= 0 && id < len(a.tabs) {
				a.active = id
				a.out = append(a.out, Patch{Op: "tab", Tab: id})
			}
		case 19:
			a.out = append(a.out, feedback(str(2)))
		case 20:
			a.out = append(a.out, a.refreshed(id))
		case 21:
			a.out = append(a.out, Patch{Op: "device", N: id, Title: str(2), Arg: str(3)})
		case 22:
			a.scrollOp(id, str(2))
		case 23:
			// A text field's selection, which the host shows (end -1: to
			// the end of its text).
			if n := a.nodes[id]; n != nil {
				if s, e := num(2), num(3); e >= s {
					a.setSelection(id, s, e)
				} else {
					delete(a.selections, id) // to its end: the renderer knows the length
				}
				if sc := a.screenOf(n); sc != nil {
					a.out = append(a.out, Patch{Op: "select", S: sc.id, Key: elemKey(id), Arg: strconv.Itoa(num(2)) + " " + strconv.Itoa(num(3))})
				}
			}
		case 24:
			// A transition or animation (motion.go).
			a.setMotion(a.nodes[id], str(2), str(3))
		case 25:
			// A stack presented over the one shown: a sheet or a
			// full-screen modal, whose screens have id as their tab.
			a.modals = append(a.modals, id)
			a.out = append(a.out, Patch{Op: "present", Tab: id, Type: str(2)})
		case 26:
			// A presented stack closed (its screens closed before).
			if i := slices.Index(a.modals, id); i >= 0 {
				a.modals = slices.Delete(a.modals, i, i+1)
			}
			a.out = append(a.out, Patch{Op: "dismiss", Tab: id})
		case 27:
			// iframe.contentWindow.postMessage (frames.go).
			a.postToFrame(id, str(2), str(3))
		case 28:
			// blur(): the field gives up the keyboard. The host's blur
			// for it comes back as an event, which the renderer has
			// heard already.
			if n := a.nodes[id]; n != nil {
				a.blurNode(id)
				if sc := a.screenOf(n); sc != nil {
					a.out = append(a.out, Patch{Op: "blur", S: sc.id, Key: elemKey(id)})
				}
			}
		}
	}
	return nil
}

// blurNode drops focus from id: blur(), or the host's blur event.
func (a *App) blurNode(id int) {
	if a.focus == id {
		a.focus = 0
	}
	if a.focused == id {
		a.setFocus(0, false)
	}
	if a.scriptFocus == id {
		a.scriptFocus = 0
	}
}

// intern returns a tag name, attribute name or event type that the
// tree keeps. The operations' strings point into the JSON they came in,
// which a kept substring would keep whole; names repeat, so they are
// shared, and other strings are copied (strings.Clone).
func (a *App) intern(s string) string {
	if v, ok := a.names[s]; ok {
		return v
	}
	v := strings.Clone(s)
	if len(a.names) < 1<<12 {
		a.names[v] = v
	}
	return v
}

// forget drops a removed node and its subtree from the maps: the
// renderer doesn't use their ids again.
func (a *App) forget(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		a.forget(c)
	}
	delete(a.loose, n)
	a.motion.forget(n)
	id, ok := a.ids[n]
	if !ok {
		return
	}
	delete(a.ids, n)
	delete(a.nodes, id)
	delete(a.listens, id)
	delete(a.keptOpen, id)
	if a.focus == id {
		a.focus = 0
	}
	if a.focused == id {
		a.focused = 0
	}
	if a.pressed == id {
		a.pressed = 0
	}
	delete(a.inputs, n)
	delete(a.titles, n)
	delete(a.heads, n)
	delete(a.bars, n)
	delete(a.searches, n)
	delete(a.menus, n)
	delete(a.tabHiders, n)
	delete(a.gestures, n)
	delete(a.reorders, n)
	delete(a.refreshers, n)
	delete(a.live, n)
	if a.layered[n] {
		delete(a.layered, n)
		if i := slices.Index(a.layerOrder, n); i >= 0 {
			a.layerOrder = slices.Delete(a.layerOrder, i, i+1)
		}
	}
}

// dropEmptyFragment forgets an emptied fragment but its id (node makes
// it again if Svelte fills it later): most are never used again.
func (a *App) dropEmptyFragment(n *html.Node) {
	if n.Type != html.DocumentNode || n.FirstChild != nil || n.Parent != nil {
		return
	}
	delete(a.loose, n)
	if id, ok := a.ids[n]; ok {
		delete(a.ids, n)
		delete(a.nodes, id)
	}
}

// node returns the node with id; an emptied fragment comes back empty.
func (a *App) node(id int) *html.Node {
	n := a.nodes[id]
	if n == nil && a.fragments[id] {
		n = &html.Node{Type: html.DocumentNode}
		a.add(id, n)
	}
	return n
}

// Nodes is how many nodes the app keeps, for tests.
func (a *App) Nodes() int { return len(a.nodes) }

func (a *App) add(id int, n *html.Node) {
	a.nodes[id] = n
	a.ids[n] = id
}

func setAttr(n *html.Node, k, v string) {
	for i := range n.Attr {
		if n.Attr[i].Key == k {
			n.Attr[i].Val = v
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: k, Val: v})
}

func removeAttr(n *html.Node, k string) {
	for i := range n.Attr {
		if n.Attr[i].Key == k {
			n.Attr = append(n.Attr[:i], n.Attr[i+1:]...)
			return
		}
	}
}

func attr(n *html.Node, k string) (string, bool) {
	for _, at := range n.Attr {
		if at.Key == k {
			return at.Val, true
		}
	}
	return "", false
}

// update lays out the screens that changed and returns the patches: the
// navigation patches of this call (a.out), then each screen's.
func (a *App) update() []Patch {
	t := time.Now()
	a.fieldTexts()
	var out []Patch
	if l := a.lookPatch(); len(a.screens) > 0 && l.Type+l.Title != a.look {
		a.look = l.Type + l.Title
		out = append(out, l)
	}
	if s := a.Scheme(); s != a.scheme && len(a.screens) > 0 {
		a.scheme = s
		out = append(out, Patch{Op: "scheme", Title: s})
	}
	if d := a.direction(); d != cmp.Or(a.dir, "ltr") && len(a.screens) > 0 {
		a.dir = d
		out = append(out, Patch{Op: "dir", Title: d})
	}
	// Focus goes last, to views this update makes, and blur with it, in
	// the order the app asked.
	var focus []Patch
	for _, p := range a.out {
		if p.Op == "focus" || p.Op == "blur" {
			focus = append(focus, p)
		} else {
			out = append(out, p)
		}
	}
	a.focusing = slices.ContainsFunc(focus, func(p Patch) bool { return p.Op == "focus" })
	a.out = a.out[:0]
	out = append(out, a.chromePatches()...)
	out = append(out, a.menuPatches()...)
	a.layoutScreens()
	a.Last.Layout = time.Since(t)
	t = time.Now()
	a.findRefreshers()
	// Scrolls from script and for the keyboard: the views sync at the
	// new offsets, which the host gets after the views.
	a.scrollOut = append(a.scrollOut, a.resolveScrolls()...)
	offs := a.scrollOut
	a.scrollOut = nil
	// Live regions speak after this update's other patches.
	said := a.announcements()
	// Every screen syncs: one whose layout didn't change may have
	// scrolled, and comparing its frames is quick.
	for _, id := range a.order {
		sc := a.screens[id]
		out = append(out, a.sync(sc)...)
		if sc.fresh {
			sc.fresh = false
			if ps, ok := a.restore[indexOf(a.order, sc.id)]; ok {
				delete(a.restore, indexOf(a.order, sc.id))
				out = append(out, a.restoreScroll(sc, ps)...)
			}
		}
	}
	a.motion.synced()
	a.checkObservers(false)
	out = append(out, offs...)
	out = append(out, focus...)
	out = append(out, said...)
	a.Last.Diff, a.Last.Patches = time.Since(t), len(out)
	return out
}

// fieldTexts makes a text field's content its value or placeholder, so
// that it is as tall as a line of its font (a text area as its lines);
// the native field draws it.
func (a *App) fieldTexts() {
	for in := range a.inputs {
		if c := in.FirstChild; c != nil && c.Type == html.TextNode {
			if s := fieldText(in); c.Data != s {
				c.Data = s
				a.changed(in)
			}
		}
	}
}

// layoutScreens lays out the screens that changed.
func (a *App) layoutScreens() {
	for _, id := range a.order {
		sc := a.screens[id]
		if sc.dirty {
			sc.dirty = false
			sc.frame = sc.live.Lay(sc.root, a.width, a.viewH())
		}
	}
}

// sync returns the patches from what the host shows of sc to its layout.
func (a *App) sync(sc *screen) []Patch {
	p := a.tag(sc, append(sc.views.sync(sc.frame), a.outros(sc)...))
	if sc.views.more {
		sc.views.more = false
		a.rt.push(hostEvent{Kind: viewsEvent})
	}
	return p
}

// viewsEvent asks Tick for the views a first sync left out: the host
// calls it once the views on screen are shown.
const viewsEvent = "tern:views"

// tag marks patches with their screen.
func (a *App) tag(sc *screen, ps []Patch) []Patch {
	for i := range ps {
		ps[i].S = sc.id
	}
	return ps
}

// trimTitle takes the app's name off the end of a page title, as in
// "Sign in · Shelf".
func (a *App) trimTitle(t string) string {
	if a.appName == "" || t == a.appName {
		return t
	}
	for _, sep := range []string{" · ", " | ", " - ", " – ", " — "} {
		if s, ok := strings.CutSuffix(t, sep+a.appName); ok {
			return s
		}
	}
	return t
}

// FullLayout turns incremental layout off (on): every update lays out
// the whole tree, for tests and measurements.
func (a *App) FullLayout(on bool) {
	a.full = on
	for _, sc := range a.screens {
		sc.live.Full = on
	}
}

// ScrollPos is a scroll view's offset and where its element is in the
// tree, which a reloaded app may have at the same place.
type ScrollPos struct {
	// Screen is the screen's place in the stack, from 0 at the bottom.
	Screen int
	// Path is the element's index among its parent's elements, for each
	// ancestor from the root down; nil is the page.
	Path []int
	X, Y float64
}

// ScrollState returns the offsets of the scroll views that scrolled, on
// every screen.
func (a *App) ScrollState() []ScrollPos {
	var out []ScrollPos
	for i, sid := range a.order {
		sc := a.screens[sid]
		for id, off := range sc.views.scrolls {
			if off == [2]float64{} {
				continue
			}
			if id == 0 {
				out = append(out, ScrollPos{Screen: i, X: off[0], Y: off[1]})
				continue
			}
			n := a.nodes[id]
			if n == nil {
				continue
			}
			var path []int
			for ; n != nil && n != sc.root && n.Parent != nil; n = n.Parent {
				i := 0
				for c := n.Parent.FirstChild; c != n; c = c.NextSibling {
					if c.Type == html.ElementNode {
						i++
					}
				}
				path = append([]int{i}, path...)
			}
			if n == sc.root {
				out = append(out, ScrollPos{Screen: i, Path: path, X: off[0], Y: off[1]})
			}
		}
	}
	return out
}

// RestoreScroll scrolls the views at the places in ps (from another
// app's ScrollState) and returns the patches: views that come into view,
// and an offset patch for each scroll view. Offsets for screens the app
// hasn't opened yet (a router app loads its pages) wait until it does.
func (a *App) RestoreScroll(ps []ScrollPos) []Patch {
	by := map[int][]ScrollPos{}
	for _, p := range ps {
		by[p.Screen] = append(by[p.Screen], p)
	}
	var out []Patch
	for i, list := range by {
		if i < len(a.order) && !a.screens[a.order[i]].fresh {
			out = append(out, a.restoreScroll(a.screens[a.order[i]], list)...)
			continue
		}
		if a.restore == nil {
			a.restore = map[int][]ScrollPos{}
		}
		a.restore[i] = list
	}
	return out
}

func (a *App) restoreScroll(sc *screen, ps []ScrollPos) []Patch {
	var offs []Patch
	for _, p := range ps {
		if p.Path == nil {
			sc.views.scrolled(0, p.X, p.Y)
			offs = append(offs, Patch{Op: "offset", S: sc.id, DX: p.X, DY: p.Y})
			continue
		}
		n := sc.root
		for _, i := range p.Path {
			c := n.FirstChild
			for ; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode {
					if i == 0 {
						break
					}
					i--
				}
			}
			if n = c; n == nil {
				break
			}
		}
		if id, ok := a.ids[n]; ok && n != nil {
			sc.views.scrolled(id, p.X, p.Y)
			offs = append(offs, Patch{Op: "offset", S: sc.id, Key: elemKey(id), DX: p.X, DY: p.Y})
		}
	}
	if len(ps) == 0 {
		return nil
	}
	p := a.sync(sc)
	return append(p, offs...)
}

// natural notes the size of the picture an <img> loaded, from the host's
// load event ({"naturalWidth": …, "naturalHeight": …}, in pixels): an
// image without a CSS size is laid out again at the picture's size, or
// its ratio, as in a browser.
func (a *App) natural(n *html.Node, detail string) {
	var d struct{ NaturalWidth, NaturalHeight int }
	if json.Unmarshal([]byte(detail), &d) != nil {
		return
	}
	sc := a.byRoot[topOf(n)]
	if sc == nil {
		return
	}
	src, _ := attr(n, "src")
	if sc.live.Natural(n, src, d.NaturalWidth, d.NaturalHeight) {
		sc.dirty = true
	}
}

// resolve makes a URL in the app (an image's src) absolute, against the
// app's server.
func (a *App) resolve(s string) string {
	if s == "" || a.rt.base == nil || strings.HasPrefix(s, "data:") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil || u.IsAbs() {
		return s
	}
	return a.rt.base.ResolveReference(u).String()
}

// layer notes whether n is in the top layer, after one of its top-layer
// attributes changed.
func (a *App) layer(n *html.Node) {
	if inLayer(n) == a.layered[n] {
		return
	}
	if inLayer(n) {
		a.layered[n] = true
		a.layerOrder = append(a.layerOrder, n)
		return
	}
	delete(a.layered, n)
	delete(a.keptOpen, a.ids[n])
	if i := slices.Index(a.layerOrder, n); i >= 0 {
		a.layerOrder = slices.Delete(a.layerOrder, i, i+1)
	}
}

// docAttr copies attribute k of document.documentElement to every
// screen's <html>.
func (a *App) docAttr(k string) {
	v, ok := attr(a.docEl, k)
	if k == "dir" && !ok && a.opts.rtl() {
		v, ok = "rtl", true
	}
	for _, sc := range a.screens {
		if ok {
			setAttr(sc.root, k, v)
		} else {
			removeAttr(sc.root, k)
		}
		sc.live.Changed(sc.root)
		sc.dirty = true
	}
}

// keyTarget is the element a key press goes to when the host names none:
// the focused element, else the top screen's root element.
func (a *App) keyTarget() int {
	if a.nodes[a.focus] != nil {
		return a.focus
	}
	sc := a.top()
	if sc == nil || sc.root == nil {
		return 0
	}
	for c := sc.root.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && a.ids[c] != 0 {
			return a.ids[c]
		}
	}
	return 0
}
