package mobile

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestCrashChild is the process TestGoPanicLeavesReport crashes: it
// starts crash reports in TERN_CRASH_DIR and panics on another goroutine.
func TestCrashChild(t *testing.T) {
	dir := os.Getenv("TERN_CRASH_DIR")
	if dir == "" {
		t.Skip("run by TestGoPanicLeavesReport")
	}
	if err := StartCrashReports(dir, CrashInfo{App: "Todos", Version: "1.2.0", Build: "7", OS: "iOS 18.2", Device: "iPhone16,1"}); err != nil {
		t.Fatal(err)
	}
	done := make(chan bool)
	go func() {
		defer close(done)
		var xs []int
		_ = xs[3] // index out of range
	}()
	<-done
}

// A Go panic on any goroutine leaves the runtime's crash output, which
// the next start turns into a report.
func TestGoPanicLeavesReport(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashChild$", "-test.count=1")
	cmd.Env = append(os.Environ(), "TERN_CRASH_DIR="+dir)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the child didn't crash:\n%s", out)
	}
	collectCrashes(dir)
	rs, err := PendingCrashes(dir)
	if err != nil || len(rs) != 1 {
		t.Fatalf("reports %+v, %v", rs, err)
	}
	r := rs[0]
	if r.Kind != "go" || !strings.HasPrefix(r.Message, "panic: runtime error: index out of range [3] with length 0") {
		t.Errorf("kind %q, message %q", r.Kind, r.Message)
	}
	if !strings.Contains(r.Stack, "goroutine ") || !strings.Contains(r.Stack, "TestCrashChild") {
		t.Errorf("stack:\n%s", r.Stack)
	}
	if r.App != "Todos" || r.Version != "1.2.0" || r.Build != "7" || r.OS != "iOS 18.2" || r.Device != "iPhone16,1" {
		t.Errorf("app and phone: %+v", r)
	}
	if time.Since(r.Time) > time.Minute || r.ID == "" {
		t.Errorf("time %v, id %q", r.Time, r.ID)
	}
	if fs, _ := filepath.Glob(filepath.Join(dir, "*.crash")); len(fs) != 0 {
		t.Errorf("raw files left: %v", fs)
	}
}

func TestCollectCrashes(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 18, 10, 4, 5, 0, time.UTC)
	write := func(name, s string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, at, at)
	}
	head := crashHeaderText(CrashReport{Kind: "go", App: "Todos", Version: "1.0", Build: "1", OS: "iOS 18.2", Device: "iPhone16,1"})
	// A run that didn't crash: only the header.
	write("go.crash", head)
	collectCrashes(dir)
	if rs, _ := PendingCrashes(dir); len(rs) != 0 {
		t.Fatalf("a run without a crash: %+v", rs)
	}

	// Go's crash, the abort it ends in as the Swift host saw it, and a
	// Java exception.
	write("go.crash", head+"panic: boom\n\ngoroutine 1 [running]:\nmain.main()\n")
	write("swift.crash", crashHeaderText(CrashReport{Kind: "swift", Message: "SIGABRT"})+"0 Todos 0x1\n")
	write("java-1.crash", crashHeaderText(CrashReport{Kind: "java", Time: at.Add(-time.Hour), Message: "java.lang.IllegalStateException: x", App: "Todos"})+"thread: main\n\tat a.b(c.java:1)\n")
	write("junk.crash", "not a crash file")
	collectCrashes(dir)
	rs, _ := PendingCrashes(dir)
	var got []string
	for _, r := range rs {
		got = append(got, r.Kind+" "+r.Message+" "+r.Time.Format(time.RFC3339))
	}
	want := []string{"java java.lang.IllegalStateException: x 2026-12-18T09:04:05Z", "go panic: boom 2026-12-18T10:04:05Z"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("reports\n%q\nwant\n%q", got, want)
	}
	if rs[1].Stack != "panic: boom\n\ngoroutine 1 [running]:\nmain.main()" {
		t.Errorf("stack %q", rs[1].Stack)
	}
	if err := RemoveCrash(dir, rs[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := RemoveCrash(dir, "../x"); err != nil {
		t.Fatal(err)
	}
	if rs, _ := PendingCrashes(dir); len(rs) != 1 || rs[0].Kind != "go" {
		t.Fatalf("after remove: %+v", rs)
	}

	// The newest 20 are kept.
	for i := range 25 {
		write(fmt.Sprintf("java-%d.crash", i), crashHeaderText(CrashReport{Kind: "java", Time: at.Add(time.Duration(i) * time.Minute), Message: fmt.Sprint(i)})+"x\n")
	}
	collectCrashes(dir)
	rs, _ = PendingCrashes(dir)
	if len(rs) != maxCrashReports || rs[0].Message != "5" || rs[len(rs)-1].Message != "24" {
		t.Fatalf("%d reports, %q to %q", len(rs), rs[0].Message, rs[len(rs)-1].Message)
	}
}

// mobile.crashReports: reports go to the app's server, with its cookies,
// and only the ones it took are removed.
func TestSendCrashes(t *testing.T) {
	dir := t.TempDir()
	for i, kind := range []string{"go", "java"} {
		r := CrashReport{ID: fmt.Sprintf("r%d", i), Kind: kind, Time: time.Unix(int64(i), 0).UTC(), Message: kind + " crash"}
		b, _ := json.Marshal(r)
		_ = os.WriteFile(filepath.Join(dir, r.ID+".json"), b, 0o600)
	}
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var rep CrashReport
		_ = json.Unmarshal(b, &rep)
		mu.Lock()
		got = append(got, r.Method+" "+r.URL.Path+" "+r.Header.Get("Content-Type")+" "+rep.Message+" "+r.Header.Get("Cookie"))
		mu.Unlock()
		if rep.Kind == "java" {
			http.Error(w, "no", http.StatusInternalServerError)
		}
	}))
	defer srv.Close()
	jar, _ := NewCookieJar("")
	client := &http.Client{Jar: jar}
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	jar.SetCookies(req.URL, []*http.Cookie{{Name: "session", Value: "s1"}})

	if n := sendCrashes(context.Background(), client, srv.URL, "//evil.example/x", dir); n != 0 || len(got) != 0 {
		t.Fatalf("a path to another host: %d, %v", n, got)
	}
	if n := sendCrashes(context.Background(), client, srv.URL, "/native/crashes", dir); n != 1 {
		t.Fatalf("sent %d", n)
	}
	want := []string{
		"POST /native/crashes application/json go crash session=s1",
		"POST /native/crashes application/json java crash session=s1",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("requests\n%q\nwant\n%q", got, want)
	}
	rs, _ := PendingCrashes(dir)
	if len(rs) != 1 || rs[0].Kind != "java" {
		t.Fatalf("left: %+v", rs)
	}
	// Offline: nothing is lost.
	if n := sendCrashes(context.Background(), client, "http://127.0.0.1:1", "/native/crashes", dir); n != 0 {
		t.Fatalf("sent %d offline", n)
	}
	if rs, _ := PendingCrashes(dir); len(rs) != 1 {
		t.Fatalf("left offline: %+v", rs)
	}
}

// The app's crashes.pending() and crashes.remove() reach the reports in
// the data directory.
func TestCrashCalls(t *testing.T) {
	r, _ := newTestRuntime(t, nil, "")
	r.dataDir = t.TempDir()
	if v, err := r.call([]any{"crash", "list"}); err != nil || v != "[]" {
		t.Fatalf("no reports: %v, %v", v, err)
	}
	dir := CrashDir(r.dataDir)
	_ = os.MkdirAll(dir, 0o700)
	b, _ := json.Marshal(CrashReport{ID: "x1", Kind: "go", Message: "panic: boom"})
	_ = os.WriteFile(filepath.Join(dir, "x1.json"), b, 0o600)
	v, err := r.call([]any{"crash", "list"})
	if err != nil || !strings.Contains(v.(string), `"message":"panic: boom"`) {
		t.Fatalf("list: %v, %v", v, err)
	}
	if _, err := r.call([]any{"crash", "remove", "x1"}); err != nil {
		t.Fatal(err)
	}
	if v, _ := r.call([]any{"crash", "list"}); v != "[]" {
		t.Fatalf("after remove: %v", v)
	}
}
