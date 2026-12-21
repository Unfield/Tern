package mobile

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// HostFunc is a function the app's JavaScript calls in Go, as both
// engines bind it (js.Realm.HostFunc, quickjs.VM.RegisterHostFunc):
// arguments are strings, numbers, bools or nil, and so is the result.
type HostFunc func(args []any) (any, error)

// hostName is the global the bundle calls the host through
// (@ternkit/tern/native's globals).
const hostName = "__tern_host"

// runtime is what an app's JavaScript reaches outside itself: timers
// and HTTP. Both finish on other goroutines; what they deliver waits in
// a queue until the host calls Tick on its main thread, after wake told
// it there is something. Each App has its own runtime, so that a timer
// of an app that was replaced (a reload) never reaches the new one.
type runtime struct {
	client *http.Client
	base   *url.URL
	wake   func()

	ctx    context.Context
	cancel context.CancelFunc

	mu     sync.Mutex
	queue  []hostEvent
	timers map[int]*time.Timer

	// The web's device APIs (device.go): localStorage and sessionStorage,
	// the files the user picked, which the app may read, what navigator
	// tells about the phone, and matchMedia.
	local, session *store
	files          map[string]bool
	env            *env
	media          func(query string) bool
	// measure answers "measure": an element's place in the app's layout
	// (scroll.go).
	measure func(id int, ops string) (string, error)
	// observe answers "observe": ResizeObserver and IntersectionObserver
	// (observe.go).
	observe func(args []any)
	// selection answers "selection": a text field's selection (keyboard.go).
	selection func(id int) string

	// Native modules (modules.go): how many listeners each module's event
	// has, the Go calls waiting for the glue's answer, by their (negative)
	// ids, and the app's data directory.
	listening  map[string]int
	waiting    map[int]chan string
	nextNative int
	dataDir    string

	// cache keeps the last data of the pages the app showed, for when
	// the server can't be reached (pagedata.go), in cacheDir.
	cache    *pageCache
	cacheDir string
}

// hostEvent is something that happened outside JavaScript, for
// app.tick: a timer that fired or a response that came.
type hostEvent struct {
	Kind    string      `json:"k"`
	ID      int         `json:"id"`
	Status  int         `json:"status,omitempty"`
	URL     string      `json:"url,omitempty"`
	Headers [][2]string `json:"headers,omitempty"`
	Body    string      `json:"body,omitempty"`
	// Body64 is a response body that isn't UTF-8 text, in base64, in
	// place of Body: bytes must reach the app as they came.
	Body64 string `json:"body64,omitempty"`
	Error  string `json:"error,omitempty"`
	// Cached is when a page's data that came from the page cache was
	// fetched (Unix milliseconds); Done ends a page's response
	// (pagedata.go).
	Cached int64 `json:"cached,omitempty"`
	Done   bool  `json:"done,omitempty"`
}

func newRuntime(client *http.Client, base string, wake func()) *runtime {
	if client == nil {
		client = http.DefaultClient
	}
	if wake == nil {
		wake = func() {}
	}
	r := &runtime{client: client, wake: wake, timers: map[int]*time.Timer{}, files: map[string]bool{}, session: sessionStore,
		listening: map[string]int{}, waiting: map[int]chan string{}}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	if base != "" {
		r.base, _ = url.Parse(base)
	}
	return r
}

// call is the host function: call(kind, ...).
//
//	"timer", id, ms   after ms milliseconds, deliver {k: "timer", id}
//	"clear", id       forget timer id
//	"http", request   send request (JSON: id, method, url, headers,
//	                  body, redirect), deliver {k: "http", id, status,
//	                  url, headers, body} or {k: "http", id, error}
//	"page", request   load a page's data (JSON: id, url), from the server
//	                  or, when it can't be reached, the page cache
//	                  (pagedata.go)
//	"base"            the backend's URL ("" if none)
//	"measure", id, ops an element's place and size in the layout, after
//	                  the operations ops (JSON) the app recorded so far
//	                  (App.measure in scroll.go)
//	"selection", id   a text field's selection, "start end" ("": none
//	                  the user made)
//	"observe", key, id, kind, options  observe element id's size
//	                  ("resize") or visibility ("intersect"); kind ""
//	                  stops (observe.go)
//
// and the device calls (deviceCall in device.go): storage, file, env and
// media, and the native modules' (moduleCall in modules.go).
func (r *runtime) call(args []any) (any, error) {
	if len(args) == 0 {
		return nil, errors.New("__tern_host: no arguments")
	}
	kind, _ := args[0].(string)
	switch kind {
	case "timer":
		if len(args) < 3 {
			return nil, errors.New("__tern_host timer: want id and ms")
		}
		r.timer(toInt(args[1]), toFloat(args[2]))
		return nil, nil
	case "clear":
		if len(args) < 2 {
			return nil, errors.New("__tern_host clear: want id")
		}
		r.clear(toInt(args[1]))
		return nil, nil
	case "http":
		s, _ := arg(args, 1).(string)
		var req httpRequest
		if err := json.Unmarshal([]byte(s), &req); err != nil {
			return nil, fmt.Errorf("__tern_host http: %w", err)
		}
		return nil, r.request(req)
	case "page":
		s, _ := arg(args, 1).(string)
		var req pageRequest
		if err := json.Unmarshal([]byte(s), &req); err != nil {
			return nil, fmt.Errorf("__tern_host page: %w", err)
		}
		return nil, r.page(req)
	case "measure":
		if r.measure == nil {
			return "", nil
		}
		ops, _ := arg(args, 2).(string)
		return r.measure(toInt(arg(args, 1)), ops)
	case "selection":
		if r.selection == nil {
			return "", nil
		}
		return r.selection(toInt(arg(args, 1))), nil
	case "observe":
		if r.observe != nil {
			r.observe(args)
		}
		return nil, nil
	case "base":
		if r.base == nil {
			return "", nil
		}
		return r.base.String(), nil
	}
	if v, ok, err := r.deviceCall(kind, args); ok {
		return v, err
	}
	if r.moduleCall(kind, args) {
		return nil, nil
	}
	return nil, fmt.Errorf("__tern_host: unknown call %q", kind)
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return nil
}

func toInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float64:
		return x
	}
	return 0
}

// push queues an event and wakes the host if the queue was empty.
func (r *runtime) push(e hostEvent) {
	r.mu.Lock()
	if r.ctx.Err() != nil {
		r.mu.Unlock()
		return
	}
	first := len(r.queue) == 0
	r.queue = append(r.queue, e)
	r.mu.Unlock()
	if first {
		r.wake()
	}
}

// drain returns the queued events and empties the queue.
func (r *runtime) drain() []hostEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	q := r.queue
	r.queue = nil
	return q
}

// armed reports whether a timer is set.
func (r *runtime) armed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.timers) > 0
}

// pending reports whether events wait for Tick.
func (r *runtime) pending() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.queue) > 0
}

func (r *runtime) timer(id int, ms float64) {
	d := time.Duration(max(0, ms) * float64(time.Millisecond))
	r.mu.Lock()
	if old := r.timers[id]; old != nil {
		old.Stop()
		delete(r.timers, id)
	}
	if d > 0 {
		r.timers[id] = time.AfterFunc(d, func() { r.fire(id) })
		r.mu.Unlock()
		return
	}
	// Due now (setTimeout(fn, 0)): queued for the next Tick, without a
	// runtime timer, whose arming wakes Go's poller with a system call.
	first := r.ctx.Err() == nil && len(r.queue) == 0
	if r.ctx.Err() == nil {
		r.queue = append(r.queue, hostEvent{Kind: "timer", ID: id})
	}
	r.mu.Unlock()
	if first {
		r.wake()
	}
}

// fire queues timer id, which is due.
func (r *runtime) fire(id int) {
	r.mu.Lock()
	// Queued as it stops being armed: Settle sees one or the other.
	delete(r.timers, id)
	first := r.ctx.Err() == nil && len(r.queue) == 0
	if r.ctx.Err() == nil {
		r.queue = append(r.queue, hostEvent{Kind: "timer", ID: id})
	}
	r.mu.Unlock()
	if first {
		r.wake()
	}
}

func (r *runtime) clear(id int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if t := r.timers[id]; t != nil {
		t.Stop()
		delete(r.timers, id)
	}
}

// close stops the timers and the requests; nothing is delivered after.
func (r *runtime) close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cancel()
	for id, t := range r.timers {
		t.Stop()
		delete(r.timers, id)
	}
	r.queue = nil
}

// httpRequest is a fetch from the app (globals.ts in @ternkit/tern/native).
type httpRequest struct {
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	URL     string      `json:"url"`
	Headers [][2]string `json:"headers"`
	Body    *string     `json:"body"`
	// Form, instead of Body, is a FormData body with files: it is sent
	// as multipart/form-data.
	Form []formPart `json:"form"`
	// BodyPath (a picked file, sent from disk) or Body64 (base64) is a
	// body of bytes: a Blob, an ArrayBuffer or a typed array.
	BodyPath string `json:"bodyPath"`
	Body64   string `json:"body64"`
	// Redirect is fetch's: follow (the default), manual or error.
	Redirect string `json:"redirect"`
}

// maxBody bounds a response the app reads, so a large download can't
// take the app's memory.
const maxBody = 32 << 20

func (r *runtime) request(in httpRequest) error {
	u, err := url.Parse(in.URL)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	if !u.IsAbs() {
		if r.base == nil {
			return fmt.Errorf("fetch %s: a relative URL, and the app has no server (tern.json: mobile.server)", in.URL)
		}
		u = r.base.ResolveReference(u)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("fetch %s: only http and https", in.URL)
	}
	method := strings.ToUpper(in.Method)
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	contentType := ""
	switch {
	case in.Body != nil:
		body = strings.NewReader(*in.Body)
	case in.Form != nil:
		rc, ct, err := r.multipartBody(in.Form)
		if err != nil {
			return err
		}
		body, contentType = rc, ct
	case in.Body64 != "":
		b, err := base64.StdEncoding.DecodeString(in.Body64)
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		body = bytes.NewReader(b)
	case in.BodyPath != "":
		f, err := r.openPicked(in.BodyPath)
		if err != nil {
			return err
		}
		body = f // the transport closes it
	}
	req, err := http.NewRequestWithContext(r.ctx, method, u.String(), body)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	for _, h := range in.Headers {
		req.Header.Add(h[0], h[1])
	}
	// As a browser does: the app's language and the phone's, unless the
	// app set the header.
	if req.Header.Get("Accept-Language") == "" {
		if al := acceptLanguage(r.env.langs()); al != "" {
			req.Header.Set("Accept-Language", al)
		}
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	client := r.client
	if in.Redirect == "manual" || in.Redirect == "error" {
		c := *client
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		client = &c
	}
	go func() {
		res, err := client.Do(req)
		if err != nil {
			if r.ctx.Err() == nil {
				r.push(hostEvent{Kind: "http", ID: in.ID, Error: err.Error()})
			}
			return
		}
		defer func() { _ = res.Body.Close() }()
		r.syncCache()
		b, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
		if err != nil {
			r.push(hostEvent{Kind: "http", ID: in.ID, Error: err.Error()})
			return
		}
		e := hostEvent{Kind: "http", ID: in.ID, Status: res.StatusCode, URL: res.Request.URL.String()}
		// UTF-8 goes as text; anything else (an encrypted blob, an image)
		// as base64, which JSON would otherwise mangle into U+FFFD.
		if utf8.Valid(b) {
			e.Body = string(b)
		} else {
			e.Body64 = base64.StdEncoding.EncodeToString(b)
		}
		for k, vs := range res.Header {
			for _, v := range vs {
				e.Headers = append(e.Headers, [2]string{strings.ToLower(k), v})
			}
		}
		if in.Redirect == "error" && res.StatusCode >= 300 && res.StatusCode < 400 {
			e = hostEvent{Kind: "http", ID: in.ID, Error: "redirect"}
		}
		r.push(e)
	}()
	return nil
}
