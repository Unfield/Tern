package mobile

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Page data: the router's GET <path>/__data.json, which the host
// function's "page" call makes (pages.ts in @ternkit/tern/native). It
// differs from fetch in two ways:
//
//   - The response is delivered line by line as it arrives, so that a
//     page's streamed (deferred) values resolve one by one, as on the web.
//   - The last successful response of each URL is kept in the page cache,
//     on disk in the app's cache directory, and is what the page gets when
//     the server can't be reached, marked with the time it was fetched.
//
// The cache belongs to one signed-in user at a time: it is tied to the
// cookies the app holds for its server, and emptied as soon as they
// change (a sign-in, a sign-out, a session the server ended), so one
// user's data is never shown to the next. A response is kept unless the
// server asked explicitly that it not be stored (Tern-Native-Cache: no-store,
// which kit sends for a route whose CacheControl or load says no-store),
// it isn't a success, or it is larger than maxCachedPage.

// pageEvent is the hostEvent kind of a page data response.
const pageEvent = "page"

// The cache's size: what it keeps in all, and the largest response it
// keeps.
const (
	maxPageCache  = 20 << 20
	maxCachedPage = 4 << 20
)

// pageCache keeps the last successful __data.json response of each URL
// for one user, on disk in dir (in memory when dir is "").
type pageCache struct {
	dir string

	mu sync.Mutex
	// user is the fingerprint of the cookies the entries were fetched
	// with; "" until known.
	user    string
	entries map[string]*cacheEntry
	total   int64
}

// cacheEntry is one URL's response.
type cacheEntry struct {
	size int64
	used time.Time
	body []byte // in memory only (dir is "")
}

// cachedPage is a cache file: the URL, when it was fetched, and the
// response's body.
type cachedPage struct {
	URL   string `json:"url"`
	Saved int64  `json:"saved"` // Unix milliseconds
	Body  string `json:"body"`
}

var (
	cachesMu sync.Mutex
	caches   = map[string]*pageCache{}
)

// openPageCache returns the page cache in dir: the same one for every
// app of the process (a reload in tern native dev keeps it). An empty dir
// is a cache in memory of its own.
func openPageCache(dir string) *pageCache {
	if dir == "" {
		return &pageCache{entries: map[string]*cacheEntry{}}
	}
	dir = filepath.Clean(dir)
	cachesMu.Lock()
	defer cachesMu.Unlock()
	if c := caches[dir]; c != nil {
		return c
	}
	c := &pageCache{dir: dir, entries: map[string]*cacheEntry{}}
	c.read()
	caches[dir] = c
	return c
}

// read lists the cache's files, which a previous run left.
func (c *pageCache) read() {
	if b, err := os.ReadFile(filepath.Join(c.dir, "user")); err == nil {
		c.user = strings.TrimSpace(string(b))
	}
	files, _ := os.ReadDir(c.dir)
	for _, f := range files {
		name := f.Name()
		if f.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		info, err := f.Info()
		if err != nil {
			continue
		}
		c.entries[strings.TrimSuffix(name, ".json")] = &cacheEntry{size: info.Size(), used: info.ModTime()}
		c.total += info.Size()
	}
}

// fingerprint identifies the user the app is signed in as: a hash of
// the cookies it sends to its server (none: signed out).
func fingerprint(jar http.CookieJar, base *url.URL) string {
	if jar == nil || base == nil {
		return "-"
	}
	var parts []string
	for _, ck := range jar.Cookies(&url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/"}) {
		parts = append(parts, ck.Name+"="+ck.Value)
	}
	sort.Strings(parts)
	h := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(h[:])
}

// checkUser empties the cache if its entries are another user's; c.mu is
// held.
func (c *pageCache) checkUser(user string) {
	if c.user == user {
		return
	}
	if c.user != "" || len(c.entries) > 0 {
		c.clearLocked()
	}
	c.user = user
	if c.dir != "" {
		if os.MkdirAll(c.dir, 0o700) == nil {
			_ = os.WriteFile(filepath.Join(c.dir, "user"), []byte(user), 0o600)
		}
	}
}

// sync empties the cache if user (the cookies' fingerprint) isn't the
// one its entries were fetched for.
func (c *pageCache) sync(user string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkUser(user)
}

// clearLocked deletes every entry; c.mu is held.
func (c *pageCache) clearLocked() {
	if c.dir != "" {
		for k := range c.entries {
			_ = os.Remove(filepath.Join(c.dir, k+".json"))
		}
	}
	c.entries = map[string]*cacheEntry{}
	c.total = 0
}

// Clear empties the cache.
func (c *pageCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clearLocked()
}

func cacheKey(u string) string {
	h := sha256.Sum256([]byte(u))
	return hex.EncodeToString(h[:16])
}

// get returns the response kept for URL u, fetched by user, and when it
// was fetched.
func (c *pageCache) get(user, u string) (string, time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkUser(user)
	k := cacheKey(u)
	e := c.entries[k]
	if e == nil {
		return "", time.Time{}, false
	}
	var raw []byte
	if c.dir == "" {
		raw = e.body
	} else {
		b, err := os.ReadFile(filepath.Join(c.dir, k+".json"))
		if err != nil {
			c.dropLocked(k)
			return "", time.Time{}, false
		}
		raw = b
	}
	var p cachedPage
	if json.Unmarshal(raw, &p) != nil || p.URL != u {
		c.dropLocked(k)
		return "", time.Time{}, false
	}
	e.used = time.Now()
	if c.dir != "" {
		_ = os.Chtimes(filepath.Join(c.dir, k+".json"), e.used, e.used)
	}
	return p.Body, time.UnixMilli(p.Saved), true
}

// put keeps body as URL u's response, fetched by user now, and makes
// room for it by deleting the entries used least recently.
func (c *pageCache) put(user, u, body string, saved time.Time) {
	raw, err := json.Marshal(cachedPage{URL: u, Saved: saved.UnixMilli(), Body: body})
	if err != nil || len(raw) > maxCachedPage {
		c.remove(user, u)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkUser(user)
	k := cacheKey(u)
	c.dropLocked(k)
	size := int64(len(raw))
	for c.total+size > maxPageCache && len(c.entries) > 0 {
		oldest, at := "", time.Time{}
		for key, e := range c.entries {
			if oldest == "" || e.used.Before(at) {
				oldest, at = key, e.used
			}
		}
		c.dropLocked(oldest)
	}
	e := &cacheEntry{size: size, used: saved}
	if c.dir == "" {
		e.body = raw
	} else {
		if err := os.MkdirAll(c.dir, 0o700); err != nil {
			return
		}
		tmp := filepath.Join(c.dir, k+".tmp")
		if os.WriteFile(tmp, raw, 0o600) != nil || os.Rename(tmp, filepath.Join(c.dir, k+".json")) != nil {
			_ = os.Remove(tmp)
			return
		}
	}
	c.entries[k] = e
	c.total += size
}

// remove forgets URL u's response.
func (c *pageCache) remove(user, u string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkUser(user)
	c.dropLocked(cacheKey(u))
}

// dropLocked deletes entry k; c.mu is held.
func (c *pageCache) dropLocked(k string) {
	e := c.entries[k]
	if e == nil {
		return
	}
	delete(c.entries, k)
	c.total -= e.size
	if c.dir != "" {
		_ = os.Remove(filepath.Join(c.dir, k+".json"))
	}
}

// len is how many responses the cache keeps.
func (c *pageCache) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// pageRequest is the router's request for a page's data.
type pageRequest struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

// user is the fingerprint of the cookies the app sends to its server.
func (r *runtime) user() string {
	return fingerprint(r.client.Jar, r.base)
}

// syncCache empties the page cache if the cookies changed: called after
// every response, so that signing out empties it at once.
func (r *runtime) syncCache() {
	if r.cache != nil {
		r.cache.sync(r.user())
	}
}

// page loads a page's data (see above): it delivers
//
//	{k: "page", id, status, headers, body, done}   the response's first line
//	                                               (with the rest, if it's in)
//	{k: "page", id, body}                          the next lines, as they come
//	{k: "page", id, done: true}                    the end of the response
//	{k: "page", id, status: 200, body, cached, done}  the cached response, when
//	                                               the server can't be reached
//	{k: "page", id, error, done: true}             it can't, and nothing is cached
func (r *runtime) page(in pageRequest) error {
	u, err := url.Parse(in.URL)
	if err != nil {
		return fmt.Errorf("page data: %w", err)
	}
	if !u.IsAbs() {
		if r.base == nil {
			return fmt.Errorf("page data %s: the app has no server (tern.json: mobile.server)", in.URL)
		}
		u = r.base.ResolveReference(u)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("page data %s: only http and https", in.URL)
	}
	key := u.String()
	// Without a network, the cache answers at once; the router asks again
	// when the phone is back online.
	if !r.env.online() && r.serveCached(in.ID, key) {
		return nil
	}
	req, err := http.NewRequestWithContext(r.ctx, http.MethodGet, key, nil)
	if err != nil {
		return fmt.Errorf("page data: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	// The server's locale for the page (kit picks it from the locale
	// cookie, then Accept-Language): the app's language and the phone's.
	if al := acceptLanguage(r.env.langs()); al != "" {
		req.Header.Set("Accept-Language", al)
	}
	go r.loadPage(in.ID, key, req)
	return nil
}

// serveCached delivers the cached response for key, if there is one.
func (r *runtime) serveCached(id int, key string) bool {
	if r.cache == nil {
		return false
	}
	body, saved, ok := r.cache.get(r.user(), key)
	if !ok {
		return false
	}
	r.push(hostEvent{Kind: pageEvent, ID: id, Status: http.StatusOK, Headers: [][2]string{{"content-type", "application/json"}},
		Body: body, Cached: saved.UnixMilli(), Done: true})
	return true
}

// unreachable reports whether a status means that a proxy in front of
// the server couldn't reach it, so that the cache answers as if the
// connection had failed.
func unreachable(status int) bool {
	return status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
}

func (r *runtime) loadPage(id int, key string, req *http.Request) {
	res, err := r.client.Do(req)
	if err != nil {
		if r.ctx.Err() != nil {
			return
		}
		if !r.serveCached(id, key) {
			r.push(hostEvent{Kind: pageEvent, ID: id, Error: err.Error(), Done: true})
		}
		return
	}
	defer func() { _ = res.Body.Close() }()
	r.syncCache()
	ctype := res.Header.Get("Content-Type")
	isJSON := strings.Contains(ctype, "application/json")
	if unreachable(res.StatusCode) && !isJSON && r.serveCached(id, key) {
		return
	}
	first := hostEvent{Kind: pageEvent, ID: id, Status: res.StatusCode, URL: res.Request.URL.String(),
		Headers: [][2]string{{"content-type", ctype}}}
	if !isJSON {
		b, _ := io.ReadAll(io.LimitReader(res.Body, maxBody))
		first.Body, first.Done = string(b), true
		r.push(first)
		return
	}
	keep := r.cache != nil && res.StatusCode == http.StatusOK && !noStore(res.Header)
	saved := time.Now()
	var all strings.Builder
	br := bufio.NewReader(io.LimitReader(res.Body, maxBody))
	sent := false
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			if keep {
				if all.Len()+len(line) > maxCachedPage {
					keep = false
				} else {
					all.WriteString(line)
				}
			}
			if !sent {
				first.Body = line
				r.push(first)
				sent = true
			} else {
				r.push(hostEvent{Kind: pageEvent, ID: id, Body: line})
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				if !sent {
					if !r.serveCached(id, key) {
						r.push(hostEvent{Kind: pageEvent, ID: id, Error: err.Error(), Done: true})
					}
					return
				}
				r.push(hostEvent{Kind: pageEvent, ID: id, Error: err.Error(), Done: true})
				return
			}
			break
		}
	}
	// Kept before the end is delivered, so that what the page does next
	// finds it.
	switch {
	case keep:
		r.cache.put(r.user(), key, all.String(), saved)
	case r.cache != nil && res.StatusCode == http.StatusOK:
		// The server asked that it not be kept: an older copy goes too.
		r.cache.remove(r.user(), key)
	}
	if !sent {
		first.Done = true
		r.push(first)
	} else {
		r.push(hostEvent{Kind: pageEvent, ID: id, Done: true})
	}
}

// noStore reports whether the server asked that a page's data not be
// kept: kit's Tern-Native-Cache: no-store. kit's default Cache-Control of
// page data (private, no-store) is for browsers and shared caches, and
// doesn't count.
func noStore(h http.Header) bool {
	return strings.Contains(strings.ToLower(h.Get("Tern-Native-Cache")), "no-store")
}
