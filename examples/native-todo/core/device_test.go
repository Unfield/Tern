package core

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
)

// fakeHost is what the Swift and Java hosts do with device patches, for
// a test: it records the requests, and the test answers them.
type fakeHost struct {
	t   *testing.T
	a   *mobile.App
	req []mobile.Patch
	mod []mobile.Patch // native modules' calls and listens (modules_test.go)
	log []string       // every step's patches, to compare the engines
}

func (h *fakeHost) take(step string, ps []mobile.Patch, err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatalf("%s: %v", step, err)
	}
	// A position request's timeout timer stays armed until the answer:
	// settle what is queued, not the timers.
	more, err := h.a.Settle(200 * time.Millisecond)
	if err != nil {
		h.t.Fatalf("%s: %v", step, err)
	}
	ps = append(ps, more...)
	for _, p := range ps {
		switch {
		case p.Op == "device" && strings.HasPrefix(p.Title, "module"):
			h.mod = append(h.mod, p)
		case p.Op == "device":
			h.req = append(h.req, p)
		}
	}
	b, _ := json.Marshal(ps)
	h.log = append(h.log, step+": "+string(b))
}

// tap clicks the button that shows label.
func (h *fakeHost) tap(label string) {
	h.t.Helper()
	ps, err := h.a.Event(find(h.t, h.a, "button", label), "click", "")
	h.take("tap "+label, ps, err)
}

// request returns the oldest unanswered request, which must be api.
func (h *fakeHost) request(api string) mobile.Patch {
	h.t.Helper()
	if len(h.req) == 0 {
		h.t.Fatalf("no %s request", api)
	}
	p := h.req[0]
	h.req = h.req[1:]
	if p.Title != api {
		h.t.Fatalf("request %s (%s), want %s", p.Title, p.Arg, api)
	}
	return p
}

func (h *fakeHost) answer(p mobile.Patch, answer string) {
	h.t.Helper()
	h.a.Answer(p.N, answer)
	h.take("answer "+p.Title, nil, nil)
}

// screen is the screen's text (in no particular order across views).
func screen(a *mobile.App) string {
	var ts []mobile.View
	for _, v := range a.Views() {
		if v.Kind == "text" {
			ts = append(ts, v)
		}
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Y < ts[j].Y || ts[i].Y == ts[j].Y && ts[i].X < ts[j].X })
	var b strings.Builder
	for _, v := range ts {
		b.WriteString(v.Text)
		b.WriteByte(' ')
	}
	return b.String()
}

// atBottom is the screen's text scrolled to the end of the device tab,
// which then scrolls back to the top.
func atBottom(a *mobile.App) string {
	var sv mobile.View
	for _, v := range a.Views() {
		if v.Kind == "scroll" {
			sv = v
		}
	}
	scroller := sv.Node
	a.Scroll(scroller, 0, max(0, sv.CH-sv.H))
	s := screen(a)
	a.Scroll(scroller, 0, 0)
	return s
}

func viewOf(a *mobile.App, kind string) mobile.View {
	for _, v := range a.Views() {
		if v.Kind == kind {
			return v
		}
	}
	return mobile.View{}
}

// TestDeviceAPIs runs native-todo's device tab in both engines against a
// fake host: geolocation, the clipboard, sharing, a photo from the picker
// shown and uploaded with FormData, localStorage across launches,
// navigator.language and onLine, and matchMedia. The engines must make
// the same patches.
func TestDeviceAPIs(t *testing.T) {
	var uploads []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		mr := multipart.NewReader(r.Body, params["boundary"])
		var got []string
		for {
			p, err := mr.NextPart()
			if err != nil {
				break
			}
			b, _ := io.ReadAll(p)
			got = append(got, fmt.Sprintf("%s=%s(%s, %d bytes)", p.FormName(), p.FileName(), p.Header.Get("Content-Type"), len(b)))
		}
		uploads = append(uploads, strings.Join(got, " "))
		_, _ = fmt.Fprintf(w, "%d Teil", len(got))
	}))
	defer srv.Close()
	photo := filepath.Join(t.TempDir(), "IMG_0001.jpg")
	if err := os.WriteFile(photo, make([]byte, 3*1024+100), 0o600); err != nil {
		t.Fatal(err)
	}
	props := `{"todos":[],"rows":10,"tab":"device","upload":` + fmt.Sprintf("%q", srv.URL+"/upload") + `}`

	logs := map[string][]string{}
	for _, eng := range []string{"go", "quickjs"} {
		t.Run(eng, func(t *testing.T) {
			o := Options()
			if eng == "quickjs" {
				o = quickJS(t)
			}
			o.HTTP = srv.Client()
			o.DataDir = t.TempDir()
			o.Languages = []string{"de-DE", "en-US"}
			o.ReducedMotion = true
			a, _ := newApp(t, o, props)
			defer a.Close()
			h := &fakeHost{t: t, a: a}
			if v := viewOf(a, "file"); v.Kind != "" {
				t.Fatalf("the hidden file inputs have a view: %+v", v)
			}
			if s := atBottom(a); !strings.Contains(s, "de-DE · online · Bewegung reduziert") {
				t.Fatalf("navigator and matchMedia: %s", s)
			}

			// Geolocation: one position, then a watch until stopped.
			h.tap("Position")
			get := h.request("geo.get")
			if get.Arg != `{"high":true,"maxAge":0}` {
				t.Fatalf("geo.get %s", get.Arg)
			}
			fix := `{"value":{"coords":{"latitude":52.520008,"longitude":13.404954,"accuracy":5},"timestamp":1765900000000}}`
			h.answer(get, fix)
			if s := screen(a); !strings.Contains(s, "52.52001, 13.40495 ± 5 m") {
				t.Fatalf("position: %s", s)
			}
			h.tap("Verfolgen")
			w := h.request("geo.watch")
			h.answer(w, fix)
			h.answer(w, strings.Replace(fix, "52.520008", "48.137154", 1))
			if s := screen(a); !strings.Contains(s, "48.13715, 13.40495 ± 5 m · 2×") {
				t.Fatalf("watch: %s", s)
			}
			h.tap("Stopp")
			if stop := h.request("geo.stop"); stop.N != w.N {
				t.Fatalf("stopped %d, watching %d", stop.N, w.N)
			}
			h.tap("Position")
			h.answer(h.request("geo.get"), `{"error":"GeolocationPositionError","code":1,"message":"denied"}`)
			if s := screen(a); !strings.Contains(s, "Kein Zugriff auf den Standort") {
				t.Fatalf("denied: %s", s)
			}

			// The clipboard.
			h.tap("Kopieren")
			cw := h.request("clip.write")
			if cw.Arg != `{"text":"Hallo aus Tern Native"}` {
				t.Fatalf("clip.write %s", cw.Arg)
			}
			h.answer(cw, `{}`)
			h.tap("Einfügen")
			h.answer(h.request("clip.read"), `{"value":"Aus der Zwischenablage"}`)
			pasted := false
			for _, v := range a.Views() {
				pasted = pasted || v.Kind == "input" && v.Text == "Aus der Zwischenablage"
			}
			if !pasted {
				t.Fatalf("pasted: %s", screen(a))
			}

			// Sharing, dismissed.
			h.tap("Teilen …")
			sh := h.request("share")
			if sh.Arg != `{"title":"Tern Native","text":"Svelte als native App, ohne Web View","url":"https://tern.land/","files":[]}` {
				t.Fatalf("share %s", sh.Arg)
			}
			h.answer(sh, `{"error":"AbortError","message":"dismissed"}`)
			if s := screen(a); !strings.Contains(s, "Abgebrochen") {
				t.Fatalf("share dismissed: %s", s)
			}

			// A photo from the picker: shown from its file, uploaded.
			h.tap("Kamera")
			if p := h.request("file.pick"); !strings.HasPrefix(p.Arg, `{"accept":"image/*","multiple":false,"capture":"environment","labels":{"library":"Fotomediathek","camera":"Foto aufnehmen",`) {
				t.Fatalf("camera %s", p.Arg)
			} else {
				h.answer(p, `{"value":[]}`) // canceled
			}
			h.tap("Foto wählen")
			pick := h.request("file.pick")
			if !strings.HasPrefix(pick.Arg, `{"accept":"image/*","multiple":false,"capture":null,"labels":{`) {
				t.Fatalf("file.pick %s", pick.Arg)
			}
			h.answer(pick, fmt.Sprintf(`{"value":[{"path":%q,"name":"IMG_0001.jpg","type":"image/jpeg","size":%d,"lastModified":1765900000000}]}`, photo, 3*1024+100))
			// encodeURI escapes the backslashes of a Windows temp path.
			if img := viewOf(a, "image"); img.Src != "file://"+strings.ReplaceAll(photo, `\`, "%5C") || img.Label != "IMG_0001.jpg" {
				t.Fatalf("image %+v", img)
			}
			if s := screen(a); !strings.Contains(s, "IMG_0001.jpg · 3 KB") {
				t.Fatalf("photo: %s", s)
			}
			// The response comes when it comes: the event's patches only.
			if _, err := a.Event(find(t, a, "button", "Hochladen"), "click", ""); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(5 * time.Second)
			for !strings.Contains(screen(a), "Hochgeladen") && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
				if _, err := a.Settle(time.Second); err != nil {
					t.Fatal(err)
				}
			}
			if s := screen(a); !strings.Contains(s, "Hochgeladen: 1 Teil") {
				t.Fatalf("upload: %s", s)
			}
			if want := "photo=IMG_0001.jpg(image/jpeg, 3172 bytes)"; uploads[len(uploads)-1] != want {
				t.Fatalf("uploaded %q, want %q", uploads[len(uploads)-1], want)
			}

			// crypto, from Go's crypto/rand in both engines.
			h.tap("Zufall prüfen")
			if s := screen(a); !strings.Contains(s, "UUID v4 ✓ · 16 Bytes ✓ · QuotaExceededError ·") || !strings.Contains(s, "TypeMismatchError") {
				t.Fatalf("crypto: %s", s)
			}

			// localStorage: the counter survives a new app in the same
			// container (a relaunch); onLine follows the host.
			h.tap("+1")
			h.tap("+1")
			a.SetOnline(false)
			h.take("offline", nil, nil)
			if s := atBottom(a); !strings.Contains(s, "de-DE · offline") {
				t.Fatalf("offline: %s", s)
			}
			b, _ := newApp(t, o, props)
			defer b.Close()
			kept := false
			for _, v := range b.Views() {
				kept = kept || v.Kind == "text" && v.Text == "2"
			}
			if !kept {
				t.Fatalf("the counter after a relaunch: %s", screen(b))
			}
			h.tap("Zurücksetzen")
			logs[eng] = h.log
		})
	}
	g, q := logs["go"], logs["quickjs"]
	if len(g) != len(q) {
		t.Fatalf("%d steps in Go, %d in QuickJS", len(g), len(q))
	}
	for i := range g {
		if g[i] != q[i] {
			t.Fatalf("the engines' patches differ:\ncompiled %.600s\nQuickJS  %.600s", g[i], q[i])
		}
	}
}
