package nativeapp

import (
	"encoding/base64"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Unfield/Tern/internal/layout"
)

// fontURL is a url() in a @font-face rule.
var fontURL = regexp.MustCompile(`(?i)url\(\s*(["']?)([^"')]+)(["']?)\s*\)`)

// inlineFonts bundles the app's fonts into its CSS: in each @font-face
// rule, a root-relative URL of a TrueType file in the app's static
// directory (url(/fonts/Inter.ttf)) becomes a data: URL, which Go reads
// for layout and the host registers to draw with. Fonts Vite imported
// (relative URLs) are data: URLs already. It returns the CSS and what
// layout can't use, for a warning.
func inlineFonts(css, static string) (string, []string) {
	if !strings.Contains(strings.ToLower(css), "@font-face") {
		return css, nil
	}
	var b strings.Builder
	rest := css
	for {
		i := strings.Index(strings.ToLower(rest), "@font-face")
		if i < 0 {
			break
		}
		end := strings.IndexByte(rest[i:], '}')
		if end < 0 {
			break
		}
		end += i + 1
		b.WriteString(rest[:i])
		b.WriteString(fontURL.ReplaceAllStringFunc(rest[i:end], func(m string) string {
			u := fontURL.FindStringSubmatch(m)[2]
			ext := strings.ToLower(path.Ext(u))
			if !strings.HasPrefix(u, "/") || strings.HasPrefix(u, "//") || ext != ".ttf" && ext != ".otf" {
				return m
			}
			clean := path.Clean(u)
			data, err := os.ReadFile(filepath.Join(static, filepath.FromSlash(clean)))
			if err != nil {
				return m
			}
			return "url(data:font/" + ext[1:] + ";base64," + base64.StdEncoding.EncodeToString(data) + ")"
		}))
		rest = rest[end:]
	}
	b.WriteString(rest)
	out := b.String()
	_, skipped := layout.FontFaces(out)
	return out, skipped
}

// fontWarnings formats inlineFonts' skipped fonts.
func fontWarnings(skipped []string) string {
	var b strings.Builder
	for _, s := range skipped {
		fmt.Fprintf(&b, "  warning: %s: the system font is used\n", s)
	}
	return b.String()
}
