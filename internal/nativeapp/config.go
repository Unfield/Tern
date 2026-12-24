// Package nativeapp is what tern native runs (experimental): it builds a
// Tern Native app for iOS or Android (tern native build) and runs it in
// the dev host with hot reload (tern native dev). See docs/native/.
//
// A release build bundles the app's native entry with Vite, compiles the
// bundle to Go, generates a Go module with the app's gomobile package
// (ternnative) and an XcodeGen project around Tern's Swift host, and runs
// gomobile bind, XcodeGen and xcodebuild. The dev host is the same app
// without a bundle: it runs the bundle in QuickJS (package mobile/dev),
// fetched from tern native dev's server, so it is built once per machine
// and serves every app. Android builds use the same gomobile package and
// the Android SDK's command-line tools instead of Xcode (android.go).
package nativeapp

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Unfield/Tern/internal/i18n"
	"github.com/Unfield/Tern/mobile/module"
)

// Config is the "mobile" section of tern.json: the app's native settings
// (docs/native/app-config.md). LoadConfig fills in the defaults and
// checks it; ResolvePermissions checks the permissions against the
// built-in ones and the app's modules'.
type Config struct {
	// Name is the app's name on the home screen. Default: the
	// directory's name.
	Name string `json:"name"`
	// BundleID is the app's bundle identifier, such as
	// com.example.todos. tern native build needs it. Android's
	// application ID is the same, unless android.applicationId says
	// otherwise.
	BundleID string `json:"bundleId"`
	// Entry is the native entry, which calls createNativeApp. Default:
	// src/native.js if there is one; otherwise, for an app with pages
	// (src/routes), an entry that runs them with the native router.
	Entry string `json:"entry"`
	// Props are the root component's props, as JSON.
	Props json.RawMessage `json:"props"`
	// Server is the app's server, such as https://example.com: fetch
	// resolves relative URLs against it, and an app with pages loads
	// their data and posts their forms there. tern native dev uses its
	// -server flag or, without one, the app's tern dev server.
	Server string `json:"server"`
	// Version is the version users see (CFBundleShortVersionString,
	// Android's versionName): up to three numbers, such as 1.2.3.
	// Default: 1.0.
	Version string `json:"version"`
	// Build is the build number (CFBundleVersion; Android's versionCode
	// unless android.versionCode says otherwise). Default: 1.
	Build string `json:"build"`
	// Icon is the app's icon: one square PNG or JPEG of at least
	// 1024×1024 pixels, which the build scales to every size iOS and
	// Android ask for.
	Icon Icon `json:"icon"`
	// Splash is the launch screen: a background color and an image in
	// its middle.
	Splash Splash `json:"splash"`
	// Orientation is portrait (the default), landscape or all.
	Orientation string `json:"orientation"`
	// Dir is the app's direction: ltr (the default), rtl, or auto: right
	// to left when the phone's first language is written right to left
	// (Arabic, Hebrew, Persian, Urdu and others). The app can change it
	// with document.documentElement.dir.
	Dir string `json:"dir"`
	// Appearance is the app's light or dark style: system (the default)
	// follows the phone; dark or light keep the app in that style, its
	// bars, controls, keyboard and alerts included, and
	// prefers-color-scheme matches it.
	Appearance string `json:"appearance"`
	// Tint is the color of the bars' buttons, the back arrow, the
	// selected tab and the system controls' accent, as a CSS hex color
	// (#rgb, #rgba, #rrggbb or #rrggbbaa). Default: the platform's.
	Tint string `json:"tint"`
	// Navbar is every screen's navigation bar: visible (the default, a
	// bar with the screen's title, large on a stack's first screen),
	// inline (a bar with a small title on every screen), hidden (none;
	// the page starts under the status bar and draws its own header) or
	// transparent (no background or title, the page runs under it).
	// data-native-navbar overrides it for a screen.
	Navbar string `json:"navbar"`
	// Locales are the languages the app is in, as BCP 47 tags such as
	// de or pt-BR: iOS lists them as the app's localizations
	// (CFBundleLocalizations, with an .lproj folder each) and Android in
	// its locales_config, so the system's own sheets speak the app's
	// language and the phone's settings offer a language per app.
	// Default: the locales of src/locales.
	Locales []string `json:"locales"`
	// DefaultLocale is the app's first language: tern.json's
	// i18n.defaultLocale if Locales has it, else src/locales' default,
	// else Locales' first. iOS's CFBundleDevelopmentRegion.
	DefaultLocale string `json:"-"`
	// Tabs, for an app with pages, make it a tab bar: each tab is a
	// stack of screens that starts at Path, shown as Title with the SF
	// Symbol Icon. The native build passes them to the router.
	Tabs []Tab `json:"tabs"`
	// OfflineBanner, false, leaves out the banner a screen shows when
	// its data came from the page cache because the server couldn't be
	// reached (docs/native/data.md). The native build passes it to the
	// router. Default: true.
	OfflineBanner *bool `json:"offlineBanner"`
	// CrashReports is a path on the app's server, such as
	// /native/crashes, that the app posts the reports of earlier crashes
	// to when it starts, as JSON (docs/native/device-apis.md, Crash reports). Default:
	// none; the app can read them with crashes.pending().
	CrashReports string `json:"crashReports"`
	// Permissions are the reasons the app gives when it asks the user
	// for access, which iOS shows in its prompt (the Info.plist's usage
	// descriptions), by permission: the built-in location and camera,
	// and those of the app's modules. Each has a default; false leaves
	// the permission out (Android's manifest, iOS's usage description),
	// and the API then fails with a permission error.
	Permissions map[string]Permission `json:"permissions"`
	// Push turns on push notifications (pushManager.subscribe): true, or
	// {"environment": "production"} for builds that go to the App Store
	// (default: development, APNs' sandbox). iOS gets the aps-environment
	// entitlement and remote-notification background mode, which the
	// app's provisioning profile must allow, and a notification service
	// extension, which shows a push's actions and image (its own bundle
	// identifier, BundleID.NotificationService, which store builds sign
	// too; "serviceExtension": false leaves it out); Android gets
	// UnifiedPush's receiver. Local notifications need no setting.
	Push Push `json:"push"`
	// Scheme is the app's own URL scheme, such as "shelf": a link
	// shelf://books/3 opens the app at the route /books/3
	// (docs/native/navigation.md).
	Scheme string `json:"scheme"`
	// Schemes are more URL schemes the app opens, such as an OAuth
	// client's callback scheme ("com.example.shelf"): their links open
	// the app as Scheme's do, and openAuthSession takes them as callback
	// schemes.
	Schemes []string `json:"schemes"`
	// Links are web domains, such as example.com, whose https links open
	// the app at the same path: universal links on iOS (the Associated
	// Domains entitlement, which the provisioning profile must allow) and
	// App Links on Android. Each domain serves a file that says the app
	// may open its links, which kit serves from this config.
	Links []string `json:"links"`
	// Modules are the app's native modules: Go packages, by import path,
	// with an exported Module (package mobile/module). Secure storage
	// and biometrics (mobile/modules/securestorage, .../biometrics) are
	// always there.
	Modules []string `json:"modules"`
	IOS     struct {
		// DeploymentTarget is the lowest iOS version. Default: 17.0,
		// the lowest Tern supports (MinIOS); a later one raises it.
		DeploymentTarget string `json:"deploymentTarget"`
		// Team is the Apple developer team that signs builds for devices;
		// -team overrides it.
		Team string `json:"team"`
		// Sources are Swift files or folders of the app's own, relative to
		// the app. A class TernSetup (TernAppSetup) in them may set up
		// the host.
		Sources []string `json:"sources"`
		// Info are Info.plist entries of the app's own, as JSON values:
		// the escape hatch for what the config has no key for.
		Info map[string]any `json:"info"`
		// Privacy is what the app adds to its privacy manifest
		// (PrivacyInfo.xcprivacy) besides Tern's and its modules'.
		Privacy Privacy `json:"privacy"`
		// Frameworks are prebuilt .xcframeworks the app's own Swift
		// (Sources) uses: by path, relative to the app, or by URL and
		// SHA-256 (binaries.go).
		Frameworks []Binary `json:"frameworks"`
	} `json:"ios"`
	// Mac is the Mac app's (tern native build -mac, experimental).
	Mac     MacConfig `json:"mac"`
	Android struct {
		// Sources are Java files or folders of the app's own, relative
		// to the app. A class TernSetup in no package that implements
		// land.tern.host.TernAppSetup may set up the host.
		Sources []string `json:"sources"`
		// ApplicationID is the application ID, if not the bundle
		// identifier (with hyphens as underscores).
		ApplicationID string `json:"applicationId"`
		// VersionCode is the versionCode, if not Build.
		VersionCode int `json:"versionCode"`
		// CertFingerprints are the SHA-256 fingerprints of the
		// certificates that sign the app (Play App Signing's and the
		// upload key's), such as "14:6D:E9:...": kit puts them in
		// /.well-known/assetlinks.json for mobile.links.
		CertFingerprints []string `json:"certFingerprints"`
		// Permissions are manifest permissions of the app's own, such as
		// android.permission.RECORD_AUDIO.
		Permissions []string `json:"permissions"`
		// ExactAlarms is how notifications.schedule gets exact alarms:
		// "schedule" (the default) declares SCHEDULE_EXACT_ALARM, which
		// the user grants in the settings on Android 14 and later; "use"
		// declares USE_EXACT_ALARM, granted at install but allowed on
		// Google Play only for alarm clocks and calendars; "none" declares
		// neither, and scheduled notifications are inexact.
		ExactAlarms string `json:"exactAlarms"`
		// Manifest are XML elements for the manifest, Application for
		// its <application> element: the escape hatch for what the
		// config has no key for.
		Manifest    []string `json:"manifest"`
		Application []string `json:"application"`
		// FCM turns on push through Firebase Cloud Messaging besides
		// UnifiedPush (with mobile.push): the Firebase app's values, or
		// the path of its google-services.json, relative to the app. The
		// build adds Firebase's client libraries, which tern native
		// downloads once (firebase.go).
		FCM *FCM `json:"fcm"`
		// Libraries are prebuilt .aar and .jar libraries the app's own
		// Java (Sources) uses: by path, relative to the app, or by URL
		// and SHA-256 (binaries.go, android_libs.go).
		Libraries []Binary `json:"libraries"`
	} `json:"android"`
}

// FCM is mobile.android.fcm: the path of the Firebase app's
// google-services.json, or {"googleServices": path} or the values
// themselves. LoadConfig reads the file into the values.
type FCM struct {
	// GoogleServices is google-services.json's path, relative to the app.
	GoogleServices string `json:"googleServices"`
	// ProjectID is the Firebase project's ID, AppID the Android app's
	// Firebase app ID (1:<sender>:android:<hex>), APIKey its API key and
	// SenderID the project's number.
	ProjectID string `json:"projectId"`
	AppID     string `json:"appId"`
	APIKey    string `json:"apiKey"`
	SenderID  string `json:"senderId"`
}

// UnmarshalJSON reads a path or an object, whose unknown keys are errors.
func (f *FCM) UnmarshalJSON(b []byte) error {
	var path string
	if json.Unmarshal(b, &path) == nil {
		*f = FCM{GoogleServices: path}
		return nil
	}
	type plain FCM
	var p plain
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		if k, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			return fmt.Errorf("mobile.android.fcm: unknown key %s; it takes googleServices, or projectId, appId, apiKey and senderId", k)
		}
		return errors.New(`mobile.android.fcm: give the path of google-services.json, or {"projectId", "appId", "apiKey", "senderId"}`)
	}
	*f = FCM(p)
	return nil
}

var (
	fcmProjectRe = regexp.MustCompile(`^[a-z][a-z0-9-]{4,62}$`)
	fcmAppIDRe   = regexp.MustCompile(`^1:[0-9]+:android:[0-9a-f]+$`)
	fcmSenderRe  = regexp.MustCompile(`^[0-9]+$`)
	// Firebase's client takes API keys of this form only.
	fcmAPIKeyRe = regexp.MustCompile(`^A[0-9A-Za-z_-]{38}$`)
)

// resolve reads google-services.json (relative to dir) for the app
// appID and checks the values.
func (f *FCM) resolve(dir, appID string) error {
	if f.GoogleServices != "" {
		if f.ProjectID != "" || f.AppID != "" || f.APIKey != "" || f.SenderID != "" {
			return errors.New("tern.json: mobile.android.fcm: give googleServices or the values, not both")
		}
		b, err := os.ReadFile(filepath.Join(dir, f.GoogleServices))
		if err != nil {
			return fmt.Errorf("tern.json: mobile.android.fcm: %w", err)
		}
		var gs struct {
			ProjectInfo struct {
				ProjectNumber string `json:"project_number"`
				ProjectID     string `json:"project_id"`
			} `json:"project_info"`
			Client []struct {
				ClientInfo struct {
					AppID   string `json:"mobilesdk_app_id"`
					Android struct {
						Package string `json:"package_name"`
					} `json:"android_client_info"`
				} `json:"client_info"`
				APIKey []struct {
					Current string `json:"current_key"`
				} `json:"api_key"`
			} `json:"client"`
		}
		if err := json.Unmarshal(b, &gs); err != nil {
			return fmt.Errorf("tern.json: mobile.android.fcm: %s isn't google-services.json: %w", f.GoogleServices, err)
		}
		var apps []string
		for _, c := range gs.Client {
			apps = append(apps, c.ClientInfo.Android.Package)
			if c.ClientInfo.Android.Package != appID {
				continue
			}
			f.ProjectID, f.SenderID, f.AppID = gs.ProjectInfo.ProjectID, gs.ProjectInfo.ProjectNumber, c.ClientInfo.AppID
			if len(c.APIKey) > 0 {
				f.APIKey = c.APIKey[0].Current
			}
		}
		if f.AppID == "" {
			return fmt.Errorf("tern.json: mobile.android.fcm: %s has no Android app %s (it has %s): add the app in the Firebase console and download the file again", f.GoogleServices, appID, strings.Join(apps, ", "))
		}
	}
	switch {
	case !fcmProjectRe.MatchString(f.ProjectID):
		return fmt.Errorf("tern.json: mobile.android.fcm.projectId %q isn't a Firebase project ID, such as my-app-1a2b3", f.ProjectID)
	case !fcmAppIDRe.MatchString(f.AppID):
		return fmt.Errorf("tern.json: mobile.android.fcm.appId %q isn't a Firebase Android app ID, such as 1:1234567890:android:0a1b2c3d4e5f", f.AppID)
	case !fcmAPIKeyRe.MatchString(f.APIKey):
		return fmt.Errorf("tern.json: mobile.android.fcm.apiKey %q isn't a Firebase API key (39 characters, starting with AIza)", f.APIKey)
	case !fcmSenderRe.MatchString(f.SenderID):
		return fmt.Errorf("tern.json: mobile.android.fcm.senderId %q isn't the project's number", f.SenderID)
	case !strings.HasPrefix(f.AppID, "1:"+f.SenderID+":"):
		return fmt.Errorf("tern.json: mobile.android.fcm: the app ID %s isn't of the project number %s", f.AppID, f.SenderID)
	}
	return nil
}

// Push is mobile.push: true, or {"environment": "development" |
// "production", "serviceExtension": false}.
type Push struct {
	Enabled     bool
	Environment string
	// ServiceExtension is iOS's notification service extension, which
	// shows a push's actions and downloads its image: on with push,
	// unless "serviceExtension" is false.
	ServiceExtension bool
}

// UnmarshalJSON reads true, false or an object.
func (p *Push) UnmarshalJSON(b []byte) error {
	switch strings.TrimSpace(string(b)) {
	case "true":
		*p = Push{Enabled: true, Environment: "development", ServiceExtension: true}
		return nil
	case "false", "null":
		*p = Push{}
		return nil
	}
	var o struct {
		Environment      string `json:"environment"`
		ServiceExtension *bool  `json:"serviceExtension"`
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&o); err != nil {
		if k, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			return fmt.Errorf("mobile.push: unknown key %s; it takes environment and serviceExtension", k)
		}
		return errors.New(`mobile.push: give true, or {"environment": "production", "serviceExtension": false}`)
	}
	if o.Environment == "" {
		o.Environment = "development"
	}
	*p = Push{Enabled: true, Environment: o.Environment, ServiceExtension: o.ServiceExtension == nil || *o.ServiceExtension}
	return nil
}

// ServiceExtensionID is the bundle identifier of the app's notification
// service extension.
func (c Config) ServiceExtensionID() string { return c.BundleID + ".NotificationService" }

// HasServiceExtension reports whether the iOS app has the notification
// service extension (mobile.push).
func (c Config) HasServiceExtension() bool { return c.Push.Enabled && c.Push.ServiceExtension }

// Icon is mobile.icon: a path, or {"image", "background", "dark",
// "tinted", "monochrome", "small"}.
type Icon struct {
	// Image is the icon's file, relative to the app.
	Image string `json:"image"`
	// Background fills what the image leaves transparent (iOS shows no
	// transparency) and Android's adaptive icon's background layer.
	// Default: white.
	Background string `json:"background"`
	// Dark is the icon of iOS 18's dark home screen: kept transparent,
	// as the system draws its own dark background behind it.
	Dark string `json:"dark"`
	// Tinted is the icon of iOS 18's tinted home screen, made grayscale:
	// the system tints it.
	Tinted string `json:"tinted"`
	// Monochrome is Android 13's themed icon: only its alpha counts, in
	// the adaptive icon's 72 dp like Image.
	Monochrome string `json:"monochrome"`
	// Small is the icon at small sizes, with less detail: iOS's 20 and
	// 29 points (notifications, Settings) and Android's legacy mdpi and
	// hdpi icons.
	Small string `json:"small"`
}

// iconVariant is one of mobile.icon's optional images: its key, file, and
// the fewest pixels on a side it needs.
type iconVariant struct {
	key, file string
	min       int
}

// variants are the icon's optional images that are set.
func (i Icon) variants() []iconVariant {
	var out []iconVariant
	for _, v := range []iconVariant{{"dark", i.Dark, 1024}, {"tinted", i.Tinted, 1024}, {"monochrome", i.Monochrome, monochromeMin}, {"small", i.Small, smallMin}} {
		if v.file != "" {
			out = append(out, v)
		}
	}
	return out
}

// UnmarshalJSON reads a path or an object.
func (i *Icon) UnmarshalJSON(b []byte) error {
	var path string
	if json.Unmarshal(b, &path) == nil {
		*i = Icon{Image: path}
		return nil
	}
	type plain Icon
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return errors.New(`give a path, such as "assets/icon.png", or {"image": "assets/icon.png", "background": "#ffffff"}`)
	}
	*i = Icon(p)
	return nil
}

// Splash is mobile.splash, the launch screen.
type Splash struct {
	// Background is its color, such as #ffffff. Default: white.
	Background string `json:"background"`
	// DarkBackground is its color in dark mode. Default: Background.
	DarkBackground string `json:"darkBackground"`
	// Image is a PNG or JPEG in its middle, relative to the app; none
	// shows the background only on iOS and the app's icon on Android 12
	// and newer, as the system draws it.
	Image string `json:"image"`
	// ImageWidth is the image's width on screen, in points (dp).
	// Default: 200.
	ImageWidth float64 `json:"imageWidth"`
}

// LoadConfig reads the mobile section of root's tern.json; a missing
// file or section is the defaults. Errors name the key and say what it
// takes.
func LoadConfig(root string) (Config, error) {
	var file struct {
		Mobile *Config `json:"mobile"`
		I18n   struct {
			DefaultLocale string `json:"defaultLocale"`
		} `json:"i18n"`
	}
	var c Config
	b, err := os.ReadFile(filepath.Join(root, "tern.json"))
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return c, err
	default:
		if err := json.Unmarshal(b, &file); err != nil {
			return c, fmt.Errorf("tern.json: %w", explainJSON(err))
		}
		if file.Mobile != nil {
			c = *file.Mobile
			// A wrong key (bundleIdentifier for bundleId) would be dropped
			// without a word, so keys tern.json doesn't know are an error.
			var raw struct {
				Mobile json.RawMessage `json:"mobile"`
			}
			_ = json.Unmarshal(b, &raw)
			d := json.NewDecoder(bytes.NewReader(raw.Mobile))
			d.DisallowUnknownFields()
			if err := d.Decode(new(Config)); err != nil && strings.HasPrefix(err.Error(), "json: unknown field ") {
				return c, fmt.Errorf("tern.json: mobile: unknown key %s (docs/native/app-config.md lists the keys)", strings.TrimPrefix(err.Error(), "json: unknown field "))
			}
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return c, err
	}
	if c.Name == "" {
		c.Name = filepath.Base(abs)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "native.js")); c.Entry == "" && err == nil {
		c.Entry = "src/native.js"
	}
	if c.Version == "" {
		c.Version = "1.0"
	}
	if c.Build == "" {
		c.Build = "1"
	}
	if c.IOS.DeploymentTarget == "" {
		c.IOS.DeploymentTarget = MinIOS
	}
	if c.Appearance == "" {
		c.Appearance = "system"
	}
	if c.Navbar == "" {
		c.Navbar = "visible"
	}
	if c.Orientation == "" {
		c.Orientation = "portrait"
	}
	if c.Android.ExactAlarms == "" {
		c.Android.ExactAlarms = "schedule"
	}
	if c.Splash.ImageWidth == 0 {
		c.Splash.ImageWidth = 200
	}
	if err := c.resolveLocales(abs, file.I18n.DefaultLocale); err != nil {
		return c, err
	}
	return c, c.check(abs)
}

// localeRe is a BCP 47 tag as the platforms take it: a language and
// optional subtags (script, region), such as de, pt-BR or zh-Hant.
var localeRe = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`)

// resolveLocales fills in Locales from src/locales when tern.json names
// none, checks them, and picks DefaultLocale: def (tern.json's
// i18n.defaultLocale) if the app has it, else the catalog's default, else
// the first.
func (c *Config) resolveLocales(dir, def string) error {
	catDefault := ""
	if len(c.Locales) == 0 {
		if cat, err := i18n.Load(os.DirFS(filepath.Join(dir, "src", "locales")), ""); err == nil {
			c.Locales = cat.Locales
			catDefault = cat.Default
		}
	}
	seen := map[string]bool{}
	for _, l := range c.Locales {
		if !localeRe.MatchString(l) {
			return fmt.Errorf("tern.json: mobile.locales: %q is not a language tag such as de or pt-BR", l)
		}
		if seen[strings.ToLower(l)] {
			return fmt.Errorf("tern.json: mobile.locales: %q twice", l)
		}
		seen[strings.ToLower(l)] = true
	}
	switch {
	case len(c.Locales) == 0:
		c.DefaultLocale = ""
	case def != "" && slices.Contains(c.Locales, def):
		c.DefaultLocale = def
	case catDefault != "":
		c.DefaultLocale = catDefault
	default:
		c.DefaultLocale = c.Locales[0]
	}
	return nil
}

// explainJSON says which key a type error is at.
func explainJSON(err error) error {
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) && te.Field != "" {
		return fmt.Errorf("%s: a %s where tern.json wants %s", te.Field, te.Value, te.Type)
	}
	return err
}

var (
	versionRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,2}$`)
	colorRe   = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	tintRe    = regexp.MustCompile(`^#([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	javaIDRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
	permRe    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)
	modRe     = regexp.MustCompile(`^[A-Za-z0-9._~/-]+$`)
)

// URLSchemes are the URL schemes the app opens: Scheme, then Schemes.
func (c *Config) URLSchemes() []string {
	var out []string
	if c.Scheme != "" {
		out = append(out, c.Scheme)
	}
	return append(out, c.Schemes...)
}

// check validates c; dir is the app's directory.
func (c *Config) check(dir string) error {
	if len(c.Props) > 0 && !json.Valid(c.Props) {
		return errors.New("tern.json: mobile.props is not valid JSON")
	}
	if c.Server != "" {
		u, err := url.Parse(c.Server)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("tern.json: mobile.server %q: use an http or https URL, such as https://example.com", c.Server)
		}
		c.Server = strings.TrimRight(c.Server, "/")
	}
	for i, t := range c.Tabs {
		if !strings.HasPrefix(t.Path, "/") || t.Title == "" {
			return fmt.Errorf(`tern.json: mobile.tabs[%d]: give a "path" that starts with / and a "title", such as {"path": "/", "title": "Home", "icon": "house"}`, i)
		}
	}
	if c.CrashReports != "" && (!strings.HasPrefix(c.CrashReports, "/") || strings.HasPrefix(c.CrashReports, "//") || strings.ContainsAny(c.CrashReports, "?# ")) {
		return fmt.Errorf("tern.json: mobile.crashReports %q: give a path on the app's server, such as \"/native/crashes\" (reports never go to another host)", c.CrashReports)
	}
	if c.Scheme != "" {
		if !schemeRe.MatchString(c.Scheme) || reservedSchemes[c.Scheme] {
			return fmt.Errorf("tern.json: mobile.scheme %q: use lowercase letters, digits, +, - and ., starting with a letter, such as \"shelf\" (not http, https or another the system has)", c.Scheme)
		}
	}
	for i, s := range c.Schemes {
		if !schemeRe.MatchString(s) || reservedSchemes[s] {
			return fmt.Errorf("tern.json: mobile.schemes[%d] %q: use lowercase letters, digits, +, - and ., starting with a letter, such as \"com.example.shelf\" (not http, https or another the system has)", i, s)
		}
		if s == c.Scheme || slices.Contains(c.Schemes[:i], s) {
			return fmt.Errorf("tern.json: mobile.schemes[%d] %q: given twice (mobile.scheme counts too)", i, s)
		}
	}
	for i, d := range c.Links {
		if !domainRe.MatchString(d) {
			return fmt.Errorf("tern.json: mobile.links[%d] %q: give a domain without https:// or a path, such as \"example.com\" or \"*.example.com\"", i, d)
		}
	}
	if c.BundleID != "" && !bundleIDRe.MatchString(c.BundleID) {
		return fmt.Errorf("tern.json: mobile.bundleId %q: use letters, digits, hyphens and dots, such as com.example.todos", c.BundleID)
	}
	if err := checkDeploymentTarget(c.IOS.DeploymentTarget); err != nil {
		return err
	}
	if err := c.Mac.check(); err != nil {
		return err
	}
	if !versionRe.MatchString(c.Version) {
		return fmt.Errorf("tern.json: mobile.version %q: use up to three numbers with dots, such as 1.2.3 (stores take no letters)", c.Version)
	}
	if !versionRe.MatchString(c.Build) {
		return fmt.Errorf("tern.json: mobile.build %q: use a number, such as 42", c.Build)
	}
	if c.Android.VersionCode < 0 {
		return fmt.Errorf("tern.json: mobile.android.versionCode %d: use a positive number", c.Android.VersionCode)
	}
	if c.Android.VersionCode == 0 && strings.Contains(c.Build, ".") {
		return fmt.Errorf("tern.json: mobile.build %q: Android's versionCode is one number; use one, or set mobile.android.versionCode", c.Build)
	}
	if id := c.Android.ApplicationID; id != "" && !javaIDRe.MatchString(id) {
		return fmt.Errorf("tern.json: mobile.android.applicationId %q: use parts of letters, digits and underscores, each starting with a letter, such as com.example.todos", id)
	}
	if id := c.ApplicationID(); id != "" && c.Android.ApplicationID == "" && !javaIDRe.MatchString(id) {
		return fmt.Errorf("tern.json: mobile.bundleId %q isn't an Android application ID (each part must start with a letter): set mobile.android.applicationId", c.BundleID)
	}
	switch c.Dir {
	case "", "ltr", "rtl", "auto":
	default:
		return fmt.Errorf("tern.json: mobile.dir %q: use ltr, rtl or auto", c.Dir)
	}
	switch c.Appearance {
	case "system", "dark", "light":
	default:
		return fmt.Errorf("tern.json: mobile.appearance %q: use system, dark or light", c.Appearance)
	}
	switch c.Navbar {
	case "visible", "inline", "hidden", "transparent":
	default:
		return fmt.Errorf("tern.json: mobile.navbar %q: use visible, inline, hidden or transparent", c.Navbar)
	}
	if c.Tint != "" && !tintRe.MatchString(c.Tint) {
		return fmt.Errorf("tern.json: mobile.tint %q: use a hex color such as #8b7cff", c.Tint)
	}
	switch c.Orientation {
	case "portrait", "landscape", "all":
	default:
		return fmt.Errorf("tern.json: mobile.orientation %q: use portrait, landscape or all", c.Orientation)
	}
	switch c.Android.ExactAlarms {
	case "schedule", "use", "none":
	default:
		return fmt.Errorf("tern.json: mobile.android.exactAlarms %q: use schedule, use or none", c.Android.ExactAlarms)
	}
	if c.Icon.Image != "" {
		if err := checkImage(filepath.Join(dir, c.Icon.Image), 1024); err != nil {
			return fmt.Errorf("tern.json: mobile.icon %q: %w", c.Icon.Image, err)
		}
	}
	for _, v := range c.Icon.variants() {
		if c.Icon.Image == "" {
			return fmt.Errorf("tern.json: mobile.icon.%s needs mobile.icon.image", v.key)
		}
		if err := checkImage(filepath.Join(dir, v.file), v.min); err != nil {
			return fmt.Errorf("tern.json: mobile.icon.%s %q: %w", v.key, v.file, err)
		}
	}
	if c.Icon.Background != "" && !colorRe.MatchString(c.Icon.Background) {
		return fmt.Errorf("tern.json: mobile.icon.background %q: use a color such as #ffffff", c.Icon.Background)
	}
	for key, col := range map[string]string{"background": c.Splash.Background, "darkBackground": c.Splash.DarkBackground} {
		if col != "" && !colorRe.MatchString(col) {
			return fmt.Errorf("tern.json: mobile.splash.%s %q: use a color such as #ffffff", key, col)
		}
	}
	if c.Splash.ImageWidth < 0 || c.Splash.ImageWidth > 1000 {
		return fmt.Errorf("tern.json: mobile.splash.imageWidth %v: use points between 1 and 1000", c.Splash.ImageWidth)
	}
	if c.Splash.Image != "" {
		if err := checkImage(filepath.Join(dir, c.Splash.Image), 0); err != nil {
			return fmt.Errorf("tern.json: mobile.splash.image %q: %w", c.Splash.Image, err)
		}
	}
	if c.Push.Enabled && c.Push.Environment != "development" && c.Push.Environment != "production" {
		return fmt.Errorf("tern.json: mobile.push.environment %q: use development or production", c.Push.Environment)
	}
	if c.Android.FCM != nil {
		if !c.Push.Enabled {
			return errors.New("tern.json: mobile.android.fcm needs mobile.push")
		}
		if err := c.Android.FCM.resolve(dir, c.ApplicationID()); err != nil {
			return err
		}
	}
	for name := range c.Permissions {
		if !identRe.MatchString(name) {
			return fmt.Errorf("tern.json: mobile.permissions: %q isn't a permission's name", name)
		}
	}
	for i, m := range c.Modules {
		if m == "" || !modRe.MatchString(m) || strings.HasPrefix(m, ".") || strings.HasPrefix(m, "/") {
			return fmt.Errorf("tern.json: mobile.modules[%d] %q: give a Go package's import path, such as example.com/app/native/battery", i, m)
		}
	}
	if err := c.checkBinaries(); err != nil {
		return err
	}
	for k := range c.IOS.Info {
		if why, ok := reservedInfo[k]; ok {
			return fmt.Errorf("tern.json: mobile.ios.info.%s: Tern sets it; %s", k, why)
		}
	}
	if err := checkPrivacyAPIs("tern.json: mobile.ios.privacy.accessedAPIs", c.IOS.Privacy.AccessedAPIs); err != nil {
		return err
	}
	for i, d := range c.IOS.Privacy.CollectedDataTypes {
		if _, ok := d["NSPrivacyCollectedDataType"].(string); !ok {
			return fmt.Errorf("tern.json: mobile.ios.privacy.collectedDataTypes[%d]: give NSPrivacyCollectedDataType, such as NSPrivacyCollectedDataTypeEmailAddress", i)
		}
	}
	for _, p := range c.Android.Permissions {
		if !permRe.MatchString(p) {
			return fmt.Errorf("tern.json: mobile.android.permissions: %q: give a permission's full name, such as android.permission.RECORD_AUDIO", p)
		}
	}
	for key, list := range map[string][]string{"manifest": c.Android.Manifest, "application": c.Android.Application} {
		for i, x := range list {
			if err := checkXML(x); err != nil {
				return fmt.Errorf("tern.json: mobile.android.%s[%d]: %w", key, i, err)
			}
		}
	}
	return nil
}

// MinIOS is the lowest iOS version Tern Native supports, and the default
// of mobile.ios.deploymentTarget. Android's is androidMinSDK. Raising
// either is announced ahead (docs/native/platforms.md, Supported
// versions).
const MinIOS = "17.0"

// checkDeploymentTarget checks mobile.ios.deploymentTarget: a version,
// and not below MinIOS, which the host needs.
func checkDeploymentTarget(v string) error {
	if !versionRe.MatchString(v) {
		return fmt.Errorf("tern.json: mobile.ios.deploymentTarget %q: use an iOS version, such as %s", v, MinIOS)
	}
	if compareVersions(v, MinIOS) < 0 {
		return fmt.Errorf("tern.json: mobile.ios.deploymentTarget %q: Tern Native needs iOS %s or newer; leave it out, or raise it", v, MinIOS)
	}
	return nil
}

// compareVersions compares dotted versions such as 17.0 and 17.4.1
// number by number: -1, 0 or 1.
func compareVersions(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(as), len(bs)) {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// reservedInfo are Info.plist keys Tern writes, and where to set them.
var reservedInfo = map[string]string{
	"CFBundleIdentifier":               "use mobile.bundleId",
	"CFBundleDisplayName":              "use mobile.name",
	"CFBundleShortVersionString":       "use mobile.version",
	"CFBundleVersion":                  "use mobile.build",
	"CFBundleExecutable":               "the build names the executable",
	"UILaunchScreen":                   "use mobile.splash",
	"UISupportedInterfaceOrientations": "use mobile.orientation",
	"UIApplicationSceneManifest":       "the host is the app's one scene",
	"TernSetup":                        "it names the app's TernSetup class",
	"TernModules":                      "it lists the app's native modules (mobile.modules)",
	"TernDevURL":                       "the dev host's",
	"TernPushEnvironment":              "use mobile.push",
	"TernMacWindowSize":                "use mobile.mac.windowSize",
	"TernMacMinWindowSize":             "use mobile.mac.minWindowSize",
	"LSApplicationCategoryType":        "use mobile.mac.category",
}

// checkXML reports whether s is one or more well-formed XML elements, with
// the android namespace.
func checkXML(s string) error {
	if !strings.HasPrefix(strings.TrimSpace(s), "<") {
		return fmt.Errorf("%q: give an XML element, such as <uses-feature android:name=\"android.hardware.camera\" />", s)
	}
	d := xml.NewDecoder(strings.NewReader(`<x xmlns:android="http://schemas.android.com/apk/res/android" xmlns:tools="http://schemas.android.com/tools">` + s + `</x>`))
	for {
		_, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%q: not well-formed XML: %w", s, err)
		}
	}
}

// Permission is a permission's reason, or false for none.
type Permission struct {
	Reason string
	Off    bool
}

// UnmarshalJSON reads a reason (a string) or false.
func (p *Permission) UnmarshalJSON(b []byte) error {
	switch s := strings.TrimSpace(string(b)); s {
	case "false":
		*p = Permission{Off: true}
		return nil
	case "true", "null":
		*p = Permission{}
		return nil
	}
	var r string
	if err := json.Unmarshal(b, &r); err != nil {
		return errors.New(`give a reason, such as "Shows your position on the map", or false`)
	}
	*p = Permission{Reason: strings.TrimSpace(r)}
	return nil
}

// Text is the reason to show: the app's, or the default.
func (p Permission) Text(def string) string {
	if p.Reason != "" {
		return p.Reason
	}
	return def
}

// The reasons apps give when tern.json gives none.
const (
	defaultLocationReason = "The app shows your location when you ask for it."
	defaultCameraReason   = "The app uses the camera when you ask it to take a photo or scan a code."
	// The microphone is opt-in: an <iframe allow="microphone"> page's
	// getUserMedia (docs/native/web-views.md).
	defaultMicrophoneReason = "The app records audio when you ask for it."
	// Photos is opt-in too: saveToPhotos (docs/native/device-apis.md).
	defaultPhotosReason = "The app saves photos and videos to your library when you ask it to."
	// iOS's notification prompt shows no reason; the default documents
	// the permission in tern.json.
	defaultNotificationsReason = "The app shows notifications you allow."
)

// builtinPermissions are what the web's device APIs ask for (ADR 0035,
// milestone 2). The photo pickers need none, nor Android's camera app.
var builtinPermissions = []module.Permission{
	{Name: "location", Reason: defaultLocationReason, IOS: "NSLocationWhenInUseUsageDescription",
		Android: []string{"android.permission.ACCESS_COARSE_LOCATION", "android.permission.ACCESS_FINE_LOCATION"}},
	{Name: "camera", Reason: defaultCameraReason, IOS: "NSCameraUsageDescription"},
	// Notification.requestPermission: Android 13's runtime permission;
	// iOS asks without a usage description.
	{Name: "notifications", Reason: defaultNotificationsReason, Android: []string{"android.permission.POST_NOTIFICATIONS"}},
	{Name: "microphone", Reason: defaultMicrophoneReason, IOS: "NSMicrophoneUsageDescription",
		Android: []string{"android.permission.RECORD_AUDIO", "android.permission.MODIFY_AUDIO_SETTINGS"}},
	// saveToPhotos: adding to Photos on iOS; Android 10's MediaStore needs
	// no permission.
	{Name: "photos", Reason: defaultPhotosReason, IOS: "NSPhotoLibraryAddUsageDescription"},
}

// optInPermissions are built-in permissions an app declares only when
// mobile.permissions names them; the others it declares unless they are
// false. Naming camera also declares Android's CAMERA, which an
// <iframe allow="camera"> page's getUserMedia needs (Android's camera app
// takes photos for <input capture> without it).
var optInPermissions = map[string]bool{"microphone": true, "photos": true}

// grant is a permission the app declares: its Info.plist key and reason,
// and its manifest permissions.
type grant struct {
	Name    string
	IOS     string
	Reason  string
	Android []string
}

// grants returns the permissions the app declares: the built-in ones and
// its modules', less those tern.json turns off (all of them in the dev
// host, which serves every app). An unknown name in mobile.permissions is
// an error that lists the known ones.
func (p *Project) grants() ([]grant, error) {
	all := append([]module.Permission(nil), builtinPermissions...)
	for _, m := range p.Modules {
		all = append(all, m.Describe.Permissions...)
	}
	known := map[string]bool{}
	var out []grant
	for _, perm := range all {
		if known[perm.Name] {
			continue // two modules ask for the same: one is enough
		}
		known[perm.Name] = true
		set, named := p.Config.Permissions[perm.Name]
		if set.Off && !p.Dev || optInPermissions[perm.Name] && !named && !p.Dev {
			continue
		}
		g := grant{Name: perm.Name, IOS: perm.IOS, Reason: set.Text(perm.Reason), Android: perm.Android}
		if perm.Name == "camera" && (named || p.Dev) {
			g.Android = append(g.Android[:len(g.Android):len(g.Android)], "android.permission.CAMERA")
		}
		out = append(out, g)
	}
	var unknown []string
	for name := range p.Config.Permissions {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		names := make([]string, 0, len(known))
		for n := range known {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("tern.json: mobile.permissions: no permission %s; the app's are %s (a module adds its own)",
			strings.Join(unknown, ", "), strings.Join(names, ", "))
	}
	return out, nil
}

// Tab is one of mobile.tabs.
type Tab struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
}

var (
	bundleIDRe = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	// schemeRe is a URL scheme an app may claim (mobile.scheme).
	schemeRe = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)
	// domainRe is a domain for mobile.links: a host name, or *. and one.
	domainRe = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$`)
	identRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// ApplicationID is the Android application ID: android.applicationId,
// or the bundle identifier with hyphens, which Java package names don't
// allow, as underscores.
func (c Config) ApplicationID() string {
	if c.Android.ApplicationID != "" {
		return c.Android.ApplicationID
	}
	return strings.ReplaceAll(c.BundleID, "-", "_")
}

// VersionCode is Android's versionCode: android.versionCode, or the build.
func (c Config) VersionCode() int {
	if c.Android.VersionCode > 0 {
		return c.Android.VersionCode
	}
	n, err := strconv.Atoi(c.Build)
	if err != nil || n <= 0 {
		return 1
	}
	return n
}

// ProjectName is the Xcode project's and the executable's name: the
// app's name without what Xcode doesn't take in a target's name.
func (c Config) ProjectName() string {
	var b strings.Builder
	for _, r := range c.Name {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "App"
	}
	s := b.String()
	if s[0] >= '0' && s[0] <= '9' {
		s = "App" + s
	}
	return s
}

// PropsJSON returns the props, "" when there are none.
func (c Config) PropsJSON() string {
	if len(c.Props) == 0 {
		return ""
	}
	return string(c.Props)
}

// reservedSchemes are schemes the system or the web has: an app that
// claimed one would take links that aren't its.
var reservedSchemes = map[string]bool{
	"http": true, "https": true, "file": true, "ftp": true, "mailto": true, "tel": true, "sms": true,
	"data": true, "javascript": true, "about": true, "content": true, "intent": true, "market": true,
}

// MacConfig is tern.json's mobile.mac: the Mac app's (Mac Catalyst).
type MacConfig struct {
	// WindowSize is the first window's width and height in points, the
	// first time the app opens; none is UIKit's 1024 by 768. macOS
	// remembers the size the user gives the window after that.
	WindowSize []float64 `json:"windowSize"`
	// MinWindowSize is the window's smallest size; none is 320 by 480.
	MinWindowSize []float64 `json:"minWindowSize"`
	// Category is the Mac App Store's category, LSApplicationCategoryType,
	// such as public.app-category.productivity.
	Category string `json:"category"`
	// Files is what the App Sandbox lets the app open of the user's
	// files (a -sandbox build): "read", "readwrite" (the default: files
	// the user picks, and saves) or "none".
	Files string `json:"files"`
}

// macCategoryRe is an LSApplicationCategoryType.
var macCategoryRe = regexp.MustCompile(`^public\.app-category\.[a-z-]+$`)

func (m MacConfig) check() error {
	for _, sz := range []struct {
		name string
		v    []float64
	}{{"windowSize", m.WindowSize}, {"minWindowSize", m.MinWindowSize}} {
		if sz.v != nil && (len(sz.v) != 2 || sz.v[0] < 200 || sz.v[1] < 200 || sz.v[0] > 10000 || sz.v[1] > 10000) {
			return fmt.Errorf("tern.json: mobile.mac.%s: give a width and a height in points, each 200 or more, such as [480, 720]", sz.name)
		}
	}
	if m.Category != "" && !macCategoryRe.MatchString(m.Category) {
		return fmt.Errorf("tern.json: mobile.mac.category %q: use an LSApplicationCategoryType, such as public.app-category.productivity", m.Category)
	}
	if len(m.WindowSize) == 2 && len(m.MinWindowSize) == 2 && (m.WindowSize[0] < m.MinWindowSize[0] || m.WindowSize[1] < m.MinWindowSize[1]) {
		return fmt.Errorf("tern.json: mobile.mac.windowSize %v is smaller than minWindowSize %v", m.WindowSize, m.MinWindowSize)
	}
	switch m.Files {
	case "", "read", "readwrite", "none":
	default:
		return fmt.Errorf("tern.json: mobile.mac.files %q: use read, readwrite or none", m.Files)
	}
	return nil
}

// sizeString is a size for Info.plist: "480x720".
func sizeString(v []float64) string {
	return strconv.FormatFloat(v[0], 'f', -1, 64) + "x" + strconv.FormatFloat(v[1], 'f', -1, 64)
}
