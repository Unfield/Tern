package mobile

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"
)

// Crash reports (docs/native/device-apis.md, Crash reports). A crash leaves a file in
// the app's crash directory (<data dir>/crashes), and the next start
// turns it into a report the app reads with crashes.pending() and may
// send to its own server:
//
//   - A Go panic or fatal error, in the compiled bundle or in Go code on
//     any goroutine: the Go runtime writes its crash output (the panic and
//     every goroutine's stack) to go.crash, whose header StartCrashReports
//     wrote (runtime/debug.SetCrashOutput).
//   - A crash in a host: the Swift host's handlers (an uncaught
//     Objective-C exception, a Swift runtime error's SIGTRAP or SIGILL, an
//     abort) and the Java host's uncaught exception handler write a file
//     of the same format, <kind>-<time>.crash.
//
// A raw file is a header of "key: value" lines, an empty line, and the
// stack:
//
//	tern-crash 1
//	kind: swift
//	time: 2026-12-18T10:04:05Z
//	app: Todos
//	version: 1.1.0
//	build: 2
//	os: iOS 18.2
//	device: iPhone16,1
//	message: SIGTRAP
//
//	0 Todos 0x0000000102b4c8f4 …
//
// A report has no user data the app didn't put in a panic's message: no
// view contents, no cookies, no identifiers of the phone or the user.

// CrashReport is one crash, as crashes.pending() gives it to the app
// and as the app's server receives it (mobile.crashReports).
type CrashReport struct {
	// ID names the report, for crashes.remove.
	ID string `json:"id"`
	// Time is when the app crashed.
	Time time.Time `json:"time"`
	// Kind is where: "go" (a panic or fatal error in Go, which includes
	// the compiled app), "swift" (the iOS host) or "java" (the Android
	// host).
	Kind string `json:"kind"`
	// Message is the panic's or exception's message, or the signal.
	Message string `json:"message"`
	// Stack is the stack trace: for Go every goroutine's, for the hosts
	// the crashing thread's.
	Stack string `json:"stack"`
	// App, Version and Build are the app's name, version and build
	// number when it crashed.
	App     string `json:"app"`
	Version string `json:"version"`
	Build   string `json:"build"`
	// OS is the system and its version, such as "iOS 18.2" or "Android
	// 15 (API 35)"; Device the model, such as "iPhone16,1" or "Pixel 8".
	OS     string `json:"os"`
	Device string `json:"device"`
}

// CrashInfo is what every report of this run says about the app and
// the phone.
type CrashInfo struct {
	App, Version, Build, OS, Device string
}

const (
	// maxCrashReports is how many reports are kept: the newest.
	maxCrashReports = 20
	// maxCrashStack bounds a report's stack (Go's lists every goroutine).
	maxCrashStack = 64 << 10
	// crashHeader starts a raw crash file.
	crashHeader = "tern-crash 1"
)

var crashState struct {
	sync.Mutex
	dir  string
	file *os.File
}

// CrashDir is the crash directory in an app's data directory.
func CrashDir(dataDir string) string {
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, "crashes")
}

// StartCrashReports turns the crash files earlier runs left in dir into
// reports, and makes a Go panic or fatal error in this run leave one:
// the host calls it once, early, with the app's version and the phone's
// system and model. A later call with the same dir does nothing.
func StartCrashReports(dir string, info CrashInfo) error {
	crashState.Lock()
	defer crashState.Unlock()
	if dir == "" || crashState.dir == dir {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	collectCrashes(dir)
	f, err := os.OpenFile(filepath.Join(dir, "go.crash"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	// The time is the file's: when the runtime wrote the crash.
	h := crashHeaderText(CrashReport{Kind: "go", App: info.App, Version: info.Version, Build: info.Build, OS: info.OS, Device: info.Device})
	if _, err := f.WriteString(h); err != nil {
		_ = f.Close()
		return err
	}
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		_ = f.Close()
		return err
	}
	if crashState.file != nil {
		_ = crashState.file.Close()
	}
	crashState.dir, crashState.file = dir, f
	return nil
}

// crashHeaderText is a raw file's header for r, with the empty line.
func crashHeaderText(r CrashReport) string {
	var b strings.Builder
	b.WriteString(crashHeader + "\n")
	line := func(k, v string) {
		if v != "" {
			fmt.Fprintf(&b, "%s: %s\n", k, strings.ReplaceAll(v, "\n", " "))
		}
	}
	line("kind", r.Kind)
	if !r.Time.IsZero() {
		line("time", r.Time.UTC().Format(time.RFC3339))
	}
	line("app", r.App)
	line("version", r.Version)
	line("build", r.Build)
	line("os", r.OS)
	line("device", r.Device)
	line("message", r.Message)
	b.WriteString("\n")
	return b.String()
}

// parseCrash reads a raw crash file; ok is false when it records no
// crash (a run's go.crash that only has its header).
func parseCrash(b []byte, modTime time.Time) (r CrashReport, ok bool) {
	head, body, _ := bytes.Cut(b, []byte("\n\n"))
	sc := bufio.NewScanner(bytes.NewReader(head))
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			first = false
			if line != crashHeader {
				return r, false
			}
			continue
		}
		k, v, _ := strings.Cut(line, ": ")
		switch k {
		case "kind":
			r.Kind = v
		case "time":
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				r.Time = t
			}
		case "app":
			r.App = v
		case "version":
			r.Version = v
		case "build":
			r.Build = v
		case "os":
			r.OS = v
		case "device":
			r.Device = v
		case "message":
			r.Message = v
		}
	}
	if first {
		return r, false
	}
	stack := strings.TrimSpace(string(body))
	if stack == "" && r.Message == "" {
		return r, false
	}
	if r.Message == "" {
		r.Message = goCrashMessage(stack)
	}
	if len(stack) > maxCrashStack {
		stack = stack[:maxCrashStack] + "\n…"
	}
	r.Stack = stack
	if r.Time.IsZero() {
		r.Time = modTime.UTC()
	}
	r.Time = r.Time.Truncate(time.Second)
	return r, true
}

// goCrashMessage is the Go runtime's crash output's first line that
// says what happened: "panic: …" or "fatal error: …".
func goCrashMessage(out string) string {
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: ") || strings.HasPrefix(line, "SIG") {
			return strings.TrimSpace(line)
		}
	}
	first, _, _ := strings.Cut(out, "\n")
	return strings.TrimSpace(first)
}

// collectCrashes turns the raw crash files in dir into reports
// (<id>.json), and keeps the newest maxCrashReports.
func collectCrashes(dir string) {
	raws, _ := filepath.Glob(filepath.Join(dir, "*.crash"))
	var found []CrashReport
	for _, path := range raws {
		b, err := os.ReadFile(path)
		st, serr := os.Stat(path)
		if err != nil || serr != nil {
			continue
		}
		if r, ok := parseCrash(b, st.ModTime()); ok {
			found = append(found, r)
		}
		_ = os.Remove(path)
	}
	// A Go crash ends in abort(), which the Swift host's handler may see
	// too: the Go report says more.
	var keep []CrashReport
	for _, r := range found {
		if r.Kind != "go" && r.Message == "SIGABRT" && hasGoCrashNear(found, r.Time) {
			continue
		}
		keep = append(keep, r)
	}
	for _, r := range keep {
		r.ID = r.Time.UTC().Format("20060102T150405Z") + "-" + randomHex(4)
		b, err := json.Marshal(r)
		if err != nil {
			continue
		}
		_ = os.WriteFile(filepath.Join(dir, r.ID+".json"), b, 0o600)
	}
	all, _ := PendingCrashes(dir)
	for i := 0; i < len(all)-maxCrashReports; i++ {
		_ = RemoveCrash(dir, all[i].ID)
	}
}

func hasGoCrashNear(rs []CrashReport, t time.Time) bool {
	for _, r := range rs {
		if r.Kind == "go" && r.Time.Sub(t).Abs() <= 5*time.Second {
			return true
		}
	}
	return false
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// PendingCrashes returns the reports in dir, oldest first.
func PendingCrashes(dir string) ([]CrashReport, error) {
	if dir == "" {
		return nil, nil
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []CrashReport
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var r CrashReport
		if json.Unmarshal(b, &r) == nil && r.ID != "" {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Time.Equal(out[j].Time) {
			return out[i].Time.Before(out[j].Time)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// RemoveCrash deletes report id from dir. An unknown id is no error.
func RemoveCrash(dir, id string) error {
	if dir == "" || id == "" || strings.ContainsAny(id, `/\.`) {
		return nil
	}
	err := os.Remove(filepath.Join(dir, id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// sendCrashes posts each pending report to the app's server at path
// (mobile.crashReports), as JSON, with the app's cookies, and removes
// the ones the server took (a 2xx answer). The rest wait for the next
// start.
func sendCrashes(ctx context.Context, client *http.Client, baseURL, path, dir string) (sent int) {
	if client == nil || baseURL == "" || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return 0
	}
	rs, _ := PendingCrashes(dir)
	url := strings.TrimRight(baseURL, "/") + path
	for _, r := range rs {
		b, err := json.Marshal(r)
		if err != nil {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
		if err != nil {
			return sent
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			return sent // offline: the next start tries again
		}
		_ = res.Body.Close()
		if res.StatusCode >= 200 && res.StatusCode < 300 {
			_ = RemoveCrash(dir, r.ID)
			sent++
		}
	}
	return sent
}

// Crash panics with message: the crash:go script step, to try crash
// reports.
func Crash(message string) { panic("mobile: " + message) }
