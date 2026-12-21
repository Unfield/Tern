package nativeapp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Unfield/Tern/internal/ui"
)

// BuildOptions configure Build.
type BuildOptions struct {
	// AppDir is the app's directory (its go.mod and tern.json).
	AppDir string
	Target Target
	// Out is where the .app (and for a device the .ipa) go. Default:
	// dist/ios/iphonesimulator or dist/ios/iphoneos in the app, or
	// dist/macos for Target.Mac.
	Out string
	// Log gets progress, one line per step.
	Log     io.Writer
	Verbose bool
	// Release makes a store build (tern native build -release): for iOS
	// an .xcarchive and the .ipa exported from it (IOS says how it is
	// signed), for Android an App Bundle and an APK signed with the
	// upload key (Signing). Out defaults to dist/ios/release or
	// dist/android/release.
	Release bool
	IOS     IOSRelease
	Signing *AndroidSigning
	// BuildNumber, if set, replaces mobile.build (and Android's
	// versionCode), for CI that numbers its builds.
	BuildNumber string
	// ABIs are the Android ABIs the APK has: arm64-v8a (the default) and
	// x86_64, for the emulator on an Intel or AMD machine, such as CI's.
	ABIs []string
}

// BuildResult is what Build made.
type BuildResult struct {
	// App is the .app, or for Android the .apk.
	App, IPA string
	// Archive is a store build's .xcarchive, AAB its App Bundle.
	Archive, AAB string
	// Zip is a notarized Mac app, zipped to hand out.
	Zip string
	// Findings are the store checks' warnings (tern native doctor).
	Findings []Finding
	Bundle   *BundleResult
	// Steps are the steps' times, in order.
	Steps []Step
}

// Step is a build step and its time.
type Step struct {
	Name string
	Time time.Duration
}

// WorkDir is where tern native build generates the project, in the app;
// AndroidWorkDir for Android, MacWorkDir for Mac Catalyst (its own, so
// that the Simulator's and the Mac's frameworks don't replace each
// other on every build).
const (
	WorkDir        = ".tern/native/ios"
	AndroidWorkDir = ".tern/native/android"
	MacWorkDir     = ".tern/native/macos"
)

// checkTarget reports a target that mixes platforms, or asks the Mac for
// what it doesn't build yet.
func checkTarget(t Target, release bool) error {
	n := 0
	for _, on := range []bool{t.Device, t.Android, t.Mac} {
		if on {
			n++
		}
	}
	switch {
	case n > 1:
		return errors.New("build for one platform: -device, -android or -mac")
	case t.Mac && release:
		return errors.New("-mac doesn't make a Mac App Store build yet: -sign developer-id makes one to hand out, -sign development one for the team's Macs")
	case t.MacSign != nil && !t.Mac:
		return errors.New("-sign signs a Mac build: add -mac")
	case t.MacSign != nil:
		return t.MacSign.check()
	}
	return nil
}

// Build builds a release app: the bundle compiled to Go, the generated
// gomobile package and Xcode project, gomobile bind and xcodebuild.
func Build(o BuildOptions) (*BuildResult, error) {
	abs, err := filepath.Abs(o.AppDir)
	if err != nil {
		return nil, err
	}
	o.AppDir = abs
	if err := checkTarget(o.Target, o.Release); err != nil {
		return nil, err
	}
	c, err := LoadConfig(o.AppDir)
	if err != nil {
		return nil, err
	}
	if c.BundleID == "" {
		return nil, errors.New(`tern.json has no mobile.bundleId, such as {"mobile": {"bundleId": "com.example.todos"}}`)
	}
	if err := checkServer(o.AppDir, c); err != nil {
		return nil, err
	}
	if o.Target.Team == "" {
		o.Target.Team = c.IOS.Team
	}
	if o.BuildNumber != "" {
		if err := c.setBuildNumber(o.BuildNumber); err != nil {
			return nil, err
		}
	}
	for _, a := range o.ABIs {
		if _, ok := androidABIs[a]; !ok {
			return nil, fmt.Errorf("-abi %s: use arm64-v8a or x86_64", a)
		}
	}
	if s := o.Target.MacSign; s != nil {
		if s.Team == "" {
			s.Team = o.Target.Team
		}
		ids, err := Identities()
		if err != nil {
			return nil, err
		}
		if err := s.resolve(ids); err != nil {
			return nil, err
		}
	}
	var signing *iosSigning
	if o.Release {
		o.Target.Release = true
		if !o.Target.Android {
			o.Target.Device = true
			if signing, err = checkIOSSigning(c, o.IOS, o.Target.Team, defaultSigningEnv()); err != nil {
				return nil, err
			}
		} else if o.Signing == nil {
			return nil, errors.New("an Android release build needs the upload key's settings")
		}
	}
	if o.Out == "" && o.Release {
		o.Out = filepath.Join(o.AppDir, "dist", "ios", "release")
		if o.Target.Android {
			o.Out = filepath.Join(o.AppDir, "dist", "android", "release")
		}
	}
	if o.Out == "" {
		o.Out = defaultOut(o.AppDir, o.Target)
	}
	var sdk *AndroidSDK
	tools := &Tools{Log: o.Log, Verbose: o.Verbose}
	if o.Target.Android {
		if sdk, err = FindAndroidSDK(); err != nil {
			return nil, err
		}
		if o.Release {
			if err := tools.CheckKeystore(sdk, *o.Signing); err != nil {
				return nil, err
			}
		}
	}
	res := &BuildResult{}
	step := func(name string, f func() error) error {
		fmt.Fprintf(o.Log, "  %-48s", name)
		t := time.Now()
		err := f()
		d := time.Since(t)
		res.Steps = append(res.Steps, Step{name, d})
		fmt.Fprintf(o.Log, " %s\n", ui.Duration(d))
		return err
	}
	p := &Project{Dir: filepath.Join(o.AppDir, WorkDir), Config: c, AppDir: o.AppDir, Android: o.Target.Android, Mac: o.Target.Mac, MacSign: o.Target.MacSign, Store: o.Release || o.Target.MacSign != nil, ABIs: o.ABIs}
	switch {
	case o.Target.Android:
		p.Dir = filepath.Join(o.AppDir, AndroidWorkDir)
	case o.Target.Mac:
		p.Dir = filepath.Join(o.AppDir, MacWorkDir)
	}
	err = step("resolve Tern", func() error {
		var err error
		p.Tern, p.Mobile, p.GoVersion, err = ResolveTern(o.AppDir)
		return err
	})
	if err != nil {
		return nil, err
	}
	err = step("bundle: Vite, then the JS→Go compiler", func() error {
		r, err := Bundle(o.AppDir, c, filepath.Join(p.Dir, "bundle"), o.Log)
		res.Bundle = r
		if err == nil && len(r.Problems) > 0 {
			fmt.Fprintf(o.Log, "\n    %d constructs the compiler doesn't support; running one throws an InternalError:\n", len(r.Problems))
			for _, pr := range r.Problems {
				fmt.Fprintf(o.Log, "      %s\n", pr)
			}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	err = step("native modules: resolve, generate, describe", func() error {
		return tools.PrepareModules(p, o.AppDir)
	})
	if err != nil {
		return nil, err
	}
	if o.Target.Android && c.Android.FCM != nil {
		err = step("Firebase libraries (mobile.android.fcm)", func() error {
			return p.PrepareFirebase(o.Log)
		})
		if err != nil {
			return nil, err
		}
	}
	if len(p.binaryDecls()) > 0 {
		err = step("prebuilt libraries (frameworks, AARs, jars)", func() error {
			return p.PrepareBinaries(o.Target, o.Log)
		})
		if err != nil {
			return nil, err
		}
	}
	what := "the Xcode project and assets"
	if o.Target.Android {
		what = "the manifest and resources"
	}
	if err := step("generate "+what, p.GenerateNative); err != nil {
		return nil, err
	}
	if o.Release {
		var errs []Finding
		err := step("store checks (tern native doctor)", func() error {
			fs := p.storeChecks(o.Target.Android, !o.Target.Android, doctorEnv{method: signingMethod(signing), out: o.Out})
			for _, f := range fs {
				if f.Level == LevelError {
					errs = append(errs, f)
				} else {
					res.Findings = append(res.Findings, f)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		if len(errs) > 0 {
			var b strings.Builder
			for _, f := range errs {
				fmt.Fprintf(&b, "\n  %s", f)
			}
			return nil, fmt.Errorf("the store build stops at what the stores reject:%s", b.String())
		}
	}
	if o.Target.Android && o.Release {
		var aar string
		if err := step("gomobile bind ("+p.gomobileAndroidTargets()+")", func() error {
			var err error
			aar, err = tools.BindAndroid(p, sdk)
			return err
		}); err != nil {
			return nil, err
		}
		if err := step("javac, d8, aapt2 (binary and proto), sign APK and AAB", func() error {
			var err error
			res.App, res.AAB, err = tools.ReleaseAndroid(p, sdk, aar, *o.Signing, o.Out)
			return err
		}); err != nil {
			return nil, err
		}
		return res, nil
	}
	if o.Target.Android {
		var aar, apk string
		if err := step("gomobile bind ("+p.gomobileAndroidTargets()+")", func() error {
			var err error
			aar, err = tools.BindAndroid(p, sdk)
			return err
		}); err != nil {
			return nil, err
		}
		if err := step("javac, d8, aapt2, zipalign and apksigner", func() error {
			var err error
			apk, err = tools.APK(p, sdk, aar)
			return err
		}); err != nil {
			return nil, err
		}
		res.App = filepath.Join(o.Out, filepath.Base(apk))
		if err := os.MkdirAll(o.Out, 0o755); err != nil {
			return nil, err
		}
		b, err := os.ReadFile(apk)
		if err != nil {
			return nil, err
		}
		return res, os.WriteFile(res.App, b, 0o644)
	}
	work, err := os.MkdirTemp("", "tern-native-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	if err := step("gomobile bind", func() error { return tools.Bind(p, o.Target, work) }); err != nil {
		return nil, err
	}
	if o.Release {
		return res, releaseIOS(p, tools, signing, o.Out, res, step)
	}
	var app string
	err = step("xcodegen and xcodebuild ("+o.Target.config()+")", func() error {
		var err error
		app, err = tools.Xcode(p, o.Target)
		return err
	})
	if err != nil {
		return nil, err
	}
	res.App = filepath.Join(o.Out, filepath.Base(app))
	if err := copyApp(app, res.App, o.Target.Device); err != nil {
		return nil, err
	}
	if o.Target.Device {
		res.IPA = filepath.Join(o.Out, c.ProjectName()+".ipa")
	}
	if s := o.Target.MacSign; s != nil {
		if err := step("codesign --verify", func() error { return verifyMacSignature(res.App, s, o.Log) }); err != nil {
			return nil, err
		}
		if s.NotaryProfile != "" {
			res.Zip = filepath.Join(o.Out, c.ProjectName()+".zip")
			if err := step("notarize (notarytool, profile "+s.NotaryProfile+") and staple", func() error {
				return tools.notarize(res.App, res.Zip, s.NotaryProfile)
			}); err != nil {
				return nil, err
			}
		}
	}
	return res, nil
}

// defaultOut is where a development build's app goes: dist/ios/<sdk>,
// dist/android or dist/macos.
func defaultOut(appDir string, t Target) string {
	switch {
	case t.Android:
		return filepath.Join(appDir, "dist", "android")
	case t.Mac:
		return filepath.Join(appDir, "dist", "macos")
	}
	return filepath.Join(appDir, "dist", "ios", t.sdk())
}

// setBuildNumber replaces the build number (and Android's versionCode).
func (c *Config) setBuildNumber(n string) error {
	if !versionRe.MatchString(n) {
		return fmt.Errorf("-build-number %q: use a number, such as 42", n)
	}
	c.Build = n
	if code, err := strconv.Atoi(n); err == nil && code > 0 {
		c.Android.VersionCode = code
	}
	return nil
}

// releaseIOS archives and exports the app (after gomobile bind) and
// checks the archive's binary for the dev host's code.
func releaseIOS(p *Project, tools *Tools, s *iosSigning, out string, res *BuildResult, step func(string, func() error) error) error {
	what := "xcodebuild archive (Release, " + s.describe() + ")"
	err := step(what, func() error {
		var err error
		res.Archive, err = tools.Archive(p, s, out)
		return err
	})
	if err != nil {
		return err
	}
	name := p.Config.ProjectName()
	res.App = filepath.Join(res.Archive, "Products", "Applications", name+".app")
	if err := step("check the binary: no dev host, no QuickJS", func() error {
		return CheckNoDevCode(filepath.Join(res.App, name))
	}); err != nil {
		return err
	}
	if s.Unsigned {
		return nil
	}
	return step("xcodebuild -exportArchive ("+s.Method+")", func() error {
		var err error
		res.IPA, err = tools.Export(p, s, res.Archive, out)
		return err
	})
}

// describe says how s signs, for the build's log.
func (s *iosSigning) describe() string {
	switch {
	case s.Unsigned:
		return "unsigned"
	case s.Profile != nil:
		return "manual signing: " + s.Identity.Name
	}
	return "automatic signing, team " + s.Team
}

func signingMethod(s *iosSigning) string {
	if s == nil {
		return ""
	}
	return s.Method
}
