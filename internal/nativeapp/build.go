package nativeapp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/Unfield/Tern/internal/ui"
)

// BuildOptions configure Build.
type BuildOptions struct {
	// AppDir is the app's directory (its go.mod and tern.json).
	AppDir string
	Target Target
	// Out is where the .app (and for a device the .ipa) go. Default:
	// dist/ios/iphonesimulator or dist/ios/iphoneos in the app.
	Out string
	// Log gets progress, one line per step.
	Log     io.Writer
	Verbose bool
}

// BuildResult is what Build made.
type BuildResult struct {
	// App is the .app, or for Android the .apk.
	App, IPA string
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
// AndroidWorkDir for Android.
const (
	WorkDir        = ".tern/native/ios"
	AndroidWorkDir = ".tern/native/android"
)

// Build builds a release app: the bundle compiled to Go, the generated
// gomobile package and Xcode project, gomobile bind and xcodebuild.
func Build(o BuildOptions) (*BuildResult, error) {
	abs, err := filepath.Abs(o.AppDir)
	if err != nil {
		return nil, err
	}
	o.AppDir = abs
	c, err := LoadConfig(o.AppDir)
	if err != nil {
		return nil, err
	}
	if c.BundleID == "" {
		return nil, errors.New(`tern.json has no mobile.bundleId, such as {"mobile": {"bundleId": "com.example.todos"}}`)
	}
	if o.Target.Team == "" {
		o.Target.Team = c.IOS.Team
	}
	if o.Out == "" {
		o.Out = filepath.Join(o.AppDir, "dist", "ios", o.Target.sdk())
		if o.Target.Android {
			o.Out = filepath.Join(o.AppDir, "dist", "android")
		}
	}
	var sdk *AndroidSDK
	if o.Target.Android {
		if sdk, err = FindAndroidSDK(); err != nil {
			return nil, err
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
	p := &Project{Dir: filepath.Join(o.AppDir, WorkDir), Config: c, AppDir: o.AppDir, Android: o.Target.Android}
	if o.Target.Android {
		p.Dir = filepath.Join(o.AppDir, AndroidWorkDir)
	}
	tools := &Tools{Log: o.Log, Verbose: o.Verbose}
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
			fmt.Fprintf(o.Log, "\n    %d constructs the compiler doesn't support; the app panics if it runs them:\n", len(r.Problems))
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
	what := "the Xcode project and assets"
	if o.Target.Android {
		what = "the manifest and resources"
	}
	if err := step("generate "+what, p.GenerateNative); err != nil {
		return nil, err
	}
	if o.Target.Android {
		var aar, apk string
		if err := step("gomobile bind (android/"+androidArch+")", func() error {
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
	return res, nil
}
