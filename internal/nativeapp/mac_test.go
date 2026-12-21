package nativeapp

import (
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
		{Target{Mac: true}, true, "development build only"},
		{Target{Android: true}, true, ""},
	} {
		err := checkTarget(c.t, c.release)
		if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
			t.Errorf("checkTarget(%+v, %v) = %v, want %q", c.t, c.release, err, c.err)
		}
	}
}
