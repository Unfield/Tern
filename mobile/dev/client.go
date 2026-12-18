package dev

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Path is where tern native dev serves the protocol, under its URL:
//
//	GET  Path/bundle   the current Bundle, as JSON
//	GET  Path/events   server-sent events: "data: <version>" whenever the
//	                   bundle changes (built, or failed to build), and once
//	                   on connecting
//	POST Path/log      a LogEntry from the app, for the terminal
const Path = "/__tern/native"

// Bundle is what tern native dev serves: the app's bundle as it was last
// built.
type Bundle struct {
	// Version counts builds, from 1.
	Version int `json:"version"`
	// JS is the bundle, a script that calls createNativeApp; Map is its
	// source map.
	JS  string `json:"js"`
	Map string `json:"map,omitempty"`
	// CSS is the components' scoped CSS.
	CSS string `json:"css"`
	// Props are the props from tern.json's mobile section.
	Props json.RawMessage `json:"props,omitempty"`
	// Server is the app's server, which fetch and a router app's pages
	// use: tern.json's mobile.server or -server, as the phone reaches it.
	Server string `json:"server,omitempty"`
	// Name is the app's name (tern.json's mobile.name).
	Name string `json:"name,omitempty"`
	// Appearance and Tint are tern.json's mobile.appearance and
	// mobile.tint.
	Appearance string `json:"appearance,omitempty"`
	Tint       string `json:"tint,omitempty"`
	// Navbar is tern.json's mobile.navbar.
	Navbar string `json:"navbar,omitempty"`
	// Error is why the last build failed, with the file and line; JS is
	// then the last bundle that built.
	Error string `json:"error,omitempty"`
}

// LogEntry is a line the app sends to the terminal.
type LogEntry struct {
	// Level is debug, info, warn or error; reload reports a reload.
	Level   string `json:"level"`
	Message string `json:"message"`
	// Version is the bundle's, for reload.
	Version int `json:"version,omitempty"`
	// Millis is how long the reload took in the app, by step.
	Millis map[string]float64 `json:"ms,omitempty"`
}

// Client talks to tern native dev.
type Client struct {
	// URL is the dev server's, such as http://192.168.1.20:8790.
	URL  string
	HTTP *http.Client

	once sync.Once
	logs chan LogEntry
}

// NewClient returns a client for the dev server at url.
func NewClient(url string) *Client {
	return &Client{URL: strings.TrimRight(url, "/"), HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// Bundle fetches the current bundle.
func (c *Client) Bundle(ctx context.Context) (*Bundle, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+Path+"/bundle", nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("can't reach tern native dev at %s: %w", c.URL, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tern native dev at %s: %s", c.URL, res.Status)
	}
	var b Bundle
	if err := json.NewDecoder(res.Body).Decode(&b); err != nil {
		return nil, err
	}
	return &b, nil
}

// Watch calls changed with the bundle's version when the dev server
// says it changed, and once when it connects; it reconnects until ctx
// ends. connected reports the connection's state (it may be nil).
func (c *Client) Watch(ctx context.Context, changed func(version int), connected func(bool)) {
	// No timeout: the stream stays open.
	hc := &http.Client{Transport: c.HTTP.Transport}
	wait := 250 * time.Millisecond
	for ctx.Err() == nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+Path+"/events", nil)
		if err != nil {
			return
		}
		res, err := hc.Do(req)
		if err == nil && res.StatusCode == http.StatusOK {
			wait = 250 * time.Millisecond
			if connected != nil {
				connected(true)
			}
			readEvents(res.Body, changed)
			if connected != nil {
				connected(false)
			}
		}
		if res != nil {
			_ = res.Body.Close()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, 2*time.Second)
	}
}

// readEvents reads server-sent events until the stream ends.
func readEvents(r io.Reader, changed func(int)) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		if v, err := strconv.Atoi(strings.TrimSpace(data)); err == nil {
			changed(v)
		}
	}
}

// Log sends an entry to the terminal, in order; it doesn't wait or fail.
func (c *Client) Log(e LogEntry) {
	c.once.Do(func() {
		c.logs = make(chan LogEntry, 256)
		go c.sendLogs()
	})
	select {
	case c.logs <- e:
	default: // the server is gone or slow: drop it
	}
}

func (c *Client) sendLogs() {
	for e := range c.logs {
		b, _ := json.Marshal(e)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+Path+"/log", bytes.NewReader(b))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			if res, err := c.HTTP.Do(req); err == nil {
				_ = res.Body.Close()
			}
		}
		cancel()
	}
}
