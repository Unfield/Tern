// Package nativeapp is what tern native runs (experimental): it builds a
// Tern Native app for iOS or Android (tern native build) and runs it in
// the dev host with hot reload (tern native dev). See docs/native.md.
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
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Config is the "mobile" section of tern.json.
type Config struct {
	// Name is the app's name on the home screen. Default: the
	// directory's name.
	Name string `json:"name"`
	// BundleID is the app's bundle identifier, such as
	// com.example.todos. tern native build needs it.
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
	// Version is the version users see (CFBundleShortVersionString).
	// Default: 1.0.
	Version string `json:"version"`
	// Build is the build number (CFBundleVersion). Default: 1.
	Build string `json:"build"`
	// Tabs, for an app with pages, make it a tab bar: each tab is a
	// stack of screens that starts at Path, shown as Title with the SF
	// Symbol Icon. The native build passes them to the router.
	Tabs []Tab `json:"tabs"`
	// Permissions are the reasons the app gives when it asks the user
	// for access, which iOS shows in its prompt (the Info.plist's usage
	// descriptions). Each has a default; false leaves the permission out
	// (Android's manifest, iOS's usage description), and the API then
	// fails with a permission error.
	Permissions Permissions `json:"permissions"`
	IOS         struct {
		// DeploymentTarget is the lowest iOS version. Default: 17.0.
		DeploymentTarget string `json:"deploymentTarget"`
		// Team is the Apple developer team that signs builds for devices;
		// -team overrides it.
		Team string `json:"team"`
		// Sources are Swift files or folders of the app's own, relative to
		// the app. A class TernSetup (TernAppSetup) in them may set up
		// the host.
		Sources []string `json:"sources"`
	} `json:"ios"`
	Android struct {
		// Sources are Java files or folders of the app's own, relative
		// to the app. A class TernSetup in no package that implements
		// land.tern.host.TernAppSetup may set up the host.
		Sources []string `json:"sources"`
	} `json:"android"`
}

// LoadConfig reads the mobile section of root's tern.json; a missing
// file or section is the defaults.
func LoadConfig(root string) (Config, error) {
	var file struct {
		Mobile *Config `json:"mobile"`
	}
	var c Config
	b, err := os.ReadFile(filepath.Join(root, "tern.json"))
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return c, err
	default:
		if err := json.Unmarshal(b, &file); err != nil {
			return c, fmt.Errorf("tern.json: %w", err)
		}
		if file.Mobile != nil {
			c = *file.Mobile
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
		c.IOS.DeploymentTarget = "17.0"
	}
	if len(c.Props) > 0 && !json.Valid(c.Props) {
		return c, errors.New("tern.json: mobile.props is not valid JSON")
	}
	if c.Server != "" {
		u, err := url.Parse(c.Server)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return c, fmt.Errorf("tern.json: mobile.server %q: use an http or https URL, such as https://example.com", c.Server)
		}
		c.Server = strings.TrimRight(c.Server, "/")
	}
	for i, t := range c.Tabs {
		if !strings.HasPrefix(t.Path, "/") || t.Title == "" {
			return c, fmt.Errorf(`tern.json: mobile.tabs[%d]: give a "path" that starts with / and a "title", such as {"path": "/", "title": "Home", "icon": "house"}`, i)
		}
	}
	if c.BundleID != "" && !bundleIDRe.MatchString(c.BundleID) {
		return c, fmt.Errorf("tern.json: mobile.bundleId %q: use letters, digits, hyphens and dots, such as com.example.todos", c.BundleID)
	}
	return c, nil
}

// Permissions are mobile.permissions: what the device APIs ask for.
type Permissions struct {
	// Location is for navigator.geolocation (iOS's
	// NSLocationWhenInUseUsageDescription; Android's fine and coarse
	// location).
	Location Permission `json:"location"`
	// Camera is for <input type="file" capture> (iOS's
	// NSCameraUsageDescription; Android's camera app needs none).
	Camera Permission `json:"camera"`
}

// The reasons apps give when tern.json gives none.
const (
	defaultLocationReason = "The app shows your location when you ask for it."
	defaultCameraReason   = "The app takes photos when you ask for it."
)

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

// Tab is one of mobile.tabs.
type Tab struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
}

var bundleIDRe = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)

// ApplicationID is the Android application ID: the bundle identifier,
// with hyphens, which Java package names don't allow, as underscores.
func (c Config) ApplicationID() string { return strings.ReplaceAll(c.BundleID, "-", "_") }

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
