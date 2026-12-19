package mobile

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// An <iframe> is a native web view (docs/native/web-views.md): WKWebView
// on iOS, android.webkit.WebView on Android, laid out as a replaced box
// (300 by 150 unless CSS or its width and height say otherwise). Go sends
// what the attributes mean as a "web" view: the URL or the srcdoc
// document with its base URL, flags for sandbox, allow and loading, and
// the Referer of the first request. Messages travel as in a browser:
// iframe.contentWindow.postMessage (renderer operation 27, a "post"
// patch) reaches the page's message listeners, and the page's
// window.parent.postMessage comes back as Bridge.Event(node,
// "tern:message", {data, origin, target}), which the renderer fires on
// window as a message event whose source is the iframe's contentWindow.

// The flags of a web view (View.Web).
const (
	// webNoScripts: sandbox without allow-scripts.
	webNoScripts = 1 << iota
	// webNoPopups: sandbox without allow-popups: target=_blank and
	// window.open do nothing.
	webNoPopups
	// webOpaque: sandbox without allow-same-origin: a srcdoc document has
	// no base URL, so its origin is opaque ("null").
	webOpaque
	// webLazy: loading=lazy: the host loads it when it comes on screen.
	webLazy
	// webAutoplay, webCamera, webMicrophone, webFullscreen,
	// webDisplayCapture: the features allow grants the page.
	webAutoplay
	webCamera
	webMicrophone
	webFullscreen
	webDisplayCapture
)

// allowFeatures are the features of allow the hosts know.
var allowFeatures = map[string]int{
	"autoplay": webAutoplay, "camera": webCamera, "microphone": webMicrophone,
	"fullscreen": webFullscreen, "display-capture": webDisplayCapture,
}

// frameView fills v, the view of an <iframe>.
func (a *App) frameView(v *View, n *html.Node) {
	v.Kind = "web"
	v.Web = frameFlags(n)
	base := "http://localhost/"
	if a.rt.base != nil {
		base = a.rt.base.String()
	}
	if doc, ok := attr(n, "srcdoc"); ok {
		// srcdoc wins over src; the document's base URL is the app's,
		// so that its origin is the app's, as in a browser.
		v.Doc = doc
		if v.Web&webOpaque == 0 {
			v.Src = base
		}
		return
	}
	src, _ := attr(n, "src")
	src = strings.TrimSpace(src)
	if src == "" {
		return // about:blank
	}
	v.Src = a.resolve(src)
	if a.rt.base != nil {
		v.Ref = referrer(attrOr(n, "referrerpolicy"), a.rt.base.String(), v.Src)
	}
}

// frameFlags reads sandbox, allow, allowfullscreen and loading.
func frameFlags(n *html.Node) int {
	f := 0
	if sb, ok := attr(n, "sandbox"); ok {
		tokens := map[string]bool{}
		for _, t := range strings.Fields(strings.ToLower(sb)) {
			tokens[t] = true
		}
		if !tokens["allow-scripts"] {
			f |= webNoScripts
		}
		if !tokens["allow-popups"] {
			f |= webNoPopups
		}
		if !tokens["allow-same-origin"] {
			f |= webOpaque
		}
	}
	for _, part := range strings.Split(attrOr(n, "allow"), ";") {
		fs := strings.Fields(part)
		if len(fs) == 0 {
			continue
		}
		bit, ok := allowFeatures[strings.ToLower(fs[0])]
		if !ok || len(fs) > 1 && fs[1] == "'none'" {
			continue
		}
		f |= bit
	}
	if hasAttr(n, "allowfullscreen") {
		f |= webFullscreen
	}
	if strings.EqualFold(strings.TrimSpace(attrOr(n, "loading")), "lazy") {
		f |= webLazy
	}
	return f
}

// referrer is the Referer a request from the page at source to target
// sends under policy (referrerpolicy; "" is the default,
// strict-origin-when-cross-origin), as in a browser; "" for none.
func referrer(policy, source, target string) string {
	s, err := url.Parse(source)
	if err != nil || s.Scheme != "http" && s.Scheme != "https" {
		return ""
	}
	t, err := url.Parse(target)
	if err != nil {
		return ""
	}
	full := *s
	full.Fragment, full.User, full.RawFragment = "", nil, ""
	origin := s.Scheme + "://" + s.Host + "/"
	same := s.Scheme == t.Scheme && s.Host == t.Host
	downgrade := s.Scheme == "https" && t.Scheme != "https"
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "no-referrer":
		return ""
	case "origin":
		return origin
	case "unsafe-url":
		return full.String()
	case "same-origin":
		if same {
			return full.String()
		}
		return ""
	case "strict-origin":
		if downgrade {
			return ""
		}
		return origin
	case "origin-when-cross-origin":
		if same {
			return full.String()
		}
		return origin
	case "no-referrer-when-downgrade":
		if downgrade {
			return ""
		}
		return full.String()
	default: // strict-origin-when-cross-origin
		switch {
		case same:
			return full.String()
		case downgrade:
			return ""
		}
		return origin
	}
}

// postToFrame is renderer operation 27: iframe id's contentWindow
// .postMessage(data, target), target "*" or an origin: a "post" patch,
// which the host delivers if the page's origin matches.
func (a *App) postToFrame(id int, target, data string) {
	n := a.nodes[id]
	if n == nil || n.Data != "iframe" {
		return
	}
	if sc := a.screenOf(n); sc != nil {
		a.out = append(a.out, Patch{Op: "post", S: sc.id, Key: elemKey(id), Title: target, Arg: data})
	}
}
