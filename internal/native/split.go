package native

import (
	"bytes"
	"compress/gzip"
	"container/heap"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"hash/fnv"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// The modules compile to several Go packages. The Go compiler keeps a
// whole package in memory, so one with a large app's thousand modules
// takes gigabytes; several small ones compile side by side in a fraction
// of it, and those that didn't change come from Go's build cache.
//
// Go packages can't import each other in a circle, which modules can: the
// modules of a circle stay together, and the packages are cut from the
// modules in dependency order, so each one only imports earlier ones. A
// package has a Realm of its own, with its modules' variables and caches,
// that points at the Realms of the packages it imports.

// DefaultGroupSize is Options.GroupSize's default: about a megabyte of Go,
// which takes the Go compiler a few hundred megabytes.
const DefaultGroupSize = 300_000

// group is the modules of one Go package.
type group struct {
	name  string // the package's name and directory
	index int    // its place among the groups, which imports go back in
	mods  []*module
	// imports are the groups whose packages it imports, known once written.
	imports []*group

	ics, globalRefs int
	fnInfos         []string
	body, direct    strings.Builder
}

// split puts the modules into groups and orders them.
func (c *Compiler) split(size int) ([]*group, error) {
	if size <= 0 {
		size = DefaultGroupSize
	}
	single := c.opts.ImportPath == ""
	circles := c.circles()
	codeSize := func(ms []*module) (n int) {
		for _, m := range ms {
			n += len(c.ir.Modules[m.index].Code)
		}
		return n
	}
	var groups []*group
	var cur *group
	curSize := 0
	names := map[string]bool{}
	for i, ms := range circles {
		n := codeSize(ms)
		// Besides when it is full, a group can end after a module picked by
		// its name: when a module comes or goes, the groups a few modules on
		// are cut in the same places as before, and stay in the cache.
		if cur != nil && !single && (curSize+n > size || curSize > size/2 && hash(circles[i-1][0].id)%8 == 0 || isLibrary(ms[0].id) != isLibrary(circles[i-1][0].id)) {
			cur = nil
		}
		if cur == nil {
			name := fmt.Sprintf("p%08x", hash(ms[0].id))
			if single {
				name = c.opts.Package
			}
			if names[name] {
				return nil, fmt.Errorf("native: two packages named %s", name)
			}
			names[name] = true
			cur, curSize = &group{name: name, index: len(groups)}, 0
			groups = append(groups, cur)
		}
		for _, m := range ms {
			m.group, m.local = cur, len(cur.mods)
			cur.mods = append(cur.mods, m)
		}
		curSize += n
	}
	return groups, nil
}

func hash(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

// isLibrary tells the modules an app gets from packages from its own,
// which change more often: they go to packages of their own.
func isLibrary(id string) bool { return strings.Contains(id, "node_modules/") }

// links are the modules m's code refers to.
func (m *module) links() []*module {
	return slices.Concat(m.deps, m.dynamic, m.required)
}

// circles gives the modules in dependency order, those that import each
// other in a circle as one. Libraries come before the app's own modules
// where they can, and names decide the rest, so that the order hardly
// changes when a module comes or goes.
func (c *Compiler) circles() [][]*module {
	// Tarjan's algorithm, without recursion: import chains can be long.
	type frame struct {
		m    *module
		next int
	}
	index, low, onStack := map[*module]int{}, map[*module]int{}, map[*module]bool{}
	var stack []*module
	var circles [][]*module
	of := map[*module]int{}
	for _, root := range c.order {
		if _, seen := index[root]; seen {
			continue
		}
		calls := []*frame{{m: root}}
		for len(calls) > 0 {
			f := calls[len(calls)-1]
			if f.next == 0 {
				index[f.m], low[f.m] = len(index), len(index)
				stack, onStack[f.m] = append(stack, f.m), true
			}
			links := f.m.links()
			descended := false
			for f.next < len(links) {
				d := links[f.next]
				f.next++
				if _, seen := index[d]; !seen {
					calls = append(calls, &frame{m: d})
					descended = true
					break
				}
				if onStack[d] {
					low[f.m] = min(low[f.m], index[d])
				}
			}
			if descended {
				continue
			}
			f.next = max(f.next, 1)
			if low[f.m] == index[f.m] {
				at := slices.Index(stack, f.m)
				ms := slices.Clone(stack[at:])
				for _, m := range ms {
					onStack[m] = false
					of[m] = len(circles)
				}
				stack = stack[:at]
				sort.Slice(ms, func(i, j int) bool { return ms[i].id < ms[j].id })
				circles = append(circles, ms)
			}
			calls = calls[:len(calls)-1]
			if len(calls) > 0 {
				p := calls[len(calls)-1].m
				low[p] = min(low[p], low[f.m])
			}
		}
	}
	waits := make([]int, len(circles)) // how many circles each still waits for
	users := make([][]int, len(circles))
	for i, ms := range circles {
		on := map[int]bool{}
		for _, m := range ms {
			for _, d := range m.links() {
				if j := of[d]; j != i && !on[j] {
					on[j] = true
					users[j] = append(users[j], i)
				}
			}
		}
		waits[i] = len(on)
	}
	ready := &circleHeap{circles: circles}
	for i, n := range waits {
		if n == 0 {
			heap.Push(ready, i)
		}
	}
	out := make([][]*module, 0, len(circles))
	for ready.Len() > 0 {
		i := heap.Pop(ready).(int)
		out = append(out, circles[i])
		for _, u := range users[i] {
			if waits[u]--; waits[u] == 0 {
				heap.Push(ready, u)
			}
		}
	}
	return out
}

// circleHeap gives libraries first, then by name.
type circleHeap struct {
	circles [][]*module
	at      []int
}

func (h *circleHeap) Len() int { return len(h.at) }
func (h *circleHeap) Less(i, j int) bool {
	a, b := h.circles[h.at[i]][0].id, h.circles[h.at[j]][0].id
	if la, lb := isLibrary(a), isLibrary(b); la != lb {
		return la
	}
	return a < b
}
func (h *circleHeap) Swap(i, j int) { h.at[i], h.at[j] = h.at[j], h.at[i] }
func (h *circleHeap) Push(x any)    { h.at = append(h.at, x.(int)) }
func (h *circleHeap) Pop() any {
	x := h.at[len(h.at)-1]
	h.at = h.at[:len(h.at)-1]
	return x
}

// groupFiles writes the groups' packages.
func (c *Compiler) groupFiles(groups []*group) (map[string][]byte, error) {
	files := map[string][]byte{}
	errs := make([]error, len(groups))
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, g := range groups {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			src, err := c.groupFile(g, nil)
			gz := c.sources(g)
			errs[i] = err
			mu.Lock()
			defer mu.Unlock()
			files[g.name+"/native.go"] = src
			files[g.name+"/sources.gz"] = gz
		}()
	}
	wg.Wait()
	return files, errors.Join(errs...)
}

// groupFile writes a group's Go file: one of several packages, or, with
// the module that starts the app, the whole app in one.
func (c *Compiler) groupFile(g *group, entry *module) ([]byte, error) {
	var b strings.Builder
	for _, m := range g.mods {
		// Each module loads its imports, then runs, once: the order ES
		// modules evaluate in, and how import() loads what nothing else did.
		fmt.Fprintf(&b, "func (r *Realm) Load%d() {\n\tif r.loaded[%d] {\n\t\treturn\n\t}\n\tr.loaded[%d] = true\n", m.index, m.local, m.local)
		for _, d := range m.deps {
			fmt.Fprintf(&b, "\tr.Load%d()\n", d.index)
		}
		fmt.Fprintf(&b, "\tr.Init%d()\n}\n\n", m.index)
		if m.isRequired {
			b.WriteString(c.requireFunc(m))
		}
	}
	var zero strings.Builder
	for _, m := range g.mods {
		fmt.Fprintf(&zero, "\t%s\n", m.zero)
	}
	uses := map[*group]bool{}
	body, err := c.link(g, g.body.String()+b.String()+g.direct.String(), uses)
	if err != nil {
		return nil, err
	}
	init, err := c.link(g, zero.String(), uses)
	if err != nil {
		return nil, err
	}
	b.Reset()
	doc, embed := "// Package "+g.name+" is a part of the app's server renderer.\n", "\n\t_ \"embed\"\n"
	if entry != nil {
		doc, embed = "", ""
	}
	fmt.Fprintf(&b, "// Code generated by tern build from the server build's modules. DO NOT EDIT.\n\n"+doc+"package %s\n\nimport ("+embed+"\n\t\"github.com/Unfield/Tern/native/js\"\n\t\"github.com/Unfield/Tern/native/svelte\"\n", g.name)
	imports := sortedGroups(uses)
	for _, d := range imports {
		fmt.Fprintf(&b, "\t%s\n", quote(c.opts.ImportPath+"/"+d.name))
	}
	b.WriteString(")\n\nvar _ = svelte.Escape\n\n")
	// The Realm holds everything that changes: the modules' variables and
	// the caches. Each realm runs on its own.
	b.WriteString("// Realm is the package's modules in a js.Realm.\ntype Realm struct {\n\t*js.Realm\n")
	for _, d := range imports {
		fmt.Fprintf(&b, "\t%s *%s.Realm\n", d.field(), d.name)
	}
	for _, m := range g.mods {
		fmt.Fprintf(&b, "\tM%d M%d\n", m.local, m.local)
	}
	fmt.Fprintf(&b, "\tics     [%d]js.IC\n\tglobals [%d]js.GlobalRef\n\tloaded  [%d]bool\n}\n\n", g.ics, g.globalRefs, len(g.mods))
	if entry != nil {
		fmt.Fprintf(&b, "%sfunc New(setup func(*js.Realm)) *js.Realm {\n\tr := &Realm{Realm: js.NewRealm()}\n\tif setup != nil {\n\t\tsetup(r.Realm)\n\t}\n%s\tr.Load%d()\n\treturn r.Realm\n}\n\n%s", newDoc("New"), init, entry.local, body)
	} else {
		b.WriteString("// New adds the package's modules to a realm, without running them.\nfunc New(rt *js.Realm")
		for i, d := range imports {
			fmt.Fprintf(&b, ", d%d *%s.Realm", i, d.name)
		}
		b.WriteString(") *Realm {\n\tr := &Realm{Realm: rt")
		for i, d := range imports {
			fmt.Fprintf(&b, ", %s: d%d", d.field(), i)
		}
		fmt.Fprintf(&b, "}\n%s\treturn r\n}\n\n%s", init, body)
	}
	// The functions' names, lengths and where their source text is.
	if entry != nil {
		fmt.Fprintf(&b, "\nvar sourcesGz = %q\n", c.sources(g))
	} else {
		b.WriteString("\n//go:embed sources.gz\nvar sourcesGz string\n")
	}
	b.WriteString("\nvar sources = js.Sources{GZ: &sourcesGz}\n\n")
	for _, d := range g.fnInfos {
		b.WriteString(d)
	}
	src := []byte(b.String())
	formatted, err := format.Source(src)
	if err != nil {
		return src, fmt.Errorf("native: generated Go doesn't parse: %w", err)
	}
	if formatted, err = prune(formatted); err != nil {
		return src, fmt.Errorf("native: pruning generated Go: %w", err)
	}
	// What the file imports, for mainFile.
	g.imports = imports
	return formatted, nil
}

func sortedGroups(set map[*group]bool) []*group {
	out := make([]*group, 0, len(set))
	for g := range set {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].index < out[j].index })
	return out
}

// newDoc is the comment of the function that makes a realm.
func newDoc(name string) string {
	return "// " + name + " makes a realm and evaluates the app's modules in it, in the order\n// JavaScript would. setup, if not nil, runs first: it adds host functions.\n"
}

// field is the Realm field pointing at the group's Realm.
func (g *group) field() string { return strings.ToUpper(g.name[:1]) + g.name[1:] }

// mainFile writes the file that puts the packages together.
func (c *Compiler) mainFile(groups []*group, entry *module) ([]byte, error) {
	var b strings.Builder
	b.WriteString("// Code generated by tern build from the server build's modules. DO NOT EDIT.\n\n")
	if c.opts.Tag != "" {
		fmt.Fprintf(&b, "//go:build %s\n\n", c.opts.Tag)
	}
	fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"github.com/Unfield/Tern/native/js\"\n\n", c.opts.Package)
	for _, g := range groups {
		fmt.Fprintf(&b, "\t%s\n", quote(c.opts.ImportPath+"/"+g.name))
	}
	name := "New"
	if c.opts.Prefix != "" {
		name = c.opts.Prefix + "New"
	}
	fmt.Fprintf(&b, ")\n\n%sfunc %s(setup func(*js.Realm)) *js.Realm {\n\tr := js.NewRealm()\n\tif setup != nil {\n\t\tsetup(r)\n\t}\n", newDoc(name), name)
	used := map[*group]bool{entry.group: true}
	for _, g := range groups {
		for _, d := range g.imports {
			used[d] = true
		}
	}
	for _, g := range groups {
		v := "_"
		if used[g] {
			v = "g" + strconv.Itoa(g.index) + " :"
		}
		fmt.Fprintf(&b, "\t%s= %s.New(r", v, g.name)
		for _, d := range g.imports {
			fmt.Fprintf(&b, ", g%d", d.index)
		}
		b.WriteString(")\n")
	}
	fmt.Fprintf(&b, "\tg%d.Load%d()\n\treturn r\n}\n", entry.group.index, entry.local)
	if c.opts.Register != "" {
		fmt.Fprintf(&b, "\nfunc init() { %s = %s }\n", c.opts.Register, name)
	}
	return format.Source([]byte(b.String()))
}

// sources gzips the code of the group's modules as a JSON array.
func (c *Compiler) sources(g *group) []byte {
	codes := make([]string, len(g.mods))
	for i, m := range g.mods {
		codes[i] = c.ir.Modules[m.index].Code
	}
	raw, _ := json.Marshal(codes)
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	_, _ = zw.Write(raw)
	_ = zw.Close()
	return buf.Bytes()
}

// link turns the names in a group's compiled modules into the package's.
// The compiler writes them the same wherever they are used:
//   - r.M12, r.Load12 and the like, with the module's index in the IR,
//     become r.M3 in its own group and r.P1a2b.M3 in the others
//   - js.Name becomes r.Name where Name belongs to js.Realm
//   - &ics[ and &globals[ become the Realm's
//
// Strings and comments stay as they are. uses gets the groups referred to.
func (c *Compiler) link(g *group, src string, uses map[*group]bool) (string, error) {
	var b strings.Builder
	b.Grow(len(src) + len(src)/8)
	ident := func(i int) int {
		for i < len(src) && (src[i] == '_' || src[i] >= '0' && src[i] <= '9' || src[i] >= 'a' && src[i] <= 'z' || src[i] >= 'A' && src[i] <= 'Z') {
			i++
		}
		return i
	}
	for i := 0; i < len(src); {
		ch := src[i]
		switch {
		case ch == '"' || ch == '\'':
			j := i + 1
			for j < len(src) && src[j] != ch {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			j = min(j+1, len(src))
			b.WriteString(src[i:j])
			i = j
		case ch == '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 {
				return "", errors.New("native: unclosed string in generated Go")
			}
			b.WriteString(src[i : i+j+2])
			i += j + 2
		case ch == '/' && i+1 < len(src) && src[i+1] == '/':
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				j = len(src) - i
			}
			b.WriteString(src[i : i+j])
			i += j
		case ch == '_' || ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z':
			j := ident(i)
			word := src[i:j]
			field := i > 0 && src[i-1] == '.' // of something: not a name of its own
			switch {
			case word == "r" && !field && j < len(src) && src[j] == '.':
				k := ident(j + 1)
				name, d, err := c.linked(src[j+1 : k])
				if err != nil {
					return "", err
				}
				b.WriteString("r.")
				if d != nil && d != g {
					if d.index > g.index {
						return "", fmt.Errorf("native: %s refers to the later %s", g.name, d.name)
					}
					uses[d] = true
					b.WriteString(d.field() + ".")
				}
				b.WriteString(name)
				j = k
			case word == "js" && !field && j < len(src) && src[j] == '.':
				k := ident(j + 1)
				if realmNames[src[j+1:k]] {
					b.WriteString("r" + src[j:k])
				} else {
					b.WriteString(src[i:k])
				}
				j = k
			case i > 0 && src[i-1] == '&' && (word == "ics" || word == "globals"):
				b.WriteString("r." + word)
			case i >= 10 && strings.HasSuffix(src[:i], "(r *Realm) "):
				name, _, err := c.linked(word)
				if err != nil {
					return "", err
				}
				b.WriteString(name)
			default:
				b.WriteString(word)
			}
			i = j
		default:
			b.WriteByte(ch)
			i++
		}
	}
	return b.String(), nil
}

// linkKinds are the names link gives a module's index in its group.
var linkKinds = []string{"M", "Load", "Init", "Ns", "Require", "Fn", "Call"}

// linked is a name after r. with the module's index in its group instead
// of the IR, and the group; names of js.Realm's stay, with no group.
func (c *Compiler) linked(name string) (string, *group, error) {
	for _, kind := range linkKinds {
		rest, ok := strings.CutPrefix(name, kind)
		if !ok || rest == "" || rest[0] < '0' || rest[0] > '9' {
			continue
		}
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		i, err := strconv.Atoi(rest[:end])
		if err != nil || i >= len(c.ir.Modules) {
			return "", nil, fmt.Errorf("native: no module for %s", name)
		}
		m := c.mods[c.ir.Modules[i].ID]
		if m == nil || m.group == nil {
			return "", nil, fmt.Errorf("native: %s is not compiled, but %s is used", c.ir.Modules[i].ID, name)
		}
		return kind + strconv.Itoa(m.local) + rest[end:], m.group, nil
	}
	return name, nil, nil
}
