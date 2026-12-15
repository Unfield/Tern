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

// WorkDir is where tern native build generates the project, in the app.
const WorkDir = ".tern/native/ios"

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
	p := &Project{Dir: filepath.Join(o.AppDir, WorkDir), Config: c, AppDir: o.AppDir}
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
	if err := step("generate the Go module and the Xcode project", p.Generate); err != nil {
		return nil, err
	}
	if err := step("go mod tidy", func() error { return tools.Tidy(p, filepath.Join(o.AppDir, "go.sum")) }); err != nil {
		return nil, err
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
