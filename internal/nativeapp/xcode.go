package nativeapp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Target is what an app is built for.
type Target struct {
	// Device builds for iPhones (signed with Team), not the Simulator.
	Device bool
	Team   string
	// Release builds the Release configuration, else Debug.
	Release bool
	// Android builds an APK for Android (arm64) instead.
	Android bool
}

func (t Target) sdk() string {
	if t.Android {
		return "android"
	}
	if t.Device {
		return "iphoneos"
	}
	return "iphonesimulator"
}

func (t Target) config() string {
	if t.Release {
		return "Release"
	}
	return "Debug"
}

// gomobileTarget is gomobile's -target: one architecture is enough for
// the Simulator on this Mac, and half the work.
func (t Target) gomobileTarget() string {
	if t.Device {
		return "ios/arm64"
	}
	return "iossimulator/" + runtime.GOARCH
}

// Tools runs the build's commands.
type Tools struct {
	// Log gets the commands' output.
	Log io.Writer
	// Verbose shows everything, not only errors.
	Verbose bool

	shim string // a directory with an xcrun that hides a space in Xcode's path
	bin  string // a directory with gobind, which gomobile bind runs from PATH
}

// path is PATH for the tools: gobind's directory and the xcrun shim
// first.
func (t *Tools) path() string {
	p := os.Getenv("PATH")
	for _, d := range []string{t.shim, t.bin} {
		if d != "" {
			p = d + string(os.PathListSeparator) + p
		}
	}
	return "PATH=" + p
}

// buildGobind builds the generated module's gobind into its bin
// directory: gomobile bind looks for gobind on PATH, and a machine that
// never ran go install for it (CI) has none.
func (t *Tools) buildGobind(p *Project) error {
	bin := filepath.Join(p.Dir, "bin")
	name := "gobind"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := t.run(p.Dir, "go", "build", "-o", filepath.Join(bin, name), "golang.org/x/mobile/cmd/gobind"); err != nil {
		return err
	}
	t.bin = bin
	return nil
}

func (t *Tools) run(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), t.path())
	var out bytes.Buffer
	if t.Verbose {
		cmd.Stdout, cmd.Stderr = io.MultiWriter(&out, t.Log), io.MultiWriter(&out, t.Log)
	} else {
		cmd.Stdout, cmd.Stderr = &out, &out
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w\n%s", filepath.Base(name), strings.Join(args, " "), err, tail(out.String(), name))
	}
	return nil
}

// tail keeps what explains a failure: xcodebuild's error lines, or the
// end of the output.
func tail(s, name string) string {
	if filepath.Base(name) == "xcodebuild" {
		var keep []string
		for _, l := range strings.Split(s, "\n") {
			if strings.Contains(l, "error:") || strings.Contains(l, "BUILD FAILED") || strings.Contains(l, "Signing") {
				keep = append(keep, l)
			}
		}
		if len(keep) > 0 {
			return strings.Join(keep, "\n")
		}
	}
	if len(s) > 4000 {
		s = "…" + s[len(s)-4000:]
	}
	return s
}

// ResolveTern returns the Tern module the app in dir uses, its
// golang.org/x/mobile version (or MobileModule) and its go version.
func ResolveTern(dir string) (tern Module, mobile, goVersion string, err error) {
	list := func(path string) (*struct{ Path, Version, Dir string }, error) {
		cmd := exec.Command("go", "list", "-m", "-json", path)
		cmd.Dir = dir
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("go list -m %s: %s", path, strings.TrimSpace(stderr.String()))
		}
		var m struct{ Path, Version, Dir string }
		return &m, json.Unmarshal(out, &m)
	}
	t, err := list("github.com/Unfield/Tern")
	if err != nil {
		return tern, "", "", fmt.Errorf("the app's go.mod doesn't require Tern: %w", err)
	}
	if t.Dir == "" {
		return tern, "", "", errors.New("the Tern module isn't downloaded: run go mod download")
	}
	tern = Module{Path: t.Path, Version: t.Version, Dir: t.Dir}
	mobile = MobileModule
	if m, err := list("golang.org/x/mobile"); err == nil && m.Version != "" {
		mobile = m.Version
	}
	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return tern, "", "", err
	}
	var gm struct{ Go string }
	if err := json.Unmarshal(out, &gm); err != nil {
		return tern, "", "", err
	}
	return tern, mobile, gm.Go, nil
}

// Tidy completes the generated module's go.sum: it starts from the app's,
// which has most of what it needs.
func (t *Tools) Tidy(p *Project, appGoSum string) error {
	sum := filepath.Join(p.Dir, "go.sum")
	if _, err := os.Stat(sum); err != nil {
		if b, err := os.ReadFile(appGoSum); err == nil {
			if err := os.WriteFile(sum, b, 0o644); err != nil {
				return err
			}
		}
	}
	return t.run(p.Dir, "go", "mod", "tidy")
}

// shimXcrun works around gomobile handing cgo the C compiler's path
// unquoted, which breaks when Xcode's path has a space in it: it puts an
// xcrun first in PATH that names Xcode through a link without one.
func (t *Tools) shimXcrun(work string) error {
	out, err := exec.Command("/usr/bin/xcode-select", "-p").Output()
	if err != nil {
		return errors.New("xcode-select -p failed: is Xcode installed?")
	}
	dev := strings.TrimSpace(string(out))
	if !strings.Contains(dev, " ") {
		return nil
	}
	app := strings.TrimSuffix(dev, "/Contents/Developer")
	dir := filepath.Join(work, "xcrun-shim")
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		return err
	}
	link := filepath.Join(dir, "Xcode.app")
	_ = os.Remove(link)
	if err := os.Symlink(app, link); err != nil {
		return err
	}
	if strings.Contains(link, " ") {
		return fmt.Errorf("the build directory %s has a space in its path, as Xcode's does; gomobile can't handle that", work)
	}
	script := fmt.Sprintf("#!/bin/sh\n/usr/bin/xcrun \"$@\" | sed \"s#%s#%s#g\"\n", app, link)
	if err := os.WriteFile(filepath.Join(dir, "bin", "xcrun"), []byte(script), 0o755); err != nil {
		return err
	}
	t.shim = filepath.Join(dir, "bin")
	return nil
}

// Bind runs gomobile bind on the generated package: Ternnative.xcframework.
func (t *Tools) Bind(p *Project, target Target, work string) error {
	if err := t.shimXcrun(work); err != nil {
		return err
	}
	if err := t.buildGobind(p); err != nil {
		return err
	}
	return t.run(p.Dir, "go", "tool", "gomobile", "bind", "-target", target.gomobileTarget(),
		"-o", filepath.Join(p.Dir, "Ternnative.xcframework"), "./"+bindPkg)
}

// Xcode generates the Xcode project with XcodeGen and builds the app; it
// returns the .app's path.
func (t *Tools) Xcode(p *Project, target Target) (string, error) {
	if _, err := exec.LookPath("xcodegen"); err != nil {
		return "", errors.New("XcodeGen is not installed (https://github.com/yonaskolb/XcodeGen; brew install xcodegen)")
	}
	if err := t.run(p.Dir, "xcodegen", "generate", "--quiet"); err != nil {
		return "", err
	}
	name := p.Config.ProjectName()
	args := []string{"-project", name + ".xcodeproj", "-scheme", name, "-sdk", target.sdk(),
		"-configuration", target.config(), "-derivedDataPath", filepath.Join(p.Dir, "derived"),
		"SYMROOT=" + filepath.Join(p.Dir, "products"), "OBJROOT=" + filepath.Join(p.Dir, "derived", "obj")}
	if target.Device {
		if target.Team == "" {
			return "", errors.New("a build for a device needs a team: -team TEAMID or mobile.ios.team in tern.json")
		}
		args = append(args, "-destination", "generic/platform=iOS", "-allowProvisioningUpdates",
			"CODE_SIGNING_ALLOWED=YES", "CODE_SIGN_STYLE=Automatic", "DEVELOPMENT_TEAM="+target.Team)
	} else {
		// The framework has this Mac's architecture only (gomobileTarget).
		arch := "arm64"
		if runtime.GOARCH == "amd64" {
			arch = "x86_64"
		}
		// Signed ad hoc ("-"): no team needed, and the app gets the
		// application-identifier entitlement the Keychain (secure storage)
		// needs; an unsigned app gets errSecMissingEntitlement.
		args = append(args, "-destination", "generic/platform=iOS Simulator", "ARCHS="+arch,
			"CODE_SIGNING_ALLOWED=YES", "CODE_SIGN_STYLE=Manual", "CODE_SIGN_IDENTITY=-", "DEVELOPMENT_TEAM=")
	}
	args = append(args, "build")
	if err := t.run(p.Dir, "xcodebuild", args...); err != nil {
		if !buildServiceCrashed(err) {
			return "", err
		}
		// Xcode's build service sometimes crashes on an incremental build
		// after the framework changed (reading a stale module): the same
		// build from a clean derived directory works.
		if rmErr := os.RemoveAll(filepath.Join(p.Dir, "derived")); rmErr != nil {
			return "", err
		}
		if err := t.run(p.Dir, "xcodebuild", args...); err != nil {
			return "", err
		}
	}
	return filepath.Join(p.Dir, "products", target.config()+"-"+target.sdk(), name+".app"), nil
}

// buildServiceCrashed reports whether xcodebuild failed because its build
// service crashed, rather than because of the project.
func buildServiceCrashed(err error) bool {
	return err != nil && strings.Contains(err.Error(), "build system has crashed")
}

// copyApp copies the built .app to dst (replacing it), and for a device
// writes dst's .ipa too: the app in Payload/, zipped.
func copyApp(app, dst string, ipa bool) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	_ = os.RemoveAll(dst)
	if out, err := exec.Command("/usr/bin/ditto", app, dst).CombinedOutput(); err != nil {
		return fmt.Errorf("ditto: %w: %s", err, out)
	}
	if !ipa {
		return nil
	}
	tmp, err := os.MkdirTemp("", "tern-ipa-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	payload := filepath.Join(tmp, "Payload", filepath.Base(app))
	if out, err := exec.Command("/usr/bin/ditto", app, payload).CombinedOutput(); err != nil {
		return fmt.Errorf("ditto: %w: %s", err, out)
	}
	file := strings.TrimSuffix(dst, ".app") + ".ipa"
	_ = os.Remove(file)
	cmd := exec.Command("/usr/bin/zip", "-qry", file, "Payload")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("zip: %w: %s", err, out)
	}
	return nil
}
