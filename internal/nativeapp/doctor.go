package nativeapp

import (
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
)

// tern native doctor: the store checklist. It flags what App Review and
// Google Play reject or warn about, before an upload: missing icons,
// usage descriptions, debug flags, plain HTTP, version numbers that
// didn't go up, required-reason APIs missing from the privacy manifest,
// and signing that isn't set up. tern native build -release runs the same
// checks and stops at errors.

// Levels of a finding.
const (
	LevelError   = "error"
	LevelWarning = "warning"
	LevelInfo    = "info"
)

// Finding is one thing the store checks found.
type Finding struct {
	// Level is error (the store rejects it), warning or info.
	Level string
	// Platform is ios, android or "" for both.
	Platform string
	// Rule names the check: icon, permissions, debug, ats, server,
	// version, privacy, push, encryption, signing, bundle-id.
	Rule    string
	Message string
}

func (f Finding) String() string {
	p := ""
	if f.Platform != "" {
		p = " " + f.Platform
	}
	return fmt.Sprintf("%s%s %s: %s", f.Level, p, f.Rule, f.Message)
}

// doctorEnv is what the checks know besides the project: the iOS export
// method and where the last store build is.
type doctorEnv struct {
	method string
	out    string
}

// storeChecks runs the checks on a project whose native files are
// generated (GenerateNative) in p.Dir.
func (p *Project) storeChecks(android, ios bool, env doctorEnv) []Finding {
	var out []Finding
	add := func(level, rule, format string, args ...any) {
		out = append(out, Finding{Level: level, Rule: rule, Message: fmt.Sprintf(format, args...)})
	}
	c := p.Config
	if strings.HasPrefix(c.BundleID, "com.example.") || strings.HasPrefix(c.ApplicationID(), "com.example.") {
		add(LevelError, "bundle-id", "%s: the stores don't take com.example identifiers; use a domain of yours (mobile.bundleId)", c.BundleID)
	}
	grants, err := p.grants()
	if err != nil {
		add(LevelError, "permissions", "%v", err)
	}
	used := apisUsed(p.AppDir)
	for _, name := range used {
		if c.Permissions[name].Off {
			add(LevelError, "permissions", "the app uses %s (%s), but mobile.permissions turns it off: the API fails, and on iOS a missing usage description ends the app",
				name, usageHint[name])
		}
	}
	if ios {
		out = append(out, p.iosChecks(grants, env)...)
	}
	if android {
		out = append(out, p.androidChecks(env)...)
	}
	if err := checkServer(p.AppDir, c); err != nil {
		add(LevelError, "server", "%v", err)
	}
	if strings.HasPrefix(c.Server, "http://") {
		add(LevelWarning, "ats", "mobile.server is plain HTTP (%s): a release build only reaches it on the local network (iOS's App Transport Security, Android's cleartext rule); use https", c.Server)
	}
	sort.SliceStable(out, func(i, j int) bool { return levelRank(out[i].Level) < levelRank(out[j].Level) })
	return out
}

func levelRank(l string) int {
	switch l {
	case LevelError:
		return 0
	case LevelWarning:
		return 1
	}
	return 2
}

// usageHint says what in the source shows a permission's use.
var usageHint = map[string]string{
	"location":      "navigator.geolocation",
	"camera":        "<input capture> or getUserMedia",
	"notifications": "Notification or pushManager",
}

// usagePatterns find the built-in permissions' APIs in the app's source.
var usagePatterns = map[string][]string{
	"location":      {"navigator.geolocation", "geolocation.getCurrentPosition", "geolocation.watchPosition"},
	"camera":        {"capture=", "capture>", "capture ", "getUserMedia"},
	"notifications": {"Notification.requestPermission", "new Notification(", "pushManager.subscribe", "notifications.schedule"},
}

// apisUsed returns the built-in permissions the app's source (src/) uses.
func apisUsed(appDir string) []string {
	found := map[string]bool{}
	_ = filepath.WalkDir(filepath.Join(appDir, "src"), func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // a missing src is no finding
		}
		if e.IsDir() {
			if e.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".svelte", ".js", ".ts":
		default:
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil //nolint:nilerr // unreadable files are skipped
		}
		s := string(b)
		for name, pats := range usagePatterns {
			for _, pat := range pats {
				if name == "camera" && strings.HasPrefix(pat, "capture") {
					// capture on an <input>, not a variable named capture.
					if !strings.Contains(s, "<input") || !strings.Contains(s, pat) {
						continue
					}
				} else if !strings.Contains(s, pat) {
					continue
				}
				found[name] = true
			}
		}
		return nil
	})
	var out []string
	for n := range found {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (p *Project) iosChecks(grants []grant, env doctorEnv) []Finding {
	var out []Finding
	add := func(level, rule, format string, args ...any) {
		out = append(out, Finding{Level: level, Platform: "ios", Rule: rule, Message: fmt.Sprintf(format, args...)})
	}
	c := p.Config
	// Icons: the App Store's 1024-pixel icon and the iPhone's sizes,
	// opaque.
	if c.Icon.Image == "" {
		add(LevelError, "icon", "no app icon (mobile.icon): App Store Connect refuses an upload without one")
	} else {
		set := filepath.Join(p.Dir, "Assets.xcassets", "AppIcon.appiconset")
		for _, s := range iosIcons {
			px := int(s.pt * float64(s.scale))
			file := filepath.Join(set, fmt.Sprintf("icon-%d.png", px))
			if err := checkIconFile(file, px, true); err != nil {
				add(LevelError, "icon", "%s %gpt@%dx: %v", s.idiom, s.pt, s.scale, err)
			}
		}
		// iOS 18's dark and tinted icons may be transparent.
		for _, v := range []struct{ appearance, file string }{{"dark", c.Icon.Dark}, {"tinted", c.Icon.Tinted}} {
			if v.file == "" {
				continue
			}
			if err := checkIconFile(filepath.Join(set, "icon-"+v.appearance+"-1024.png"), 1024, false); err != nil {
				add(LevelError, "icon", "%s icon (mobile.icon.%s): %v", v.appearance, v.appearance, err)
			}
		}
	}
	// Usage descriptions: every permission the app declares needs its
	// reason, and Apple asks for reasons that say what the app does.
	defaults := map[string]bool{defaultLocationReason: true, defaultCameraReason: true, defaultMicrophoneReason: true}
	for _, m := range p.Modules {
		for _, perm := range m.Describe.Permissions {
			if perm.Reason != "" {
				defaults[perm.Reason] = true
			}
		}
	}
	for _, g := range grants {
		if g.IOS == "" {
			continue
		}
		switch {
		case strings.TrimSpace(g.Reason) == "":
			add(LevelError, "permissions", "%s (%s) has no reason; iOS ends the app when it asks", g.Name, g.IOS)
		case defaults[g.Reason] && p.Config.Permissions[g.Name].Reason == "":
			add(LevelInfo, "permissions", "%s uses the default reason %q; App Review asks for one that says what the app does with it (mobile.permissions.%s)", g.Name, g.Reason, g.Name)
		}
	}
	for k, v := range c.IOS.Info {
		if strings.HasPrefix(k, "NS") && strings.HasSuffix(k, "UsageDescription") {
			if s, _ := v.(string); strings.TrimSpace(s) == "" {
				add(LevelError, "permissions", "mobile.ios.info.%s is empty; iOS ends the app when it asks", k)
			}
		}
	}
	for _, name := range []string{"location", "camera"} {
		if c.Permissions[name].Off {
			add(LevelWarning, "permissions", "mobile.permissions.%s is false, but Tern's iOS host links the API: App Store Connect may answer the upload with ITMS-90683 (missing purpose string)", name)
		}
	}
	// Debug and dev settings.
	info, err := p.info(true)
	if err == nil {
		if _, ok := info.vals["TernDevURL"]; ok {
			add(LevelError, "debug", "the Info.plist has the dev host's TernDevURL")
		}
		if ats, ok := info.vals["NSAppTransportSecurity"].(map[string]any); ok && ats["NSAllowsArbitraryLoads"] == true {
			add(LevelWarning, "ats", "NSAllowsArbitraryLoads turns App Transport Security off; App Review asks why (mobile.ios.info)")
		}
	}
	if _, ok := c.IOS.Info["ITSAppUsesNonExemptEncryption"]; !ok {
		add(LevelInfo, "encryption", "App Store Connect asks about encryption for each build; an app that only uses HTTPS is exempt: set mobile.ios.info.ITSAppUsesNonExemptEncryption to false")
	}
	// Push: store and ad hoc builds get APNs' production environment.
	if c.Push.Enabled && c.Push.Environment != "production" && env.method != "" && env.method != "debugging" {
		add(LevelError, "push", "mobile.push is APNs' development environment, but %s builds get production tokens: set mobile.push to {\"environment\": \"production\"}", env.method)
	}
	// The privacy manifest covers what the app's Swift and its modules'
	// glue use.
	declared := p.privacyAPIs()
	var dirs []string
	for _, s := range c.IOS.Sources {
		dirs = append(dirs, filepath.Join(p.AppDir, s))
	}
	for _, m := range p.Modules {
		if !slices.Contains(builtinModules, m.Import) {
			dirs = append(dirs, filepath.Join(m.Dir, "ios"))
		}
	}
	missing := map[string][]string{}
	for _, d := range dirs {
		_ = filepath.WalkDir(d, func(path string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() || (filepath.Ext(path) != ".swift" && filepath.Ext(path) != ".m") {
				return nil //nolint:nilerr // what can't be read isn't checked
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return nil //nolint:nilerr // as above
			}
			for _, cat := range privacyUses(string(b)) {
				if len(declared[cat]) == 0 {
					rel, _ := filepath.Rel(p.AppDir, path)
					missing[cat] = append(missing[cat], rel)
				}
			}
			return nil
		})
	}
	for _, cat := range sortedKeys(missing) {
		add(LevelError, "privacy", "%s uses %s, which the privacy manifest doesn't declare (ITMS-91053): add it with a reason to mobile.ios.privacy.accessedAPIs, or to the module's IOS.PrivacyAPIs",
			strings.Join(sortedStrings(missing[cat]), ", "), cat)
	}
	if c.IOS.Privacy.Tracking && len(c.IOS.Privacy.TrackingDomains) == 0 {
		add(LevelWarning, "privacy", "mobile.ios.privacy.tracking is true but lists no trackingDomains")
	}
	// The build number must go up from the last store build.
	if env.out != "" {
		es, _ := os.ReadDir(env.out)
		for _, e := range es {
			if filepath.Ext(e.Name()) != ".xcarchive" {
				continue
			}
			_, version, build, err := archiveInfo(filepath.Join(env.out, e.Name()))
			if err == nil && version == c.Version && !versionLess(build, c.Build) {
				add(LevelWarning, "version", "the last store build (%s) is %s (%s) too: App Store Connect takes each build number once per version; raise mobile.build",
					e.Name(), c.Version, build)
			}
		}
	}
	return out
}

func (p *Project) androidChecks(env doctorEnv) []Finding {
	var out []Finding
	add := func(level, rule, format string, args ...any) {
		out = append(out, Finding{Level: level, Platform: "android", Rule: rule, Message: fmt.Sprintf(format, args...)})
	}
	c := p.Config
	if c.Icon.Image == "" {
		add(LevelWarning, "icon", "no app icon (mobile.icon): the launcher shows Android's default")
	} else {
		for _, d := range androidDensities {
			px := int(48 * d.scale)
			if err := checkIconFile(filepath.Join(p.Dir, "res", "mipmap-"+d.name, "ic_launcher.png"), px, false); err != nil {
				add(LevelError, "icon", "mipmap-%s: %v", d.name, err)
			}
			if c.Icon.Monochrome != "" {
				if err := checkIconFile(filepath.Join(p.Dir, "res", "mipmap-"+d.name, "ic_launcher_monochrome.png"), int(108*d.scale), false); err != nil {
					add(LevelError, "icon", "mipmap-%s themed icon (mobile.icon.monochrome): %v", d.name, err)
				}
			}
		}
	}
	manifest, err := os.ReadFile(filepath.Join(p.Dir, "AndroidManifest.xml"))
	if err == nil {
		m := string(manifest)
		for _, bad := range []string{`android:debuggable="true"`, `android:testOnly="true"`} {
			if strings.Contains(m, bad) {
				add(LevelError, "debug", "the manifest has %s (mobile.android): Google Play refuses debuggable and test-only apps", bad)
			}
		}
		if strings.Contains(m, `TernDevURL`) {
			add(LevelError, "debug", "the manifest has the dev host's TernDevURL")
		}
	}
	if env.out != "" {
		es, _ := os.ReadDir(env.out)
		for _, e := range es {
			if filepath.Ext(e.Name()) != ".aab" {
				continue
			}
			b, err := ReadBundle(filepath.Join(env.out, e.Name()))
			if err == nil && b.VersionCode >= c.VersionCode() {
				add(LevelWarning, "version", "the last store build (%s) has versionCode %d; this one has %d: Google Play takes each versionCode once; raise mobile.build (or mobile.android.versionCode)",
					e.Name(), b.VersionCode, c.VersionCode())
			}
		}
	}
	return out
}

// checkIconFile checks a generated icon's size, and that it is opaque
// where iOS wants that.
func checkIconFile(file string, px int, opaqueOnly bool) error {
	f, err := os.Open(file)
	if err != nil {
		return fmt.Errorf("missing (%s)", filepath.Base(file))
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	if b := img.Bounds(); b.Dx() != px || b.Dy() != px {
		return fmt.Errorf("%d×%d pixels, not %d×%d", b.Dx(), b.Dy(), px, px)
	}
	if opaqueOnly && !opaque(img) {
		return fmt.Errorf("%s has transparency, which the App Store refuses", filepath.Base(file))
	}
	return nil
}

// DoctorOptions configure Doctor.
type DoctorOptions struct {
	AppDir string
	// IOS and Android pick the platforms; neither means both. Mac checks
	// the Mac app (-mac) instead.
	IOS, Android, Mac bool
	// Method is the iOS export method the app will be built for
	// (default app-store-connect).
	Method string
	// Lookup reads the signing settings (the environment and .env).
	Lookup func(string) (string, bool)
	Log    io.Writer
}

// Doctor runs the store checks on the app in a project of their own
// (.tern/native/doctor), and looks at signing: the upload key's settings
// and, on a Mac, the keychain's identities. It doesn't build.
func Doctor(o DoctorOptions) ([]Finding, error) {
	abs, err := filepath.Abs(o.AppDir)
	if err != nil {
		return nil, err
	}
	c, err := LoadConfig(abs)
	if err != nil {
		return nil, err
	}
	if !o.IOS && !o.Android {
		o.IOS, o.Android = true, true
	}
	method, err := ExportMethod(o.Method)
	if err != nil {
		return nil, err
	}
	var out []Finding
	if c.BundleID == "" {
		out = append(out, Finding{Level: LevelError, Rule: "bundle-id", Message: "tern.json has no mobile.bundleId"})
		return out, nil
	}
	root := filepath.Join(abs, ".tern", "native", "doctor")
	p := &Project{Dir: root, Config: c, AppDir: abs}
	if p.Tern, p.Mobile, p.GoVersion, err = ResolveTern(abs); err != nil {
		return nil, err
	}
	tools := &Tools{Log: o.Log}
	if err := tools.describeOnly(p, abs); err != nil {
		return nil, err
	}
	if o.Mac {
		q := *p
		q.Dir, q.Mac, q.MacSign = filepath.Join(root, "macos"), true, &MacSign{Mode: "developer-id"}
		if err := os.MkdirAll(q.Dir, 0o755); err != nil {
			return nil, err
		}
		if err := q.GenerateNative(); err != nil {
			return nil, err
		}
		out = q.macChecks(apisUsed(abs))
		if runtime.GOOS == "darwin" {
			out = append(out, macSigningFindings()...)
		}
		sort.SliceStable(out, func(i, j int) bool { return levelRank(out[i].Level) < levelRank(out[j].Level) })
		return out, nil
	}
	for _, plat := range []struct {
		on      bool
		android bool
		dir     string
		out     string
	}{
		{o.IOS, false, "ios", filepath.Join(abs, "dist", "ios", "release")},
		{o.Android, true, "android", filepath.Join(abs, "dist", "android", "release")},
	} {
		if !plat.on {
			continue
		}
		q := *p
		q.Dir, q.Android = filepath.Join(root, plat.dir), plat.android
		if err := os.MkdirAll(q.Dir, 0o755); err != nil {
			return nil, err
		}
		if err := q.GenerateNative(); err != nil {
			return nil, err
		}
		m := ""
		if !plat.android {
			m = method
		}
		out = append(out, q.storeChecks(plat.android, !plat.android, doctorEnv{method: m, out: plat.out})...)
	}
	// Both platforms' checks report what is shared; once is enough.
	out = dedupe(out)
	if o.Android && o.Lookup != nil {
		if _, err := LoadAndroidSigning(o.Lookup, "", ""); err != nil {
			out = append(out, Finding{Level: LevelWarning, Platform: "android", Rule: "signing", Message: err.Error()})
		}
	}
	if o.IOS && runtime.GOOS == "darwin" {
		out = append(out, iosSigningFindings(c, method)...)
	}
	sort.SliceStable(out, func(i, j int) bool { return levelRank(out[i].Level) < levelRank(out[j].Level) })
	return out, nil
}

// macChecks are the Mac app's checks (tern native doctor -mac), on a
// project generated for a signed Mac build: the icon's Mac sizes, the
// store's category, and what the App Sandbox lets the app do.
func (p *Project) macChecks(used []string) []Finding {
	var out []Finding
	add := func(level, rule, format string, args ...any) {
		out = append(out, Finding{Level: level, Platform: "mac", Rule: rule, Message: fmt.Sprintf(format, args...)})
	}
	c := p.Config
	if c.Icon.Image == "" {
		add(LevelError, "icon", "no app icon (mobile.icon): the Mac shows a blank one in the Dock and Finder")
	} else {
		set := filepath.Join(p.Dir, "Assets.xcassets", "AppIcon.appiconset")
		for _, pt := range macIcons {
			for _, scale := range []int{1, 2} {
				px := int(pt) * scale
				if err := checkIconFile(filepath.Join(set, fmt.Sprintf("mac-%d.png", px)), px, false); err != nil {
					add(LevelError, "icon", "mac %gpt@%dx: %v", pt, scale, err)
				}
			}
		}
	}
	if c.Mac.Category == "" {
		add(LevelWarning, "category", "no mobile.mac.category: the Mac App Store needs one (LSApplicationCategoryType, such as public.app-category.productivity), and Finder sorts apps by it")
	}
	if len(c.Mac.WindowSize) == 0 {
		add(LevelInfo, "window", "no mobile.mac.windowSize: the first window is UIKit's 1024 by 768 points")
	}
	grants, _ := p.grants()
	es := p.macEntitlements(grants)
	var names []string
	for _, e := range es {
		names = append(names, strings.TrimPrefix(e.key, "com.apple.security."))
	}
	add(LevelInfo, "sandbox", "a signed build (-sign) runs in the App Sandbox with %s", strings.Join(names, ", "))
	if c.Mac.Files == "none" && fileInputs(p.AppDir) {
		add(LevelWarning, "sandbox", "the app has a file input, but mobile.mac.files is none: the sandbox doesn't let it read what the user picks")
	}
	if c.Push.Enabled {
		add(LevelWarning, "push", "push (mobile.push) reaches a Mac build only with -sign development -allow-provisioning-updates: the entitlement needs a provisioning profile")
	}
	for _, name := range used {
		if c.Permissions[name].Off {
			add(LevelWarning, "sandbox", "the app uses %s, but mobile.permissions turns it off: the sandbox doesn't allow it", name)
		}
	}
	if len(c.Links) > 0 {
		add(LevelWarning, "links", "universal links and passkeys (mobile.links) reach a Mac build only with -sign development -allow-provisioning-updates: associated domains need a provisioning profile")
	}
	return out
}

// fileInputs reports whether the app's source has a file input.
func fileInputs(appDir string) bool {
	found := false
	_ = filepath.WalkDir(filepath.Join(appDir, "src"), func(path string, e fs.DirEntry, err error) error {
		if err != nil || found {
			return nil //nolint:nilerr // a missing src is no finding
		}
		if e.IsDir() {
			if e.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".svelte" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(b), `type="file"`) {
			found = true
		}
		return nil
	})
	return found
}

// macSigningFindings say which signed Mac builds the keychain's
// certificates allow.
func macSigningFindings() []Finding {
	ids, err := Identities()
	if err != nil {
		return []Finding{{Level: LevelWarning, Platform: "mac", Rule: "signing", Message: err.Error()}}
	}
	has := map[string]bool{}
	for _, i := range ids {
		if i.Kind() == "development" || strings.HasPrefix(i.Name, "Developer ID Application:") {
			has[i.Kind()] = true
		}
	}
	var out []Finding
	for _, m := range []struct{ kind, mode, what string }{
		{"development", "development", "an Apple Development"},
		{"developer-id", "developer-id", "a Developer ID Application"},
	} {
		if has[m.kind] {
			out = append(out, Finding{Level: LevelInfo, Platform: "mac", Rule: "signing", Message: fmt.Sprintf("-sign %s: the keychain has %s certificate", m.mode, m.what)})
		} else {
			out = append(out, Finding{Level: LevelWarning, Platform: "mac", Rule: "signing", Message: fmt.Sprintf("-sign %s needs %s certificate; the keychain has none (Xcode → Settings → Accounts → Manage Certificates)", m.mode, m.what)})
		}
	}
	return out
}

func dedupe(in []Finding) []Finding {
	seen := map[string]bool{}
	var out []Finding
	for _, f := range in {
		k := f.Level + f.Platform + f.Rule + f.Message
		if !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	return out
}

// iosSigningFindings say whether the keychain has a certificate for the
// method and the team.
func iosSigningFindings(c Config, method string) []Finding {
	ids, err := Identities()
	if err != nil {
		return []Finding{{Level: LevelWarning, Platform: "ios", Rule: "signing", Message: err.Error()}}
	}
	want := "development"
	if distribution(method) {
		want = "distribution"
	}
	var names []string
	for _, i := range ids {
		if i.Kind() == want && (c.IOS.Team == "" || i.Team == c.IOS.Team) {
			return nil
		}
		names = append(names, i.String())
	}
	have := "none"
	if len(names) > 0 {
		have = strings.Join(names, "; ")
	}
	team := ""
	if c.IOS.Team != "" {
		team = " of team " + c.IOS.Team
	}
	return []Finding{{Level: LevelWarning, Platform: "ios", Rule: "signing",
		Message: fmt.Sprintf("no %s certificate%s in the keychain for %s builds (the keychain has: %s)", want, team, method, have)}}
}

// describeOnly writes the generated module with only the modules'
// describe program, completes go.sum and describes the modules: what the
// checks need of them, without the app's bundle.
func (t *Tools) describeOnly(p *Project, appDir string) error {
	ms, err := ResolveModules(appDir, p.Config)
	if err != nil {
		return err
	}
	p.Modules = ms
	if err := os.MkdirAll(filepath.Join(p.Dir, "describe"), 0o755); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(p.Dir, bindPkg))
	if err := writeIfChanged(filepath.Join(p.Dir, "go.mod"), []byte(p.goMod())); err != nil {
		return err
	}
	if err := writeIfChanged(filepath.Join(p.Dir, "describe", "main.go"), p.describeMain()); err != nil {
		return err
	}
	if err := t.Tidy(p, filepath.Join(appDir, "go.sum")); err != nil {
		return err
	}
	return t.DescribeModules(p)
}
