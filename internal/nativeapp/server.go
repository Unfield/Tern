package nativeapp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Unfield/Tern/mobile/dev"
)

// Server is tern native dev's server: it serves the bundle to the dev
// host and tells it when the bundle changed (the protocol is in package
// mobile/dev).
type Server struct {
	// OnLog gets what the app sends: console output, errors and reload
	// times. It may be nil.
	OnLog func(dev.LogEntry)
	// Static is the app's static directory, whose fonts the CSS's
	// @font-face rules bundle (inlineFonts); "" none.
	Static string

	mu      sync.Mutex
	bundle  dev.Bundle
	started time.Time // the build's
	built   time.Time
	subs    map[chan int]bool
}

// NewServer returns a server with no bundle yet; props are tern.json's.
func NewServer(props json.RawMessage) *Server {
	return &Server{bundle: dev.Bundle{Props: props}, subs: map[chan int]bool{}}
}

// SetApp sets the app's name and the URL of its server, which the dev
// host gets with the bundle.
func (s *Server) SetApp(name, server string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bundle.Name, s.bundle.Server = name, server
}

// SetLook sets the app's appearance, tint and navigation bar (tern.json's
// mobile.appearance, mobile.tint and mobile.navbar), which the dev host
// gets with the bundle.
func (s *Server) SetLook(appearance, tint, navbar string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bundle.Appearance, s.bundle.Tint, s.bundle.Navbar = appearance, tint, navbar
}

// Building notes that a build started, for the reload's time.
func (s *Server) Building() {
	s.mu.Lock()
	s.started = time.Now()
	s.mu.Unlock()
}

// Update sets a new bundle (js, its source map and css) and tells the
// dev hosts.
func (s *Server) Update(js, sourceMap, css string) {
	s.mu.Lock()
	s.bundle.JS, s.bundle.Map, s.bundle.CSS, s.bundle.Error = js, sourceMap, css, ""
	s.bump()
	s.mu.Unlock()
}

// UpdateFrom reads a build's app.js, app.js.map and app.css from dir.
func (s *Server) UpdateFrom(dir string) error {
	js, err := os.ReadFile(filepath.Join(dir, "app.js"))
	if err != nil {
		return err
	}
	m, _ := os.ReadFile(filepath.Join(dir, "app.js.map"))
	css, _ := os.ReadFile(filepath.Join(dir, "app.css"))
	inlined := string(css)
	if s.Static != "" {
		inlined, _ = inlineFonts(inlined, s.Static)
	}
	s.Update(string(js), string(m), inlined)
	return nil
}

// Fail records a failed build, which the dev hosts show.
func (s *Server) Fail(msg string) {
	s.mu.Lock()
	s.bundle.Error = msg
	s.bump()
	s.mu.Unlock()
}

// bump counts a new version and tells the subscribers. s.mu is held.
func (s *Server) bump() {
	s.bundle.Version++
	s.built = time.Now()
	for c := range s.subs {
		select {
		case c <- s.bundle.Version:
		default: // it has one to read already, which leads to a fetch
		}
	}
}

// Version returns the bundle's version, 0 before the first build.
func (s *Server) Version() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bundle.Version
}

// SinceBuild returns the time since the last build started (or ended,
// if it didn't say when it started).
func (s *Server) SinceBuild() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started.IsZero() || s.started.After(s.built) {
		return time.Since(s.built)
	}
	return time.Since(s.started)
}

// ServeHTTP serves the protocol under dev.Path.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case dev.Path + "/bundle":
		s.mu.Lock()
		b, err := json.Marshal(s.bundle)
		s.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	case dev.Path + "/events":
		s.events(w, r)
	case dev.Path + "/log":
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var e dev.LogEntry
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&e); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if s.OnLog != nil {
			s.OnLog(e)
		}
		w.WriteHeader(http.StatusNoContent)
	case "/":
		fmt.Fprintf(w, "tern native dev: bundle version %d\n", s.Version())
	default:
		http.NotFound(w, r)
	}
}

// events streams the bundle's version: now, and after each change.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	c := make(chan int, 1)
	s.mu.Lock()
	s.subs[c] = true
	v := s.bundle.Version
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, c)
		s.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	if v > 0 {
		fmt.Fprintf(w, "data: %d\n\n", v)
	}
	fl.Flush()
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case v := <-c:
			fmt.Fprintf(w, "data: %d\n\n", v)
			fl.Flush()
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

// Subscribers is how many dev hosts listen, for tests and the terminal.
func (s *Server) Subscribers() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.subs)
}
