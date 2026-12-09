package uikit

import (
	"html"
	"regexp"
	"strings"
)

var (
	propsStartRe = regexp.MustCompile(`(?m)^\ttype Props\s*=\s*`)
	elementRe    = regexp.MustCompile(`HTML(\w*?)Attributes`)
	codeRe       = regexp.MustCompile("`([^`]+)`")
	linkRe       = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
)

// Props reads a component's props from its type Props: each field with
// its type, whether it is required, the comment above it, and its default
// from the $props() destructuring. Extends names the HTML element whose
// attributes the component passes on, as in HTMLInputAttributes & {...}.
// Types named in Props and declared in the file are read too; sibling
// reads another component's source, for props taken from it with
// ComponentProps<typeof Other>.
func Props(src string, sibling func(name string) string) ([]Prop, string) {
	var parts []string
	loc := propsStartRe.FindStringIndex(src)
	if loc != nil {
		parts = splitTop(statement(src[loc[1]:]), '&')
	} else if m := wrapsRe.FindStringSubmatch(src); m != nil && sibling != nil {
		// let props: Omit<ComponentProps<typeof LineChart<Row>>, 'area'> = $props()
		props, ext := Props(sibling(m[1]), nil)
		omit := map[string]bool{}
		for _, q := range quotedRe.FindAllStringSubmatch(m[2], -1) {
			omit[q[1]] = true
		}
		var out []Prop
		for _, p := range props {
			if !omit[p.Name] {
				out = append(out, p)
			}
		}
		return out, ext
	}
	defaults := defaultsOf(src)
	var props []Prop
	var extends string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		for strings.HasPrefix(part, "(") && strings.HasSuffix(part, ")") {
			part = strings.TrimSpace(part[1 : len(part)-1])
		}
		switch {
		case strings.HasPrefix(part, "{"):
			if body, ok := braces(part); ok {
				props = append(props, literal(body, defaults)...)
			}
		case strings.Contains(part, "Attributes"):
			// An element's attributes, or a union of them: the first one names it.
			if extends == "" {
				if m := elementRe.FindStringSubmatch(part); m != nil {
					extends = strings.ToLower(m[1])
					if extends == "" {
						extends = "element"
					}
				}
			}
		default:
			if named := regexp.MustCompile(`(?m)^\ttype ` + regexp.QuoteMeta(part) + `\s*=\s*`).FindStringIndex(src); named != nil {
				rest := src[named[1]:]
				if body, ok := braces(rest); ok && strings.HasPrefix(rest, "{") {
					props = append(props, literal(body, defaults)...)
				}
			}
		}
	}
	return props, extends
}

var (
	wrapsRe  = regexp.MustCompile(`let props:\s*(?:Omit<)?ComponentProps<typeof (\w+)(?:<\w+>)?>(.*?)= \$props\(\)`)
	quotedRe = regexp.MustCompile(`'(\w+)'`)
)

// statement is s up to its first semicolon outside brackets.
func statement(s string) string {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '(', '[', '<':
			depth++
		case '}', ')', ']':
			depth--
		case '>':
			if i > 0 && s[i-1] != '=' {
				depth--
			}
		case ';':
			if depth == 0 {
				return s[:i]
			}
		}
	}
	return s
}

// splitTop splits s at sep outside brackets.
func splitTop(s string, sep byte) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '(', '[', '<':
			depth++
		case '}', ')', ']':
			depth--
		case '>':
			if i > 0 && s[i-1] != '=' {
				depth--
			}
		case sep:
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// literal reads the fields of a type literal's body.
func literal(body string, defaults map[string]string) []Prop {
	var props []Prop
	var doc string
	for _, field := range fields(body) {
		field = strings.TrimSpace(field)
		if strings.HasPrefix(field, "/**") {
			end := strings.Index(field, "*/")
			if end < 0 {
				continue
			}
			doc = cleanDoc(field[3:end])
			field = strings.TrimSpace(field[end+2:])
		}
		colon := strings.IndexByte(field, ':')
		if colon < 0 {
			doc = ""
			continue
		}
		name := strings.TrimSpace(field[:colon])
		typ := strings.Join(strings.Fields(strings.TrimSpace(field[colon+1:])), " ")
		required := !strings.HasSuffix(name, "?")
		name = strings.TrimSuffix(name, "?")
		if name == "class" {
			doc = ""
			continue
		}
		props = append(props, Prop{Name: name, Type: typ, Required: required, Doc: doc, Default: defaults[name]})
		doc = ""
	}
	return props
}

// braces returns what is between s's first brace and the one that closes it.
func braces(s string) (string, bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '(', '[', '<':
			depth++
		case '}', ')', ']':
			depth--
			if depth == 0 {
				return s[1:i], true
			}
		case '>':
			if i > 0 && s[i-1] != '=' {
				depth--
			}
		case '/':
			if i+1 < len(s) && s[i+1] == '*' {
				if end := strings.Index(s[i:], "*/"); end > 0 {
					i += end + 1
				}
			}
		}
	}
	return "", false
}

// fields splits a type literal's body at semicolons and newlines that
// aren't inside brackets or comments.
func fields(body string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(body); i++ {
		switch c := body[i]; c {
		case '{', '(', '[', '<':
			depth++
		case '}', ')', ']':
			depth--
		case '>':
			if i > 0 && body[i-1] != '=' {
				depth--
			}
		case '/':
			if i+1 < len(body) && body[i+1] == '*' {
				if end := strings.Index(body[i:], "*/"); end > 0 {
					i += end + 1
				}
			}
		case ';', '\n':
			if depth == 0 {
				if s := strings.TrimSpace(body[start:i]); s != "" && !(c == '\n' && strings.HasPrefix(s, "/**") && !strings.Contains(s, "*/")) {
					// A doc comment ends its own line; it belongs to the next field.
					if strings.HasPrefix(s, "/**") && strings.HasSuffix(s, "*/") {
						continue
					}
					out = append(out, s)
					start = i + 1
				}
			}
		}
	}
	if s := strings.TrimSpace(body[start:]); s != "" {
		out = append(out, s)
	}
	return out
}

func cleanDoc(s string) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "*"))
		if l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, " ")
}

var propsCallRe = regexp.MustCompile(`(?s)let \{(.*?)\}\s*:\s*Props\s*=\s*\$props\(\)`)

// defaultsOf reads defaults from let { a = 1, b = $bindable(2) }: Props = $props().
func defaultsOf(src string) map[string]string {
	out := map[string]string{}
	m := propsCallRe.FindStringSubmatch(src)
	if m == nil {
		return out
	}
	for _, part := range fields(strings.ReplaceAll(m[1], ",", ";")) {
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if k, _, ok := strings.Cut(name, ":"); ok {
			name = strings.TrimSpace(k)
		}
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, "$bindable(") {
			value = strings.TrimSuffix(strings.TrimPrefix(value, "$bindable("), ")")
		}
		// Defaults that come from a Field or a translation aren't worth showing.
		if value == "" || strings.Contains(value, "field?.") || strings.Contains(value, "tb(") || strings.Contains(value, "=>") {
			continue
		}
		out[name] = value
	}
	return out
}

// inlineHTML turns a line of Markdown from docs/ui.md into HTML: code and links.
func inlineHTML(md string) string {
	s := html.EscapeString(md)
	s = codeRe.ReplaceAllString(s, "<code>$1</code>")
	s = linkRe.ReplaceAllStringFunc(s, func(m string) string {
		p := linkRe.FindStringSubmatch(m)
		href := p[2]
		if strings.HasSuffix(href, ".md") || strings.Contains(href, ".md#") {
			href = "/docs/" + strings.TrimSuffix(strings.Replace(href, ".md#", "#", 1), ".md")
		}
		return `<a href="` + href + `">` + p[1] + `</a>`
	})
	return s
}
