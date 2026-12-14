// Package htmltext turns HTML into readable plain text, for the text part
// of emails.
package htmltext

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var blocks = map[string]bool{
	"p": true, "div": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"ul": true, "ol": true, "table": true, "tr": true, "blockquote": true, "pre": true, "section": true,
	"article": true, "header": true, "footer": true, "hr": true,
}

var spaces = regexp.MustCompile(`[ \t\r\n\x{a0}]+`)
var blankLines = regexp.MustCompile(`\n{3,}`)

// invisible are characters that only pad, such as the zero-width ones
// after an email's preview text.
var invisible = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "", "\u034f", "", "\u00ad", "")

// hiddenStyle matches the inline styles that hide an element.
var hiddenStyle = regexp.MustCompile(`(?i)(^|;)\s*(display\s*:\s*none|mso-hide\s*:\s*all)`)

// void elements have no end tag.
var void = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

// Convert returns the text of an HTML document: block elements are
// separated by blank lines, list items start with "- ", links show their
// URL in parentheses, and <head>, <style>, <script> and hidden elements,
// such as an email's preview text, are left out.
func Convert(doc string) string {
	z := html.NewTokenizer(strings.NewReader(doc))
	var b strings.Builder
	skip := 0
	var href []string
	pre := 0
	// The element hidden by its style, and how deep in it the tokenizer is.
	hidden, depth := "", 0
	write := func(s string) {
		if skip == 0 {
			b.WriteString(s)
		}
	}
	for {
		tt := z.Next()
		if depth > 0 {
			if name, _ := z.TagName(); string(name) == hidden {
				switch tt {
				case html.StartTagToken:
					depth++
				case html.EndTagToken:
					depth--
				}
			}
			if tt != html.ErrorToken {
				continue
			}
		}
		switch tt {
		case html.ErrorToken:
			lines := strings.Split(b.String(), "\n")
			for i, l := range lines {
				lines[i] = strings.TrimRight(l, " ")
			}
			out := blankLines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
			return strings.TrimSpace(out)
		case html.TextToken:
			t := invisible.Replace(string(z.Text()))
			if pre == 0 {
				t = spaces.ReplaceAllString(t, " ")
				if strings.HasSuffix(b.String(), "\n") || b.Len() == 0 {
					t = strings.TrimLeft(t, " ")
				}
			}
			write(t)
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			name, hasAttr := z.TagName()
			tag := string(name)
			end := tt == html.EndTagToken
			var attrs map[string]string
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				if attrs == nil {
					attrs = map[string]string{}
				}
				attrs[string(k)] = string(v)
			}
			_, hide := attrs["hidden"]
			if tt == html.StartTagToken && !void[tag] && (hide || hiddenStyle.MatchString(attrs["style"])) {
				hidden, depth = tag, 1
				continue
			}
			switch tag {
			case "head", "style", "script", "title":
				if end {
					skip--
				} else if tt == html.StartTagToken {
					skip++
				}
				continue
			case "br":
				write("\n")
			case "li":
				if !end {
					write("\n- ")
				}
			case "pre":
				if end {
					pre--
				} else {
					pre++
				}
				write("\n\n")
			case "a":
				if !end {
					href = append(href, attrs["href"])
				} else if n := len(href); n > 0 {
					link := href[n-1]
					href = href[:n-1]
					text := b.String()
					if link != "" && !strings.HasPrefix(link, "#") && !strings.HasPrefix(link, "mailto:") && !strings.HasSuffix(text, link) {
						write(" (" + link + ")")
					}
				}
			case "td", "th":
				if end {
					write("  ")
				}
			case "img":
				write(attrs["alt"])
			default:
				if blocks[tag] {
					write("\n\n")
				}
				if tag == "hr" {
					write("---\n\n")
				}
			}
		}
	}
}
