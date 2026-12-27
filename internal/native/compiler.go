package native

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/Unfield/Tern/native/js"
)

// Problem is something the compiler couldn't compile. The code compiles
// to a stub that raises js.Unsupported when it runs, so only a request that
// reaches it falls back to the JavaScript engine.
type Problem struct {
	Module string
	Offset int
	What   string
}

func (p Problem) String() string { return fmt.Sprintf("%s:%d: %s", p.Module, p.Offset, p.What) }

// Result is a compiled app.
type Result struct {
	// Source is the Go file for Options.Package: it has the function that
	// makes a realm, and imports the packages in Files.
	Source []byte
	// Files are the packages the modules compile to, by path under
	// Options.ImportPath: a directory each, with its Go and the modules'
	// gzipped sources.
	Files map[string][]byte
	// Problems lists what couldn't be compiled, in module order.
	Problems []Problem
	// Modules is how many modules were compiled.
	Modules int
	// Mismatches lists the intrinsics not used because the function they
	// stand for has changed, with its fingerprint now.
	Mismatches []string
}

// nativeModules are the imports Go provides, by specifier.
var nativeModules = map[string]string{
	"svelte/internal/server": "js.NewNamespace()",
	"svelte/server":          "js.NewNamespace()",
	"svelte":                 "js.NewNamespace()",
	"esm-env":                "js.NewNamespace()",
}

type module struct {
	id    string
	index int
	ast   *Node // nil once compiled
	// kept is whether the module is compiled: the bundle has it, or it is
	// a barrel, only imports and exports, which the bundler removes while
	// keeping what it re-exports.
	kept    bool
	imports map[string]*string
	goVar   string // r.M3, with its index: see link
	group   *group
	local   int // its index in the group
	scope   *scope
	// exports maps export names to the Go expression of their binding.
	exports map[string]string
	// starFrom lists modules whose exports `export * from` re-exports.
	starFrom []*module
	// zero is the module struct's initial value: every binding undefined.
	zero string
	// deps are the modules it imports, in order; dynamic those it
	// import()s; required those it require()s.
	deps, dynamic, required []*module
	resolved                bool
	// cjs marks a CommonJS module; nodeMode an ES module that imports
	// CommonJS as Node does (see IR).
	cjs, nodeMode bool
	// isRequired is set when some module require()s it.
	isRequired bool
	// interop holds, for each CommonJS module it imports, the field with
	// its ES module view (js.ToESM), made in that order when it runs.
	interop      map[*module]string
	interopOrder []*module
}

// Compiler turns the IR into Go.
type Compiler struct {
	opts       Options
	mismatches []string
	ir         *IR
	mods       map[string]*module
	order      []*module
	problems   []Problem
	tmp        int
	cur        *module
	group      *group // cur's
}

// Options say how the Go comes out.
type Options struct {
	// Package is the package name of Result.Source.
	Package string
	// Prefix starts the names Result.Source declares, so it can share a
	// package: with "tern", New is ternNew.
	Prefix string
	// Register, if set, is an assignable expression, such as
	// "ternManifest.Native", that an init function sets to New.
	Register string
	// Tag, if set, is the build tag Result.Source needs.
	Tag string
	// ImportPath is the import path of the directory Result.Files go to.
	// Without one, everything is in Result.Source, whose names have no
	// prefix then: a bundle, which is one module, gains nothing from more
	// packages.
	ImportPath string
	// GroupSize is about how much JavaScript, in bytes, one package holds;
	// 0 means DefaultGroupSize.
	GroupSize int
}

// Compile compiles the IR's modules reachable from its entry.
func Compile(ir *IR, opts Options) (*Result, error) {
	c := &Compiler{ir: ir, mods: map[string]*module{}, opts: opts}
	for i, m := range ir.Modules {
		c.mods[m.ID] = &module{id: m.ID, index: i, imports: m.Imports, goVar: "r.M" + strconv.Itoa(i), cjs: m.Format == "cjs", nodeMode: m.NodeMode}
	}
	for _, m := range c.mods {
		if m.ast = parseAST(ir.Modules[m.index].AST); m.ast == nil {
			return nil, fmt.Errorf("native: %s has no syntax tree in the IR", m.id)
		}
		if m.kept = ir.Bundled == nil || ir.Bundled[m.id] || isBarrel(m.ast); !m.kept {
			m.ast = nil
		}
	}
	entry, ok := c.mods[ir.Entry]
	if !ok {
		return nil, fmt.Errorf("native: the entry %s is not in the IR", ir.Entry)
	}
	seen := map[*module]bool{}
	c.visit(entry, seen)
	// Modules only imported dynamically or required come after, loaded
	// when imported or required.
	for i := 0; i < len(c.order); i++ {
		for _, dep := range c.order[i].dynamic {
			c.visit(dep, seen)
		}
		for _, dep := range c.order[i].required {
			c.visit(dep, seen)
		}
	}
	for _, m := range c.order {
		c.declareModule(m)
	}
	for _, m := range c.order {
		c.resolveExports(m, map[*module]bool{})
	}
	for _, m := range c.order {
		c.declareDirect(m)
	}
	groups, err := c.split(opts.GroupSize)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		for _, m := range g.mods {
			c.cur, c.group = m, g
			// Names count from zero in each module, so a change in one
			// leaves the others' code, and what Go has cached of it, alone.
			c.tmp = 0
			g.body.WriteString(c.compileModule(m))
			m.ast = nil // nothing needs it from here on
		}
	}
	res := &Result{Problems: c.problems, Modules: len(c.order), Mismatches: c.mismatches}
	sort.SliceStable(c.problems, func(i, j int) bool { return c.mods[c.problems[i].Module].index < c.mods[c.problems[j].Module].index })
	if opts.ImportPath == "" {
		res.Source, err = c.groupFile(groups[0], entry)
		return res, err
	}
	res.Files, err = c.groupFiles(groups)
	if err != nil {
		return res, err
	}
	res.Source, err = c.mainFile(groups, entry)
	return res, err
}

// visit orders modules as ESM evaluates them: each module after its imports.
func (c *Compiler) visit(m *module, seen map[*module]bool) {
	if seen[m] {
		return
	}
	seen[m] = true
	for _, n := range m.ast.List("body") {
		switch n.Type {
		case "ImportDeclaration", "ExportAllDeclaration", "ExportNamedDeclaration":
			src := n.Child("source")
			if src == nil {
				continue
			}
			if dep := c.resolveModule(m, src.Str("value")); dep != nil {
				m.deps = append(m.deps, dep)
				c.visit(dep, seen)
			}
		}
	}
	walkNodes(m.ast, func(n *Node) {
		if spec, ok := requireSpec(n); ok {
			if dep := c.resolveModule(m, spec); dep != nil {
				dep.isRequired = true
				m.required = append(m.required, dep)
			}
		}
		if n.Type == "ImportExpression" {
			if src := n.Child("source"); src != nil && src.Type == "Literal" {
				if dep := c.resolveModule(m, src.Str("value")); dep != nil {
					m.dynamic = append(m.dynamic, dep)
				}
			}
		}
	})
	c.order = append(c.order, m)
}

// resolveModule is the recorded module an import resolves to, or nil for native
// modules and ones the IR doesn't have.
func (c *Compiler) resolveModule(m *module, spec string) *module {
	id, ok := m.imports[spec]
	if !ok || id == nil {
		return nil
	}
	if !c.kept(*id) {
		return nil // tree-shaken: see isShaken
	}
	return c.mods[*id]
}

// kept reports whether a module is compiled: see module.kept.
func (c *Compiler) kept(id string) bool {
	m := c.mods[id]
	return m == nil && (c.ir.Bundled == nil || c.ir.Bundled[id]) || m != nil && m.kept
}

// isBarrel reports whether a module is only imports and exports.
func isBarrel(ast *Node) bool {
	for _, n := range ast.List("body") {
		switch n.Type {
		case "ImportDeclaration", "ExportAllDeclaration":
		case "ExportNamedDeclaration":
			if n.Child("declaration") != nil {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// isShaken reports whether an import is of a module the bundler left out:
// nothing the bundle runs uses it, so it isn't compiled.
func (c *Compiler) isShaken(m *module, spec string) bool {
	id, ok := m.imports[spec]
	return ok && id != nil && c.mods[*id] != nil && !c.kept(*id)
}

func (c *Compiler) problem(n *Node, format string, args ...any) {
	off := 0
	if n != nil {
		off = n.Start
	}
	c.problems = append(c.problems, Problem{Module: c.cur.id, Offset: off, What: fmt.Sprintf(format, args...)})
}

func (c *Compiler) temp(prefix string) string {
	c.tmp++
	return prefix + strconv.Itoa(c.tmp)
}

// goIdent makes a JavaScript identifier into a Go one: v_ plus the name,
// with $ as _S.
func goIdent(name string) string {
	var b strings.Builder
	b.WriteString("v_")
	for _, r := range name {
		switch {
		case r == '$':
			b.WriteString("_S")
		case r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "_u%x_", r)
		}
	}
	return b.String()
}

// fieldIdent is goIdent for a module's bindings, which are fields other
// packages reach: exported.
func fieldIdent(name string) string { return "V" + strings.TrimPrefix(goIdent(name), "v") }

// field is the Go expression of a module's binding.
func (m *module) field(name string) string { return m.goVar + "." + fieldIdent(name) }

// quote is a Go string literal holding the exact bytes of s, including
// WTF-8 surrogates.
func quote(s string) string { return strconv.Quote(s) }

// fnInfo declares a function's js.FnInfo and returns its name.
func (c *Compiler) fnInfo(name string, length int, n *Node) string {
	v := "fi" + strconv.Itoa(len(c.group.fnInfos))
	src := "nil"
	if c.ir.Modules[c.cur.index].Code != "" {
		src = "&sources"
	}
	c.group.fnInfos = append(c.group.fnInfos, fmt.Sprintf("var %s = js.FnInfo{Name: %s, Length: %d, Src: %s, Module: %d, Start: %d, End: %d}\n", v, quote(name), length, src, c.cur.local, n.Start, n.End))
	return v
}

// realmNames are the names of js.Realm's exported methods and fields:
// compiled code reaches them through its realm, r.
var realmNames = func() map[string]bool {
	out := map[string]bool{}
	t := reflect.TypeOf(&js.Realm{})
	for i := range t.NumMethod() {
		out[t.Method(i).Name] = true
	}
	for i := range t.Elem().NumField() {
		if f := t.Elem().Field(i); f.IsExported() {
			out[f.Name] = true
		}
	}
	return out
}()
