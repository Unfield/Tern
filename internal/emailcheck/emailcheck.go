// Package emailcheck finds HTML and CSS that common mail clients don't
// show as written, for the email previews under tern dev.
package emailcheck

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// GmailClip is the size from which Gmail cuts an email's HTML off and
// shows a "View entire message" link instead of the rest.
const GmailClip = 102 * 1024

// A rule finds one problem in CSS.
type rule struct {
	re      *regexp.Regexp
	message string
}

var cssRules = []rule{
	{regexp.MustCompile(`(?i)display\s*:\s*(inline-)?(flex|grid)\b`), "display: flex and grid: Outlook on Windows ignores them, and so do some webmail clients. Use Row and Column, or tables."},
	{regexp.MustCompile(`(?i)(^|[;{\s])position\s*:\s*(absolute|fixed|relative|sticky)`), "position: most clients remove it."},
	{regexp.MustCompile(`var\(\s*--`), "CSS custom properties (var(--…)): Gmail and Outlook don't support them. Write the values."},
	{regexp.MustCompile(`(?i)background(-image)?\s*:[^;]*url\(`), "background images: Outlook on Windows doesn't show them. Set a background color as well."},
	{regexp.MustCompile(`(?i)@import\b`), "@import: clients don't load other stylesheets."},
}

// Check returns warnings about doc, an email's HTML: features that break
// in Outlook, Gmail or Apple Mail, images without alt text or a width,
// and a size over GmailClip.
func Check(doc string) []string {
	counts := map[string]int{}
	var order []string
	warn := func(msg string) {
		if counts[msg] == 0 {
			order = append(order, msg)
		}
		counts[msg]++
	}
	css := func(s string) {
		for _, r := range cssRules {
			for range len(r.re.FindAllStringIndex(s, -1)) {
				warn(r.message)
			}
		}
	}

	if len(doc) > GmailClip {
		warn(fmt.Sprintf("The HTML is %d KB: Gmail clips emails over %d KB behind a link. Shorten it, or link to the rest.", (len(doc)+1023)/1024, GmailClip/1024))
	}
	z := html.NewTokenizer(strings.NewReader(doc))
	inStyle := false
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			out := make([]string, len(order))
			for i, msg := range order {
				out[i] = msg
				if n := counts[msg]; n > 1 {
					out[i] = fmt.Sprintf("%s (%d times)", msg, n)
				}
			}
			return out
		case html.TextToken:
			if inStyle {
				css(string(z.Text()))
			}
		case html.EndTagToken:
			if name, _ := z.TagName(); string(name) == "style" {
				inStyle = false
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			attrs := map[string]string{}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				attrs[string(k)] = string(v)
			}
			css(attrs["style"])
			switch tag := string(name); tag {
			case "style":
				inStyle = tt == html.StartTagToken
			case "link":
				if strings.EqualFold(attrs["rel"], "stylesheet") {
					warn("<link rel=\"stylesheet\">: clients don't load stylesheets. Styles belong in the email.")
				}
			case "svg":
				warn("<svg>: Gmail and Outlook don't show SVG. Use a PNG or JPEG image.")
			case "script", "iframe", "form":
				warn(fmt.Sprintf("<%s>: mail clients remove or disable it.", tag))
			case "img":
				if _, ok := attrs["alt"]; !ok {
					warn(`Images without alt text: clients that block images show nothing in their place. Use alt="" for decoration.`)
				}
				if _, ok := attrs["width"]; !ok {
					warn("Images without a width attribute: Outlook on Windows shows them at the size of the file.")
				}
			}
		}
	}
}
