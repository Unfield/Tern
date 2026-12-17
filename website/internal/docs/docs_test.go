package docs

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	Root = "../../.." // the tests run in website/internal/docs
	os.Exit(m.Run())
}

func TestEveryPageRenders(t *testing.T) {
	ps, err := list()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		d, err := Get(p.Slug)
		if err != nil {
			t.Fatalf("%s: %v", p.Source, err)
		}
		if d.HTML == "" || d.Title == "" {
			t.Errorf("%s: empty", p.Source)
		}
		// Links to other Markdown files in the repository become pages.
		for _, bad := range []string{`href="../`, `.md"`, `.md#`} {
			if strings.Contains(d.HTML, bad) && !strings.Contains(d.HTML, "github.com/Unfield/Tern/blob") {
				t.Errorf("%s: a link left as %q", p.Source, bad)
			}
		}
	}
	if _, err := Get("nonesuch"); err != ErrNotFound {
		t.Error(err)
	}
}

func TestRewrite(t *testing.T) {
	if _, err := list(); err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"guide.md#logging":    "/docs/guide#logging",
		"adr/0014-logging.md": "/docs/decisions/0014-logging",
		"../examples/todos":   RepoURL + "/tree/main/examples/todos",
		"../kit/app.go":       RepoURL + "/blob/main/kit/app.go",
		"https://x.example":   "https://x.example",
		"#here":               "#here",
	} {
		if got := rewrite("docs/logging.md", in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

func TestTabs(t *testing.T) {
	docs, err := Nav("")
	if err != nil {
		t.Fatal(err)
	}
	native, err := Nav("native")
	if err != nil {
		t.Fatal(err)
	}
	// The sidebar's sections are keyed by name.
	for _, nav := range [][]Section{docs, native} {
		seen := map[string]bool{}
		for _, s := range nav {
			if seen[s.Name] {
				t.Errorf("two sections named %s", s.Name)
			}
			seen[s.Name] = true
		}
	}
	// The docs' sidebar has one link to Tern Native, not its pages.
	var toNative []Link
	for _, s := range docs {
		for _, l := range s.Links {
			if strings.HasPrefix(l.URL, "/docs/native") {
				toNative = append(toNative, l)
			}
		}
	}
	if len(toNative) != 1 || toNative[0].URL != "/docs/native" {
		t.Errorf("the docs' sidebar links to Tern Native as %v", toNative)
	}
	// Tern Native's has only its own pages.
	n := 0
	for _, s := range native {
		for _, l := range s.Links {
			n++
			if l.URL != "/docs/native" && !strings.HasPrefix(l.URL, "/docs/native/") {
				t.Errorf("Tern Native's sidebar has %s", l.URL)
			}
		}
	}
	if n < 10 {
		t.Errorf("Tern Native's sidebar has %d pages", n)
	}
	// Previous and next stay in the tab.
	d, err := Get("native")
	if err != nil {
		t.Fatal(err)
	}
	if d.Prev != nil || d.Next == nil || !strings.HasPrefix(d.Next.URL, "/docs/native/") {
		t.Errorf("native: prev %v, next %v", d.Prev, d.Next)
	}
}

func TestMoved(t *testing.T) {
	d, err := GetMoved("native-vs-react-native")
	if err != nil {
		t.Fatal(err)
	}
	if d.MovedTo != "/docs/native/react-native" || d.Tab != "native" {
		t.Errorf("%+v", d)
	}
	if _, err := Get("native-vs-react-native"); err != ErrNotFound {
		t.Errorf("the old slug is a page too: %v", err)
	}
}

// TestLinksResolve checks that every link from one page to another goes
// to a page, and to a section that is there.
func TestLinksResolve(t *testing.T) {
	ps, err := list()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]map[string]bool{}
	for _, p := range ps {
		d, err := Get(p.Slug)
		if err != nil {
			t.Fatal(err)
		}
		ids[p.URL()] = map[string]bool{}
		for _, m := range idRe.FindAllStringSubmatch(d.HTML, -1) {
			ids[p.URL()][m[1]] = true
		}
	}
	for _, p := range ps {
		if p.Source == "CHANGELOG.md" || strings.HasPrefix(p.Slug, "decisions/") {
			continue // records of their time
		}
		d, _ := Get(p.Slug)
		for _, m := range hrefRe.FindAllStringSubmatch(d.HTML, -1) {
			u := m[1]
			if !strings.HasPrefix(u, "/docs") && !strings.HasPrefix(u, "#") {
				continue
			}
			path, anchor, _ := strings.Cut(u, "#")
			if path == "" {
				path = p.URL()
			}
			sections, ok := ids[path]
			if !ok {
				t.Errorf("%s: a link to %s, which is no page", p.Source, u)
				continue
			}
			if anchor != "" && !sections[anchor] {
				t.Errorf("%s: a link to %s, which has no section %q", p.Source, path, anchor)
			}
		}
	}
}

var (
	idRe   = regexp.MustCompile(`id="([^"]+)"`)
	hrefRe = regexp.MustCompile(`href="([^"]+)"`)
)
