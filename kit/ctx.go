package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Unfield/Tern/internal/jsonenc"
)

// Ctx is the request context passed to Load, LayoutLoad, actions,
// endpoints and hooks. It implements context.Context, so it can be passed
// directly to database calls and other APIs that take a context.
type Ctx struct {
	// Request is the incoming request.
	Request *http.Request
	// Locals holds request-scoped values, typically set by a hook (for
	// example the signed-in user) and read by loads and actions.
	Locals map[string]any

	app     *App
	routeID string
	params  map[string]string
	writer  http.ResponseWriter

	mu      sync.Mutex
	header  http.Header
	cookies []*http.Cookie

	// parent returns the merged data of the layouts above the running load.
	parent func() (map[string]json.RawMessage, error)
	// root is the Ctx that owns response state, when this one is a fork.
	root *Ctx

	deferredSeq int
	deferreds   []*deferred

	// uses records what the running load reads; nil outside loads.
	uses *nodeUses
	// reuse is the client's list of layout data it already has.
	reuse string

	locale          string
	localeFromParam bool

	// tags are what Tag named, for the page cache.
	tags []string
	// def is the matched route's, or nil.
	def *RouteDef
}

var _ context.Context = (*Ctx)(nil)

func newCtx(app *App, w http.ResponseWriter, r *http.Request) *Ctx {
	return &Ctx{
		Request: r,
		Locals:  map[string]any{},
		app:     app,
		params:  map[string]string{},
		writer:  w,
		header:  http.Header{},
	}
}

// fork returns a copy of c for one load, sharing everything except parent.
func (c *Ctx) fork(parent func() (map[string]json.RawMessage, error)) *Ctx {
	return &Ctx{
		Request: c.Request,
		Locals:  c.Locals,
		app:     c.app,
		routeID: c.routeID,
		params:  c.params,
		writer:  c.writer,
		parent:  parent,
		root:    c.rootCtx(),
		reuse:   c.reuse,
	}
}

// Deadline implements context.Context.
func (c *Ctx) Deadline() (time.Time, bool) { return c.Request.Context().Deadline() }

// Done implements context.Context.
func (c *Ctx) Done() <-chan struct{} { return c.Request.Context().Done() }

// Err implements context.Context.
func (c *Ctx) Err() error { return c.Request.Context().Err() }

// Value implements context.Context.
func (c *Ctx) Value(key any) any { return c.Request.Context().Value(key) }

// URL returns the page's URL. On a client navigation it is the page's own
// path and query, without Tern's /__data.json and reuse parameter. A load
// that reads it runs again on every client navigation that changes the URL.
func (c *Ctx) URL() *url.URL {
	if c.uses != nil {
		c.uses.set(func(u *nodeUses) { u.URL = true })
	}
	return c.Request.URL
}

// NativeOrigins returns the origins the app's Tern Native apps sign
// passkey requests with, besides the site's own (see AppLinks).
func (c *Ctx) NativeOrigins() []string { return c.app.m.AppLinks.NativeOrigins() }

// BasePath returns the app's base path from tern.json, such as "/app", or "".
func (c *Ctx) BasePath() string { return c.app.m.BasePath }

// Path prefixes an app path such as "/projects/1" with the base path, for
// links built in Go. kit.Redirect adds the base path itself.
func (c *Ctx) Path(p string) string { return c.app.withBase(p) }

// RouteID returns the matched route's ID, e.g. "/blog/slug.param".
func (c *Ctx) RouteID() string { return c.routeID }

// Param returns the value of a route parameter, or "" if it is absent. A
// load that reads a parameter runs again when the parameter changes.
func (c *Ctx) Param(name string) string {
	if c.uses != nil {
		c.uses.param(name)
	}
	return c.params[name]
}

// Params returns all route parameters. The map must not be modified.
func (c *Ctx) Params() map[string]string {
	if c.uses != nil {
		for name := range c.params {
			c.uses.param(name)
		}
	}
	return c.params
}

// Depends declares that the running load depends on keys, such as
// "app:projects" or a URL it fetches. Calling invalidate("app:projects")
// in the browser reruns every load that depends on it.
//
// On client navigation, a layout's load only runs again when something it
// used changed: a parameter read with Param, the URL read with URL, the
// data of a parent it read with Parent, or an invalidated dependency.
// Reading Request directly is not tracked; use these methods instead.
func (c *Ctx) Depends(keys ...string) {
	if c.uses == nil {
		return
	}
	for _, k := range keys {
		c.uses.dep(k)
	}
}

// Header returns a request header value.
func (c *Ctx) Header(name string) string { return c.Request.Header.Get(name) }

// SetHeader sets a response header. Loads may call it concurrently.
func (c *Ctx) SetHeader(name, value string) {
	r := c.rootCtx()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.header.Set(name, value)
}

// Cookie returns the value of a request cookie.
func (c *Ctx) Cookie(name string) (string, bool) {
	ck, err := c.Request.Cookie(name)
	if err != nil {
		return "", false
	}
	return ck.Value, true
}

// SetCookie adds a Set-Cookie header; setting the same cookie again in a
// request replaces it. Unset fields get safe defaults:
// Path "/", SameSite=Lax, and Secure unless the request is plain HTTP to
// localhost. Set HttpOnly yourself for cookies scripts must not read, such
// as session cookies. Loads may call it concurrently.
func (c *Ctx) SetCookie(ck *http.Cookie) {
	cp := *ck
	if cp.Path == "" {
		cp.Path = "/"
	}
	if cp.SameSite == 0 || cp.SameSite == http.SameSiteDefaultMode {
		cp.SameSite = http.SameSiteLaxMode
	}
	if !cp.Secure && !isLocalHTTP(c.Request) {
		cp.Secure = true
	}
	r := c.rootCtx()
	r.mu.Lock()
	defer r.mu.Unlock()
	// Setting a cookie again in the same request replaces it.
	for i, old := range r.cookies {
		if old.Name == cp.Name && old.Path == cp.Path && old.Domain == cp.Domain {
			r.cookies[i] = &cp
			return
		}
	}
	r.cookies = append(r.cookies, &cp)
}

// DeleteCookie removes a cookie set with the default path "/".
func (c *Ctx) DeleteCookie(name string) {
	c.SetCookie(&http.Cookie{Name: name, Value: "", MaxAge: -1, HttpOnly: true})
}

// Form parses and returns the submitted form, including multipart forms.
func (c *Ctx) Form() (url.Values, error) {
	ct, _, _ := mime.ParseMediaType(c.Request.Header.Get("Content-Type"))
	var err error
	if ct == "multipart/form-data" {
		err = c.Request.ParseMultipartForm(c.app.opts.multipartMemory)
	} else {
		err = c.Request.ParseForm()
	}
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, Error(http.StatusRequestEntityTooLarge, "Request body too large")
		}
		return nil, Error(http.StatusBadRequest, "Invalid form data")
	}
	return c.Request.PostForm, nil
}

// Writer returns the response writer for endpoints, with headers and
// cookies set through the Ctx already applied. Do not use it in loads.
func (c *Ctx) Writer() http.ResponseWriter {
	c.applyHeaders()
	return c.writer
}

// JSON writes v as a JSON response. It is meant for endpoints.
func (c *Ctx) JSON(status int, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("kit: encoding JSON response: %w", err)
	}
	w := c.Writer()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(b)
	return err
}

// jsonNoNil is JSON with nil slices as [], for typed endpoints.
func (c *Ctx) jsonNoNil(status int, v any) error {
	b, err := jsonenc.Marshal(v)
	if err != nil {
		return fmt.Errorf("kit: encoding JSON response: %w", err)
	}
	w := c.Writer()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(b)
	return err
}

// Text writes a plain-text response. It is meant for endpoints.
func (c *Ctx) Text(status int, s string) error {
	w := c.Writer()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write([]byte(s))
	return err
}

// root points at the Ctx that owns response state; forks share it.
func (c *Ctx) rootCtx() *Ctx {
	if c.root != nil {
		return c.root
	}
	return c
}

// applyHeaders copies headers and cookies collected so far to the response.
func (c *Ctx) tagList() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.tags)
}

func (c *Ctx) applyHeaders() {
	r := c.rootCtx()
	r.mu.Lock()
	defer r.mu.Unlock()
	h := c.writer.Header()
	for k, vs := range r.header {
		h[k] = vs
	}
	for _, ck := range r.cookies {
		if v := ck.String(); v != "" {
			h.Add("Set-Cookie", v)
		}
	}
	r.header = http.Header{}
	r.cookies = nil
}

// Parent waits for the layouts above the current load, merges their data,
// and decodes it into T. Use it in Load or LayoutLoad to build on data a
// parent layout loaded:
//
//	type Parent struct{ User User `json:"user"` }
//	p, err := kit.Parent[Parent](ctx)
//
// Loads that do not call Parent run fully in parallel.
func Parent[T any](c *Ctx) (T, error) {
	var out T
	if c.parent == nil {
		return out, errors.New("kit.Parent: only available in Load and LayoutLoad")
	}
	if c.uses != nil {
		c.uses.set(func(u *nodeUses) { u.Parent = true })
	}
	merged, err := c.parent()
	if err != nil {
		return out, err
	}
	b, err := json.Marshal(merged)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return out, fmt.Errorf("kit.Parent: decoding parent data: %w", err)
	}
	return out, nil
}

func isLocalHTTP(r *http.Request) bool {
	if isHTTPS(r) {
		return false
	}
	host := r.Host
	if i := strings.LastIndexByte(host, ':'); i >= 0 && !strings.HasSuffix(host, "]") {
		host = host[:i]
	}
	host = strings.Trim(host, "[]")
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".localhost")
}

// Content returns the app's src/content directory: embedded in the binary in
// production, and read from disk in development so edits show on reload.
// The content package builds typed collections on top of it.
func (c *Ctx) Content() fs.FS {
	a := c.app
	if a.dev != nil {
		return os.DirFS(filepath.Join(a.dev.root, "src", "content"))
	}
	if a.m.Content == nil {
		return emptyFS{}
	}
	return a.m.Content
}

// Dev reports whether the app runs under tern dev.
func (c *Ctx) Dev() bool { return c.app.dev != nil }

type emptyFS struct{}

func (emptyFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// SetBodyLimit raises (or lowers) the request body limit for this request,
// such as for an action that accepts file uploads. Call it before reading
// the body, with ctx.Form or otherwise. The default is set with
// WithBodyLimit.
func (c *Ctx) SetBodyLimit(n int64) {
	if l, ok := c.Request.Body.(*bodyLimiter); ok {
		l.mu.Lock()
		l.limit = n
		l.mu.Unlock()
	}
}

// bodyLimiter is http.MaxBytesReader with a limit that can change before
// the body is read.
type bodyLimiter struct {
	r     io.ReadCloser
	mu    sync.Mutex
	limit int64
	n     int64
	err   error
}

func (l *bodyLimiter) Read(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return 0, l.err
	}
	if len(p) == 0 {
		return 0, nil
	}
	if left := l.limit - l.n + 1; int64(len(p)) > left {
		p = p[:max(left, 0)]
	}
	n, err := l.r.Read(p)
	l.n += int64(n)
	if l.n > l.limit {
		n -= int(l.n - l.limit)
		l.err = &http.MaxBytesError{Limit: l.limit}
		return n, l.err
	}
	if err != nil {
		l.err = err
	}
	return n, err
}

func (l *bodyLimiter) Close() error { return l.r.Close() }
