package mobile

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// wait returns the runtime's events once it has n.
func wait(t *testing.T, r *runtime, wake chan struct{}, n int) []hostEvent {
	t.Helper()
	var got []hostEvent
	deadline := time.After(5 * time.Second)
	for len(got) < n {
		select {
		case <-wake:
			got = append(got, r.drain()...)
		case <-deadline:
			t.Fatalf("%d of %d events: %+v", len(got), n, got)
		}
	}
	return got
}

func newTestRuntime(t *testing.T, client *http.Client, base string) (*runtime, chan struct{}) {
	wake := make(chan struct{}, 1)
	r := newRuntime(client, base, func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	})
	t.Cleanup(r.close)
	return r, wake
}

func request(t *testing.T, r *runtime, req httpRequest) {
	t.Helper()
	b, _ := json.Marshal(req)
	if _, err := r.call([]any{"http", string(b)}); err != nil {
		t.Fatal(err)
	}
}

func TestHostHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/echo":
			b, _ := io.ReadAll(r.Body)
			w.Header().Set("X-Method", r.Method)
			w.Header().Set("X-Got", r.Header.Get("X-Tern-Action"))
			_, _ = w.Write(b)
		case "/bytes":
			all := make([]byte, 256)
			for i := range all {
				all[i] = byte(i)
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(all)
		case "/moved":
			http.Redirect(w, r, "/echo", http.StatusSeeOther)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	r, wake := newTestRuntime(t, srv.Client(), srv.URL+"/app/")

	if base, _ := r.call([]any{"base"}); base != srv.URL+"/app/" {
		t.Fatalf("base: %v", base)
	}
	body := "a=1"
	request(t, r, httpRequest{ID: 1, Method: "post", URL: "/echo", Body: &body, Headers: [][2]string{{"x-tern-action", "true"}}})
	e := wait(t, r, wake, 1)[0]
	if e.Kind != "http" || e.ID != 1 || e.Status != 200 || e.Body != "a=1" || e.URL != srv.URL+"/echo" {
		t.Fatalf("POST: %+v", e)
	}
	has := func(e hostEvent, k, v string) bool {
		for _, h := range e.Headers {
			if h[0] == k && h[1] == v {
				return true
			}
		}
		return false
	}
	if !has(e, "x-method", "POST") || !has(e, "x-got", "true") {
		t.Fatalf("headers: %v", e.Headers)
	}

	// Bytes that aren't UTF-8 come as base64, every value intact.
	request(t, r, httpRequest{ID: 9, URL: "/bytes"})
	if e := wait(t, r, wake, 1)[0]; e.Body != "" || e.Body64 == "" {
		t.Fatalf("bytes: %+v", e)
	} else if b, err := base64.StdEncoding.DecodeString(e.Body64); err != nil || len(b) != 256 || b[0] != 0 || b[200] != 200 || b[255] != 255 {
		t.Fatalf("bytes: %d %v", len(b), err)
	}

	// Redirects: followed by default, given to the app with manual.
	request(t, r, httpRequest{ID: 2, URL: "../moved"})
	if e := wait(t, r, wake, 1)[0]; e.Status != 200 || e.URL != srv.URL+"/echo" {
		t.Fatalf("follow: %+v", e)
	}
	request(t, r, httpRequest{ID: 3, URL: srv.URL + "/moved", Redirect: "manual"})
	if e := wait(t, r, wake, 1)[0]; e.Status != 303 || !has(e, "location", "/echo") {
		t.Fatalf("manual: %+v", e)
	}
	request(t, r, httpRequest{ID: 4, URL: "http://127.0.0.1:1/"})
	if e := wait(t, r, wake, 1)[0]; e.ID != 4 || e.Error == "" {
		t.Fatalf("refused: %+v", e)
	}
	for _, bad := range []string{"file:///etc/passwd", "javascript:alert(1)"} {
		b, _ := json.Marshal(httpRequest{ID: 5, URL: bad})
		if _, err := r.call([]any{"http", string(b)}); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	noBase, _ := newTestRuntime(t, srv.Client(), "")
	b, _ := json.Marshal(httpRequest{ID: 6, URL: "/echo"})
	if _, err := noBase.call([]any{"http", string(b)}); err == nil || !strings.Contains(err.Error(), "mobile.server") {
		t.Errorf("relative URL without a server: %v", err)
	}
}

func TestHostTimers(t *testing.T) {
	r, wake := newTestRuntime(t, nil, "")
	// Far apart: Windows' timers tick every 15.6 ms, so 5 ms and 30 ms
	// could fire in one tick and come in ID order.
	for _, c := range [][]any{{"timer", 1, 150}, {"timer", 2, 5}, {"timer", 3, 50}, {"clear", 3}} {
		if _, err := r.call(c); err != nil {
			t.Fatal(err)
		}
	}
	got := wait(t, r, wake, 2)
	if got[0].ID != 2 || got[1].ID != 1 || got[0].Kind != "timer" {
		t.Fatalf("timers: %+v", got)
	}
	time.Sleep(60 * time.Millisecond)
	if r.pending() {
		t.Fatalf("a cleared timer fired: %+v", r.drain())
	}
	if _, err := r.call([]any{"nope"}); err == nil {
		t.Error("unknown call: no error")
	}
}

// TestCookiesPersist: a persistent cookie (Max-Age) outlives the jar, as
// "keep me signed in" outlives the app; a session cookie doesn't, and a
// cookie the server clears is gone from the file too.
func TestCookiesPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.json")
	u, _ := url.Parse("http://127.0.0.1:5173/login")
	j, err := NewCookieJar(path)
	if err != nil {
		t.Fatal(err)
	}
	j.SetCookies(u, []*http.Cookie{
		{Name: "session", Value: "s1", Path: "/", HttpOnly: true},
		{Name: "remember", Value: "r1", Path: "/", MaxAge: 3600},
		{Name: "old", Value: "o", Path: "/", Expires: time.Now().Add(-time.Hour)},
	})
	names := func(j *CookieJar) string {
		var n []string
		for _, c := range j.Cookies(u) {
			n = append(n, c.Name+"="+c.Value)
		}
		return strings.Join(n, " ")
	}
	if got := names(j); got != "session=s1 remember=r1" {
		t.Fatalf("in memory: %q", got)
	}
	j2, err := NewCookieJar(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(j2); got != "remember=r1" {
		t.Fatalf("after a restart: %q", got)
	}
	j2.SetCookies(u, []*http.Cookie{{Name: "remember", Value: "", Path: "/", MaxAge: -1}})
	j3, _ := NewCookieJar(path)
	if got := names(j3); got != "" {
		t.Fatalf("after signing out: %q", got)
	}
	j3.SetCookies(u, []*http.Cookie{{Name: "remember", Value: "r2", Path: "/", MaxAge: 60}})
	if err := j3.Clear(); err != nil {
		t.Fatal(err)
	}
	if j4, _ := NewCookieJar(path); names(j4) != "" {
		t.Fatalf("after Clear: %q", names(j4))
	}
}

// In the Android emulator the dev machine is 10.0.2.2: a Secure cookie a
// dev server sets over http there comes back, as on localhost.
func TestCookiesLoopbackAlias(t *testing.T) {
	old := loopbackAliases
	loopbackAliases = []string{"10.0.2.2"}
	defer func() { loopbackAliases = old }()
	jar, err := NewCookieJar("")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("http://10.0.2.2:5173/signup")
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "s", Path: "/", Secure: true}})
	back, _ := url.Parse("http://10.0.2.2:5173/")
	if got := jar.Cookies(back); len(got) != 1 || got[0].Value != "s" {
		t.Fatalf("cookies for the alias: %v", got)
	}
	other, _ := url.Parse("http://10.0.2.3:5173/")
	if got := jar.Cookies(other); len(got) != 0 {
		t.Fatalf("cookies for another host: %v", got)
	}
}

// TestImageCookies: an image on the app's server is loaded with the
// app's session; one on any other host, port or scheme gets no cookies.
func TestImageCookies(t *testing.T) {
	b := NewBridge(Options{})
	if err := b.SetServer("http://127.0.0.1:5173", ""); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("http://127.0.0.1:5173/login")
	b.opts.HTTP.Jar.SetCookies(u, []*http.Cookie{
		{Name: "session", Value: "s1", Path: "/", HttpOnly: true},
		{Name: "theme", Value: "dark", Path: "/settings"},
	})
	for url, want := range map[string]string{
		"http://127.0.0.1:5173/avatars/1.png":     "session=s1",
		"http://127.0.0.1:5173/settings/a.png":    "theme=dark; session=s1", // longer paths first
		"http://127.0.0.1:5174/avatars/1.png":     "",
		"https://127.0.0.1:5173/avatars/1.png":    "",
		"http://cdn.example.com/avatars/1.png":    "",
		"http://127.0.0.1.example.com:5173/a.png": "",
		"data:image/png;base64,AAAA":              "",
		"file:///tmp/a.png":                       "",
		"::bad":                                   "",
	} {
		if got := b.ImageCookies(url); got != want {
			t.Errorf("%s: %q, want %q", url, got, want)
		}
	}
}
