// Package nativeapp is what tern native runs (experimental): it builds a
// Tern Native app for iOS (tern native build) and runs it in the dev host
// with hot reload (tern native dev). See docs/native.md.
//
// A release build bundles the app's native entry with Vite, compiles the
// bundle to Go, generates a Go module with the app's gomobile package
// (ternnative) and an XcodeGen project around Tern's Swift host, and runs
// gomobile bind, XcodeGen and xcodebuild. The dev host is the same app
// without a bundle: it runs the bundle in QuickJS (package mobile/dev),
// fetched from tern native dev's server, so it is built once per machine
// and serves every app.
package nativeapp

import (
	"encoding/json"
	"errors"
	"fmt"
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
	// src/native.js.
	Entry string `json:"entry"`
	// Props are the root component's props, as JSON.
	Props json.RawMessage `json:"props"`
	// Version is the version users see (CFBundleShortVersionString).
	// Default: 1.0.
	Version string `json:"version"`
	// Build is the build number (CFBundleVersion). Default: 1.
	Build string `json:"build"`
	IOS   struct {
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
	if c.Entry == "" {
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
	if c.BundleID != "" && !bundleIDRe.MatchString(c.BundleID) {
		return c, fmt.Errorf("tern.json: mobile.bundleId %q: use letters, digits, hyphens and dots, such as com.example.todos", c.BundleID)
	}
	return c, nil
}

var bundleIDRe = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)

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
