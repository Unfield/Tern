package layout

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// FontFaces reads css's @font-face rules whose src has a data: URL of a
// TrueType font (.ttf, or .otf with glyf outlines): the fonts a native app
// bundles. A rule names its family, weight (a range, as variable fonts
// give, counts as its first weight) and style; src's first usable URL is
// taken. Rules without one (a URL to fetch, WOFF, CFF outlines) are left
// out, and skipped says why for each.
func FontFaces(css string) (fonts []Font, skipped []string) {
	for rest := css; ; {
		i := indexFold(rest, "@font-face")
		if i < 0 {
			return fonts, skipped
		}
		rest = rest[i+len("@font-face"):]
		open := strings.IndexByte(rest, '{')
		end := strings.IndexByte(rest, '}')
		if open < 0 || end < open {
			return fonts, skipped
		}
		body := rest[open+1 : end]
		rest = rest[end+1:]
		f, err := fontFace(body)
		if err != nil {
			skipped = append(skipped, err.Error())
			continue
		}
		fonts = append(fonts, f)
	}
}

func indexFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i] == sub[0] && strings.EqualFold(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

// fontFace reads one @font-face rule's declarations.
func fontFace(body string) (Font, error) {
	var f Font
	var src string
	for _, d := range splitTop(body, ';') {
		name, val, ok := strings.Cut(d, ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(val), "!important"))
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "font-family":
			f.Family = strings.Trim(val, `"' `)
		case "font-weight":
			switch w := strings.ToLower(strings.Fields(val + " ")[0]); w {
			case "normal":
				f.Weight = 400
			case "bold":
				f.Weight = 700
			default:
				if n, err := strconv.ParseFloat(w, 64); err == nil {
					f.Weight = int(n)
				}
			}
		case "font-style":
			v := strings.ToLower(val)
			f.Italic = strings.HasPrefix(v, "italic") || strings.HasPrefix(v, "oblique")
		case "src":
			src = val
		}
	}
	if f.Family == "" {
		return f, fmt.Errorf("@font-face without font-family")
	}
	var why string
	for _, s := range splitTop(src, ',') {
		data, err := fontSource(s)
		if err != nil {
			why = err.Error()
			continue
		}
		if _, err := parseFace(f.Family, f.Weight, f.Italic, data); err != nil {
			why = strings.TrimPrefix(err.Error(), "pdf: ")
			continue
		}
		f.Data = data
		return f, nil
	}
	if why == "" {
		why = "no src"
	}
	return f, fmt.Errorf("@font-face %q: %s", f.Family, why)
}

// fontSource decodes one src entry: url("data:...") [format(...)].
func fontSource(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	if !strings.HasPrefix(low, "url(") {
		return nil, fmt.Errorf("%s isn't a URL", s)
	}
	if i := strings.Index(low, "format("); i >= 0 {
		fm := strings.Trim(low[i+len("format("):], `"') `)
		if fm != "truetype" && fm != "opentype" && !strings.HasPrefix(fm, "truetype") && !strings.HasPrefix(fm, "opentype") {
			return nil, fmt.Errorf("format %s isn't supported (only TrueType)", fm)
		}
	}
	end := strings.LastIndexByte(s, ')')
	if i := strings.Index(low, "format("); i >= 0 {
		end = strings.LastIndexByte(s[:i], ')')
	}
	if end < 4 {
		return nil, fmt.Errorf("bad url")
	}
	u := strings.Trim(strings.TrimSpace(s[4:end]), `"'`)
	head, payload, ok := strings.Cut(u, ",")
	if !ok || !strings.HasPrefix(strings.ToLower(head), "data:") {
		if len(u) > 60 {
			u = u[:60] + "…"
		}
		return nil, fmt.Errorf("%s isn't bundled (fonts must be in the app's static directory or imported)", u)
	}
	if strings.HasSuffix(strings.ToLower(head), ";base64") {
		return base64.StdEncoding.DecodeString(strings.Map(func(r rune) rune {
			if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
				return -1
			}
			return r
		}, payload))
	}
	b, err := url.PathUnescape(payload)
	return []byte(b), err
}

// splitTop splits s at sep outside parentheses and quotes.
func splitTop(s string, sep byte) []string {
	var out []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == sep && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
