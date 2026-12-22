package nativeapp

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Unfield/Tern/internal/ui"
)

// tern native test runs the app's host test scripts on the iOS Simulator
// or an Android emulator or phone: it builds the app as tern native build
// does (or takes -app), installs it fresh, and launches it once per
// script with the steps as -TernScript, which the host runs as a user
// would (tap, type, navigate, read the screen as VoiceOver or TalkBack
// does). A script passes when the host logs "script: done, 0 failed";
// it fails on a failed step, a crash it didn't ask for, or a timeout.

// TestOptions configure Test.
type TestOptions struct {
	// AppDir is the app's directory.
	AppDir string
	// Scripts are the script files; none is tests/native/*.txt.
	Scripts []string
	// Android runs on an Android emulator or phone (Serial, or the only
	// one adb lists); else the Simulator (Simulator, or the booted
	// iPhone).
	Android   bool
	Serial    string
	Simulator string
	// Mac runs the app as a Mac app on this Mac (Mac Catalyst,
	// experimental).
	Mac bool
	// App is a built .app or .apk; "" builds one.
	App string
	// Server is the app's server, instead of mobile.server.
	Server string
	// Out is where each script's log and screenshot go.
	Out string
	// Timeout bounds one script's run.
	Timeout time.Duration
	Log     io.Writer
	Verbose bool
}

// TestResult is one script's outcome.
type TestResult struct {
	Script string
	// Failures are the failed steps, or why the run failed.
	Failures []string
	// Crashed says the app stopped before the script ended; Expected
	// that the script asked for it (crash:go, crash:host).
	Crashed, Expected bool
	Log, Screenshot   string
	Time              time.Duration
}

// OK reports whether the script passed.
func (r TestResult) OK() bool { return len(r.Failures) == 0 }

// ReadScript reads a script file: a step a line; blank lines and lines
// that start with # are skipped.
func ReadScript(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var steps []string
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ";") {
			return nil, fmt.Errorf("%s:%d: a step can't have a ; in it", path, i+1)
		}
		steps = append(steps, line)
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("%s: no steps", path)
	}
	return steps, nil
}

// scriptLine is a line the host logs about the script.
var (
	scriptDone = regexp.MustCompile(`script: done, (\d+) failed`)
	scriptFail = regexp.MustCompile(`script: FAIL (.*)`)
)

// hostTarget is where Test runs the app.
type hostTarget interface {
	name() string
	install(app string) error
	// launch starts the app with the script and sends the host's log
	// lines to lines until the app stops or ctx ends; it returns when
	// the app stopped (exited true) or ctx ended.
	launch(ctx context.Context, script, server string, lines chan<- string) (exited bool, err error)
	stop()
	screenshot(path string) error
}

// Test builds (unless o.App), installs and runs each script.
func Test(ctx context.Context, o TestOptions) ([]TestResult, error) {
	abs, err := filepath.Abs(o.AppDir)
	if err != nil {
		return nil, err
	}
	o.AppDir = abs
	c, err := LoadConfig(o.AppDir)
	if err != nil {
		return nil, err
	}
	if len(o.Scripts) == 0 {
		o.Scripts, _ = filepath.Glob(filepath.Join(o.AppDir, "tests", "native", "*.txt"))
		if len(o.Scripts) == 0 {
			return nil, errors.New("no scripts: write tests/native/*.txt, a step a line (see https://tern.land/docs/native/development#host-tests)")
		}
	}
	sort.Strings(o.Scripts)
	scripts := make([][]string, len(o.Scripts))
	for i, s := range o.Scripts {
		if scripts[i], err = ReadScript(s); err != nil {
			return nil, err
		}
	}
	if o.Out == "" {
		o.Out = filepath.Join(o.AppDir, ".tern", "native", "test")
	}
	if err := os.MkdirAll(o.Out, 0o755); err != nil {
		return nil, err
	}
	if o.Timeout <= 0 {
		o.Timeout = 3 * time.Minute
	}
	p := ui.New(o.Log)

	var target hostTarget
	var abis []string
	if o.Mac && (o.Android || o.Simulator != "" || o.Serial != "") {
		return nil, errors.New("-mac runs the app on this Mac: leave out -android, -sim and -serial")
	}
	switch {
	case o.Mac:
		target = &macHost{}
	case o.Android:
		at, err := findAndroidTarget(o.Serial, false)
		if err != nil {
			return nil, err
		}
		// The emulator on an Intel or AMD machine (CI) runs x86_64.
		if out, err := at.adb("shell", "getprop", "ro.product.cpu.abi"); err == nil && strings.TrimSpace(string(out)) == "x86_64" {
			abis = []string{"x86_64"}
		}
		if o.Server != "" {
			if o.Server, err = at.server(o.Server); err != nil {
				return nil, err
			}
		}
		target = &androidHost{t: at, id: c.ApplicationID()}
	default:
		sim, err := findSimulator(o.Simulator, p)
		if err != nil {
			return nil, err
		}
		target = &simHost{udid: sim.UDID, label: sim.Name, id: c.BundleID}
	}

	if o.App == "" {
		p.Printf("  building %s for %s\n", c.Name, target.name())
		res, err := Build(BuildOptions{
			AppDir: o.AppDir, Log: o.Log, Verbose: o.Verbose, ABIs: abis,
			Target: Target{Release: true, Android: o.Android, Mac: o.Mac},
			Out:    filepath.Join(o.AppDir, ".tern", "native", "test", "app"),
		})
		if err != nil {
			return nil, err
		}
		o.App = res.App
	}
	p.Printf("  installing %s on %s\n", filepath.Base(o.App), target.name())
	if err := target.install(o.App); err != nil {
		return nil, err
	}

	var results []TestResult
	for i, path := range o.Scripts {
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		r := runScript(ctx, target, name, scripts[i], o)
		results = append(results, r)
		switch {
		case r.OK() && r.Expected:
			p.Printf("  %s %s %s\n", p.Green("✓"), name, p.Dim(fmt.Sprintf("(%s, crashed as asked)", ui.Duration(r.Time))))
		case r.OK():
			p.Printf("  %s %s %s\n", p.Green("✓"), name, p.Dim("("+ui.Duration(r.Time)+")"))
		default:
			p.Printf("  %s %s\n", p.Red("✗"), name)
			for _, f := range r.Failures {
				p.Printf("      %s\n", f)
			}
			p.Printf("      %s\n", p.Dim("log: "+r.Log))
			if r.Screenshot != "" {
				p.Printf("      %s\n", p.Dim("screenshot: "+r.Screenshot))
			}
		}
		if err := ctx.Err(); err != nil {
			return results, err
		}
	}
	return results, nil
}

// runScript launches the app with one script and waits for its end.
func runScript(ctx context.Context, target hostTarget, name string, steps []string, o TestOptions) (r TestResult) {
	r = TestResult{Script: name, Log: filepath.Join(o.Out, name+".log")}
	t := time.Now()
	defer func() { r.Time = time.Since(t) }()
	logf, err := os.Create(r.Log)
	if err != nil {
		r.Failures = append(r.Failures, err.Error())
		return r
	}
	defer func() { _ = logf.Close() }()

	// Each step takes a second or more; a step that waits for something
	// gives up after 10.
	timeout := o.Timeout
	rctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	lines := make(chan string, 256)
	var exited bool
	var lerr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(lines)
		exited, lerr = target.launch(rctx, strings.Join(steps, ";"), o.Server, lines)
	}()
	done, crashing := false, false
	for line := range lines {
		fmt.Fprintln(logf, line)
		if o.Verbose {
			fmt.Fprintf(o.Log, "    %s\n", line)
		}
		if m := scriptFail.FindStringSubmatch(line); m != nil {
			r.Failures = append(r.Failures, m[1])
		}
		if strings.Contains(line, "script: crashing") {
			crashing = true
		}
		if strings.Contains(line, "script: ignored in a store build") {
			r.Failures = append(r.Failures, "the app is a store build, which runs no scripts: test a build without -release")
			done = true
			cancel()
		}
		if m := scriptDone.FindStringSubmatch(line); m != nil && !done {
			done = true
			// The screen as the script left it.
			shot := filepath.Join(o.Out, name+".png")
			if target.screenshot(shot) == nil {
				r.Screenshot = shot
			}
			cancel()
		}
	}
	wg.Wait()
	target.stop()
	switch {
	case done:
	case crashing && exited:
		r.Crashed, r.Expected = true, true
	case exited:
		r.Crashed = true
		r.Failures = append(r.Failures, "the app stopped before the script ended: it crashed (see the log)")
	case lerr != nil && ctx.Err() == nil && !errors.Is(lerr, context.DeadlineExceeded) && !errors.Is(lerr, context.Canceled):
		r.Failures = append(r.Failures, lerr.Error())
	default:
		r.Failures = append(r.Failures, fmt.Sprintf("the script didn't end within %s", timeout))
		shot := filepath.Join(o.Out, name+".png")
		if target.screenshot(shot) == nil {
			r.Screenshot = shot
		}
	}
	return r
}

// simHost runs the app on a Simulator.
type simHost struct {
	udid, label, id string
}

func (s *simHost) name() string { return s.label }

func (s *simHost) install(app string) error {
	// Fresh: no data of an earlier run.
	_ = exec.Command("xcrun", "simctl", "terminate", s.udid, s.id).Run()
	_ = exec.Command("xcrun", "simctl", "uninstall", s.udid, s.id).Run()
	if out, err := exec.Command("xcrun", "simctl", "install", s.udid, app).CombinedOutput(); err != nil {
		return fmt.Errorf("xcrun simctl install: %w: %s", err, out)
	}
	return nil
}

func (s *simHost) launch(ctx context.Context, script, server string, lines chan<- string) (bool, error) {
	args := []string{"simctl", "launch", "--console-pty", "--terminate-running-process", s.udid, s.id, "-TernScript", script}
	if server != "" {
		args = append(args, "-TernServer", server)
	}
	cmd := exec.CommandContext(ctx, "xcrun", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return false, err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		lines <- strings.TrimRight(sc.Text(), "\r")
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	// simctl launch --console-pty returns when the app ends.
	return true, err
}

func (s *simHost) stop() { _ = exec.Command("xcrun", "simctl", "terminate", s.udid, s.id).Run() }

func (s *simHost) screenshot(path string) error {
	return exec.Command("xcrun", "simctl", "io", s.udid, "screenshot", path).Run()
}

// androidHost runs the app on an Android emulator or phone.
type androidHost struct {
	t  *androidTarget
	id string
}

func (a *androidHost) name() string {
	if a.t.emulator {
		return a.t.serial + " (emulator)"
	}
	return a.t.serial
}

func (a *androidHost) install(apk string) error {
	_, _ = a.t.adb("uninstall", a.id)
	if out, err := a.t.adb("install", "-r", "-t", "-g", apk); err != nil {
		return fmt.Errorf("adb install: %w: %s", err, out)
	}
	return nil
}

// shellQuote quotes s for the device's shell, which adb shell runs its
// arguments in.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func (a *androidHost) launch(ctx context.Context, script, server string, lines chan<- string) (bool, error) {
	_, _ = a.t.adb("logcat", "-c")
	logcat := exec.CommandContext(ctx, a.t.sdk.ADB(), "-s", a.t.serial, "logcat", "-v", "brief", "-s", "tern:V", "AndroidRuntime:E", "GoLog:V", "Go:V")
	out, err := logcat.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err := logcat.Start(); err != nil {
		return false, err
	}
	read := make(chan struct{})
	go func() {
		defer close(read)
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		for sc.Scan() {
			line := sc.Text()
			// The emulator's GL library writes to stderr, which gomobile
			// sends to the log.
			if strings.Contains(line, "s_glBindAttribLocation") {
				continue
			}
			select {
			case lines <- line:
			case <-ctx.Done():
				return
			}
		}
	}()
	// The caller closes lines when launch returns: the reader ends first.
	defer func() {
		_ = logcat.Process.Kill()
		<-read
		_ = logcat.Wait()
	}()
	start := "am start -S -W -n " + shellQuote(a.id+"/land.tern.host.TernActivity") + " --es TernScript " + shellQuote(script)
	if server != "" {
		start += " --es TernServer " + shellQuote(server)
	}
	if o, err := a.t.adb("shell", start); err != nil {
		return false, fmt.Errorf("adb shell am start: %w: %s", err, o)
	} else if strings.Contains(string(o), "Error") {
		return false, fmt.Errorf("adb shell am start: %s", o)
	}
	// The app runs until it is stopped; it crashed when its process is
	// gone.
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			if o, _ := a.t.adb("shell", "pidof", a.id); ctx.Err() == nil && strings.TrimSpace(string(o)) == "" {
				// Let logcat catch up with the crash's lines.
				time.Sleep(2 * time.Second)
				return
			}
		}
	}()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-gone:
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return true, nil
	}
}

func (a *androidHost) stop() { _, _ = a.t.adb("shell", "am", "force-stop", a.id) }

func (a *androidHost) screenshot(path string) error {
	cmd := exec.Command(a.t.sdk.ADB(), "-s", a.t.serial, "exec-out", "screencap", "-p")
	b, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("screencap: %w", err)
	}
	if len(b) == 0 {
		return errors.New("screencap: no image")
	}
	return os.WriteFile(path, b, 0o644)
}

// macHost runs the app on this Mac, as a Mac Catalyst app: its
// executable, with the script as -TernScript; its standard output has
// the host's log. The app saves its window as it ends the script
// (-TernScreenshot), as a screenshot of another app's window needs a
// permission the terminal may not have. The app's data (localStorage,
// files) stays from run to run.
type macHost struct {
	app  string
	shot string
	cmd  *exec.Cmd
}

func (m *macHost) name() string { return "this Mac" }

func (m *macHost) install(app string) error {
	if _, err := macExecutable(app); err != nil {
		return err
	}
	m.app = app
	return nil
}

func (m *macHost) launch(ctx context.Context, script, server string, lines chan<- string) (bool, error) {
	exe, err := macExecutable(m.app)
	if err != nil {
		return false, err
	}
	f, err := os.CreateTemp("", "tern-mac-shot-*.png")
	if err != nil {
		return false, err
	}
	m.shot = f.Name()
	_ = f.Close()
	_ = os.Remove(m.shot)
	// -ApplePersistenceIgnoreState: no window restored from an earlier
	// run, and no dialog asking about one after a crash (crash:go).
	args := []string{"-TernScript", script, "-TernScreenshot", m.shot, "-ApplePersistenceIgnoreState", "YES"}
	if server != "" {
		args = append(args, "-TernServer", server)
	}
	cmd := exec.Command(exe, args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return false, err
	}
	m.cmd = cmd
	read := make(chan struct{})
	go func() {
		defer close(read)
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-ctx.Done():
				// Drain, so that the app never blocks on a full pipe.
			}
		}
	}()
	var werr error
	exited := make(chan struct{})
	go func() { <-read; werr = cmd.Wait(); close(exited) }()
	select {
	case <-ctx.Done():
		// Stopped: the exit status after the signal says nothing more.
		m.stop()
		<-exited
		return false, ctx.Err()
	case <-exited:
		m.cmd = nil
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return true, werr
	}
}

func (m *macHost) stop() {
	if m.cmd == nil || m.cmd.Process == nil {
		return
	}
	_ = m.cmd.Process.Signal(syscall.SIGTERM)
	p := m.cmd.Process
	time.AfterFunc(3*time.Second, func() { _ = p.Kill() })
	m.cmd = nil
}

func (m *macHost) screenshot(path string) error {
	if m.shot == "" {
		return errors.New("no screenshot")
	}
	b, err := os.ReadFile(m.shot)
	if err != nil {
		return err
	}
	_ = os.Remove(m.shot)
	return os.WriteFile(path, b, 0o644)
}
