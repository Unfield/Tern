package mobile

import (
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Deep links: a link to the app (its URL scheme, such as shelf://books/3,
// or a universal link or App Link, such as https://example.com/books/3)
// reaches it through OpenURL. Go turns the link into the path of a route
// and gives it to JavaScript with the next Tick as an "open" event: a
// router app navigates there, and an app's onOpenURL listeners hear it
// (@ternkit/tern/native).

// openEvent is the kind of a hostEvent with a link: Body is
// {"url", "path"}.
const openEvent = "open"

// link is what JavaScript gets: the link as it came and the path it
// opens.
type link struct {
	URL  string `json:"url"`
	Path string `json:"path"`
}

// linkPath returns the route path a link opens: an http or https link's
// path, query and fragment; for a link with the app's own scheme, the
// part after the scheme, so that shelf://books/3 and shelf:///books/3
// both open /books/3.
func linkPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	m := schemeRe.FindStringSubmatch(raw)
	if m == nil {
		return "", errors.New("not a URL")
	}
	rest := raw[len(m[0]):]
	var p, query, frag string
	switch strings.ToLower(m[1]) {
	case "http", "https":
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "", errors.New("not a URL")
		}
		p, query, frag = u.EscapedPath(), u.RawQuery, u.EscapedFragment()
		if u.Fragment == "" {
			frag = ""
		}
	default:
		// What follows the scheme is the path, as written: shelf://books/3,
		// shelf:///books/3 and shelf:books/3 are all /books/3.
		if i := strings.IndexByte(rest, '#'); i >= 0 {
			rest, frag = rest[:i], rest[i+1:]
		}
		if i := strings.IndexByte(rest, '?'); i >= 0 {
			rest, query = rest[:i], rest[i+1:]
		}
		p = rest
	}
	// Not another site's address: //host/path in a router is a host.
	p = "/" + strings.TrimLeft(p, "/")
	if query != "" {
		p += "?" + query
	}
	if frag != "" {
		p += "#" + frag
	}
	return p, nil
}

// schemeRe matches a URL's scheme and colon.
var schemeRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]*):`)

// OpenURL delivers a link that opened the app at the next Tick.
func (a *App) OpenURL(raw string) error {
	p, err := linkPath(raw)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(link{URL: raw, Path: p})
	a.rt.push(hostEvent{Kind: openEvent, Body: string(b)})
	return nil
}

// OpenURL delivers a link that opened the app (its URL scheme, a
// universal link or an App Link): at the next Tick, or, before the app
// started (the link launched it), once it has.
func (b *Bridge) OpenURL(raw string) error {
	if b.app == nil {
		if _, err := linkPath(raw); err != nil {
			return err
		}
		b.links = append(b.links, raw)
		return nil
	}
	return b.app.OpenURL(raw)
}

// deliverLinks hands the app the links that came before it started.
func (b *Bridge) deliverLinks() {
	if b.app == nil {
		return
	}
	for _, l := range b.links {
		_ = b.app.OpenURL(l)
	}
	b.links = nil
}
