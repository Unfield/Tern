package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Unfield/Tern/internal/nativeapp"
	"github.com/Unfield/Tern/internal/ui"
	"github.com/Unfield/Tern/settings"
)

const nativeUsage = `usage: tern native <command> [options]

Tern Native (experimental): runs the app's Svelte components as a native
iOS or Android app. The app's settings are tern.json's "mobile" section.

Commands:
  dev      run the app in the dev host on the Simulator (or -device, an
           Android emulator or phone with -android, or this Mac with
           -mac), and reload it on every save
  build    build a release app for the Simulator, or for an iPhone with
           -device (an .app, and an .ipa for -device, in dist/ios), an
           APK with -android (dist/android), or a Mac app with -mac
           (Mac Catalyst, experimental; dist/macos); -release makes a
           store build: an .xcarchive and .ipa, or a signed .aab and .apk
  doctor   check the app against what the stores reject (icons, usage
           descriptions, debug flags, versions, privacy manifest, signing)
  submit   upload a store build to App Store Connect, or Google Play with
           -android (-dry-run checks everything and uploads nothing)
  keystore make an Android upload keystore (-o file)
  bundle   compile the native bundle to a Go package (-o dir), for tests
           and headless runs
  test     build the app, install it on the Simulator (or an Android
           emulator or phone with -android, or run it on this Mac with
           -mac) and run tests/native/*.txt:
           scripts of taps, typing and checks the host runs

Run tern native <command> -h for its options. See https://tern.land/docs/native/cli.
`

// cmdNative runs tern native.
func cmdNative(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, nativeUsage)
		return 2
	}
	switch args[0] {
	case "dev":
		return cmdNativeDev(args[1:], stdout, stderr)
	case "build":
		return cmdNativeBuild(args[1:], stdout, stderr)
	case "bundle":
		return cmdNativeBundle(args[1:], stdout, stderr)
	case "doctor":
		return cmdNativeDoctor(args[1:], stdout, stderr)
	case "submit":
		return cmdNativeSubmit(args[1:], stdout, stderr)
	case "keystore":
		return cmdNativeKeystore(args[1:], stdout, stderr)
	case "test":
		return cmdNativeTest(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, nativeUsage)
		return 0
	default:
		fmt.Fprint(stderr, nativeUsage)
		return 2
	}
}

func cmdNativeDev(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native dev", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var o nativeapp.DevOptions
	fl.IntVar(&o.Port, "port", nativeapp.DefaultPort, "the dev server's port")
	fl.StringVar(&o.Simulator, "sim", "", "the Simulator's name or UDID (default: the booted iPhone)")
	fl.StringVar(&o.Device, "device", "", "run on this iPhone instead (devicectl's identifier or name)")
	fl.StringVar(&o.Team, "team", "", "the team that signs the dev host for a device (default: mobile.ios.team)")
	fl.StringVar(&o.HostID, "host-id", "", "the dev host's bundle identifier (default: land.tern.devhost, plus the team for a device)")
	fl.StringVar(&o.LANHost, "lan", "", "the address the iPhone reaches this Mac at (default: the local network's)")
	fl.StringVar(&o.Server, "server", "", "the app's server, such as http://127.0.0.1:5173 (default: mobile.server, or tern dev's address)")
	fl.BoolVar(&o.Android, "android", false, "run on an Android emulator or phone (adb) instead")
	fl.StringVar(&o.Serial, "serial", "", "with -android: the device's adb serial (default: the only one connected)")
	fl.BoolVar(&o.Mac, "mac", false, "run as a Mac app on this Mac instead (Mac Catalyst, experimental)")
	fl.BoolVar(&o.RebuildHost, "rebuild-host", false, "build the dev host again")
	fl.BoolVar(&o.BuildOnly, "build-host", false, "only build the dev host")
	fl.BoolVar(&o.Verbose, "v", false, "show the tools' output")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	o.AppDir, o.Out = ".", stdout
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := nativeapp.Dev(ctx, o); err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	return 0
}

func cmdNativeBuild(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native build", flag.ContinueOnError)
	fl.SetOutput(stderr)
	device := fl.Bool("device", false, "build for iPhones, signed with -team (default: the Simulator)")
	team := fl.String("team", "", "the Apple developer team that signs it (default: mobile.ios.team)")
	debug := fl.Bool("debug", false, "build the Debug configuration")
	android := fl.Bool("android", false, "build an Android APK (arm64 unless -abi says otherwise, signed with a debug key) instead")
	mac := fl.Bool("mac", false, "build a Mac app with Mac Catalyst (experimental), signed to run on this Mac unless -sign says otherwise")
	sign := fl.String("sign", "", "-mac: sign with the team's certificate and the App Sandbox: development (Apple Development) or developer-id (Developer ID, hardened runtime)")
	notary := fl.String("notary-profile", "", "-mac -sign developer-id: notarize with this notarytool keychain profile (xcrun notarytool store-credentials), then staple")
	out := fl.String("o", "", "where the output goes (default: dist/ios/iphonesimulator, dist/ios/iphoneos, dist/android or dist/macos; dist/ios/release or dist/android/release for -release)")
	verbose := fl.Bool("v", false, "show the tools' output")
	release := fl.Bool("release", false, "a store build: an .xcarchive and an exported .ipa, or with -android a signed .aab and .apk")
	method := fl.String("method", "app-store-connect", "-release, iOS: the export method: app-store-connect, ad-hoc, development or enterprise")
	identity := fl.String("identity", "", "-release, iOS: sign manually with this codesigning identity (its name or SHA-1), with -profile; -mac -sign: the certificate, if the keychain has several")
	profile := fl.String("profile", "", "-release, iOS: the provisioning profile for manual signing: its UUID, name or .mobileprovision file")
	extProfile := fl.String("extension-profile", "", "-release, iOS: with -profile, the notification service extension's profile (mobile.push): its UUID, name or file")
	unsigned := fl.Bool("unsigned", false, "-release, iOS: archive without signing and don't export (a check that the app archives)")
	updates := fl.Bool("allow-provisioning-updates", false, "-release, iOS, or -mac -sign development: let xcodebuild create and download certificates and profiles with the account in Xcode")
	keystore := fl.String("keystore", "", "-release -android: the upload keystore (default: $TERN_ANDROID_KEYSTORE)")
	alias := fl.String("key-alias", "", "-release -android: the key's alias (default: $TERN_ANDROID_KEY_ALIAS, else upload)")
	buildNumber := fl.String("build-number", "", "replace mobile.build (and Android's versionCode), such as CI's run number")
	abi := fl.String("abi", "", "-android: the ABIs, comma-separated: arm64-v8a (default), x86_64 (the emulator on Intel and AMD machines)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	p := ui.New(stdout)
	opts := nativeapp.BuildOptions{
		AppDir: ".", Out: *out, Log: stdout, Verbose: *verbose, Release: *release, BuildNumber: *buildNumber,
		Target: nativeapp.Target{Device: *device, Team: *team, Release: !*debug, Android: *android, Mac: *mac},
		IOS:    nativeapp.IOSRelease{Method: *method, Identity: *identity, Profile: *profile, ExtensionProfile: *extProfile, Unsigned: *unsigned, ProvisioningUpdates: *updates},
	}
	if *abi != "" {
		opts.ABIs = strings.Split(*abi, ",")
	}
	if *sign != "" {
		opts.Target.MacSign = &nativeapp.MacSign{Mode: *sign, Identity: *identity, Team: *team, ProvisioningUpdates: *updates, NotaryProfile: *notary}
	} else if *notary != "" {
		fmt.Fprintln(stderr, "-notary-profile notarizes a signed Mac build: add -mac -sign developer-id")
		return 2
	}
	if *release && *debug {
		fmt.Fprintln(stderr, "-release builds the Release configuration; leave out -debug")
		return 2
	}
	if *release && *android {
		s, err := nativeapp.LoadAndroidSigning(nativeLookup(), *keystore, *alias)
		if err != nil {
			ui.New(stderr).Error(err)
			return 1
		}
		opts.Signing = &s
	}
	t := time.Now()
	res, err := nativeapp.Build(opts)
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	for _, f := range res.Findings {
		if f.Level == nativeapp.LevelWarning {
			p.Warn("%s", f)
		} else {
			p.Printf("  %s\n", p.Dim(f.String()))
		}
	}
	if res.Archive != "" {
		p.Success("%s in %s", res.Archive, ui.Duration(time.Since(t)))
		if res.IPA != "" {
			p.Success("%s (%s)", res.IPA, fileSize(res.IPA))
		}
		return 0
	}
	if res.AAB != "" {
		p.Success("%s (%s) in %s", res.AAB, fileSize(res.AAB), ui.Duration(time.Since(t)))
		p.Success("%s (%s)", res.App, fileSize(res.App))
		p.Printf("  both signed with the upload key %q of %s\n", opts.Signing.Alias, opts.Signing.Keystore)
		return 0
	}
	p.Success("%s in %s", res.App, ui.Duration(time.Since(t)))
	if s := opts.Target.MacSign; s != nil {
		p.Printf("  signed for %s, with the App Sandbox\n", map[string]string{"development": "the team's Macs (Apple Development)", "developer-id": "Developer ID, with the hardened runtime"}[s.Mode])
		if res.Zip != "" {
			p.Success("%s: notarized and stapled, ready to hand out", res.Zip)
		} else if s.Mode == "developer-id" {
			p.Printf("  not notarized: Gatekeeper on other Macs opens it after -notary-profile\n")
		}
	}
	if res.IPA != "" {
		p.Success("%s", res.IPA)
	}
	return 0
}

func fileSize(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return "?"
	}
	return ui.Size(st.Size())
}

// nativeLookup reads a setting from the environment, then from the
// app's .env (in the working directory): where signing and store
// credentials come from.
func nativeLookup() func(string) (string, bool) {
	file, _ := readDotEnv(".env")
	return func(key string) (string, bool) {
		if v, ok := os.LookupEnv(key); ok {
			return v, true
		}
		for _, kv := range file {
			if k, v, _ := strings.Cut(kv, "="); k == key {
				return v, true
			}
		}
		return "", false
	}
}

func cmdNativeDoctor(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native doctor", flag.ContinueOnError)
	fl.SetOutput(stderr)
	ios := fl.Bool("ios", false, "check for the App Store only")
	android := fl.Bool("android", false, "check for Google Play only")
	mac := fl.Bool("mac", false, "check the Mac app (Mac Catalyst, experimental) instead: icon, category, sandbox, signing")
	method := fl.String("method", "app-store-connect", "the iOS export method the build will use")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	p := ui.New(stdout)
	fs, err := nativeapp.Doctor(nativeapp.DoctorOptions{AppDir: ".", IOS: *ios, Android: *android, Mac: *mac, Method: *method, Lookup: nativeLookup(), Log: stderr})
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	errs := 0
	for _, f := range fs {
		switch f.Level {
		case nativeapp.LevelError:
			errs++
			p.Failure("%s", f)
		case nativeapp.LevelWarning:
			p.Warn("%s", f)
		default:
			p.Printf("  %s\n", p.Dim(f.String()))
		}
	}
	if errs > 0 {
		p.Failure("%d %s the stores reject", errs, map[bool]string{true: "problem", false: "problems"}[errs == 1])
		return 1
	}
	p.Success("nothing the stores reject (%d notes)", len(fs))
	return 0
}

func cmdNativeSubmit(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native submit", flag.ContinueOnError)
	fl.SetOutput(stderr)
	android := fl.Bool("android", false, "upload an .aab to Google Play (default: an .ipa to App Store Connect)")
	track := fl.String("track", "internal", "-android: the track: internal, alpha, beta or production")
	status := fl.String("status", "completed", "-android: the release's status: completed, or draft for an app Play hasn't published")
	dry := fl.Bool("dry-run", false, "check the file and the credentials and print what would be uploaded; upload nothing")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: tern native submit [-android] [-dry-run] [file.ipa | file.aab]")
		return 2
	}
	p := ui.New(stdout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	res, err := nativeapp.Submit(ctx, nativeapp.SubmitOptions{AppDir: ".", Android: *android, File: fl.Arg(0),
		Track: *track, Status: *status, DryRun: *dry, Lookup: nativeLookup(), Log: stdout})
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	where := "App Store Connect"
	if *android {
		where = "Google Play (" + res.Track + " track)"
	}
	what := fmt.Sprintf("%s: %s %s (%s), %s, sha256 %s", res.File, res.Package, res.Version, res.Build, ui.Size(res.Size), res.SHA256[:16])
	if *dry {
		p.Success("dry run: would upload %s to %s; the file and the credentials check out", what, where)
		return 0
	}
	p.Success("uploaded %s to %s", what, where)
	if res.Delivery != "" {
		p.Printf("  delivery %s: App Store Connect processes the build next; it shows in TestFlight when done\n", res.Delivery)
	}
	if res.EditID != "" {
		p.Printf("  edit %s committed\n", res.EditID)
	}
	return 0
}

func cmdNativeKeystore(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native keystore", flag.ContinueOnError)
	fl.SetOutput(stderr)
	out := fl.String("o", "", "the keystore file to make, outside the repository (required)")
	alias := fl.String("key-alias", "upload", "the key's alias")
	oldAlias := fl.String("alias", "", "deprecated: use -key-alias")
	dname := fl.String("dname", "", "the certificate's name, such as \"CN=Jane Doe, O=Example\" (default: CN=<key alias>)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *out == "" {
		fmt.Fprintln(stderr, "usage: TERN_ANDROID_KEYSTORE_PASSWORD=… tern native keystore -o ~/keys/app-upload.p12 [-key-alias upload]")
		return 2
	}
	if *oldAlias != "" {
		// -alias was the flag's name up to v1.38.0; build's is -key-alias.
		ui.New(stderr).Warn("-alias is deprecated and goes away in Tern Native 1.0: use -key-alias, as tern native build does")
		*alias = *oldAlias
	}
	lookup := nativeLookup()
	pass, _ := lookup("TERN_ANDROID_KEYSTORE_PASSWORD")
	if pass == "" {
		ui.New(stderr).Error(errors.New("set TERN_ANDROID_KEYSTORE_PASSWORD to the new keystore's password (in the environment or the app's .env); Tern takes no password on the command line"))
		return 1
	}
	sdk, err := nativeapp.FindAndroidSDK()
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	path, err := filepath.Abs(*out)
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	if err := nativeapp.GenerateKeystore(sdk, nativeapp.KeystoreOptions{Path: path, Alias: *alias, DName: *dname, Password: settings.Secret(pass)}); err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	p := ui.New(stdout)
	p.Success("%s: upload key %q (RSA 4096, PKCS12, valid 30 years)", path, *alias)
	if inRepo, ignored := nativeapp.GitIgnored(path); inRepo && !ignored {
		p.Warn("%s is inside a git repository and not ignored: move it out, or add it to .gitignore; never commit it", path)
	}
	p.Warn("back it up now, with its password, somewhere other than this machine (a password manager, an encrypted backup).")
	p.Printf("  Lost, Google Play's support must reset the upload key before the app can be updated again.\n")
	p.Printf("  For builds: TERN_ANDROID_KEYSTORE=%s TERN_ANDROID_KEY_ALIAS=%s and TERN_ANDROID_KEYSTORE_PASSWORD.\n", path, *alias)
	return 0
}

func cmdNativeBundle(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native bundle", flag.ContinueOnError)
	fl.SetOutput(stderr)
	out := fl.String("o", "", "the Go package's directory; its name is the package's (required)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *out == "" {
		fmt.Fprintln(stderr, "usage: tern native bundle -o dir")
		return 2
	}
	c, err := nativeapp.LoadConfig(".")
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	res, err := nativeapp.Bundle(".", c, *out, stderr)
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	p := ui.New(stdout)
	p.Success("%s: %d modules, %s of Go", filepath.Join(*out, "bundle.go"), res.Modules, ui.Size(int64(res.Size)))
	for _, pr := range res.Problems {
		p.Warn("not supported: %s", pr)
	}
	return 0
}

func cmdNativeTest(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native test", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var o nativeapp.TestOptions
	fl.BoolVar(&o.Android, "android", false, "run on an Android emulator or phone (adb) instead of the Simulator")
	fl.BoolVar(&o.Mac, "mac", false, "run as a Mac app on this Mac instead (Mac Catalyst, experimental)")
	fl.StringVar(&o.Simulator, "sim", "", "the Simulator's name or UDID (default: the booted iPhone)")
	fl.StringVar(&o.Serial, "serial", "", "with -android: the device's adb serial (default: the only one connected)")
	fl.StringVar(&o.App, "app", "", "a built .app or .apk to test, not a store build (default: build one, as tern native build does)")
	fl.StringVar(&o.Server, "server", "", "the app's server, instead of mobile.server")
	fl.StringVar(&o.Out, "o", "", "where each script's log and screenshot go (default: .tern/native/test)")
	fl.DurationVar(&o.Timeout, "timeout", 3*time.Minute, "how long one script may take")
	fl.BoolVar(&o.Verbose, "v", false, "show the tools' output and the app's log")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	o.AppDir, o.Scripts, o.Log = ".", fl.Args(), stdout
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	t := time.Now()
	res, err := nativeapp.Test(ctx, o)
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	failed := 0
	for _, r := range res {
		if !r.OK() {
			failed++
		}
	}
	p := ui.New(stdout)
	if failed > 0 {
		p.Printf("  %s %d of %d scripts failed in %s\n", p.Red("✗"), failed, len(res), ui.Duration(time.Since(t)))
		return 1
	}
	p.Success("%d scripts passed in %s", len(res), ui.Duration(time.Since(t)))
	return 0
}
