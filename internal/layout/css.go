package layout

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// A stylesheet is the rules of <style> elements, in order.
type stylesheet struct {
	rules []rule
	page  []decl // @page declarations
	media Media  // what @media matches; the zero Media is print
	// spins are the names of @keyframes that rotate (live layout spins
	// boxes that run them).
	spins map[string]bool
	// keyframes are the @keyframes by name, for live layout's animations.
	keyframes map[string][]keyStop
	// pseudo are the rules for ::before and ::after, which live layout
	// generates boxes for.
	pseudo []rule
}

type rule struct {
	sel   complexSelector
	spec  int // specificity: ids<<20 | classes<<10 | types
	order int
	decls []decl
}

type decl struct {
	name, value string
	important   bool
}

// parseStylesheet parses CSS. Rules it can't use (unknown at-rules,
// pseudo-elements, selectors it doesn't support) are skipped.
func (s *stylesheet) parse(css string) {
	css = stripComments(css)
	s.parseBlock(css)
}

func (s *stylesheet) parseBlock(css string) {
	for {
		css = strings.TrimSpace(css)
		if css == "" {
			return
		}
		i := indexOutside(css, "{;")
		if i < 0 {
			return
		}
		prelude := strings.TrimSpace(css[:i])
		if css[i] == ';' { // @import, @charset and the like
			css = css[i+1:]
			continue
		}
		end := matchBrace(css, i)
		body := css[i+1 : end]
		if end < len(css) {
			css = css[end+1:]
		} else {
			css = ""
		}
		if strings.HasPrefix(prelude, "@") {
			s.atRule(prelude, body)
			continue
		}
		decls := parseDecls(body)
		if len(decls) == 0 {
			continue
		}
		for _, text := range splitOutside(prelude, ',') {
			sel, ok := parseSelectorIn(text, s.media.Width > 0)
			if !ok {
				continue
			}
			r := rule{sel: sel, spec: sel.specificity(), order: len(s.rules), decls: decls}
			if sel.el != "" {
				// ::before and ::after (live layout): their own list.
				r.spec++
				s.pseudo = append(s.pseudo, r)
				continue
			}
			s.rules = append(s.rules, r)
		}
	}
}

func (s *stylesheet) atRule(prelude, body string) {
	name, rest, _ := strings.Cut(prelude[1:], " ")
	name = strings.ToLower(name)
	switch name {
	case "media":
		if s.media.Width > 0 && screenMediaApplies(rest, s.media) || s.media.Width == 0 && mediaApplies(rest) {
			s.parseBlock(body)
		}
	case "supports", "layer", "container":
		s.parseBlock(body)
	case "keyframes", "-webkit-keyframes":
		if strings.Contains(body, "rotate(") {
			if s.spins == nil {
				s.spins = map[string]bool{}
			}
			s.spins[strings.ToLower(strings.TrimSpace(rest))] = true
		}
		if s.keyframes == nil {
			s.keyframes = map[string][]keyStop{}
		}
		s.keyframes[strings.ToLower(strings.TrimSpace(rest))] = parseKeyframes(body)
	case "page":
		if strings.TrimSpace(rest) == "" {
			s.page = append(s.page, parseDecls(body)...)
		}
	}
}

// mediaApplies reports whether a media query list matches print.
func mediaApplies(q string) bool {
	for _, part := range strings.Split(strings.ToLower(q), ",") {
		part = strings.TrimSpace(part)
		not := strings.HasPrefix(part, "not ")
		part = strings.TrimPrefix(strings.TrimPrefix(part, "not "), "only ")
		typ := strings.Fields(part)
		match := false
		switch {
		case len(typ) == 0:
		case typ[0] == "print" || typ[0] == "all":
			match = !strings.Contains(part, "(")
		case strings.HasPrefix(typ[0], "("):
			// Feature queries such as (min-width: …) describe screens.
			match = false
		}
		if match != not {
			return true
		}
	}
	return false
}

// screenMediaApplies reports whether a media query list matches a
// phone's screen, m: the types screen and all, width and height
// features, orientation, and a touch screen without hover, in light or
// dark mode (m.Dark).
func screenMediaApplies(q string, m Media) bool {
	for _, part := range strings.Split(strings.ToLower(q), ",") {
		part = strings.TrimSpace(part)
		not := strings.HasPrefix(part, "not ")
		part = strings.TrimPrefix(strings.TrimPrefix(part, "not "), "only ")
		match := part != ""
		for _, term := range strings.Split(part, " and ") {
			term = strings.TrimSpace(term)
			if term == "" {
				continue
			}
			if !strings.HasPrefix(term, "(") {
				match = match && (term == "screen" || term == "all")
				continue
			}
			match = match && screenFeature(strings.Trim(term, "()"), m)
		}
		if match != not {
			return true
		}
	}
	return false
}

// screenFeature evaluates one media feature, such as max-width: 40rem.
func screenFeature(f string, m Media) bool {
	name, val, _ := strings.Cut(f, ":")
	name, val = strings.TrimSpace(name), strings.TrimSpace(val)
	px := func() (float64, bool) {
		// em and rem in media queries are the initial font size, 16px.
		l, ok := parseLength(val, 16*pxToPt, 16*pxToPt)
		if !ok || !l.fixed() {
			return 0, false
		}
		return l.v * ptToPx, true
	}
	switch name {
	case "min-width", "max-width", "width", "min-height", "max-height", "height":
		v, ok := px()
		if !ok {
			return false
		}
		have := m.Width
		if strings.HasSuffix(name, "height") {
			have = m.Height
		}
		switch {
		case strings.HasPrefix(name, "min-"):
			return have >= v
		case strings.HasPrefix(name, "max-"):
			return have <= v
		}
		return have == v
	case "orientation":
		if m.Height >= m.Width {
			return val == "portrait"
		}
		return val == "landscape"
	case "pointer", "any-pointer":
		if m.Pointer {
			return val == "fine" || val == ""
		}
		return val == "coarse" || val == ""
	case "hover", "any-hover":
		if m.Pointer {
			return val == "hover" || val == ""
		}
		return val == "none"
	case "prefers-color-scheme":
		if m.Dark {
			return val == "dark"
		}
		return val == "light"
	case "prefers-reduced-motion":
		if val == "" {
			// The boolean form, (prefers-reduced-motion), matches reduce.
			return m.ReducedMotion
		}
		if m.ReducedMotion {
			return val == "reduce"
		}
		return val == "no-preference"
	case "prefers-contrast":
		if m.MoreContrast {
			return val == "" || val == "more"
		}
		return val == "no-preference"
	case "display-mode":
		// A native app is standalone, and native: a value of Tern's that
		// browsers never match.
		return val == "standalone" || val == "native"
	}
	return false
}

func stripComments(css string) string {
	var b strings.Builder
	for {
		i := strings.Index(css, "/*")
		if i < 0 {
			b.WriteString(css)
			return b.String()
		}
		b.WriteString(css[:i])
		j := strings.Index(css[i+2:], "*/")
		if j < 0 {
			return b.String()
		}
		css = css[i+2+j+2:]
	}
}

// indexOutside returns the index of the first byte of chars outside
// quotes and parentheses.
func indexOutside(s, chars string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case depth <= 0 && strings.IndexByte(chars, c) >= 0:
			return i
		}
	}
	return -1
}

// matchBrace returns the index of the brace closing the one at open, or
// len(s).
func matchBrace(s string, open int) int {
	depth := 0
	var quote byte
	for i := open; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(s)
}

func splitOutside(s string, sep byte) []string {
	var out []string
	for {
		i := indexOutside(s, string(sep))
		if i < 0 {
			return append(out, s)
		}
		out = append(out, s[:i])
		s = s[i+1:]
	}
}

// parseDecls parses a declaration block or a style attribute. Shorthands
// are expanded into longhands here, so that a later longhand overrides an
// earlier shorthand and the other way round.
func parseDecls(s string) []decl {
	var out []decl
	for _, part := range splitOutside(s, ';') {
		name, value, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		name = strings.ToLower(strings.TrimSpace(name))
		value = strings.TrimSpace(value)
		important := false
		if i := strings.LastIndex(value, "!"); i >= 0 && strings.EqualFold(strings.TrimSpace(value[i+1:]), "important") {
			important = true
			value = strings.TrimSpace(value[:i])
		}
		if name == "" || value == "" || strings.ContainsAny(name, "{}") {
			continue
		}
		if !strings.HasPrefix(name, "--") {
			// Custom properties keep their case and value as written.
			value = strings.Join(strings.Fields(value), " ")
		}
		ds := []decl{{name: name, value: value}}
		if !strings.Contains(value, "var(") && !strings.Contains(value, "env(") {
			// With var() or env(), the value is known after the cascade.
			ds = expand(name, value)
		}
		for _, d := range ds {
			d.important = important
			out = append(out, d)
		}
	}
	return out
}

// Selectors.

type complexSelector struct {
	parts []compound // right to left
	combs []byte     // combs[i] joins parts[i] to parts[i+1]: ' ' or '>' or '+' or '~'
	// el is the pseudo-element it selects, before or after (live
	// layout), or "": the element.
	el string
}

type compound struct {
	tag     string // "" or "*" for any
	id      string
	classes []string
	attrs   []attrSel
	pseudos []pseudo
}

type attrSel struct {
	name, op, value string
}

type pseudo struct {
	name string
	args []complexSelector // :is, :where, :not
	a, b int               // :nth-child(an+b)
}

func (c complexSelector) specificity() int {
	s := 0
	for _, p := range c.parts {
		s += p.specificity()
	}
	return s
}

func (c compound) specificity() int {
	s := 0
	if c.id != "" {
		s += 1 << 20
	}
	s += (len(c.classes) + len(c.attrs)) << 10
	if c.tag != "" && c.tag != "*" {
		s++
	}
	for _, p := range c.pseudos {
		switch p.name {
		case "where":
		case "is", "not":
			m := 0
			for _, a := range p.args {
				m = max(m, a.specificity())
			}
			s += m
		default:
			s += 1 << 10
		}
	}
	return s
}

// parseSelector parses one complex selector.
func parseSelector(s string) (complexSelector, bool) { return parseSelectorIn(s, false) }

// parseSelectorIn parses one complex selector; live is a live layout's
// sheet, where the state pseudo-classes (livePseudo) match.
func parseSelectorIn(s string, live bool) (complexSelector, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return complexSelector{}, false
	}
	var parts []compound
	var combs []byte
	p := &selParser{s: s, live: live}
	for {
		p.skipSpace()
		if p.done() {
			break
		}
		if len(parts) > 0 {
			comb := byte(' ')
			if c := p.peek(); c == '>' || c == '+' || c == '~' {
				comb = c
				p.i++
				p.skipSpace()
			} else if !p.sawSpace {
				return complexSelector{}, false
			}
			combs = append(combs, comb)
		}
		c, ok := p.compound()
		if !ok {
			return complexSelector{}, false
		}
		parts = append(parts, c)
	}
	if len(parts) == 0 || len(combs) != len(parts)-1 {
		return complexSelector{}, false
	}
	// Store right to left, for matching from the element up.
	out := complexSelector{el: p.el}
	for i := len(parts) - 1; i >= 0; i-- {
		out.parts = append(out.parts, parts[i])
		if i > 0 {
			out.combs = append(out.combs, combs[i-1])
		}
	}
	return out, true
}

type selParser struct {
	s        string
	i        int
	sawSpace bool
	live     bool
	el       string // the pseudo-element, which ends the selector
}

func (p *selParser) done() bool { return p.i >= len(p.s) }
func (p *selParser) peek() byte { return p.s[p.i] }

func (p *selParser) skipSpace() {
	p.sawSpace = false
	for p.i < len(p.s) && isSpace(p.s[p.i]) {
		p.i++
		p.sawSpace = true
	}
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

func (p *selParser) ident() string {
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '\\' && p.i+1 < len(p.s) {
			p.i += 2
			continue
		}
		if c == '-' || c == '_' || c >= 0x80 || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') {
			p.i++
			continue
		}
		break
	}
	return unescapeIdent(p.s[start:p.i])
}

func unescapeIdent(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (p *selParser) compound() (compound, bool) {
	var c compound
	start := p.i
	if !p.done() && p.peek() == '*' {
		c.tag = "*"
		p.i++
	} else if t := p.ident(); t != "" {
		c.tag = strings.ToLower(t)
	}
	for !p.done() {
		switch p.peek() {
		case '#':
			p.i++
			c.id = p.ident()
			if c.id == "" {
				return c, false
			}
		case '.':
			p.i++
			cl := p.ident()
			if cl == "" {
				return c, false
			}
			c.classes = append(c.classes, cl)
		case '[':
			end := strings.IndexByte(p.s[p.i:], ']')
			if end < 0 {
				return c, false
			}
			a, ok := parseAttrSel(p.s[p.i+1 : p.i+end])
			if !ok {
				return c, false
			}
			c.attrs = append(c.attrs, a)
			p.i += end + 1
		case ':':
			if p.el != "" {
				return c, false // nothing follows a pseudo-element
			}
			p.i++
			double := !p.done() && p.peek() == ':'
			if double {
				p.i++
			}
			name := strings.ToLower(p.ident())
			if name == "before" || name == "after" {
				// Live layout generates them; pages don't render them.
				if !p.live {
					return c, false
				}
				p.el = name
				continue
			}
			if double {
				return c, false // other pseudo-elements are not rendered
			}
			ps := pseudo{name: name}
			switch {
			case !p.done() && p.peek() == '(':
				end := matchParen(p.s, p.i)
				if end < 0 {
					return c, false
				}
				arg := p.s[p.i+1 : end]
				p.i = end + 1
				switch name {
				case "is", "where", "not", "matches":
					if name == "matches" {
						ps.name = "is"
					}
					for _, a := range splitOutside(arg, ',') {
						sel, ok := parseSelectorIn(a, p.live)
						if !ok {
							return c, false
						}
						ps.args = append(ps.args, sel)
					}
				case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
					a, b, ok := parseNth(arg)
					if !ok {
						return c, false
					}
					ps.a, ps.b = a, b
				default:
					return c, false
				}
			case p.live && livePseudo[name]:
				ps.name = "live:" + name
			case !knownPseudo[name]:
				return c, false
			}
			c.pseudos = append(c.pseudos, ps)
		default:
			if p.i == start {
				return c, false
			}
			return c, true
		}
	}
	return c, p.i > start
}

// knownPseudo lists the pseudo-classes without arguments that match.
// Interactive ones (:hover, :focus) never match a document.
var knownPseudo = map[string]bool{
	"first-child": true, "last-child": true, "only-child": true,
	"first-of-type": true, "last-of-type": true, "only-of-type": true,
	"root": true, "empty": true,
	"hover": true, "focus": true, "active": true, "visited": true, "focus-visible": true, "focus-within": true,
	"link": true, "any-link": true, "checked": true, "disabled": true, "user-invalid": true,
}

// livePseudo lists the state pseudo-classes that match in a live
// layout, from the attributes the native renderer keeps: a checked or
// disabled control, an open popover (tern-popover-open, which
// showPopover sets), a modal dialog (tern-modal, from showModal) and an
// open <details> or <dialog>. Pages never match them, as before.
var livePseudo = map[string]bool{
	"checked": true, "disabled": true, "enabled": true,
	"popover-open": true, "modal": true, "open": true,
	// Interaction, from attributes package mobile sets (states.go): the
	// pressed element, the focused one and its ancestors, and the one
	// under a mouse pointer and its ancestors (a Mac; never on a touch
	// screen).
	"active": true, "focus": true, "focus-visible": true, "focus-within": true, "hover": true,
	// A field a blocked submit found invalid (the renderer's submit).
	"user-invalid": true,
}

// State attributes the live pseudo-classes match: package mobile sets
// them on its tree.
const (
	ActiveAttr       = "tern-active"
	FocusAttr        = "tern-focus"
	FocusVisibleAttr = "tern-focus-visible"
	FocusWithinAttr  = "tern-focus-within"
	HoverAttr        = "tern-hover"
	UserInvalidAttr  = "tern-user-invalid"
)

func matchParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func parseAttrSel(s string) (attrSel, bool) {
	s = strings.TrimSpace(s)
	for _, op := range []string{"~=", "|=", "^=", "$=", "*=", "="} {
		if i := strings.Index(s, op); i > 0 {
			v := strings.TrimSpace(s[i+len(op):])
			if strings.HasSuffix(v, " i") || strings.HasSuffix(v, " s") {
				v = strings.TrimSpace(v[:len(v)-2])
			}
			v = strings.Trim(v, `"'`)
			return attrSel{name: strings.ToLower(strings.TrimSpace(s[:i])), op: op, value: v}, true
		}
	}
	if s == "" {
		return attrSel{}, false
	}
	return attrSel{name: strings.ToLower(s)}, true
}

// parseNth parses an+b, odd and even.
func parseNth(s string) (a, b int, ok bool) {
	s = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "")
	switch s {
	case "odd":
		return 2, 1, true
	case "even":
		return 2, 0, true
	}
	n := strings.IndexByte(s, 'n')
	if n < 0 {
		v, err := strconv.Atoi(s)
		return 0, v, err == nil
	}
	switch as := s[:n]; as {
	case "", "+":
		a = 1
	case "-":
		a = -1
	default:
		v, err := strconv.Atoi(as)
		if err != nil {
			return 0, 0, false
		}
		a = v
	}
	if rest := s[n+1:]; rest != "" {
		v, err := strconv.Atoi(rest)
		if err != nil {
			return 0, 0, false
		}
		b = v
	}
	return a, b, true
}

// Matching.

func (c complexSelector) matches(n *html.Node) bool {
	return c.matchFrom(0, n)
}

func (c complexSelector) matchFrom(i int, n *html.Node) bool {
	if !c.parts[i].matches(n) {
		return false
	}
	if i == len(c.parts)-1 {
		return true
	}
	switch c.combs[i] {
	case '>':
		p := parentElement(n)
		return p != nil && c.matchFrom(i+1, p)
	case '+':
		p := prevElement(n)
		return p != nil && c.matchFrom(i+1, p)
	case '~':
		for p := prevElement(n); p != nil; p = prevElement(p) {
			if c.matchFrom(i+1, p) {
				return true
			}
		}
		return false
	default:
		for p := parentElement(n); p != nil; p = parentElement(p) {
			if c.matchFrom(i+1, p) {
				return true
			}
		}
		return false
	}
}

func (c compound) matches(n *html.Node) bool {
	if c.tag != "" && c.tag != "*" && c.tag != n.Data {
		return false
	}
	if c.id != "" && attr(n, "id") != c.id {
		return false
	}
	if len(c.classes) > 0 {
		have := strings.Fields(attr(n, "class"))
		for _, cl := range c.classes {
			found := false
			for _, h := range have {
				if h == cl {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	for _, a := range c.attrs {
		if !a.matches(n) {
			return false
		}
	}
	for _, p := range c.pseudos {
		if !p.matches(n) {
			return false
		}
	}
	return true
}

func (a attrSel) matches(n *html.Node) bool {
	v, ok := attrOK(n, a.name)
	if !ok {
		return false
	}
	switch a.op {
	case "":
		return true
	case "=":
		return v == a.value
	case "~=":
		for _, f := range strings.Fields(v) {
			if f == a.value {
				return true
			}
		}
		return false
	case "|=":
		return v == a.value || strings.HasPrefix(v, a.value+"-")
	case "^=":
		return a.value != "" && strings.HasPrefix(v, a.value)
	case "$=":
		return a.value != "" && strings.HasSuffix(v, a.value)
	case "*=":
		return a.value != "" && strings.Contains(v, a.value)
	}
	return false
}

func (p pseudo) matches(n *html.Node) bool {
	switch p.name {
	case "is", "where":
		for _, a := range p.args {
			if a.matches(n) {
				return true
			}
		}
		return false
	case "not":
		for _, a := range p.args {
			if a.matches(n) {
				return false
			}
		}
		return true
	case "first-child":
		return prevElement(n) == nil
	case "last-child":
		return nextElement(n) == nil
	case "only-child":
		return prevElement(n) == nil && nextElement(n) == nil
	case "first-of-type":
		return siblingIndex(n, true, false) == 1
	case "last-of-type":
		return siblingIndex(n, true, true) == 1
	case "only-of-type":
		return siblingIndex(n, true, false) == 1 && siblingIndex(n, true, true) == 1
	case "root":
		return parentElement(n) == nil
	case "empty":
		return n.FirstChild == nil
	case "nth-child":
		return nthMatches(p.a, p.b, siblingIndex(n, false, false))
	case "nth-last-child":
		return nthMatches(p.a, p.b, siblingIndex(n, false, true))
	case "nth-of-type":
		return nthMatches(p.a, p.b, siblingIndex(n, true, false))
	case "nth-last-of-type":
		return nthMatches(p.a, p.b, siblingIndex(n, true, true))
	case "link", "any-link":
		return n.Data == "a" && attr(n, "href") != ""
	case "live:checked":
		v, ok := attrOK(n, "checked")
		return ok && v != "false" && (n.Data == "input" || n.Data == "option")
	case "live:disabled":
		return formControl(n) && disabledAttr(n)
	case "live:enabled":
		return formControl(n) && !disabledAttr(n)
	case "live:popover-open":
		_, ok := attrOK(n, "tern-popover-open")
		return ok
	case "live:modal":
		_, ok := attrOK(n, "tern-modal")
		return ok
	case "live:active":
		return hasAttrKey(n, ActiveAttr)
	case "live:focus":
		return hasAttrKey(n, FocusAttr)
	case "live:focus-visible":
		return hasAttrKey(n, FocusVisibleAttr)
	case "live:focus-within":
		return hasAttrKey(n, FocusWithinAttr)
	case "live:hover":
		return hasAttrKey(n, HoverAttr)
	case "live:user-invalid":
		return hasAttrKey(n, UserInvalidAttr)
	case "live:open":
		_, ok := attrOK(n, "open")
		return ok && (n.Data == "details" || n.Data == "dialog")
	}
	return false
}

func hasAttrKey(n *html.Node, k string) bool {
	_, ok := attrOK(n, k)
	return ok
}

// formControl reports whether n can be disabled.
func formControl(n *html.Node) bool {
	switch n.Data {
	case "button", "input", "select", "textarea", "fieldset", "option", "optgroup":
		return true
	}
	return false
}

func disabledAttr(n *html.Node) bool {
	v, ok := attrOK(n, "disabled")
	return ok && v != "false"
}

func nthMatches(a, b, i int) bool {
	if a == 0 {
		return i == b
	}
	k := i - b
	return k%a == 0 && k/a >= 0
}

// siblingIndex returns n's 1-based position among its element siblings,
// counting from the end when last is set.
func siblingIndex(n *html.Node, sameType, last bool) int {
	i := 1
	step := prevElement
	if last {
		step = nextElement
	}
	for s := step(n); s != nil; s = step(s) {
		if !sameType || s.Data == n.Data {
			i++
		}
	}
	return i
}

func parentElement(n *html.Node) *html.Node {
	if p := n.Parent; p != nil && p.Type == html.ElementNode {
		return p
	}
	return nil
}

func prevElement(n *html.Node) *html.Node {
	for s := n.PrevSibling; s != nil; s = s.PrevSibling {
		if s.Type == html.ElementNode {
			return s
		}
	}
	return nil
}

func nextElement(n *html.Node) *html.Node {
	for s := n.NextSibling; s != nil; s = s.NextSibling {
		if s.Type == html.ElementNode {
			return s
		}
	}
	return nil
}

func attr(n *html.Node, name string) string {
	v, _ := attrOK(n, name)
	return v
}

func attrOK(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}
