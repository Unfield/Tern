// Package codegen generates the code that connects a Tern app's routes to
// the runtime: tern.gen.go for the Go server, the client route manifest
// for Vite, and TypeScript types for every route.
package codegen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Unfield/Tern/internal/i18n"
	"github.com/Unfield/Tern/internal/routes"
	"github.com/Unfield/Tern/internal/sqlgen"
)

// Project layout conventions.
const (
	RoutesDir   = "src/routes"
	AppHTML     = "src/app.html"
	GenDir      = ".tern"
	GoFile      = "tern.gen.go"
	ClientEntry = ".tern/generated/client.js"
	ClientOut   = ".tern/output/client"
	ServerEntry = ".tern/generated/server.js"
	ServerOut   = ".tern/output/server"
)

// Result describes what Generate produced.
type Result struct {
	Manifest *routes.Manifest
	// Changed lists the files that were written because their content changed.
	Changed []string
	// GoChanged reports whether Go code changed, so the server must be rebuilt.
	GoChanged bool
	// Prerender reports whether any route is prerendered at build time.
	Prerender bool
	// Warnings are problems that do not stop the build, such as missing
	// translations.
	Warnings []string
}

// Generate scans the project at root and writes all generated files.
// Files whose content is unchanged are not rewritten, so file watchers
// only see real changes.
func Generate(root string) (*Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	m, err := routes.Scan(os.DirFS(root), RoutesDir)
	if err != nil {
		return nil, err
	}
	// Routes are closed by default (ADR 0027).
	if err := m.CheckAccess(); err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(root, AppHTML)); err != nil {
		return nil, fmt.Errorf("%s is missing: every Tern app needs an HTML template containing %%tern.head%% and %%tern.body%%", AppHTML)
	}
	cfg, err := LoadConfig(root)
	if err != nil {
		return nil, err
	}
	// Typed queries first: route packages import them (ADR 0028).
	queriesFile := path.Join(sqlgen.Dir, sqlgen.File)
	queriesChanged := false
	if src, err := sqlgen.Generate(context.Background(), root); err != nil {
		return nil, err
	} else if src != nil {
		if queriesChanged, err = writeIfChanged(filepath.Join(root, filepath.FromSlash(queriesFile)), src); err != nil {
			return nil, err
		}
	}
	pkgs, err := analyze(root, RoutesDir, m)
	if err != nil {
		return nil, err
	}

	g := &generator{root: root, m: m, pkgs: pkgs, cfg: cfg, files: map[string][]byte{}}
	if err := g.loadLocales(); err != nil {
		return nil, err
	}
	if err := g.markdownPages(); err != nil {
		return nil, err
	}
	if err := g.goFile(); err != nil {
		return nil, err
	}
	g.clientManifest()
	g.nativeRoutes()
	g.typeFiles()
	g.tsconfig()
	g.files[".tern/ambient.d.ts"] = []byte(ambientTypes)
	g.linksModule()
	g.openAPI()
	g.apiModule()
	g.serverEntry()
	g.files[ClientOut+"/.keep"] = []byte("Placeholder so the client directory can be embedded before the first build.\n")
	g.files[ServerOut+"/.keep"] = []byte("Placeholder so the server directory can be embedded before the first build.\n")

	g.i18nTypes()
	res := &Result{Manifest: m, Warnings: g.warnings}
	if queriesChanged {
		res.Changed = append(res.Changed, queriesFile)
		res.GoChanged = true
	}
	for _, rp := range pkgs {
		res.Prerender = res.Prerender || rp.prerender
	}
	for _, name := range sortedKeys(g.files) {
		changed, err := writeIfChanged(filepath.Join(root, filepath.FromSlash(name)), g.files[name])
		if err != nil {
			return nil, err
		}
		if changed {
			res.Changed = append(res.Changed, name)
			if strings.HasSuffix(name, ".go") {
				res.GoChanged = true
			}
		}
	}
	if err := g.removeStaleTypes(); err != nil {
		return nil, err
	}
	return res, nil
}

type generator struct {
	// webAssembly is set when a component runs Go in the browser.
	webAssembly bool
	cfg         Config
	locales     *i18n.Catalog
	warnings    []string
	root        string
	m           *routes.Manifest
	pkgs        map[string]*routePackage
	files       map[string][]byte

	layoutIndex map[string]int // by dir
	layouts     []routes.Layout
	live        []liveComponent
}

// collectLayouts assigns each layout directory a stable index.
func (g *generator) collectLayouts() {
	if g.layoutIndex != nil {
		return
	}
	g.layoutIndex = map[string]int{}
	byDir := map[string]routes.Layout{}
	for _, r := range g.m.Routes {
		for _, l := range r.Layouts {
			byDir[l.Dir] = l
		}
	}
	dirs := sortedKeys(byDir)
	for i, d := range dirs {
		g.layoutIndex[d] = i
		g.layouts = append(g.layouts, byDir[d])
	}
}

func (g *generator) layoutRefs(ls []routes.Layout) []int {
	out := make([]int, len(ls))
	for i, l := range ls {
		out[i] = g.layoutIndex[l.Dir]
	}
	return out
}

// rootLayouts are the layouts used for URLs that match no route.
func (g *generator) rootLayouts() []routes.Layout {
	for _, l := range g.layouts {
		if l.Dir == "" {
			return []routes.Layout{l}
		}
	}
	return nil
}

func (g *generator) goFile() error {
	g.collectLayouts()
	pkgName, err := rootPackageName(g.root)
	if err != nil {
		return err
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by tern; DO NOT EDIT.\n\npackage %s\n\nimport (\n\t\"embed\"\n\t\"io/fs\"\n\n\t\"github.com/Unfield/Tern/kit\"\n", pkgName)
	aliases := map[string]*routePackage{}
	for _, rp := range g.pkgs {
		aliases[rp.alias] = rp
	}
	live, err := g.liveComponents()
	if err != nil {
		return err
	}
	var liveImports map[string]string
	if len(live) > 0 {
		mod, err := modulePath(g.root)
		if err != nil {
			return err
		}
		liveImports = g.livePackages(live, mod)
		g.liveTypes(live, liveImports)
		b.WriteString("\t\"github.com/Unfield/Tern/goscript\"\n")
	}
	if len(aliases) > 0 || len(live) > 0 {
		b.WriteString("\n")
	}
	for _, alias := range sortedKeys(aliases) {
		fmt.Fprintf(&b, "\t%s %s\n", alias, strconv.Quote(aliases[alias].pkgPath))
	}
	for _, id := range sortedKeys(liveImports) {
		fmt.Fprintf(&b, "\tlive_%s %s\n", id, strconv.Quote(liveImports[id]))
	}
	b.WriteString(")\n\n")
	g.live = live

	fmt.Fprintf(&b, "//go:embed %s\nvar ternAppHTML string\n\n", AppHTML)
	fmt.Fprintf(&b, "//go:embed all:%s\nvar ternClientFS embed.FS\n\n", ClientOut)
	fmt.Fprintf(&b, "//go:embed all:%s\nvar ternServerFS embed.FS\n\n", ServerOut)
	if g.locales != nil {
		fmt.Fprintf(&b, "//go:embed %s\nvar ternLocalesFS embed.FS\n\n", LocalesDir)
	}
	if g.hasContent() {
		fmt.Fprintf(&b, "//go:embed %s\nvar ternContentFS embed.FS\n\n", ContentDir)
	}
	fmt.Fprintf(&b, "//go:embed %s\nvar ternOpenAPI []byte\n\n", OpenAPIFile)

	b.WriteString("var ternManifest = &kit.Manifest{\n")
	fmt.Fprintf(&b, "\tAppHTML: ternAppHTML,\n\tClientEntry: %q,\n\tOpenAPI: ternOpenAPI,\n", ClientEntry)
	if len(g.live) > 0 {
		b.WriteString("\tLive: true,\n")
	}
	if g.webAssembly {
		b.WriteString("\tWebAssembly: true,\n")
	}
	if g.cfg.BasePath != "" {
		fmt.Fprintf(&b, "\tBasePath: %q,\n", g.cfg.BasePath)
	}
	if g.locales != nil {
		fmt.Fprintf(&b, "\tDefaultLocale: %q,\n", g.locales.Default)
	}
	if m := g.cfg.Mobile; m.AppleAppID() != "" || m.AndroidPackage() != "" {
		// mobile.links: kit serves apple-app-site-association and
		// assetlinks.json.
		b.WriteString("\tAppLinks: &kit.AppLinks{")
		if id := m.AppleAppID(); id != "" {
			fmt.Fprintf(&b, "AppleAppIDs: []string{%q}, ", id)
		}
		if pkg := m.AndroidPackage(); pkg != "" {
			fmt.Fprintf(&b, "AndroidPackage: %q, AndroidFingerprints: %#v", pkg, m.Android.CertFingerprints)
		}
		b.WriteString("},\n")
	}
	b.WriteString("\tLayouts: []kit.LayoutDef{\n")
	for _, l := range g.layouts {
		fmt.Fprintf(&b, "\t\t{Dir: %q", l.Dir)
		if l.Component != "" {
			fmt.Fprintf(&b, ", Component: %q", routeFile(l.Component))
		}
		if l.Go != nil {
			fmt.Fprintf(&b, ", Load: kit.LoadOf(%s.LayoutLoad)", g.pkgs[l.Go.Dir].alias)
		}
		b.WriteString("},\n")
	}
	b.WriteString("\t},\n\tRoutes: []kit.RouteDef{\n")
	for _, r := range g.m.Routes {
		fmt.Fprintf(&b, "\t\t{\n\t\t\tID: %q,\n", r.ID)
		if refs := g.layoutRefs(r.Layouts); len(refs) > 0 {
			fmt.Fprintf(&b, "\t\t\tLayouts: %s,\n", goInts(refs))
		}
		var rp *routePackage
		if r.Go != nil {
			rp = g.pkgs[r.Go.Dir]
		}
		if r.Page != "" {
			fmt.Fprintf(&b, "\t\t\tPage: &kit.PageDef{Component: %q", routeFile(r.Page))
			if rp != nil && rp.load != nil {
				fmt.Fprintf(&b, ", Load: kit.LoadOf(%s.Load)", rp.alias)
			}
			if r.HasActions() {
				fmt.Fprintf(&b, ", Actions: %s.Actions", rp.alias)
			}
			if rp != nil && rp.noSSR {
				b.WriteString(", NoSSR: true")
			}
			if rp != nil && rp.noCSR {
				b.WriteString(", NoCSR: true")
			}
			b.WriteString("},\n")
			if errs := goErrors(r.ErrorPages, r.Layouts); errs != "" {
				fmt.Fprintf(&b, "\t\t\tErrors: %s,\n", errs)
			}
		}
		if r.Access != nil {
			fmt.Fprintf(&b, "\t\t\tAccess: %s.Access,\n", g.pkgs[r.Access.Dir].alias)
		}
		if rp != nil && rp.prerender && (r.Page != "" || slices.Contains(rp.methods, "GET")) {
			b.WriteString("\t\t\tPrerender: true,\n")
		}
		switch {
		case rp == nil || r.Page == "":
		case rp.revalidate == "duration":
			fmt.Fprintf(&b, "\t\t\tRevalidate: %s.Revalidate,\n", rp.alias)
		case rp.revalidate == "seconds":
			fmt.Fprintf(&b, "\t\t\tRevalidate: kit.Seconds(%s.Revalidate),\n", rp.alias)
		}
		if rp != nil && rp.cacheControl {
			fmt.Fprintf(&b, "\t\t\tCacheControl: %s.CacheControl,\n", rp.alias)
		}
		if rp != nil && rp.entries {
			if rp.entriesCtx {
				fmt.Fprintf(&b, "\t\t\tEntries: %s.Entries,\n", rp.alias)
			} else {
				fmt.Fprintf(&b, "\t\t\tEntries: func(*kit.Ctx) ([]map[string]string, error) { return %s.Entries() },\n", rp.alias)
			}
		}
		if rp != nil && len(rp.methods) > 0 {
			b.WriteString("\t\t\tEndpoint: map[string]kit.HandlerFunc{\n")
			for _, m := range rp.methods {
				sig, typed := rp.endpoints[m]
				switch {
				case !typed:
					fmt.Fprintf(&b, "\t\t\t\t%q: %s.%s,\n", m, rp.alias, m)
				case sig.stream && sig.in == nil:
					fmt.Fprintf(&b, "\t\t\t\t%q: kit.StreamOutputEndpoint(%s.%s),\n", m, rp.alias, m)
				case sig.stream:
					fmt.Fprintf(&b, "\t\t\t\t%q: kit.StreamEndpoint(%q, %s.%s),\n", m, m, rp.alias, m)
				case sig.in == nil:
					fmt.Fprintf(&b, "\t\t\t\t%q: kit.OutputEndpoint(%s.%s),\n", m, rp.alias, m)
				default:
					fmt.Fprintf(&b, "\t\t\t\t%q: kit.TypedEndpoint(%q, %s.%s),\n", m, m, rp.alias, m)
				}
			}
			b.WriteString("\t\t\t},\n")
		}
		b.WriteString("\t\t},\n")
	}
	b.WriteString("\t},\n")
	var fallback []string
	if refs := g.layoutRefs(g.rootLayouts()); len(refs) > 0 {
		fallback = append(fallback, "Layouts: "+goInts(refs))
	}
	if errs := goErrors(g.rootErrorPages(), g.rootLayouts()); errs != "" {
		fallback = append(fallback, "Errors: "+errs)
	}
	if len(fallback) > 0 {
		fmt.Fprintf(&b, "\tFallback: kit.FallbackDef{%s},\n", strings.Join(fallback, ", "))
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, `func init() {
	client, err := fs.Sub(ternClientFS, %q)
	if err != nil {
		panic(err)
	}
	ternManifest.Client = client
	if bundle, err := fs.ReadFile(ternServerFS, %q); err == nil {
		ternManifest.ServerBundle = string(bundle)
	}
%s}

// ternApp creates the Tern application. Options configure hooks,
// middleware, matchers and more; see the kit package.
func ternApp(opts ...kit.Option) (*kit.App, error) {
	return kit.New(ternManifest, opts...)
}
`, ClientOut, ServerOut+"/server.js", g.localesInit())

	src, err := format.Source(b.Bytes())
	if err != nil {
		return fmt.Errorf("codegen: formatting %s: %w\n%s", GoFile, err, b.String())
	}
	g.files[GoFile] = src
	return nil
}

// ServiceWorkerSources are the files that define an app's service worker.
var ServiceWorkerSources = []string{"src/service-worker.ts", "src/service-worker.js"}

// serviceWorker returns the app's service worker source, or "".
func (g *generator) serviceWorker() string { return FindServiceWorker(g.root) }

// FindServiceWorker returns the service worker source in root, or "".
func FindServiceWorker(root string) string {
	for _, f := range ServiceWorkerSources {
		if _, err := os.Stat(filepath.Join(root, f)); err == nil {
			return f
		}
	}
	return ""
}

func (g *generator) localesInit() string {
	var b strings.Builder
	for _, c := range g.live {
		fmt.Fprintf(&b, "\tgoscript.Register(%q, live_%s.Setup)\n", c.id, c.id)
	}
	if g.locales != nil {
		fmt.Fprintf(&b, "\tlocales, err := fs.Sub(ternLocalesFS, %q)\n\tif err != nil {\n\t\tpanic(err)\n\t}\n\tternManifest.Locales = locales\n", LocalesDir)
	}
	if g.hasContent() {
		fmt.Fprintf(&b, "\tcontent, err := fs.Sub(ternContentFS, %q)\n\tif err != nil {\n\t\tpanic(err)\n\t}\n\tternManifest.Content = content\n", ContentDir)
	}
	return b.String()
}

// rootPackageName returns the package name used by the project root's Go
// files, defaulting to main.
func rootPackageName(root string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == GoFile {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(root, name), nil, parser.PackageClauseOnly)
		if err != nil {
			return "", err
		}
		return f.Name.Name, nil
	}
	return "main", nil
}

// clientManifest writes the route manifest and entry module for the client.
func (g *generator) clientManifest() {
	g.collectLayouts()
	imp := func(rel string) string {
		return fmt.Sprintf("() => import(%q)", "../../"+routeFile(rel))
	}

	var b strings.Builder
	b.WriteString("// Code generated by tern; DO NOT EDIT.\n\n")
	fmt.Fprintf(&b, "export const base = %q;\n", g.cfg.BasePath)
	register := g.serviceWorker() != "" && (g.cfg.ServiceWorker.Register == nil || *g.cfg.ServiceWorker.Register)
	fmt.Fprintf(&b, "export const serviceWorker = %t;\n\n", register)
	b.WriteString("export const layouts = [\n")
	for _, l := range g.layouts {
		comp := "null"
		if l.Component != "" {
			comp = imp(l.Component)
		}
		fmt.Fprintf(&b, "\t{ dir: %q, component: %s, hasLoad: %t },\n", l.Dir, comp, l.Go != nil)
	}
	b.WriteString("];\n\n")

	errorList := func(errs []string, ls []routes.Layout) string {
		var parts []string
		for _, e := range errs {
			parts = append(parts, fmt.Sprintf("{ layouts: %d, component: %s }", layoutsAbove(e, ls), imp(e)))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}

	b.WriteString("export const routes = {\n")
	for _, r := range g.m.Routes {
		if r.Page == "" {
			continue
		}
		fmt.Fprintf(&b, "\t%q: {\n\t\tlayouts: %s,\n\t\tpage: %s,\n\t\thasLoad: %t,\n\t\terrors: %s,\n\t},\n",
			r.ID, intSlice(g.layoutRefs(r.Layouts)), imp(r.Page), r.HasLoad(), errorList(r.ErrorPages, r.Layouts))
	}
	b.WriteString("};\n\n")

	rl := g.rootLayouts()
	fmt.Fprintf(&b, "export const fallback = { layouts: %s, errors: %s };\n\n", intSlice(g.layoutRefs(rl)), errorList(g.rootErrorPages(), rl))
	b.WriteString(g.i18nClient())
	g.files[".tern/generated/manifest.js"] = []byte(b.String())

	g.files[ClientEntry] = []byte(`// Code generated by tern; DO NOT EDIT.

import { start } from '@ternkit/tern/client';
import * as manifest from './manifest.js';

start(manifest);
`)
}

// NativeRoutes is the route table Tern Native's router matches paths
// with on the device (docs/native/navigation.md).
const NativeRoutes = ".tern/generated/native-routes.js"

// nativeRoutes writes every route, in matching order, with its regular
// expression, its parameters and whether it needs its server: the native
// build passes it to the router, which renders the pages that don't on
// the device, without asking the server. The web doesn't import it.
func (g *generator) nativeRoutes() {
	var b strings.Builder
	b.WriteString("// Code generated by tern; DO NOT EDIT.\n\n")
	b.WriteString("// Tern Native: every route in matching order. A route without server\n// renders on the device, without asking the app's server.\n")
	b.WriteString("export const routes = [\n")
	for _, r := range g.m.Routes {
		params := make([][3]string, 0)
		for _, p := range r.Params() {
			params = append(params, [3]string{p.Value, p.Kind.String(), p.Matcher})
		}
		pj, _ := json.Marshal(params)
		fmt.Fprintf(&b, "\t{ id: %s, re: %s, params: %s, server: %t },\n", jsString(r.ID), jsString(r.Regexp()), pj, r.NeedsServer())
	}
	b.WriteString("];\n")
	g.files[NativeRoutes] = []byte(b.String())
}

// jsString quotes s as a JavaScript string.
func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// serverEntry writes the module Vite bundles into the server renderer. It
// imports every component statically: the renderer is one file.
func (g *generator) serverEntry() {
	g.collectLayouts()
	var b strings.Builder
	b.WriteString("// Code generated by tern; DO NOT EDIT.\n\n")
	b.WriteString("import '@ternkit/tern/polyfills';\nimport { createRenderer } from '@ternkit/tern/server';\n")
	i18nImports, i18nConfig := g.i18nServer()
	b.WriteString(i18nImports)

	names := map[string]string{}
	name := func(rel string) string {
		if n, ok := names[rel]; ok {
			return n
		}
		n := fmt.Sprintf("C%d", len(names))
		names[rel] = n
		fmt.Fprintf(&b, "import %s from %q;\n", n, "../../"+routeFile(rel))
		return n
	}
	var body strings.Builder
	body.WriteString("\nexport const render = createRenderer({\n\tlayouts: [\n")
	for _, l := range g.layouts {
		comp := "null"
		if l.Component != "" {
			comp = name(l.Component)
		}
		fmt.Fprintf(&body, "\t\t{ component: %s },\n", comp)
	}
	body.WriteString("\t],\n")

	errorList := func(errs []string, ls []routes.Layout) string {
		var parts []string
		for _, e := range errs {
			parts = append(parts, fmt.Sprintf("{ layouts: %d, component: %s }", layoutsAbove(e, ls), name(e)))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	body.WriteString("\troutes: {\n")
	for _, r := range g.m.Routes {
		if r.Page == "" {
			continue
		}
		fmt.Fprintf(&body, "\t\t%q: { layouts: %s, page: %s, errors: %s },\n",
			r.ID, intSlice(g.layoutRefs(r.Layouts)), name(r.Page), errorList(r.ErrorPages, r.Layouts))
	}
	body.WriteString("\t},\n")
	rl := g.rootLayouts()
	fmt.Fprintf(&body, "\tfallback: { layouts: %s, errors: %s },\n\ti18n: %s,\n\tbase: %q\n});\n\nglobalThis.__tern_render = render;\nglobalThis.__tern_render_raw = render.raw;\n",
		intSlice(g.layoutRefs(rl)), errorList(g.rootErrorPages(), rl), i18nConfig, g.cfg.BasePath)

	b.WriteString(body.String())
	// Email and PDF templates render with the same function, each set
	// under its own global for the Go side.
	imported, n := false, 0
	for _, t := range []struct{ dir, export, global string }{
		{EmailsDir, "renderEmail", "__tern_email"},
		{PDFsDir, "renderPDF", "__tern_pdf"},
	} {
		names := g.templates(t.dir)
		if len(names) == 0 {
			continue
		}
		if !imported {
			b.WriteString("\nimport { createTemplateRenderer } from '@ternkit/tern/server';\n")
			imported = true
		}
		var list []string
		for _, e := range names {
			id := fmt.Sprintf("T%d", n)
			n++
			fmt.Fprintf(&b, "import * as %s from %q;\n", id, "../../"+t.dir+"/"+e+".svelte")
			list = append(list, fmt.Sprintf("\t%q: %s", e, id))
		}
		fmt.Fprintf(&b, "\nexport const %s = createTemplateRenderer(%q, {\n%s\n});\n\nglobalThis.%s = %s;\n", t.export, t.dir, strings.Join(list, ",\n"), t.global, t.export)
	}
	g.files[ServerEntry] = []byte(b.String())
}

// EmailsDir holds email templates, one Svelte component per email.
const EmailsDir = "src/emails"

// PDFsDir holds PDF templates, one Svelte component per document.
const PDFsDir = "src/pdfs"

// templates returns the names of the templates in dir, sorted.
func (g *generator) templates(dir string) []string {
	entries, err := os.ReadDir(filepath.Join(g.root, filepath.FromSlash(dir)))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".svelte")
		if ok && !e.IsDir() && !strings.HasPrefix(name, "_") && name != "" {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// goErrors is the Go literal of a route's error pages, or "" without any.
func goErrors(errs []string, ls []routes.Layout) string {
	if len(errs) == 0 {
		return ""
	}
	parts := make([]string, len(errs))
	for i, e := range errs {
		parts[i] = fmt.Sprintf("{Component: %q, Layouts: %d}", routeFile(e), layoutsAbove(e, ls))
	}
	return "[]kit.ErrorDef{" + strings.Join(parts, ", ") + "}"
}

// layoutsAbove counts the layouts that wrap an error page.
func layoutsAbove(errorPage string, ls []routes.Layout) int {
	dir := path.Dir(errorPage)
	if dir == "." {
		dir = ""
	}
	n := 0
	for _, l := range ls {
		if l.Dir == "" || l.Dir == dir || strings.HasPrefix(dir, l.Dir+"/") {
			n++
		}
	}
	return n
}

func (g *generator) rootErrorPages() []string {
	for _, r := range g.m.Routes {
		for _, e := range r.ErrorPages {
			if path.Dir(e) == "." {
				return []string{e}
			}
		}
	}
	return nil
}

func (g *generator) tsconfig() {
	g.files[".tern/tsconfig.json"] = []byte(`{
	"//": "Code generated by tern; DO NOT EDIT. Extend this file from your tsconfig.json.",
	"compilerOptions": {
		"paths": {
			"$lib": ["../src/lib"],
			"$lib/*": ["../src/lib/*"],
			"$routes": ["./generated/routes"],
			"$api": ["./generated/api"]
		},
		"rootDirs": ["..", "./types"],
		"verbatimModuleSyntax": true,
		"isolatedModules": true,
		"lib": ["esnext", "DOM", "DOM.Iterable"],
		"moduleResolution": "bundler",
		"module": "esnext",
		"target": "esnext",
		"noEmit": true,
		"strict": true,
		"skipLibCheck": true
	},
	"include": [
		"../src/**/*.js",
		"../src/**/*.ts",
		"../src/**/*.svelte",
		"./types/**/$types.d.ts",
		"./types/**/$forms.d.ts",
		"./ambient.d.ts",
		"./generated/i18n.d.ts",
		"./native/modules.d.ts"
	],
	"exclude": ["../node_modules/**"]
}
`)
}

const ambientTypes = `// Code generated by tern; DO NOT EDIT.

// Types for Vite features: CSS, image and other asset imports, and import.meta.env.
/// <reference types="vite/client" />

/** Build information for src/service-worker.ts. */
declare module '$service-worker' {
	/** The app's base path, such as '/app', or ''. */
	export const base: string;
	/** URLs of the hashed JavaScript, CSS and asset files of this build. */
	export const build: string[];
	/** URLs of the files in static/. */
	export const files: string[];
	/** URLs of the prerendered pages. */
	export const prerendered: string[];
	/** A string that changes with every build, for naming caches. */
	export const version: string;
}

/** A responsive image: import hero from './hero.jpg?image'. */
declare module '*?image' {
	const picture: import('@ternkit/tern').Picture;
	export default picture;
}

/** A responsive image with chosen widths: './hero.jpg?w=400,800&image'. */
declare module '*&image' {
	const picture: import('@ternkit/tern').Picture;
	export default picture;
}
`

func writeIfChanged(name string, data []byte) (bool, error) {
	if old, err := os.ReadFile(name); err == nil && bytes.Equal(old, data) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return false, err
	}
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(tmp, name)
}

// removeStaleTypes deletes $types.d.ts files for routes that no longer exist.
func (g *generator) removeStaleTypes() error {
	dir := filepath.Join(g.root, GenDir, "types")
	return filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(g.root, p)
		if err != nil {
			return err
		}
		if _, ok := g.files[filepath.ToSlash(rel)]; !ok {
			return os.Remove(p)
		}
		return nil
	})
}

func intSlice(v []int) string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func goInts(v []int) string {
	return "[]int{" + strings.Trim(intSlice(v), "[]") + "}"
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
