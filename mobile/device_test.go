package mobile

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorage(t *testing.T) {
	dir := t.TempDir()
	r, _ := newTestRuntime(t, nil, "")
	r.local = localStore(dir)
	call := func(args ...any) any {
		t.Helper()
		v, err := r.call(append([]any{"storage"}, args...))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if v := call("local", "get", "a"); v != nil {
		t.Fatalf("get of nothing: %v", v)
	}
	call("local", "set", "a", "1")
	call("local", "set", "b", "zwei")
	call("local", "set", "a", "eins")
	if v := call("local", "get", "a"); v != "eins" {
		t.Fatalf("get a: %v", v)
	}
	if n := call("local", "length"); n != 2 {
		t.Fatalf("length %v", n)
	}
	if k := call("local", "key", 1); k != "b" {
		t.Fatalf("key 1: %v", k)
	}
	if k := call("local", "key", 2); k != nil {
		t.Fatalf("key 2: %v", k)
	}
	// Kept in a file, written after the JavaScript's turn: a new store
	// (another launch) reads it.
	r.local.persist()
	r.local.wait()
	b, err := os.ReadFile(filepath.Join(dir, "localStorage.json"))
	if err != nil || string(b) != `[["a","eins"],["b","zwei"]]` {
		t.Fatalf("file: %s, %v", b, err)
	}
	storesMu.Lock()
	delete(stores, filepath.Join(dir, "localStorage.json"))
	storesMu.Unlock()
	again := localStore(dir)
	if v, _ := again.call("get", "b", nil); v != "zwei" {
		t.Fatalf("after a launch: %v", v)
	}
	call("local", "remove", "a")
	if v := call("local", "keys"); v != `["b"]` {
		t.Fatalf("keys: %v", v)
	}
	call("local", "clear")
	if n := call("local", "length"); n != 0 {
		t.Fatalf("length after clear: %v", n)
	}

	// The quota: 5 million UTF-16 code units, as in browsers.
	big := strings.Repeat("x", storageQuota-1)
	if ok := call("local", "set", "k", big); ok != true {
		t.Fatalf("set at the quota: %v", ok)
	}
	if ok := call("local", "set", "k2", "xy"); ok != false {
		t.Fatalf("set over the quota: %v", ok)
	}
	call("local", "clear")

	// sessionStorage is the process's, kept in memory.
	call("session", "set", "s", "1")
	r2, _ := newTestRuntime(t, nil, "")
	if v, _ := r2.call([]any{"storage", "session", "get", "s"}); v != "1" {
		t.Fatalf("session in another app of the process: %v", v)
	}
	call("session", "clear")
}

func TestDeviceAnswers(t *testing.T) {
	r, wake := newTestRuntime(t, nil, "")
	dir := t.TempDir()
	photo := filepath.Join(dir, "photo.jpg")
	if err := os.WriteFile(photo, []byte("\xff\xd8jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Before the picker answered with it, the file isn't the app's.
	if _, err := r.call([]any{"file", "read", photo}); err == nil {
		t.Fatal("read a file nobody picked")
	}
	ans := `{"value":[{"path":` + jsonString(photo) + `,"name":"photo.jpg","type":"image/jpeg","size":6}]}`
	r.answer(7, ans)
	e := wait(t, r, wake, 1)[0]
	if e.Kind != "device" || e.ID != 7 || e.Body != ans {
		t.Fatalf("answer: %+v", e)
	}
	v, err := r.call([]any{"file", "read", photo})
	if err != nil || v != base64.StdEncoding.EncodeToString([]byte("\xff\xd8jpeg")) {
		t.Fatalf("read: %v, %v", v, err)
	}
	if v, err := r.call([]any{"file", "text", photo}); err != nil || v != "\xff\xd8jpeg" {
		t.Fatalf("text: %q, %v", v, err)
	}
	if _, err := r.call([]any{"file", "read", filepath.Join(dir, "other")}); err == nil {
		t.Fatal("read another file")
	}

	r.env = &env{languages: []string{"de-DE", "en-US"}, passkeys: true}
	if v, _ := r.call([]any{"env"}); v != `{"languages":["de-DE","en-US"],"online":true,"passkeys":true}` {
		t.Fatalf("env: %v", v)
	}
	r.env.setOnline(false)
	if v, _ := r.call([]any{"env"}); !strings.Contains(v.(string), `"online":false`) {
		t.Fatalf("env offline: %v", v)
	}
}

// TestShareFiles: navigator.share's files are written under their own
// names in a directory of their own, next to the page cache; only picked
// files are copied.
func TestShareFiles(t *testing.T) {
	r, wake := newTestRuntime(t, nil, "")
	caches := t.TempDir()
	r.cacheDir = filepath.Join(caches, "tern-pages")
	if err := os.MkdirAll(filepath.Join(caches, "tern-share", "old"), 0o700); err != nil {
		t.Fatal(err)
	}
	share := func(name, src, data string) (string, error) {
		v, err := r.call([]any{"file", "share", name, src, data})
		s, _ := v.(string)
		return s, err
	}
	p1, err := share("Report 2026.csv", "", base64.StdEncoding.EncodeToString([]byte("a,b\n")))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p1) != "Report 2026.csv" || !strings.HasPrefix(p1, filepath.Join(caches, "tern-share")+string(filepath.Separator)) {
		t.Fatalf("path %s", p1)
	}
	if b, _ := os.ReadFile(p1); string(b) != "a,b\n" {
		t.Fatalf("written %q", b)
	}
	if _, err := os.Stat(filepath.Join(caches, "tern-share", "old")); !os.IsNotExist(err) {
		t.Fatal("what an earlier run shared is still there")
	}
	// The same name again: another directory.
	p2, _ := share("Report 2026.csv", "", "")
	if p2 == p1 || filepath.Base(p2) != "Report 2026.csv" {
		t.Fatalf("again: %s", p2)
	}
	// A name can't leave the directory.
	if p, _ := share("../../etc/passwd", "", ""); filepath.Base(p) != "passwd" || !strings.HasPrefix(p, filepath.Join(caches, "tern-share")) {
		t.Fatalf("escaped: %s", p)
	}
	if p, _ := share("..", "", ""); filepath.Base(p) != "file" {
		t.Fatalf("dots: %s", p)
	}
	// A picked file is copied; any other isn't.
	photo := filepath.Join(t.TempDir(), "IMG_1.jpg")
	_ = os.WriteFile(photo, []byte("jpeg"), 0o600)
	if _, err := share("x.jpg", photo, ""); err == nil {
		t.Fatal("shared a file nobody picked")
	}
	r.answer(1, `{"value":[{"path":`+jsonString(photo)+`}]}`)
	wait(t, r, wake, 1)
	p3, err := share("Holiday.jpg", photo, "")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p3); string(b) != "jpeg" || filepath.Base(p3) != "Holiday.jpg" {
		t.Fatalf("copied %s: %q", p3, b)
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// TestUpload: a FormData body with a picked file goes as
// multipart/form-data, the file read from disk.
func TestUpload(t *testing.T) {
	type part struct{ name, file, typ, body string }
	got := make(chan []part, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mr := multipart.NewReader(req.Body, params["boundary"])
		var ps []part
		for {
			p, err := mr.NextPart()
			if err != nil {
				break
			}
			b, _ := io.ReadAll(p)
			ps = append(ps, part{p.FormName(), p.FileName(), p.Header.Get("Content-Type"), string(b)})
		}
		got <- ps
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	r, wake := newTestRuntime(t, srv.Client(), srv.URL)
	photo := filepath.Join(t.TempDir(), "IMG_1.jpg")
	if err := os.WriteFile(photo, []byte("JPEGDATA"), 0o600); err != nil {
		t.Fatal(err)
	}
	title := "Urlaub"
	form := []formPart{
		{Name: "title", Value: &title},
		{Name: "photo", File: "IMG_1.jpg", Type: "image/jpeg", Path: photo},
		{Name: "note", File: "note.txt", Type: "text/plain", Data: base64.StdEncoding.EncodeToString([]byte("hallo"))},
	}
	// Not picked yet: refused.
	b, _ := json.Marshal(httpRequest{ID: 1, Method: "POST", URL: "/up", Form: form})
	if _, err := r.call([]any{"http", string(b)}); err == nil {
		t.Fatal("uploaded a file nobody picked")
	}
	r.answer(1, `{"value":[{"path":`+jsonString(photo)+`}]}`)
	wait(t, r, wake, 1)
	request(t, r, httpRequest{ID: 2, Method: "POST", URL: "/up", Form: form})
	e := wait(t, r, wake, 1)[0]
	if e.Status != 200 || e.Body != "ok" {
		t.Fatalf("response: %+v", e)
	}
	ps := <-got
	want := []part{{"title", "", "", "Urlaub"}, {"photo", "IMG_1.jpg", "image/jpeg", "JPEGDATA"}, {"note", "note.txt", "text/plain", "hallo"}}
	if len(ps) != len(want) {
		t.Fatalf("parts: %+v", ps)
	}
	for i := range want {
		if ps[i].name != want[i].name || ps[i].file != want[i].file || ps[i].body != want[i].body || (want[i].typ != "" && ps[i].typ != want[i].typ) {
			t.Fatalf("part %d: %+v, want %+v", i, ps[i], want[i])
		}
	}
}

// TestDevicePatches: operation 21 is a device patch, an answer reaches
// the app at the next Tick, and navigator's state and matchMedia come
// from the options.
func TestDevicePatches(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600, Languages: []string{"de-DE"}, ReducedMotion: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.rt.close()
	ops, _ := parseOps(`[21, 3, "geo.get", "{\"high\":true}"]`)
	a.out = a.out[:0]
	if err := a.apply(ops); err != nil {
		t.Fatal(err)
	}
	if len(a.out) != 1 || a.out[0].Op != "device" || a.out[0].N != 3 || a.out[0].Title != "geo.get" || a.out[0].Arg != `{"high":true}` {
		t.Fatalf("patch: %+v", a.out)
	}
	for q, want := range map[string]bool{
		"(prefers-reduced-motion: reduce)": true,
		"(prefers-color-scheme: dark)":     false,
		"(max-width: 600px)":               true,
	} {
		if v, _ := a.rt.call([]any{"media", q}); v != want {
			t.Errorf("media %s: %v", q, v)
		}
	}
	a.SetDark(true)
	if v, _ := a.rt.call([]any{"media", "(prefers-color-scheme: dark)"}); v != true {
		t.Error("dark after SetDark")
	}
	a.SetOnline(false)
	a.SetOnline(false) // no change: no second event
	a.Answer(3, `{"value":1}`)
	var kinds []string
	for _, e := range a.rt.drain() {
		kinds = append(kinds, e.Kind)
	}
	if strings.Join(kinds, " ") != "media online device" {
		t.Fatalf("events: %v", kinds)
	}
}

// TestFileInput: a file input is a file view with the chosen file's
// name, and a label around one is a tap target.
func TestFileInput(t *testing.T) {
	a, err := build(Options{CSS: testCSS, Width: 390, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree()
	body := tr.el("body")
	in := tr.el("input", "type", "file", "accept", "image/*")
	label := tr.el("label", "style", "display: block")
	hidden := tr.el("input", "type", "file", "hidden", "")
	tr.insert(label, tr.text("Foto"), 0)
	tr.insert(label, hidden, 0)
	tr.insert(body, in, 0)
	tr.insert(body, label, 0)
	tr.op(11, 1, body, "")
	if _, err := a.mount(0, parsed(t, tr.ops)); err != nil {
		t.Fatal(err)
	}
	vs := a.Views()
	if v := vs[elemKey(in)]; v.Kind != "file" || v.Text != "Choose File" || !v.Tap || v.W <= 0 {
		t.Fatalf("file input %+v", v)
	}
	if v := vs[elemKey(label)]; !v.Tap {
		t.Fatalf("label %+v", v)
	}
	ops, _ := parseOps(`[7, ` + itoa(in) + `, "value", "C:\\fakepath\\IMG_0001.jpg"]`)
	a.out = a.out[:0]
	if err := a.apply(ops); err != nil {
		t.Fatal(err)
	}
	a.update()
	if v := a.Views()[elemKey(in)]; v.Text != "IMG_0001.jpg" {
		t.Fatalf("chosen: %+v", v)
	}
}

// TestDeviceInfo: the host's device goes to the app's env, with Apple's
// machine identifiers as their marketing names.
func TestDeviceInfo(t *testing.T) {
	cases := []struct{ platform, model, want string }{
		{"ios", "iPhone16,1", "iPhone 15 Pro"},
		{"ios", "iPad16,6", "iPad Pro 13-inch (M4)"},
		{"ios", "iPhone99,1", "iPhone99,1"},
		{"android", "Google Pixel 8", "Google Pixel 8"},
		{"android", "iPhone16,1", "iPhone16,1"},
	}
	for _, c := range cases {
		if got := modelName(c.platform, c.model); got != c.want {
			t.Errorf("modelName(%q, %q) = %q, want %q", c.platform, c.model, got, c.want)
		}
	}
	var b Bridge
	b.SetDevice("ios", "iPhone18,4", "iOS", "27.2", "1.4.0", "42")
	e := &env{device: b.opts.Device}
	var got struct{ Device Device }
	if err := json.Unmarshal([]byte(e.json()), &got); err != nil {
		t.Fatal(err)
	}
	want := Device{Platform: "ios", Model: "iPhone Air", SystemName: "iOS", SystemVersion: "27.2", AppVersion: "1.4.0", AppBuild: "42"}
	if got.Device != want {
		t.Errorf("env's device %+v, want %+v", got.Device, want)
	}
	if strings.Contains((&env{}).json(), "device") {
		t.Error("a host that said nothing has a device")
	}
}
