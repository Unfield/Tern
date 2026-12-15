package mobile

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// CookieJar is the app's cookies: an http.CookieJar that keeps its
// persistent cookies (those with an expiry) in a file, so that a
// session that should outlive the app, such as Tern accounts' "keep me
// signed in", survives a restart. Session cookies, without an expiry,
// last until the app quits, as in a browser.
//
// The file is in the app's container (Application Support on iOS), which
// only the app can read: the same place URLSession's cookie storage
// keeps its cookies.
type CookieJar struct {
	jar  *cookiejar.Jar
	path string

	mu   sync.Mutex
	kept map[string]storedCookie
}

// storedCookie is a persistent cookie and the URL that set it.
type storedCookie struct {
	URL    string       `json:"url"`
	Cookie *http.Cookie `json:"cookie"`
}

// NewCookieJar returns a jar that keeps its persistent cookies in the
// file at path ("" keeps none), reading those it kept before.
func NewCookieJar(path string) (*CookieJar, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	j := &CookieJar{jar: jar, path: path, kept: map[string]storedCookie{}}
	if path == "" {
		return j, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return j, nil
	}
	if err != nil {
		return nil, err
	}
	var stored []storedCookie
	if json.Unmarshal(b, &stored) != nil {
		stored = nil // a broken file: start signed out
	}
	now := time.Now()
	for _, s := range stored {
		u, err := url.Parse(s.URL)
		if err != nil || s.Cookie == nil || !s.Cookie.Expires.After(now) {
			continue
		}
		j.jar.SetCookies(loopback(u), []*http.Cookie{s.Cookie})
		j.kept[key(u, s.Cookie)] = s
	}
	return j, nil
}

func key(u *url.URL, c *http.Cookie) string {
	d := c.Domain
	if d == "" {
		d = u.Hostname()
	}
	p := c.Path
	if p == "" {
		p = "/"
	}
	return d + ";" + p + ";" + c.Name
}

// SetCookies is http.CookieJar's.
func (j *CookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.current().SetCookies(loopback(u), cookies)
	if j.path == "" {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	changed := false
	now := time.Now()
	for _, c := range cookies {
		k := key(u, c)
		// MaxAge wins over Expires, as in the jar.
		exp := c.Expires
		switch {
		case c.MaxAge < 0:
			exp = time.Time{}
		case c.MaxAge > 0:
			exp = now.Add(time.Duration(c.MaxAge) * time.Second)
		}
		if exp.IsZero() || !exp.After(now) || c.Value == "" {
			if _, ok := j.kept[k]; ok {
				delete(j.kept, k)
				changed = true
			}
			continue
		}
		cc := *c
		cc.Expires, cc.MaxAge, cc.Raw, cc.RawExpires, cc.Unparsed = exp, 0, "", "", nil
		j.kept[k] = storedCookie{URL: (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/"}).String(), Cookie: &cc}
		changed = true
	}
	if changed {
		_ = j.save()
	}
}

// Cookies is http.CookieJar's.
func (j *CookieJar) Cookies(u *url.URL) []*http.Cookie { return j.current().Cookies(loopback(u)) }

// loopbackAliases are hosts that are the development machine's loopback
// under another address: the Android emulator's 10.0.2.2. The jar treats
// them as 127.0.0.1, so that a Secure cookie a dev server sets over http
// comes back, as it does for localhost (a secure origin to the jar, as to
// browsers).
var loopbackAliases []string

// loopback returns u with a loopback alias's host as 127.0.0.1.
func loopback(u *url.URL) *url.URL {
	if u == nil || len(loopbackAliases) == 0 {
		return u
	}
	h := u.Hostname()
	for _, a := range loopbackAliases {
		if h == a {
			c := *u
			c.Host = "127.0.0.1"
			if p := u.Port(); p != "" {
				c.Host += ":" + p
			}
			return &c
		}
	}
	return u
}

func (j *CookieJar) current() *cookiejar.Jar {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.jar
}

// Clear forgets every cookie, as signing out of everything would.
func (j *CookieJar) Clear() error {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.jar = jar
	j.kept = map[string]storedCookie{}
	if j.path == "" {
		return nil
	}
	return j.save()
}

// save writes the kept cookies; j.mu is held.
func (j *CookieJar) save() error {
	list := make([]storedCookie, 0, len(j.kept))
	for _, s := range j.kept {
		list = append(list, s)
	}
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(j.path), 0o700); err != nil {
		return err
	}
	tmp := j.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, j.path)
}
