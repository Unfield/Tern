// Command jsprof reads a CPU profile of the compiled bundle (as text:
// go tool pprof -traces -lines) and says where the time goes in
// JavaScript terms: each sample is charged to the innermost JavaScript
// function on its stack (a func literal of the generated bundle.go, named
// by its js.FnInfo and the module of app.js it comes from), and to the
// runtime operation that function was in when the sample was taken (the
// native/js frame it called: a property get, a call, a builtin, ...).
//
//	go tool pprof -tagfocus step=delete500 -traces -lines replay cpu.pprof > del.traces
//	go run ./cmd/jsprof -bundle .../bundle.go -source .../app.js < del.traces
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// fn is a JavaScript function of the bundle: a func literal of bundle.go.
type fn struct {
	from, to int // its lines in bundle.go
	info     string
	name     string // FnInfo.Name, or "" for an anonymous function
	start    int    // FnInfo.Start: its offset in app.js
}

func main() {
	bundlePath := flag.String("bundle", "../../examples/native-todo/core/bundle/bundle.go", "the compiled bundle")
	sourcePath := flag.String("source", "../../examples/native-todo/core/bundle/app.js", "the bundle's source")
	top := flag.Int("n", 30, "functions to show")
	flag.Parse()

	fns, err := funcs(*bundlePath)
	if err != nil {
		log.Fatal(err)
	}
	src, err := os.ReadFile(*sourcePath)
	if err != nil {
		log.Fatal(err)
	}
	where := locator(string(src))

	// The innermost function of a bundle.go line.
	sort.Slice(fns, func(i, j int) bool { return fns[i].from < fns[j].from })
	innermost := func(line int) *fn {
		var best *fn
		for i := range fns {
			f := &fns[i]
			if f.from > line {
				break
			}
			if line <= f.to && (best == nil || f.from >= best.from) {
				best = f
			}
		}
		return best
	}

	frameRE := regexp.MustCompile(`^\s+(?:([\d.]+)(ms|s)\s+)?(\S+)\s+(.+):(\d+)(?: \(.*\))?$`)
	self := map[string]float64{}
	incl := map[string]float64{}
	ops := map[string]float64{}
	byFnOp := map[fnOp]float64{}
	total := 0.0

	var stack []string // "func\tfile\tline", leaf first
	var weight float64
	flush := func() {
		if len(stack) == 0 {
			return
		}
		total += weight
		js, op := "", "(no JavaScript frame: runtime, GC)"
		seen := map[string]bool{}
		for i, fr := range stack {
			p := strings.Split(fr, "\t")
			if !strings.HasSuffix(p[1], "bundle.go") {
				continue
			}
			line, _ := strconv.Atoi(p[2])
			f := innermost(line)
			label := "(bundle top level)"
			if f != nil {
				label = describe(f, where)
			}
			if js == "" {
				js = label
				op = "own code"
				if i > 0 {
					op = opName(stack[:i])
				}
			}
			if !seen[label] {
				seen[label] = true
				incl[label] += weight
			}
		}
		if js == "" {
			js = op
		}
		self[js] += weight
		ops[op] += weight
		byFnOp[fnOp{js, op}] += weight
		stack = stack[:0]
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "-----------") {
			flush()
			continue
		}
		m := frameRE.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if m[1] != "" {
			v, _ := strconv.ParseFloat(m[1], 64)
			if m[2] == "s" {
				v *= 1000
			}
			weight = v
		}
		stack = append(stack, m[3]+"\t"+m[4]+"\t"+m[5])
	}
	flush()
	if total == 0 {
		log.Fatal("jsprof: no samples on stdin (go tool pprof -traces -lines)")
	}

	fmt.Printf("%.0f ms of samples\n\nBy kind of work:\n", total)
	kinds := map[string]float64{}
	for op, v := range ops {
		kinds[kind(op)] += v
	}
	printTop(kinds, total, len(kinds))
	fmt.Printf("\nWhat the innermost JavaScript function was doing (the native/js call it was in):\n")
	printTop(ops, total, 25)
	fmt.Printf("\nSelf time by JavaScript function (its code and the runtime calls it makes, not the JavaScript functions it calls):\n")
	for _, kv := range sorted(self)[:min(*top, len(self))] {
		fmt.Printf("%5.1f%%  %s\n", 100*kv.v/total, kv.k)
		var parts []string
		for _, o := range sorted(filter(byFnOp, kv.k)) {
			if o.v/total >= 0.003 {
				parts = append(parts, fmt.Sprintf("%s %.1f%%", o.k, 100*o.v/total))
			}
		}
		if len(parts) > 0 {
			fmt.Printf("        %s\n", strings.Join(parts, ", "))
		}
	}
	fmt.Printf("\nInclusive time by JavaScript function:\n")
	printTop(incl, total, *top)
}

type kv struct {
	k string
	v float64
}

func sorted(m map[string]float64) []kv {
	out := make([]kv, 0, len(m))
	for k, v := range m {
		out = append(out, kv{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].v > out[j].v || out[i].v == out[j].v && out[i].k < out[j].k })
	return out
}

// fnOp is a JavaScript function and the runtime call it was in.
type fnOp struct{ fn, op string }

// filter returns the time of js's samples by runtime call.
func filter(m map[fnOp]float64, js string) map[string]float64 {
	out := map[string]float64{}
	for k, v := range m {
		if k.fn == js {
			out[k.op] += v
		}
	}
	return out
}

func printTop(m map[string]float64, total float64, n int) {
	for _, e := range sorted(m)[:min(n, len(m))] {
		fmt.Printf("%5.1f%%  %s\n", 100*e.v/total, e.k)
	}
}

// opName names the native/js function a JavaScript function called.
// below are the frames below the JavaScript function, leaf first. A
// call (CallIC, Call, ...) is named with what it called: a builtin by
// the name it is registered under ("CallIC → includes"), or "(dispatch)"
// when the sample is in the call machinery itself.
func opName(below []string) string {
	first := strings.Split(below[len(below)-1], "\t")
	op := trim(first[0])
	if !dispatch[op] {
		return op
	}
	for i := len(below) - 2; i >= 0; i-- {
		p := strings.Split(below[i], "\t")
		f := trim(p[0])
		if dispatch[f] {
			continue
		}
		if strings.Contains(f, ".func") && strings.Contains(p[1], "/native/js/") {
			line, _ := strconv.Atoi(p[2])
			if name := builtinName(p[1], line); name != "" {
				return op + " → " + name
			}
		}
		return op + " → " + f
	}
	return op + " (dispatch)"
}

// kind sorts an operation (opName) into a kind of work.
func kind(op string) string {
	switch {
	case strings.HasPrefix(op, "(no JavaScript"):
		return "runtime and GC outside JavaScript frames"
	case strings.HasSuffix(op, "(dispatch)") || op == "Arg" || op == "(*Realm).NewFunctionOf" || op == "(*Realm).NonArrow":
		return "calls: dispatch (invoke, argument stack, leave), closures"
	case strings.Contains(op, "→ (*Realm).GetIC") || strings.Contains(op, "→ (*Realm).getIC"):
		return "calls: method lookup (the GetIC of obj.m())"
	case strings.Contains(op, "→ "):
		return "builtins called (includes, Map/Set, push, splice, ...)"
	case op == "own code" || slices.Contains(valueOps, op):
		return "compiled code itself, value ops (Truthy, ===, bit ops, ++)"
	case strings.Contains(op, "Iterate") || strings.Contains(op, "iterate"):
		return "builtins called (includes, Map/Set, push, splice, ...)"
	default:
		return "property access (GetIC/SetIC, private fields, in, element reads)"
	}
}

var valueOps = []string{"Truthy", "BitAndIs", "BitAnd", "BitOr", "Inc", "Dec", "StrictEquals", "LooseEquals", "Box", "IsNullish", "Add", "Sub", "Less", "Not", "TypeOf", "ToNumber", "ToString"}

// dispatch are native/js's call machinery: a call's frames on the way
// to the function it calls.
var dispatch = map[string]bool{
	"(*Realm).CallIC": true, "Call": true, "(*Object).invoke": true, "(*Realm).CallMethod": true,
	"(*Realm).CallMethodV": true, "(*Realm).generic.func1": true, "(*Realm).leave": true,
	"(*Realm).enter": true, "(*Realm).push": true, "CallV": true, "(*Object).constructArgs": true,
}

func trim(f string) string {
	f = strings.TrimPrefix(f, "github.com/Unfield/Tern/native/js.")
	f = strings.TrimPrefix(f, "runtime.")
	return f
}

var (
	srcLines  = map[string][]string{}
	builtinRE = regexp.MustCompile(`method\([^,]+, "([^"]+)"|"([a-zA-Z]+)": *func|Native\("([^"]+)"`)
)

// builtinName is the name of the builtin a closure of native/js at
// file:line is: the name its registration nearest above it gives.
func builtinName(file string, line int) string {
	ls, ok := srcLines[file]
	if !ok {
		b, _ := os.ReadFile(file)
		ls = strings.Split(string(b), "\n")
		srcLines[file] = ls
	}
	for i := min(line-1, len(ls)-1); i >= 0 && i >= line-80; i-- {
		if m := builtinRE.FindStringSubmatch(ls[i]); m != nil {
			for _, g := range m[1:] {
				if g != "" {
					return g
				}
			}
		}
	}
	return ""
}

// funcs finds the bundle's JavaScript functions: the func literals passed
// with a js.FnInfo (&fiN) to the runtime, and the FnInfos' names.
func funcs(path string) ([]fn, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	infos := map[string][2]any{} // fiN -> name, start
	var out []fn
	// Direct functions (see internal/native's directFn) are methods: the
	// body fnN_name, called by the function object's func literal, and the
	// call callN_name. They are the function of the literal's FnInfo.
	methodInfo := map[string]string{}
	var methods []*ast.FuncDecl
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Recv != nil && (strings.HasPrefix(x.Name.Name, "fn") || strings.HasPrefix(x.Name.Name, "call")) {
				methods = append(methods, x)
			}
		case *ast.ValueSpec:
			if len(x.Names) == 1 && strings.HasPrefix(x.Names[0].Name, "fi") && len(x.Values) == 1 {
				if cl, ok := x.Values[0].(*ast.CompositeLit); ok {
					name, start := "", 0
					for _, e := range cl.Elts {
						kv, ok := e.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						k, _ := kv.Key.(*ast.Ident)
						lit, _ := kv.Value.(*ast.BasicLit)
						if k == nil || lit == nil {
							continue
						}
						switch k.Name {
						case "Name":
							name, _ = strconv.Unquote(lit.Value)
						case "Start":
							start, _ = strconv.Atoi(lit.Value)
						}
					}
					infos[x.Names[0].Name] = [2]any{name, start}
				}
			}
		case *ast.CallExpr:
			var info string
			for _, a := range x.Args {
				if u, ok := a.(*ast.UnaryExpr); ok && u.Op == token.AND {
					if id, ok := u.X.(*ast.Ident); ok && strings.HasPrefix(id.Name, "fi") {
						info = id.Name
					}
				}
				if lit, ok := a.(*ast.FuncLit); ok && info != "" {
					out = append(out, fn{from: fset.Position(lit.Pos()).Line, to: fset.Position(lit.End()).Line, info: info})
					if len(lit.Body.List) == 1 {
						if ret, ok := lit.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
							if call, ok := ret.Results[0].(*ast.CallExpr); ok {
								if sel, ok := call.Fun.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "fn") {
									methodInfo[sel.Sel.Name] = info
								}
							}
						}
					}
				}
			}
		}
		return true
	})
	for _, m := range methods {
		name := m.Name.Name
		if strings.HasPrefix(name, "call") {
			name = "fn" + strings.TrimPrefix(name, "call")
		}
		if info, ok := methodInfo[name]; ok {
			out = append(out, fn{from: fset.Position(m.Pos()).Line, to: fset.Position(m.End()).Line, info: info})
		}
	}
	for i := range out {
		if v, ok := infos[out[i].info]; ok {
			out[i].name, out[i].start = v[0].(string), v[1].(int)
		}
	}
	return out, nil
}

// locator returns where an offset of app.js is: its line and the module
// (rolldown writes "// path" before each module's code).
func locator(src string) func(off int) (line int, module string) {
	type mod struct {
		off  int
		name string
	}
	var mods []mod
	lineStarts := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}
	modRE := regexp.MustCompile(`(?m)^// (\S+\.(?:js|ts|svelte))$`)
	for _, m := range modRE.FindAllStringSubmatchIndex(src, -1) {
		mods = append(mods, mod{m[0], short(src[m[2]:m[3]])})
	}
	return func(off int) (int, string) {
		line := sort.SearchInts(lineStarts, off+1)
		module := ""
		for _, m := range mods {
			if m.off > off {
				break
			}
			module = m.name
		}
		return line, module
	}
}

// short shortens a module's path: svelte/…/reactivity/sources.js.
func short(p string) string {
	if i := strings.Index(p, "/svelte/src/"); i >= 0 {
		return "svelte/" + p[i+len("/svelte/src/"):]
	}
	if i := strings.Index(p, "packages/tern/dist/"); i >= 0 {
		return "@ternkit/tern/" + p[i+len("packages/tern/dist/"):]
	}
	return p
}

func describe(f *fn, where func(int) (int, string)) string {
	line, module := where(f.start)
	name := f.name
	if name == "" {
		name = "(anonymous)"
	}
	return fmt.Sprintf("%s  [%s, app.js:%d]", name, module, line)
}
