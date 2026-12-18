// Package dev is Tern Native's development mode (experimental): it runs
// an app's bundle in QuickJS (modernc.org/quickjs, pure Go) instead of
// compiled Go, and fetches it from tern native dev, which tells it when
// the bundle changed. A change to a component then needs no native
// rebuild: the dev host app loads the new bundle and mounts it again.
//
// Package mobile does the rest, as in a release build: Engine is a
// mobile.Engine.
package dev

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"modernc.org/quickjs"

	"github.com/Unfield/Tern/mobile"
)

// prelude is what the bundle needs that QuickJS doesn't have, as the
// compiled realm has it (queueMicrotask, whose callback's exception is
// reported, as a browser reports it, rather than rejecting a promise no
// one sees), plus console, which goes to the log, and the bookkeeping of
// rejected promises nothing handles (rejections.go).
const prelude = `
// QuickJS's BigInt.asUintN gets a negative BigInt wrong for 32 bits and
// more (asUintN(64, -1n) is -1n), which code that does 64-bit arithmetic
// with BigInt, such as hashes and ciphers, depends on: asIntN is right.
if (BigInt.asUintN(64, -1n) !== 18446744073709551615n) {
	const asUintN = BigInt.asUintN;
	Object.defineProperty(BigInt, 'asUintN', { writable: true, configurable: true, value: {
		asUintN(bits, n) {
			asUintN(bits, n); // its RangeError and TypeError
			const v = BigInt.asIntN(bits, n);
			return v < 0n ? v + (1n << BigInt(Math.trunc(Number(bits)))) : v;
		},
	}.asUintN });
}
globalThis.queueMicrotask ??= (f) => {
	if (typeof f !== 'function') throw new TypeError('queueMicrotask: the callback is not a function');
	Promise.resolve().then(f).then(undefined, (e) => __tern_report(e));
};
(() => {
	// The engine's error reporting (mobile.Reported): reportError as in a
	// browser, and the exceptions of queueMicrotask's callbacks.
	const describe = (e) => {
		try {
			if (e instanceof Error) return [String(e.name), String(e.message), String(e.stack ?? '')];
			return ['', String(e), ''];
		} catch {
			return ['', 'a value that has no string', ''];
		}
	};
	globalThis.__tern_report = (e) => ` + mobile.ReportName + `(...describe(e));
	globalThis.reportError ??= (e) => globalThis.__tern_report(e);
	// QuickJS's promise rejection tracker calls __tern_rejection (see
	// rejections.go) for a promise rejected without a handler, and for one
	// that got its handler later; after the jobs ran, __tern_unhandled
	// returns those that still have none, as [name, message, stack].
	const pending = new Map();
	globalThis.__tern_rejection = (p, reason, handled) => {
		if (handled) pending.delete(p);
		else pending.set(p, reason);
	};
	globalThis.__tern_unhandled = () => {
		const out = [...pending.values()].map(describe);
		pending.clear();
		return JSON.stringify(out);
	};
})();
(() => {
	const show = (v) => {
		if (typeof v === 'string') return v;
		if (v instanceof Error) return v.stack ? v.name + ': ' + v.message + '\n' + v.stack : String(v);
		try { const s = JSON.stringify(v); return s === undefined ? String(v) : s } catch { return String(v) }
	};
	const log = (level) => (...args) => __tern_log(level, args.map(show).join(' '));
	globalThis.console = { log: log('info'), info: log('info'), debug: log('debug'), warn: log('warn'), error: log('error') };
})();
`

// call is how Go calls the app: VM.Call calls a global function by name.
const call = `
function __tern_call(name, a, b, c) {
	const app = globalThis.` + mobile.AppGlobal + `;
	if (!app || typeof app[name] !== 'function') throw new TypeError('the bundle installed no ` + mobile.AppGlobal + ` with ' + name + ' (createNativeApp or createNativeRouter from @ternkit/tern/native)');
	return app[name](a, b, c);
}
`

// The bundle is an ES module (one that exports nothing) and runs as one
// in a release build, compiled to Go: its top-level names are its own.
// QuickJS evaluates a module asynchronously, and an exception in it would
// only reject a promise, so the dev host runs it in a strict function
// instead, which keeps the names out of the global object as a module
// does and throws as a script does. wrapOpen is on the bundle's first
// line, whose columns Lookup takes it off again.
const (
	wrapOpen  = "(function () { 'use strict'; "
	wrapClose = "\n}).call(undefined);\n"
)

// Engine runs a bundle in QuickJS.
type Engine struct {
	vm  *quickjs.VM
	src *SourceMap
	// reported collects the errors the app reports during a call
	// (mobile.Reported).
	reported mobile.Reported
}

// Log receives the app's console output: level is debug, info, warn or
// error.
type Log func(level, msg string)

// NewEngine evaluates the bundle (a script that calls createNativeApp)
// in a new QuickJS VM. sourceMap, if not empty, is the bundle's source
// map, which errors use to name the app's files and lines.
func NewEngine(bundle, sourceMap string, log Log) (*Engine, error) {
	syncTimeZone()
	vm, err := quickjs.NewVM()
	if err != nil {
		return nil, err
	}
	e := &Engine{vm: vm}
	if sourceMap != "" {
		e.src, _ = ParseSourceMap([]byte(sourceMap))
	}
	vm.SetMaxStackSize(8 << 20)
	if log == nil {
		log = func(string, string) {}
	}
	err = vm.RegisterHostFunc("__tern_log", func(args []any) (any, error) {
		if len(args) == 2 {
			level, _ := args[0].(string)
			msg, _ := args[1].(string)
			log(level, msg)
		}
		return nil, nil
	})
	if err == nil {
		err = vm.RegisterHostFunc(mobile.ReportName, func(args []any) (any, error) {
			if len(args) == 3 {
				name, _ := args[0].(string)
				msg, _ := args[1].(string)
				stack, _ := args[2].(string)
				e.reported = append(e.reported, e.scriptError(&quickjs.Error{Name: name, Message: msg, Stack: stack}))
			}
			return nil, nil
		})
	}
	if err == nil {
		// crypto.getRandomValues' bytes, before the bundle runs.
		err = vm.RegisterHostFunc("__tern_random", quickjs.HostFunc(mobile.Random))
	}
	if err == nil {
		_, err = vm.Eval(prelude+call, quickjs.EvalGlobal)
	}
	if err != nil {
		_ = vm.Close()
		return nil, err
	}
	trackRejections(vm)
	if _, err := vm.Eval(wrapOpen+bundle+wrapClose, quickjs.EvalGlobal); err != nil {
		_ = vm.Close()
		return nil, e.scriptError(err)
	}
	if e.jobs(); len(e.reported) > 0 {
		// The bundle's own start failed.
		_ = vm.Close()
		return nil, e.reported[0]
	}
	return e, nil
}

// Call calls app[name] with args and returns its result.
func (e *Engine) Call(name string, args ...any) (string, error) {
	if e.vm == nil {
		return "", errors.New("dev: the engine is closed")
	}
	a := make([]any, 1, 4)
	a[0] = name
	a = append(a, args...)
	e.reported = nil
	r, err := e.vm.Call("__tern_call", a...)
	if err != nil {
		return "", e.scriptError(err)
	}
	e.jobs()
	s, ok := r.(string)
	if !ok {
		return "", fmt.Errorf("dev: app.%s returned %T, not a string", name, r)
	}
	if len(e.reported) > 0 {
		return s, e.reported
	}
	return s, nil
}

// jobs runs the promise jobs and microtasks, as a browser's microtask
// checkpoint does: what throws is reported (mobile.Reported), the rest
// runs. Then the promises rejected that nothing handled are reported, as
// the compiled bundle reports them.
func (e *Engine) jobs() {
	if _, err := e.vm.ExecutePendingJobs(); err != nil {
		e.reported = append(e.reported, e.scriptError(err))
	}
	out, err := e.vm.Call("__tern_unhandled")
	if err != nil {
		e.reported = append(e.reported, e.scriptError(err))
		return
	}
	var reasons [][3]string
	if s, ok := out.(string); ok {
		_ = json.Unmarshal([]byte(s), &reasons)
	}
	for _, r := range reasons {
		e.reported = append(e.reported, mobile.Rejection(e.scriptError(&quickjs.Error{Name: r[0], Message: r[1], Stack: r[2]})))
	}
}

// Bind makes fn the global name, a function the app calls in Go.
func (e *Engine) Bind(name string, fn mobile.HostFunc) error {
	if e.vm == nil {
		return errors.New("dev: the engine is closed")
	}
	return e.vm.RegisterHostFunc(name, quickjs.HostFunc(fn))
}

// Close frees the VM.
func (e *Engine) Close() {
	if e.vm != nil {
		_ = e.vm.Close()
		e.vm = nil
	}
}

var _ mobile.Engine = (*Engine)(nil)

// scriptError turns a QuickJS error into a mobile.ScriptError whose
// stack names the app's sources, through the source map.
func (e *Engine) scriptError(err error) error {
	var qe *quickjs.Error
	if !errors.As(err, &qe) {
		return err
	}
	se := &mobile.ScriptError{Message: qe.Name + ": " + qe.Message}
	if qe.Name == "" {
		se.Message = qe.Message
	}
	var lines []string
	best := 0 // how good se's place is: 2 a component, 1 the app's code
	for _, l := range strings.Split(strings.TrimRight(qe.Stack, "\n"), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		fn, file, line, col, ok := parseFrame(l)
		if ok && fn == "__tern_call" {
			continue // the prelude's, not the app's
		}
		if ok && line == 1 {
			col = max(1, col-len(wrapOpen))
		}
		if ok && e.src != nil {
			if f, ln, c, ok := e.src.Lookup(line, col); ok {
				file, line, col = f, ln, c
				if r := rank(file); r > best {
					best = r
					se.File, se.Line, se.Column = file, line, col
				}
			}
		}
		if ok {
			l = fmt.Sprintf("at %s (%s:%d:%d)", fn, file, line, col)
		}
		lines = append(lines, l)
	}
	if se.Line == 0 && qe.LineNumber > 0 {
		se.File, se.Line, se.Column = qe.FileName, qe.LineNumber, qe.ColumnNumber
		if se.Line == 1 {
			se.Column = max(1, se.Column-len(wrapOpen))
		}
		if e.src != nil {
			if f, ln, c, ok := e.src.Lookup(se.Line, se.Column); ok {
				se.File, se.Line, se.Column = f, ln, c
			}
		}
	}
	// The wrapper's frames (wrapOpen and wrapClose): not the app's.
	if n := len(lines); n >= 2 && lines[n-2] == "at call (native)" && strings.HasPrefix(lines[n-1], "at <eval> (") {
		lines = lines[:n-2]
	}
	se.Stack = strings.Join(lines, "\n")
	return se
}

// rank says how much a source file tells where an error is: a component
// most, then the app's own code; libraries and Tern's runtime not.
func rank(file string) int {
	switch {
	case strings.Contains(file, "node_modules/") || strings.Contains(file, "packages/tern/") || strings.Contains(file, "@ternkit/"):
		return 0
	case strings.HasSuffix(file, ".svelte"):
		return 2
	default:
		return 1
	}
}

// parseFrame reads "at fn (file:line:col)", as QuickJS writes frames.
func parseFrame(l string) (fn, file string, line, col int, ok bool) {
	l = strings.TrimPrefix(l, "at ")
	open := strings.LastIndexByte(l, '(')
	if open < 0 || !strings.HasSuffix(l, ")") {
		return "", "", 0, 0, false
	}
	fn = strings.TrimSpace(l[:open])
	loc := l[open+1 : len(l)-1]
	j := strings.LastIndexByte(loc, ':')
	if j < 0 {
		return "", "", 0, 0, false
	}
	i := strings.LastIndexByte(loc[:j], ':')
	if i < 0 {
		return "", "", 0, 0, false
	}
	if _, err := fmt.Sscanf(loc[i+1:j]+" "+loc[j+1:], "%d %d", &line, &col); err != nil {
		return "", "", 0, 0, false
	}
	return fn, loc[:i], line, col, true
}

// Format describes an error for the error screen and the terminal: the
// message, where it was thrown and the stack (mobile.FormatError).
func Format(err error) string { return mobile.FormatError(err) }
