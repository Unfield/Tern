// Package docs makes the site's documentation from the Markdown in the
// repository: docs/, the README, the changelog and the decision records.
// Links between the files become links between pages; links to other files
// go to GitHub.
package docs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// RepoURL is the repository on GitHub.
const RepoURL = "https://github.com/Unfield/Tern"

// Page is one page of the docs.
type Page struct {
	Source  string `json:"source"` // repository-relative path
	Slug    string `json:"slug"`   // below /docs/, "" for the introduction
	Title   string `json:"title"`
	Section string `json:"section"`
	// Summary is a sentence under the title.
	Summary string `json:"summary,omitempty"`
	// Tab is the part of the site the page belongs to, with a sidebar of
	// its own: "" for the docs, or a tab in tabs.
	Tab string `json:"tab,omitempty"`
}

// tabInfo is a part of the docs with its own sidebar and header link.
type tabInfo struct {
	// Section and Link are the single entry the docs' sidebar has for
	// the tab, which goes to its first page.
	Section, Link string
}

// tabs are the parts of the docs other than the docs themselves.
var tabs = map[string]tabInfo{
	"native": {Section: "Native (experimental)", Link: "Native apps →"},
}

// moved maps the slugs of pages that moved to their new slugs. The old
// URLs are kept as pages that send the reader on.
var moved = map[string]string{
	"native-vs-react-native": "native/react-native",
}

// URL is the page's path on the site.
func (p *Page) URL() string {
	if p.Slug == "" {
		return "/docs"
	}
	return "/docs/" + p.Slug
}

// Heading is an h2 or h3, for the table of contents.
type Heading struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Level int    `json:"level"`
}

// Doc is a rendered page.
type Doc struct {
	Page
	HTML     string    `json:"html"`
	Headings []Heading `json:"headings"`
	Edit     string    `json:"edit"`
	Prev     *Link     `json:"prev,omitempty"`
	Next     *Link     `json:"next,omitempty"`
	// Words is the page's length, for the reading time.
	Words int `json:"words"`
	// MovedTo is set on a page that moved: its new URL. The page has
	// nothing else but its title and tab.
	MovedTo string `json:"movedTo,omitempty"`
	// text is the plain text, for search.
	text string
}

// Link is a link to another page.
type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Section is a group of pages in the sidebar.
type Section struct {
	Name  string `json:"name"`
	Links []Link `json:"links"`
}

// Root is the repository, relative to the site: the app runs in website/.
var Root = ".."

var (
	once    sync.Once
	pages   []*Page
	bySrc   map[string]*Page
	bySlug  map[string]*Page
	loadErr error
)

func list() ([]*Page, error) {
	once.Do(func() {
		pages = []*Page{
			{Source: "README.md", Slug: "", Title: "Introduction", Section: "Getting started", Summary: "What Tern is, and how its pieces fit."},
			{Source: "docs/guide.md", Slug: "guide", Title: "Guide", Section: "Getting started", Summary: "Everything a Tern app is made of, from routes to realtime."},
			{Source: "docs/migrating-from-sveltekit.md", Slug: "migrating-from-sveltekit", Title: "Coming from SvelteKit", Section: "Getting started"},
			{Source: "docs/tutorial/README.md", Slug: "tutorial", Title: "Tutorial", Section: "Tutorial", Summary: "Build a reading list with accounts, tests and a deploy, one step per page."},
			{Source: "docs/tutorial/01-create.md", Slug: "tutorial/create", Title: "1. Create the app", Section: "Tutorial"},
			{Source: "docs/tutorial/02-first-page.md", Slug: "tutorial/first-page", Title: "2. Your first page", Section: "Tutorial"},
			{Source: "docs/tutorial/03-database.md", Slug: "tutorial/database", Title: "3. A database", Section: "Tutorial"},
			{Source: "docs/tutorial/04-forms.md", Slug: "tutorial/forms", Title: "4. Saving links", Section: "Tutorial"},
			{Source: "docs/tutorial/05-link-pages.md", Slug: "tutorial/link-pages", Title: "5. A page for each link", Section: "Tutorial"},
			{Source: "docs/tutorial/06-filters.md", Slug: "tutorial/filters", Title: "6. Filtering", Section: "Tutorial"},
			{Source: "docs/tutorial/07-accounts.md", Slug: "tutorial/accounts", Title: "7. Accounts", Section: "Tutorial"},
			{Source: "docs/tutorial/08-tests.md", Slug: "tutorial/tests", Title: "8. Tests", Section: "Tutorial"},
			{Source: "docs/tutorial/09-ship.md", Slug: "tutorial/ship", Title: "9. Ship it", Section: "Tutorial"},
			{Source: "docs/accounts.md", Slug: "accounts", Title: "Accounts", Section: "Building"},
			{Source: "docs/billing.md", Slug: "billing", Title: "Billing", Section: "Building"},
			{Source: "docs/sql.md", Slug: "sql", Title: "SQL queries", Section: "Building"},
			{Source: "docs/flags.md", Slug: "flags", Title: "Feature flags", Section: "Building"},
			{Source: "docs/search.md", Slug: "search", Title: "Search", Section: "Building"},
			{Source: "docs/email.md", Slug: "email", Title: "Email layout", Section: "Building"},
			{Source: "docs/pdf.md", Slug: "pdf", Title: "PDF documents", Section: "Building"},
			{Source: "docs/push.md", Slug: "push", Title: "Push notifications", Section: "Building"},
			{Source: "docs/admin.md", Slug: "admin", Title: "Admin screens", Section: "Building"},
			{Source: "docs/ui.md", Slug: "ui", Title: "Tern UI", Section: "Building"},
			{Source: "docs/live-components.md", Slug: "live-components", Title: "Live components", Section: "Building"},
			{Source: "docs/logging.md", Slug: "logging", Title: "Logging", Section: "Building"},
			{Source: "docs/caching.md", Slug: "caching", Title: "Caching", Section: "Building"},
			{Source: "docs/tracing.md", Slug: "tracing", Title: "Tracing", Section: "Building"},
			{Source: "docs/errors.md", Slug: "errors", Title: "Error reports", Section: "Building"},
			{Source: "docs/editors.md", Slug: "editors", Title: "Editors", Section: "Building"},
			{Source: "docs/dev-tools.md", Slug: "dev-tools", Title: "Dev tools", Section: "Building"},
			{Source: "docs/testing.md", Slug: "testing", Title: "Testing", Section: "Building"},
			{Source: "docs/signals.md", Slug: "signals", Title: "Security signals", Section: "Building"},
			{Source: "docs/mcp-server.md", Slug: "assistants", Title: "Apps for assistants (MCP)", Section: "Building"},
			{Source: "docs/mcp.md", Slug: "mcp", Title: "AI coding tools (MCP)", Section: "Building"},
			{Source: "docs/experimental-go-script.md", Slug: "go-script", Title: "Go in components", Section: "Building"},
			{Source: "docs/security.md", Slug: "security", Title: "Security", Section: "Shipping"},
			{Source: "docs/deployment.md", Slug: "deployment", Title: "Deployment", Section: "Shipping"},
			{Source: "docs/benchmarks.md", Slug: "benchmarks", Title: "Benchmarks", Section: "Shipping"},
			{Source: "docs/stability.md", Slug: "stability", Title: "Stability", Section: "Shipping"},
			{Source: "docs/ARCHITECTURE.md", Slug: "architecture", Title: "Architecture", Section: "Project"},
			{Source: "docs/ROADMAP.md", Slug: "roadmap", Title: "Roadmap", Section: "Project"},
			{Source: "CHANGELOG.md", Slug: "changelog", Title: "Changelog", Section: "Project"},
			{Source: "CONTRIBUTING.md", Slug: "contributing", Title: "Contributing", Section: "Project"},
			{Source: "docs/adr/README.md", Slug: "decisions", Title: "Decision records", Section: "Decisions"},
		}
		native := []*Page{
			{Source: "docs/native/README.md", Slug: "native", Title: "Tern Native", Section: "Start", Summary: "Run a Svelte app as a native iOS or Android app, without a web view."},
			{Source: "docs/native/getting-started.md", Slug: "native/getting-started", Title: "Getting started", Section: "Start", Summary: "From an empty folder to the app in the Simulator, the emulator and a phone."},
			{Source: "docs/native/how-it-works.md", Slug: "native/how-it-works", Title: "How it works", Section: "Start", Summary: "Svelte compiled to Go, laid out with CSS, shown as native views."},
			{Source: "docs/native/roadmap.md", Slug: "native/roadmap", Title: "Roadmap to 1.0", Section: "Start", Summary: "What Tern Native needs before it is stable, in the planned order."},
			{Source: "docs/native/app-config.md", Slug: "native/app-config", Title: "App config", Section: "Building apps", Summary: "The app's name, icon, launch screen and permissions, in tern.json."},
			{Source: "docs/native/navigation.md", Slug: "native/navigation", Title: "Pages and navigation", Section: "Building apps", Summary: "Routes become screens, with tabs and navigation bars."},
			{Source: "docs/native/data.md", Slug: "native/data", Title: "Data, forms and sign-in", Section: "Building apps", Summary: "Loads, actions, cookies, fetch and timers, as on the web."},
			{Source: "docs/native/styling.md", Slug: "native/styling", Title: "Styling and layout", Section: "Building apps", Summary: "The CSS Tern Native lays out, and what it doesn't."},
			{Source: "docs/native/controls.md", Slug: "native/controls", Title: "Controls and forms", Section: "Building apps", Summary: "Form fields as the platforms' own controls."},
			{Source: "docs/native/lists.md", Slug: "native/lists", Title: "Long lists", Section: "Building apps", Summary: "Only the visible rows get views; long arrays render progressively."},
			{Source: "docs/native/images.md", Slug: "native/images", Title: "Images", Section: "Building apps"},
			{Source: "docs/native/web-views.md", Slug: "native/web-views", Title: "Web views", Section: "Building apps"},
			{Source: "docs/native/gestures.md", Slug: "native/gestures", Title: "Gestures and haptics", Section: "Building apps", Summary: "Swipe actions, context menus, pull to refresh, drags and haptics, in markup."},
			{Source: "docs/native/device-apis.md", Slug: "native/device-apis", Title: "Device APIs", Section: "Building apps", Summary: "The web's APIs for location, files, sharing and storage, on the platforms' own."},
			{Source: "docs/native/notifications.md", Slug: "native/notifications", Title: "Notifications and push", Section: "Building apps"},
			{Source: "docs/native/modules.md", Slug: "native/modules", Title: "Native modules", Section: "Building apps", Summary: "Your own native code: logic in Go, a little Swift and Java glue."},
			{Source: "docs/native/ui.md", Slug: "native/ui", Title: "Tern UI on native", Section: "Building apps"},
			{Source: "docs/native/accessibility.md", Slug: "native/accessibility", Title: "Accessibility", Section: "Building apps"},
			{Source: "docs/native/platforms.md", Slug: "native/platforms", Title: "iOS and Android", Section: "Building apps", Summary: "Where the platforms differ, and native variants of components."},
			{Source: "docs/native/macos.md", Slug: "native/macos", Title: "Mac apps", Section: "Building apps", Summary: "The iOS host on macOS with Mac Catalyst: what works, and the gaps."},
			{Source: "docs/native/development.md", Slug: "native/development", Title: "Development", Section: "Shipping", Summary: "tern native dev: the app on a simulator or phone, reloaded on every save."},
			{Source: "docs/native/release-builds.md", Slug: "native/release-builds", Title: "Release builds and signing", Section: "Shipping"},
			{Source: "docs/native/app-stores.md", Slug: "native/app-stores", Title: "App stores", Section: "Shipping", Summary: "Store checks, the privacy manifest and uploads to TestFlight and Google Play."},
			{Source: "docs/native/cli.md", Slug: "native/cli", Title: "CLI reference", Section: "Reference", Summary: "Every tern native command and flag."},
			{Source: "docs/native/api.md", Slug: "native/api", Title: "Stable API", Section: "Reference", Summary: "What 1.0 covers under semantic versioning, and what is internal."},
			{Source: "docs/native/upgrading.md", Slug: "native/upgrading", Title: "Upgrading", Section: "Reference", Summary: "From the first experimental release to the current API."},
			{Source: "docs/native/performance.md", Slug: "native/performance", Title: "Performance", Section: "Reference"},
			{Source: "docs/native/react-native.md", Slug: "native/react-native", Title: "Compared with React Native", Section: "Reference", Summary: "The same app in Tern Native and React Native, measured side by side."},
			{Source: "docs/native/internals.md", Slug: "native/internals", Title: "Internals", Section: "Reference", Summary: "The code, the views and patches protocol, and the tests."},
		}
		// Tern Native's pages have their own tab; the docs' sidebar links
		// to it where its pages are, before Shipping.
		for _, p := range native {
			p.Tab = "native"
		}
		at := slices.IndexFunc(pages, func(p *Page) bool { return p.Section == "Shipping" })
		pages = slices.Insert(pages, at, native...)
		adrs, err := filepath.Glob(filepath.Join(Root, "docs", "adr", "0*.md"))
		if err != nil {
			loadErr = err
			return
		}
		sort.Strings(adrs)
		for _, f := range adrs {
			name := strings.TrimSuffix(filepath.Base(f), ".md")
			src, err := os.ReadFile(f)
			if err != nil {
				loadErr = err
				return
			}
			title := name
			if m := titleRe.FindSubmatch(src); m != nil {
				title = string(m[1])
			}
			pages = append(pages, &Page{Source: "docs/adr/" + filepath.Base(f), Slug: "decisions/" + name, Title: title, Section: "Decisions"})
		}
		bySrc, bySlug = map[string]*Page{}, map[string]*Page{}
		for _, p := range pages {
			bySrc[p.Source] = p
			bySlug[p.Slug] = p
		}
	})
	return pages, loadErr
}

var titleRe = regexp.MustCompile(`(?m)^#\s+(.+)$`)

// Slugs lists the pages' slugs under prefix ("" for all), for prerendering.
func Slugs(prefix string) ([]string, error) {
	ps, err := list()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range ps {
		if p.Slug != "" && strings.HasPrefix(p.Slug, prefix) {
			out = append(out, strings.TrimPrefix(p.Slug, prefix))
		}
	}
	return out, nil
}

// Nav is the sidebar of a tab ("" for the docs). The docs' sidebar
// has one link to each other tab, in that tab's section, where its pages
// are in the list.
func Nav(tab string) ([]Section, error) {
	ps, err := list()
	if err != nil {
		return nil, err
	}
	var out []Section
	add := func(section string, l Link) {
		if len(out) == 0 || out[len(out)-1].Name != section {
			out = append(out, Section{Name: section})
		}
		s := &out[len(out)-1]
		s.Links = append(s.Links, l)
	}
	linked := map[string]bool{}
	for _, p := range ps {
		switch {
		case p.Tab == tab:
			add(p.Section, Link{Title: shortTitle(p), URL: p.URL()})
		case tab == "" && !linked[p.Tab]:
			linked[p.Tab] = true
			t := tabs[p.Tab]
			add(t.Section, Link{Title: t.Link, URL: p.URL()})
		}
	}
	return out, nil
}

// Navs is every tab's sidebar, by tab: "docs" for the docs.
func Navs() (map[string][]Section, error) {
	out := map[string][]Section{}
	for _, tab := range append([]string{""}, tabNames()...) {
		nav, err := Nav(tab)
		if err != nil {
			return nil, err
		}
		key := tab
		if key == "" {
			key = "docs"
		}
		out[key] = nav
	}
	return out, nil
}

func tabNames() []string {
	var out []string
	for t := range tabs {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// URLs lists every page's path, for the sitemap.
func URLs() ([]string, error) {
	ps, err := list()
	if err != nil {
		return nil, err
	}
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.URL()
	}
	return out, nil
}

// Moved is where the page that was at slug is now, as a page of the
// site, and the page itself.
func Moved(slug string) (*Page, bool) {
	if _, err := list(); err != nil {
		return nil, false
	}
	to, ok := moved[slug]
	if !ok {
		return nil, false
	}
	p, ok := bySlug[to]
	return p, ok
}

// GetMoved is the page that sends a reader from slug, where a page used
// to be, to where it is now.
func GetMoved(slug string) (*Doc, error) {
	p, ok := Moved(slug)
	if !ok {
		return nil, ErrNotFound
	}
	return &Doc{Page: Page{Slug: slug, Title: p.Title, Section: p.Section, Tab: p.Tab}, MovedTo: p.URL()}, nil
}

// MovedSlugs lists the slugs of pages that moved, for prerendering.
func MovedSlugs() []string {
	var out []string
	for s := range moved {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// shortTitle is a decision record's number and name: "0013 · Native
// rendering, phase 2".
func shortTitle(p *Page) string {
	if strings.HasPrefix(p.Slug, "decisions/") {
		num, rest, _ := strings.Cut(p.Title, ". ")
		if rest != "" {
			return num + " · " + rest
		}
	}
	return p.Title
}

// ErrNotFound is returned for a slug with no page.
var ErrNotFound = errors.New("docs: no such page")

var (
	cacheMu sync.Mutex
	cache   = map[string]*Doc{}
)

// Get renders the page at slug.
func Get(slug string) (*Doc, error) {
	ps, err := list()
	if err != nil {
		return nil, err
	}
	p, ok := bySlug[slug]
	if !ok {
		return nil, ErrNotFound
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if d, ok := cache[slug]; ok && os.Getenv("TERN_DEV_VITE_URL") == "" {
		return d, nil
	}
	d, err := render(p)
	if err != nil {
		return nil, err
	}
	// Previous and next stay in the page's tab.
	var same []*Page
	for _, q := range ps {
		if q.Tab == p.Tab {
			same = append(same, q)
		}
	}
	for i, q := range same {
		if q != p {
			continue
		}
		if i > 0 {
			d.Prev = &Link{Title: shortTitle(same[i-1]), URL: same[i-1].URL()}
		}
		if i+1 < len(same) {
			d.Next = &Link{Title: shortTitle(same[i+1]), URL: same[i+1].URL()}
		}
	}
	cache[slug] = d
	return d, nil
}

func render(p *Page) (*Doc, error) {
	src, err := os.ReadFile(filepath.Join(Root, filepath.FromSlash(p.Source)))
	if err != nil {
		return nil, err
	}
	if p.Source == "README.md" {
		src = trimReadme(src)
	}
	// The page's title is shown by the page itself.
	if loc := titleRe.FindIndex(src); loc != nil && bytes.TrimSpace(src[:loc[0]]) == nil {
		src = src[loc[1]:]
	}
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, highlighting.NewHighlighting(
			highlighting.WithFormatOptions(html.WithClasses(true)),
			highlighting.WithGuessLanguage(false),
		)),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(&linker{from: p.Source}, 100)),
		),
		goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
	)
	doc := md.Parser().Parse(text.NewReader(src))
	d := &Doc{Page: *p, Edit: RepoURL + "/edit/main/" + p.Source}
	var plain strings.Builder
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			if n.Level == 2 || n.Level == 3 {
				id, _ := n.AttributeString("id")
				ids, _ := id.([]byte)
				d.Headings = append(d.Headings, Heading{ID: string(ids), Text: nodeText(n, src), Level: n.Level})
			}
		case *ast.Text:
			plain.Write(n.Segment.Value(src))
			plain.WriteByte(' ')
		}
		return ast.WalkContinue, nil
	})
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, src, doc); err != nil {
		return nil, fmt.Errorf("docs: rendering %s: %w", p.Source, err)
	}
	d.HTML = anchorHeadings(buf.String())
	d.text = plain.String()
	d.Words = len(strings.Fields(d.text))
	return d, nil
}

func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if t, ok := c.(*ast.Text); ok {
				b.Write(t.Segment.Value(src))
			}
			if t, ok := c.(*ast.String); ok {
				b.Write(t.Value)
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

var headingRe = regexp.MustCompile(`<h([23]) id="([^"]+)">`)

// anchorHeadings adds a link to each h2 and h3, for sharing a section.
func anchorHeadings(s string) string {
	return headingRe.ReplaceAllString(s, `<h$1 id="$2"><a class="anchor" href="#$2" aria-label="Link to this section">#</a>`)
}

// trimReadme drops the README's HTML title block, which the page replaces.
func trimReadme(src []byte) []byte {
	if i := bytes.Index(src, []byte("\n---\n")); i >= 0 && bytes.HasPrefix(bytes.TrimSpace(src), []byte("<")) {
		return bytes.TrimLeft(src[i+5:], "\n")
	}
	return src
}

// linker points links between Markdown files at their pages, and other
// repository files at GitHub.
type linker struct{ from string }

func (l *linker) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch x := n.(type) {
		case *ast.Link:
			x.Destination = []byte(rewrite(l.from, string(x.Destination)))
		case *ast.Image:
			x.Destination = []byte(rewrite(l.from, string(x.Destination)))
		}
		return ast.WalkContinue, nil
	})
}

func rewrite(from, dest string) string {
	if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
		return dest
	}
	target, anchor, _ := strings.Cut(dest, "#")
	resolved := path.Clean(path.Join(path.Dir(from), target))
	if p, ok := bySrc[resolved]; ok {
		if anchor != "" {
			return p.URL() + "#" + anchor
		}
		return p.URL()
	}
	kind := "blob"
	if !strings.Contains(path.Base(resolved), ".") {
		kind = "tree"
	}
	if strings.HasPrefix(resolved, "docs/assets/") {
		kind = "raw"
	}
	u := RepoURL + "/" + kind + "/main/" + resolved
	if anchor != "" {
		u += "#" + anchor
	}
	return u
}

// SearchEntry is a page or one of its sections, for the site's search.
type SearchEntry struct {
	Title   string `json:"title"`
	Section string `json:"section"`
	URL     string `json:"url"`
	Text    string `json:"text"`
}

// Index lists every page and its sections, with a little of each page's
// text.
func Index() ([]SearchEntry, error) {
	ps, err := list()
	if err != nil {
		return nil, err
	}
	var out []SearchEntry
	for _, p := range ps {
		d, err := Get(p.Slug)
		if err != nil {
			return nil, err
		}
		snippet := d.text
		if len(snippet) > 400 {
			snippet = snippet[:400]
			if i := strings.LastIndexByte(snippet, ' '); i > 0 {
				snippet = snippet[:i]
			}
		}
		section := p.Section
		if p.Tab != "" {
			section = tabs[p.Tab].Section + " · " + section
		}
		out = append(out, SearchEntry{Title: shortTitle(p), Section: section, URL: p.URL(), Text: strings.Join(strings.Fields(snippet), " ")})
		for _, h := range d.Headings {
			out = append(out, SearchEntry{Title: h.Text, Section: shortTitle(p), URL: p.URL() + "#" + h.ID})
		}
	}
	return out, nil
}

//go:generate go run ../codecss
