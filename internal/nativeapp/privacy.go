package nativeapp

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The privacy manifest (PrivacyInfo.xcprivacy): since May 2024 the App
// Store rejects apps that use a "required reason" API without declaring
// it with one of Apple's reasons. Every build of an app gets one: what
// Tern itself uses, what the app's modules declare (module.IOS.PrivacyAPIs)
// and tern.json's mobile.ios.privacy.

// ternPrivacyAPIs are the required-reason APIs every Tern app uses, with
// the reasons that fit:
//
//   - UserDefaults (CA92.1, the app's own defaults): the host reads its
//     launch arguments and keeps the push subscription and pending
//     notification taps there.
//   - File timestamps (C617.1, files in the app's container): the host
//     reads the modification date of files the user picked, which it has
//     copied into the app's cache, for File.lastModified; Go's os.Stat
//     reads timestamps of the app's own files (localStorage, cookies).
//   - System boot time (35F9.1, time between events in the app): Go's
//     runtime measures time with mach_absolute_time, for timers and
//     performance.now.
var ternPrivacyAPIs = map[string][]string{
	"NSPrivacyAccessedAPICategoryUserDefaults":   {"CA92.1"},
	"NSPrivacyAccessedAPICategoryFileTimestamp":  {"C617.1"},
	"NSPrivacyAccessedAPICategorySystemBootTime": {"35F9.1"},
}

// Privacy is tern.json's mobile.ios.privacy: what the app adds to its
// privacy manifest.
type Privacy struct {
	// Tracking says the app tracks users as Apple defines it (App
	// Tracking Transparency); TrackingDomains are the domains it tracks
	// through.
	Tracking        bool     `json:"tracking"`
	TrackingDomains []string `json:"trackingDomains"`
	// AccessedAPIs are required-reason APIs the app's own Swift uses:
	// category to reasons, as in the manifest.
	AccessedAPIs map[string][]string `json:"accessedAPIs"`
	// CollectedDataTypes are NSPrivacyCollectedDataTypes' entries, as
	// JSON objects with the manifest's keys.
	CollectedDataTypes []map[string]any `json:"collectedDataTypes"`
}

var (
	privacyCategoryRe = regexp.MustCompile(`^NSPrivacyAccessedAPICategory[A-Za-z]+$`)
	privacyReasonRe   = regexp.MustCompile(`^[0-9A-F]{4}\.[0-9]$`)
)

// checkPrivacyAPIs checks categories and reasons; where names the key.
func checkPrivacyAPIs(where string, apis map[string][]string) error {
	for cat, reasons := range apis {
		if !privacyCategoryRe.MatchString(cat) {
			return fmt.Errorf("%s: %q isn't a required-reason API category, such as NSPrivacyAccessedAPICategoryDiskSpace", where, cat)
		}
		if len(reasons) == 0 {
			return fmt.Errorf("%s.%s: give at least one reason, such as E174.1", where, cat)
		}
		for _, r := range reasons {
			if !privacyReasonRe.MatchString(r) {
				return fmt.Errorf("%s.%s: %q isn't one of Apple's reason codes, such as CA92.1", where, cat, r)
			}
		}
	}
	return nil
}

// privacyAPIs merges Tern's, the modules' and the app's required-reason
// APIs: category to sorted reasons.
func (p *Project) privacyAPIs() map[string][]string {
	all := map[string][]string{}
	add := func(m map[string][]string) {
		for cat, rs := range m {
			all[cat] = sortedStrings(append(all[cat], rs...))
		}
	}
	add(ternPrivacyAPIs)
	for _, m := range p.Modules {
		add(m.Describe.IOS.PrivacyAPIs)
	}
	add(p.Config.IOS.Privacy.AccessedAPIs)
	return all
}

// privacyManifest is PrivacyInfo.xcprivacy.
func (p *Project) privacyManifest() ([]byte, error) {
	pr := p.Config.IOS.Privacy
	apis := p.privacyAPIs()
	cats := make([]string, 0, len(apis))
	for c := range apis {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	types := []any{}
	for _, c := range cats {
		reasons := make([]any, len(apis[c]))
		for i, r := range apis[c] {
			reasons[i] = r
		}
		types = append(types, orderedPlist("NSPrivacyAccessedAPIType", c, "NSPrivacyAccessedAPITypeReasons", reasons))
	}
	domains := []any{}
	for _, d := range pr.TrackingDomains {
		domains = append(domains, d)
	}
	collected := []any{}
	for _, c := range pr.CollectedDataTypes {
		collected = append(collected, jsonToPlist(c))
	}
	return encodePlist(orderedPlist(
		"NSPrivacyTracking", pr.Tracking,
		"NSPrivacyTrackingDomains", domains,
		"NSPrivacyCollectedDataTypes", collected,
		"NSPrivacyAccessedAPITypes", types,
	))
}

// jsonToPlist turns a JSON value (as encoding/json decodes it) into a
// plist value: whole numbers become integers.
func jsonToPlist(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, e := range x {
			m[k] = jsonToPlist(e)
		}
		return m
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = jsonToPlist(e)
		}
		return out
	case float64:
		if x == float64(int(x)) {
			return int(x)
		}
		return x
	case nil:
		return ""
	}
	return v
}

// privacyUsage are code patterns that use a required-reason API, by
// category, for tern native doctor's look at the app's own Swift and its
// modules' glue.
var privacyUsage = map[string][]string{
	"NSPrivacyAccessedAPICategoryUserDefaults":    {"UserDefaults", "NSUserDefaults"},
	"NSPrivacyAccessedAPICategoryFileTimestamp":   {"creationDate", "modificationDate", "contentModificationDate", "fileModificationDate", "getattrlist(", "fstat(", "lstat("},
	"NSPrivacyAccessedAPICategorySystemBootTime":  {"systemUptime", "mach_absolute_time"},
	"NSPrivacyAccessedAPICategoryDiskSpace":       {"volumeAvailableCapacity", "systemFreeSize", "systemSize", "statfs(", "statvfs("},
	"NSPrivacyAccessedAPICategoryActiveKeyboards": {"activeInputModes"},
}

// privacyUses returns the categories src uses.
func privacyUses(src string) []string {
	var out []string
	for cat, pats := range privacyUsage {
		for _, p := range pats {
			if strings.Contains(src, p) {
				out = append(out, cat)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}
