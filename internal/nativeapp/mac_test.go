package nativeapp

import (
	"image"
	"image/color"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestMacProject: a Mac Catalyst build's project has the Mac idiom and
// none of what a run-locally signature can't carry; the iOS project is
// unchanged.
func TestMacProject(t *testing.T) {
	p := testProject(t, false)
	p.Config.Links = []string{"example.com"}
	p.Config.Push.ServiceExtension = true
	ios, err := p.projectYML(false, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`TARGETED_DEVICE_FAMILY: "1"`, "aps-environment:", "associated-domains:", "NotificationService:"} {
		if !strings.Contains(ios, want) {
			t.Errorf("iOS project.yml lacks %s", want)
		}
	}
	if strings.Contains(ios, "MACCATALYST") {
		t.Errorf("iOS project.yml builds for Mac Catalyst:\n%s", ios)
	}
	p.Mac = true
	mac, err := p.projectYML(false, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`TARGETED_DEVICE_FAMILY: "1,2,6"`, "SUPPORTS_MACCATALYST: YES", "SUPPORTS_MAC_DESIGNED_FOR_IPHONE_IPAD: NO",
		"DERIVE_MACCATALYST_PRODUCT_BUNDLE_IDENTIFIER: NO", `PRODUCT_BUNDLE_IDENTIFIER: "com.example.todos"`} {
		if !strings.Contains(mac, want) {
			t.Errorf("Mac project.yml lacks %s:\n%s", want, mac)
		}
	}
	for _, bad := range []string{"aps-environment:", "associated-domains:", "  NotificationService:", "- target: NotificationService", "entitlements:"} {
		if strings.Contains(mac, bad) {
			t.Errorf("Mac project.yml has %s, which a run-locally signature can't carry:\n%s", bad, mac)
		}
	}
}

// TestMacTarget: -mac's gomobile target, xcodebuild arguments, output
// and which flags it goes with.
func TestMacTarget(t *testing.T) {
	mac := Target{Mac: true}
	p := &Project{Dir: "/w", Config: Config{}}
	p.Config.IOS.DeploymentTarget = "17.0"
	got := strings.Join(bindArgs(p, mac), " ")
	if want := "bind -target maccatalyst/" + runtime.GOARCH + " -iosversion 17.0 -o " + filepath.Join("/w", "Ternnative.xcframework") + " ./" + bindPkg; got != want {
		t.Errorf("bind: %s\nwant %s", got, want)
	}
	if got := strings.Join(bindArgs(p, Target{}), " "); strings.Contains(got, "-iosversion") || !strings.Contains(got, "-target iossimulator/") {
		t.Errorf("Simulator bind: %s", got)
	}

	args := xcodeArgs("/w", mac)
	if slices.Contains(args, "-sdk") {
		t.Errorf("Mac Catalyst picks its SDK by destination, not -sdk: %v", args)
	}
	for _, want := range []string{"generic/platform=macOS,variant=Mac Catalyst", "CODE_SIGN_IDENTITY=-", "ARCHS=" + xcodeArch(), "build"} {
		if !slices.Contains(args, want) {
			t.Errorf("Mac xcodebuild lacks %s: %v", want, args)
		}
	}
	sim := xcodeArgs("/w", Target{})
	if i := slices.Index(sim, "-sdk"); i < 0 || sim[i+1] != "iphonesimulator" || !slices.Contains(sim, "generic/platform=iOS Simulator") {
		t.Errorf("Simulator xcodebuild: %v", sim)
	}
	dev := xcodeArgs("/w", Target{Device: true, Team: "ABCDE12345"})
	if i := slices.Index(dev, "-sdk"); i < 0 || dev[i+1] != "iphoneos" || !slices.Contains(dev, "DEVELOPMENT_TEAM=ABCDE12345") {
		t.Errorf("device xcodebuild: %v", dev)
	}

	if mac.sdk() != "maccatalyst" || mac.variant() != "maccatalyst" || (Target{Device: true}).variant() != "" || (Target{}).variant() != "simulator" {
		t.Errorf("sdk %q, variants %q %q %q", mac.sdk(), mac.variant(), Target{Device: true}.variant(), Target{}.variant())
	}
	if got := defaultOut("/app", mac); got != filepath.Join("/app", "dist", "macos") {
		t.Errorf("Mac output: %s", got)
	}
	if got := defaultOut("/app", Target{}); got != filepath.Join("/app", "dist", "ios", "iphonesimulator") {
		t.Errorf("Simulator output: %s", got)
	}

	for _, c := range []struct {
		t       Target
		release bool
		err     string
	}{
		{Target{Mac: true}, false, ""},
		{Target{Mac: true, Device: true}, false, "one platform"},
		{Target{Mac: true, Android: true}, false, "one platform"},
		{Target{Device: true, Android: true}, false, "one platform"},
		{Target{Mac: true}, true, "App Store build"},
		{Target{Mac: true, MacSign: &MacSign{Mode: "developer-id"}}, false, ""},
		{Target{MacSign: &MacSign{Mode: "developer-id"}}, false, "add -mac"},
		{Target{Mac: true, MacSign: &MacSign{Mode: "store"}}, false, "development or developer-id"},
		{Target{Mac: true, MacSign: &MacSign{Mode: "development", NotaryProfile: "n"}}, false, "add -sign developer-id"},
		{Target{Mac: true, MacSign: &MacSign{Mode: "developer-id", ProvisioningUpdates: true}}, false, "goes with -sign development"},
		{Target{Android: true}, true, ""},
	} {
		err := checkTarget(c.t, c.release)
		if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
			t.Errorf("checkTarget(%+v, %v) = %v, want %q", c.t, c.release, err, c.err)
		}
	}
}

// fakeIDs are a keychain's identities (made up).
var fakeIDs = []Identity{
	{Hash: strings.Repeat("A", 40), Name: "Apple Development: Jane Doe (QWERTY1234)", Team: "TEAM000001"},
	{Hash: strings.Repeat("B", 40), Name: "Developer ID Application: Jane Doe (TEAM000001)", Team: "TEAM000001"},
	{Hash: strings.Repeat("C", 40), Name: "Developer ID Installer: Jane Doe (TEAM000001)", Team: "TEAM000001"},
	{Hash: strings.Repeat("D", 40), Name: "Apple Distribution: Jane Doe (TEAM000001)", Team: "TEAM000001"},
}

// TestMacSign: a signed Mac build finds its certificate and team in the
// keychain and signs with them, with the hardened runtime for Developer
// ID; a secure timestamp only when it is notarized.
func TestMacSign(t *testing.T) {
	s := &MacSign{Mode: "developer-id"}
	if err := s.resolve(fakeIDs); err != nil {
		t.Fatal(err)
	}
	args := s.xcodeSettings()
	for _, want := range []string{"CODE_SIGN_IDENTITY=" + strings.Repeat("B", 40), "DEVELOPMENT_TEAM=TEAM000001", "CODE_SIGN_STYLE=Manual",
		"ENABLE_HARDENED_RUNTIME=YES", "OTHER_CODE_SIGN_FLAGS=--timestamp=none", "CODE_SIGN_INJECT_BASE_ENTITLEMENTS=NO"} {
		if !slices.Contains(args, want) {
			t.Errorf("Developer ID settings lack %s: %v", want, args)
		}
	}
	s.NotaryProfile = "tern-notary"
	if !slices.Contains(s.xcodeSettings(), "OTHER_CODE_SIGN_FLAGS=--timestamp") {
		t.Errorf("a notarized build needs a secure timestamp: %v", s.xcodeSettings())
	}
	if got := strings.Join(notarizeArgs("/out/Todos.zip", "tern-notary"), " "); got != "notarytool submit /out/Todos.zip --keychain-profile tern-notary --wait" {
		t.Errorf("notarytool: %s", got)
	}

	d := &MacSign{Mode: "development"}
	if err := d.resolve(fakeIDs); err != nil {
		t.Fatal(err)
	}
	if args := d.xcodeSettings(); !slices.Contains(args, "CODE_SIGN_IDENTITY="+strings.Repeat("A", 40)) || slices.Contains(args, "-allowProvisioningUpdates") || slices.Contains(args, "ENABLE_HARDENED_RUNTIME=YES") {
		t.Errorf("development settings: %v", args)
	}
	d.ProvisioningUpdates = true
	if args := d.xcodeSettings(); !slices.Contains(args, "-allowProvisioningUpdates") || !slices.Contains(args, "CODE_SIGN_STYLE=Automatic") {
		t.Errorf("development settings with profile updates: %v", args)
	}

	for _, c := range []struct {
		s   MacSign
		ids []Identity
		err string
	}{
		{MacSign{Mode: "developer-id"}, fakeIDs[:1], "needs a Developer ID Application certificate"},
		{MacSign{Mode: "developer-id", Identity: "nope"}, fakeIDs, `named "nope"`},
		{MacSign{Mode: "developer-id", Team: "OTHER00001"}, fakeIDs, "needs a Developer ID"},
		{MacSign{Mode: "development"}, append([]Identity{{Hash: strings.Repeat("E", 40), Name: "Apple Development: Jane Doe (OTHER)", Team: "TEAM000002"}}, fakeIDs...), "name one with -identity or -team"},
		{MacSign{Mode: "development", Team: "TEAM000001"}, append([]Identity{{Hash: strings.Repeat("E", 40), Name: "Apple Development: Jane Doe (OTHER)", Team: "TEAM000002"}}, fakeIDs...), ""},
		{MacSign{Mode: "developer-id", Identity: strings.ToLower(strings.Repeat("B", 40))}, fakeIDs, ""},
	} {
		err := c.s.resolve(c.ids)
		if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
			t.Errorf("resolve(%+v) = %v, want %q", c.s, err, c.err)
		}
	}
}

// TestMacEntitlements: a signed Mac build is sandboxed, with the network,
// the files the user picks (mobile.mac.files) and the devices the app
// uses; push and associated domains only with a profile.
func TestMacEntitlements(t *testing.T) {
	p := testProject(t, false)
	p.Mac = true
	p.Config.Links = []string{"example.com"}
	p.MacSign = &MacSign{Mode: "developer-id"}
	yml, err := p.projectYML(true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"entitlements:", "com.apple.security.app-sandbox: true", "com.apple.security.network.client: true",
		"com.apple.security.files.user-selected.read-write: true", "com.apple.security.personal-information.location: true"} {
		if !strings.Contains(yml, want) {
			t.Errorf("signed Mac project.yml lacks %s:\n%s", want, yml)
		}
	}
	// mobile.permissions turns the camera off.
	for _, bad := range []string{"device.camera", "aps-environment", "associated-domains"} {
		if strings.Contains(yml, bad) {
			t.Errorf("signed Mac project.yml has %s:\n%s", bad, yml)
		}
	}
	p.Config.Mac.Files = "read"
	p.MacSign = &MacSign{Mode: "development", ProvisioningUpdates: true}
	yml, err = p.projectYML(true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"files.user-selected.read-only: true", "com.apple.developer.aps-environment:", "com.apple.developer.associated-domains:", `- "applinks:example.com"`} {
		if !strings.Contains(yml, want) {
			t.Errorf("profiled Mac project.yml lacks %s:\n%s", want, yml)
		}
	}
	p.Config.Mac.Files = "none"
	if yml, _ = p.projectYML(true, true); strings.Contains(yml, "user-selected") {
		t.Errorf("mobile.mac.files none still lets the app open files:\n%s", yml)
	}
}

// TestMacConfig: mobile.mac's sizes, category and files are checked, and
// reach Info.plist.
func TestMacConfig(t *testing.T) {
	for _, c := range []struct {
		m   MacConfig
		err string
	}{
		{MacConfig{WindowSize: []float64{900, 640}, MinWindowSize: []float64{400, 480}, Category: "public.app-category.productivity", Files: "read"}, ""},
		{MacConfig{WindowSize: []float64{900}}, "width and a height"},
		{MacConfig{MinWindowSize: []float64{100, 480}}, "200 or more"},
		{MacConfig{WindowSize: []float64{300, 640}, MinWindowSize: []float64{400, 480}}, "smaller than minWindowSize"},
		{MacConfig{Category: "productivity"}, "LSApplicationCategoryType"},
		{MacConfig{Files: "all"}, "read, readwrite or none"},
	} {
		err := c.m.check()
		if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
			t.Errorf("check(%+v) = %v, want %q", c.m, err, c.err)
		}
	}
	p := testProject(t, false)
	p.Mac = true
	p.Config.Mac = MacConfig{WindowSize: []float64{900, 640}, MinWindowSize: []float64{400, 480}, Category: "public.app-category.productivity"}
	yml, err := p.projectYML(true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`TernMacWindowSize: "900x640"`, `TernMacMinWindowSize: "400x480"`, `LSApplicationCategoryType: "public.app-category.productivity"`} {
		if !strings.Contains(yml, want) {
			t.Errorf("Mac Info.plist lacks %s", want)
		}
	}
}

// TestMacChecks: tern native doctor -mac checks the Mac icon sizes and
// says what the store and the sandbox need.
func TestMacChecks(t *testing.T) {
	p := testProject(t, false)
	p.Mac, p.MacSign = true, &MacSign{Mode: "developer-id"}
	if err := p.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	fs := p.macChecks(nil)
	got := map[string]string{}
	for _, f := range fs {
		if f.Platform != "mac" {
			t.Errorf("finding for %q: %s", f.Platform, f)
		}
		got[f.Rule] += f.Level + " "
	}
	if strings.Contains(got["icon"], "error") {
		t.Errorf("the generated Mac icons fail: %v", fs)
	}
	if !strings.Contains(got["category"], "warning") || !strings.Contains(got["push"], "warning") || !strings.Contains(got["sandbox"], "info") {
		t.Errorf("findings: %v", fs)
	}
	img := macIcon(image.NewNRGBA(image.Rect(0, 0, 64, 64)), 64, color.NRGBA{R: 255, A: 255})
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Error("a Mac icon's corner isn't transparent")
	}
	if _, _, _, a := img.At(32, 32).RGBA(); a != 0xffff {
		t.Error("a Mac icon's middle isn't opaque")
	}
	p.Config.Mac.Category = "public.app-category.productivity"
	p.Config.Push.Enabled = false
	for _, f := range p.macChecks(nil) {
		if f.Rule == "category" || f.Rule == "push" {
			t.Errorf("still: %s", f)
		}
	}
}
