package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func pageCall(t *testing.T, r *runtime, id int, u string) {
	t.Helper()
	b, _ := json.Marshal(pageRequest{ID: id, URL: u})
	if _, err := r.call([]any{"page", string(b)}); err != nil {
		t.Fatal(err)
	}
}

// pageEvents waits for page request id's events up to the one that's done.
func pageEvents(t *testing.T, r *runtime, wake chan struct{}, id int) []hostEvent {
	t.Helper()
	var got []hostEvent
	deadline := time.After(5 * time.Second)
	for {
		select {
		case <-wake:
			for _, e := range r.drain() {
				if e.Kind == pageEvent && e.ID == id {
					got = append(got, e)
					if e.Done {
						return got
					}
				}
			}
		case <-deadline:
			t.Fatalf("page %d isn't done: %+v", id, got)
		}
	}
}

func body(es []hostEvent) string {
	var b strings.Builder
	for _, e := range es {
		b.WriteString(e.Body)
	}
	return b.String()
}

// pageServer serves page data: /__data.json and /a/__data.json are
// data; /secret/__data.json asks not to be kept; /down answers 502 as a
// proxy does.
func pageServer(t *testing.T) *httptest.Server {
	t.Helper()
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, no-store") // kit's default: kept anyway
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: r.URL.Query().Get("as"), Path: "/"})
			return
		case "/secret/__data.json":
			w.Header().Set("Tern-Native-Cache", "no-store")
		case "/missing/__data.json":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"type":"error","status":404}`))
			return
		}
		ck, _ := r.Cookie("session")
		who := ""
		if ck != nil {
			who = ck.Value
		}
		_, _ = w.Write([]byte(`{"type":"data","status":200,"nodes":[{"who":"` + who + `","n":` + string(rune('0'+n%10)) + `}]}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestPageCache: page data the server sent is what the page gets when
// the server can't be reached, marked with when it was fetched; the
// server's explicit no-store, errors and another user's cookies keep it
// out.
func TestPageCache(t *testing.T) {
	srv := pageServer(t)
	jar, _ := NewCookieJar("")
	client := &http.Client{Jar: jar}
	dir := t.TempDir()
	r, wake := newTestRuntime(t, client, srv.URL+"/")
	r.cache = openPageCache(dir)

	before := time.Now()
	pageCall(t, r, 1, srv.URL+"/a/__data.json?x=1")
	es := pageEvents(t, r, wake, 1)
	if es[0].Status != 200 || es[0].Cached != 0 || !strings.Contains(body(es), `"who":""`) {
		t.Fatalf("from the server: %+v", es)
	}
	pageCall(t, r, 2, srv.URL+"/secret/__data.json")
	pageEvents(t, r, wake, 2)
	pageCall(t, r, 3, srv.URL+"/missing/__data.json")
	pageEvents(t, r, wake, 3)
	if n := r.cache.len(); n != 1 {
		t.Fatalf("%d responses kept, want 1 (not the no-store one, nor the 404)", n)
	}
	fresh := body(es)

	srv.Close()
	pageCall(t, r, 4, srv.URL+"/a/__data.json?x=1")
	es = pageEvents(t, r, wake, 4)
	if len(es) != 1 || es[0].Status != 200 || es[0].Body != fresh || es[0].Cached < before.UnixMilli() || es[0].Cached > time.Now().UnixMilli() {
		t.Fatalf("cached: %+v", es)
	}
	// Another query is another page; the secret page wasn't kept.
	for i, u := range []string{"/a/__data.json?x=2", "/secret/__data.json"} {
		pageCall(t, r, 5+i, srv.URL+u)
		if es := pageEvents(t, r, wake, 5+i); es[0].Error == "" {
			t.Fatalf("%s: %+v", u, es)
		}
	}

	// A new run (a relaunch) finds the cache on disk.
	cachesMu.Lock()
	delete(caches, dir)
	cachesMu.Unlock()
	r2, wake2 := newTestRuntime(t, client, srv.URL+"/")
	r2.cache = openPageCache(dir)
	pageCall(t, r2, 1, srv.URL+"/a/__data.json?x=1")
	if es := pageEvents(t, r2, wake2, 1); es[0].Body != fresh || es[0].Cached == 0 {
		t.Fatalf("after a relaunch: %+v", es)
	}

	// Another user's cookies: nothing is shown, and the files are gone.
	u, _ := url.Parse(srv.URL)
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "grace", Path: "/"}})
	pageCall(t, r2, 2, srv.URL+"/a/__data.json?x=1")
	if es := pageEvents(t, r2, wake2, 2); es[0].Error == "" {
		t.Fatalf("another user sees the cache: %+v", es)
	}
	if n := r2.cache.len(); n != 0 {
		t.Fatalf("%d responses kept for another user", n)
	}
}

// TestPageCacheSignOut: a response that changes the cookies (signing in
// or out) empties the cache at once, even for a fetch.
func TestPageCacheSignOut(t *testing.T) {
	srv := pageServer(t)
	jar, _ := NewCookieJar("")
	r, wake := newTestRuntime(t, &http.Client{Jar: jar}, srv.URL+"/")
	r.cache = openPageCache("")
	request(t, r, httpRequest{ID: 1, Method: "GET", URL: srv.URL + "/login?as=ada"})
	wait(t, r, wake, 1)
	pageCall(t, r, 2, srv.URL+"/__data.json")
	if es := pageEvents(t, r, wake, 2); !strings.Contains(body(es), `"who":"ada"`) {
		t.Fatalf("signed in: %+v", es)
	}
	if r.cache.len() != 1 {
		t.Fatal("not kept")
	}
	request(t, r, httpRequest{ID: 3, Method: "GET", URL: srv.URL + "/login?as=grace"})
	wait(t, r, wake, 1)
	if n := r.cache.len(); n != 0 {
		t.Fatalf("the cache keeps %d of ada's pages after grace signed in", n)
	}
}

// TestPageOffline: without a network the cache answers at once; with no
// copy, the server is asked anyway. A proxy's 502 counts as unreachable.
func TestPageOffline(t *testing.T) {
	srv := pageServer(t)
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}))
	defer down.Close()
	r, wake := newTestRuntime(t, srv.Client(), srv.URL+"/")
	r.cache = openPageCache("")
	r.env = &env{}
	pageCall(t, r, 1, srv.URL+"/__data.json")
	fresh := body(pageEvents(t, r, wake, 1))
	r.env.setOnline(false)
	pageCall(t, r, 2, srv.URL+"/__data.json")
	if es := pageEvents(t, r, wake, 2); es[0].Body != fresh || es[0].Cached == 0 {
		t.Fatalf("offline: %+v", es)
	}
	pageCall(t, r, 3, srv.URL+"/a/__data.json")
	if es := pageEvents(t, r, wake, 3); es[0].Cached != 0 || es[0].Status != 200 {
		t.Fatalf("offline, nothing cached: %+v", es)
	}

	r.env.setOnline(true)
	r.cache.put(r.user(), down.URL+"/__data.json", fresh, time.Now())
	pageCall(t, r, 4, down.URL+"/__data.json")
	if es := pageEvents(t, r, wake, 4); es[0].Body != fresh || es[0].Cached == 0 {
		t.Fatalf("behind a proxy: %+v", es)
	}
}

// TestPageStreams: a page's streamed values arrive one by one, before
// the response ends.
func TestPageStreams(t *testing.T) {
	next := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"type":"data","status":200,"deferred":true,"nodes":[{"slow":{"__tern_deferred":1}}]}` + "\n"))
		w.(http.Flusher).Flush()
		<-next
		_, _ = w.Write([]byte(`{"id":1,"data":"done"}` + "\n"))
	}))
	defer srv.Close()
	r, wake := newTestRuntime(t, srv.Client(), srv.URL+"/")
	r.cache = openPageCache("")
	pageCall(t, r, 1, srv.URL+"/__data.json")
	first := wait(t, r, wake, 1)[0]
	if first.Done || !strings.Contains(first.Body, `"deferred":true`) || first.Status != 200 {
		t.Fatalf("first: %+v", first)
	}
	close(next)
	rest := pageEvents(t, r, wake, 1)
	if body(rest) != `{"id":1,"data":"done"}`+"\n" {
		t.Fatalf("rest: %+v", rest)
	}
	// The whole response is kept.
	body, _, ok := r.cache.get(r.user(), srv.URL+"/__data.json")
	if !ok || strings.Count(body, "\n") != 2 {
		t.Fatalf("kept %q", body)
	}
}

// TestPageCacheSize: the cache stays under its size, dropping the
// responses used least recently.
func TestPageCacheSize(t *testing.T) {
	c := openPageCache(t.TempDir())
	big := strings.Repeat("x", maxCachedPage/2)
	at := time.Now()
	for i := range 2 * maxPageCache / len(big) {
		c.put("u", "http://x/"+string(rune('a'+i)), big, at.Add(time.Duration(i)*time.Second))
	}
	if c.total > maxPageCache {
		t.Fatalf("%d bytes kept", c.total)
	}
	if _, _, ok := c.get("u", "http://x/a"); ok {
		t.Fatal("the oldest is kept")
	}
	last := "http://x/" + string(rune('a'+2*maxPageCache/len(big)-1))
	if _, _, ok := c.get("u", last); !ok {
		t.Fatal("the newest is gone")
	}
	c.put("u", "http://x/huge", strings.Repeat("x", maxCachedPage+1), at)
	if _, _, ok := c.get("u", "http://x/huge"); ok {
		t.Fatal("a response over the limit is kept")
	}
}
