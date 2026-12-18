package nativeapp

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A small Maven resolver, for pinning the Firebase libraries that FCM
// builds take (firebase.go): it reads the POMs of a root artifact and its
// dependencies from Maven repositories and picks one version per
// group:artifact, the highest any reachable POM asks for, as Gradle
// does. Test, provided, system and optional dependencies are left out,
// and so is dependencyManagement (BOMs only align versions; their entries
// aren't dependencies). Builds don't run it: they use the pinned list
// (firebase.lock), which `go run ./internal/nativeapp/fcmpin` writes.

// mavenCoord is group:artifact:version.
type mavenCoord struct{ Group, Artifact, Version string }

func (c mavenCoord) ga() string     { return c.Group + ":" + c.Artifact }
func (c mavenCoord) String() string { return c.Group + ":" + c.Artifact + ":" + c.Version }

// path is the coordinate's directory in a repository.
func (c mavenCoord) path() string {
	return strings.ReplaceAll(c.Group, ".", "/") + "/" + c.Artifact + "/" + c.Version + "/"
}

func parseCoord(s string) (mavenCoord, error) {
	p := strings.Split(s, ":")
	if len(p) != 3 || p[0] == "" || p[1] == "" || p[2] == "" {
		return mavenCoord{}, fmt.Errorf("%q isn't group:artifact:version", s)
	}
	return mavenCoord{p[0], p[1], p[2]}, nil
}

type pomDep struct {
	Group      string `xml:"groupId"`
	Artifact   string `xml:"artifactId"`
	Version    string `xml:"version"`
	Scope      string `xml:"scope"`
	Type       string `xml:"type"`
	Classifier string `xml:"classifier"`
	Optional   string `xml:"optional"`
	Exclusions []struct {
		Group    string `xml:"groupId"`
		Artifact string `xml:"artifactId"`
	} `xml:"exclusions>exclusion"`
}

type pomFile struct {
	Group     string `xml:"groupId"`
	Artifact  string `xml:"artifactId"`
	Version   string `xml:"version"`
	Packaging string `xml:"packaging"`
	Parent    *struct {
		Group    string `xml:"groupId"`
		Artifact string `xml:"artifactId"`
		Version  string `xml:"version"`
	} `xml:"parent"`
	Properties struct {
		Any []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"properties"`
	Deps    []pomDep `xml:"dependencies>dependency"`
	Managed []pomDep `xml:"dependencyManagement>dependencies>dependency"`
}

// pom is a POM with its parents applied: properties resolved, the
// parents' dependencies added.
type pom struct {
	coord     mavenCoord
	repo      string
	packaging string
	deps      []pomDep
}

// mavenRepos fetches POMs from repositories, in order, and keeps them.
type mavenRepos struct {
	repos []string
	http  *http.Client
	cache map[string]*pom
	// fetched counts the bytes of POMs read, for the report.
	fetched int64
}

func (r *mavenRepos) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := doRetry(r.http, req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	r.fetched += int64(len(b))
	return b, err
}

var errNotFound = errors.New("not found")

// raw finds c's POM in the first repository that has it.
func (r *mavenRepos) raw(ctx context.Context, c mavenCoord) (*pomFile, string, error) {
	for _, repo := range r.repos {
		b, err := r.get(ctx, repo+c.path()+c.Artifact+"-"+c.Version+".pom")
		if errors.Is(err, errNotFound) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		var f pomFile
		if err := xml.Unmarshal(b, &f); err != nil {
			return nil, "", fmt.Errorf("%s's POM: %w", c, err)
		}
		return &f, repo, nil
	}
	return nil, "", fmt.Errorf("%s isn't in %s", c, strings.Join(r.repos, " or "))
}

var propRe = regexp.MustCompile(`\$\{([^}]+)\}`)

// pom reads c's POM and its parents'.
func (r *mavenRepos) pom(ctx context.Context, c mavenCoord) (*pom, error) {
	if p, ok := r.cache[c.String()]; ok {
		return p, nil
	}
	props := map[string]string{}
	var deps, managed []pomDep
	var packaging, repo string
	// The POM, then its parents: a child's properties win.
	cur := c
	for depth := 0; ; depth++ {
		if depth > 10 {
			return nil, fmt.Errorf("%s: too many parent POMs", c)
		}
		f, from, err := r.raw(ctx, cur)
		if err != nil {
			return nil, err
		}
		if depth == 0 {
			repo, packaging = from, f.Packaging
			props["project.groupId"], props["project.artifactId"], props["project.version"] = c.Group, c.Artifact, c.Version
			props["pom.groupId"], props["pom.version"] = c.Group, c.Version
		}
		for _, p := range f.Properties.Any {
			if _, ok := props[p.XMLName.Local]; !ok {
				props[p.XMLName.Local] = strings.TrimSpace(p.Value)
			}
		}
		deps = append(deps, f.Deps...)
		managed = append(managed, f.Managed...)
		if f.Parent == nil {
			break
		}
		if depth == 0 {
			props["project.parent.version"] = f.Parent.Version
			props["project.parent.groupId"] = f.Parent.Group
		}
		cur = mavenCoord{f.Parent.Group, f.Parent.Artifact, f.Parent.Version}
	}
	expand := func(s string) string {
		for range 5 {
			n := propRe.ReplaceAllStringFunc(s, func(m string) string {
				if v, ok := props[m[2:len(m)-1]]; ok {
					return v
				}
				return m
			})
			if n == s {
				break
			}
			s = n
		}
		return strings.TrimSpace(s)
	}
	p := &pom{coord: c, repo: repo, packaging: expand(packaging)}
	if p.packaging == "" {
		p.packaging = "jar"
	}
	for _, d := range deps {
		d.Group, d.Artifact, d.Version = expand(d.Group), expand(d.Artifact), expand(d.Version)
		d.Scope, d.Optional, d.Type = expand(d.Scope), expand(d.Optional), expand(d.Type)
		if d.Version == "" {
			// A version from dependencyManagement: only for the version,
			// never as a dependency of its own.
			for _, m := range managed {
				if expand(m.Group) == d.Group && expand(m.Artifact) == d.Artifact {
					d.Version = expand(m.Version)
				}
			}
		}
		p.deps = append(p.deps, d)
	}
	r.cache[c.String()] = p
	return p, nil
}

// pinVersion reads a dependency's version: 1.2.3, or the exact range
// [1.2.3] that Google's POMs use. Other ranges take their lowest bound,
// which is what the POM was built against.
func pinVersion(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", errors.New("no version")
	}
	if strings.HasPrefix(v, "[") || strings.HasPrefix(v, "(") {
		inner := strings.Trim(v, "[]()")
		lo, _, _ := strings.Cut(inner, ",")
		if lo = strings.TrimSpace(lo); lo == "" {
			return "", fmt.Errorf("the range %s has no lower bound", v)
		}
		return lo, nil
	}
	return v, nil
}

// compareMaven compares Maven versions the way Gradle orders them for
// conflicts, enough for release versions: numbers by value, a qualifier
// (alpha, beta, rc, …) before the plain release, and missing parts as
// zeros (1.0 is 1.0.0).
func compareMaven(a, b string) int {
	split := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == '-' || r == '_' || r == '+' })
	}
	x, y := split(a), split(b)
	for i := 0; i < len(x) || i < len(y); i++ {
		var p, q string
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p == q {
			continue
		}
		pn, pok := atoiOK(p)
		qn, qok := atoiOK(q)
		switch {
		case pok && qok:
			if pn != qn {
				if pn < qn {
					return -1
				}
				return 1
			}
		case p == "":
			// 1.0 == 1.0.0 < 1.0.1, but 1.0-rc1 < 1.0.
			if qok && qn == 0 {
				continue
			}
			if qok {
				return -1
			}
			return 1
		case q == "":
			if pok && pn == 0 {
				continue
			}
			if pok {
				return 1
			}
			return -1
		case pok:
			return 1 // 1.0.1 > 1.0-rc
		case qok:
			return -1
		default:
			if c := strings.Compare(strings.ToLower(p), strings.ToLower(q)); c != 0 {
				return c
			}
		}
	}
	return 0
}

func atoiOK(s string) (int, bool) {
	if s == "" || len(s) > 18 {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

// resolvedArtifact is one library of the resolved tree.
type resolvedArtifact struct {
	Coord     mavenCoord
	Repo      string
	Packaging string // aar, jar, or pom (nothing to download)
}

// resolveMaven resolves root's runtime dependencies: one version per
// group:artifact, the highest that a POM reachable with the versions
// picked asks for. It repeats the walk until the picks don't change, so
// that a library whose version lost doesn't add its dependencies.
func resolveMaven(ctx context.Context, repos []string, hc *http.Client, root mavenCoord) ([]resolvedArtifact, int64, error) {
	r := &mavenRepos{repos: repos, http: hc, cache: map[string]*pom{}}
	picked := map[string]string{root.ga(): root.Version}
	type edge struct {
		coord   mavenCoord
		exclude map[string]bool
	}
	for round := 0; ; round++ {
		if round > 20 {
			return nil, r.fetched, errors.New("the versions don't settle")
		}
		want := map[string]string{root.ga(): root.Version}
		seen := map[string]bool{}
		queue := []edge{{root, nil}}
		for len(queue) > 0 {
			e := queue[0]
			queue = queue[1:]
			c := e.coord
			if v, ok := picked[c.ga()]; ok {
				c.Version = v
			}
			if seen[c.String()] {
				continue
			}
			seen[c.String()] = true
			p, err := r.pom(ctx, c)
			if err != nil {
				return nil, r.fetched, err
			}
			for _, d := range p.deps {
				switch d.Scope {
				case "", "compile", "runtime":
				default:
					continue // test, provided, system, import
				}
				if d.Optional == "true" || d.Classifier != "" {
					continue
				}
				ga := d.Group + ":" + d.Artifact
				if e.exclude[ga] || e.exclude[d.Group+":*"] {
					continue
				}
				v, err := pinVersion(d.Version)
				if err != nil {
					return nil, r.fetched, fmt.Errorf("%s's dependency %s: %w", c, ga, err)
				}
				if old, ok := want[ga]; !ok || compareMaven(v, old) > 0 {
					want[ga] = v
				}
				ex := map[string]bool{}
				for k := range e.exclude {
					ex[k] = true
				}
				for _, x := range d.Exclusions {
					ex[x.Group+":"+x.Artifact] = true
				}
				queue = append(queue, edge{mavenCoord{d.Group, d.Artifact, v}, ex})
			}
		}
		// A pick only goes up: a version that lost stays lost.
		changed := false
		for ga, v := range want {
			if old, ok := picked[ga]; !ok || compareMaven(v, old) > 0 {
				picked[ga] = v
				changed = true
			}
		}
		if changed {
			continue
		}
		var out []resolvedArtifact
		for k := range seen {
			c, _ := parseCoord(k)
			if picked[c.ga()] != c.Version {
				continue
			}
			p, err := r.pom(ctx, c)
			if err != nil {
				return nil, r.fetched, err
			}
			out = append(out, resolvedArtifact{Coord: c, Repo: p.repo, Packaging: p.packaging})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Coord.String() < out[j].Coord.String() })
		return out, r.fetched, nil
	}
}

// doRetry sends a GET, and again after a pause when the repository asks
// to slow down (429, 503). Maven Central answers Go's default
// User-Agent with 429, so requests name tern native.
func doRetry(hc *http.Client, req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", "tern-native")
	wait := 2 * time.Second
	for try := 0; ; try++ {
		res, err := hc.Do(req)
		if err != nil || try == 5 || (res.StatusCode != http.StatusTooManyRequests && res.StatusCode != http.StatusServiceUnavailable) {
			return res, err
		}
		if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s > 0 && s <= 120 {
			wait = time.Duration(s) * time.Second
		}
		_ = res.Body.Close()
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(wait):
		}
		wait *= 2
	}
}
