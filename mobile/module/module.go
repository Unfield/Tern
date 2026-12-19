// Package module is how a Tern Native app gets code of its own for what
// neither the web nor @ternkit/tern/device covers (experimental; see
// docs/native/modules.md, and ADR 0035, milestone 3).
//
// A native module is a Go package, like a kit plugin: its logic is Go,
// written once, and a thin layer of Swift and Java (the glue) calls the
// platform's API where Go can't. The package declares a Module:
//
//	package battery
//
//	import "github.com/Unfield/Tern/mobile/module"
//
//	type State struct {
//		Level    float64 `json:"level"`
//		Charging bool    `json:"charging"`
//	}
//
//	var Module = &module.Module{
//		Name:    "battery",
//		IOS:     module.IOS{Class: "BatteryModule"},
//		Android: module.Android{Class: "land.tern.example.BatteryModule"},
//		Setup: func(s *module.Setup) {
//			s.Func("state", func(c *module.Ctx) (State, error) {
//				var st State
//				err := c.NativeInto(&st, "state")
//				return st, err
//			})
//			s.Event("change", State{})
//		},
//	}
//
// The app lists the package in tern.json (mobile.modules); tern native
// build and dev compile it into the app with its Swift (the package's ios/
// folder) and Java (android/). Svelte calls it through
// @ternkit/tern/device:
//
//	const battery = nativeModule('battery');
//	const { level } = await battery.state();
//	const off = battery.on('change', (s) => (level = s.level));
//
// Functions take and return values encoding/json handles; they run on a
// goroutine of their own, and JavaScript gets a promise. The glue answers
// calls the Go side makes (Ctx.Native) and may emit events.
package module

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Module is a native module's manifest and setup.
type Module struct {
	// Name is the module's name in JavaScript: nativeModule(Name). It is
	// an identifier, such as "battery" or "secureStorage".
	Name string
	// Permissions are what the module's functions ask the user for. Each
	// becomes a key of tern.json's mobile.permissions, where an app can
	// change the reason or leave it out (false), as for "location".
	Permissions []Permission
	// IOS and Android are the module's platform glue and what the app's
	// Info.plist and manifest need for it.
	IOS     IOS
	Android Android
	// Setup registers the module's functions and events. It runs once per
	// process, when the module is registered.
	Setup func(s *Setup)
}

// Permission is a permission a module needs.
type Permission struct {
	// Name is the key in tern.json's mobile.permissions, such as "faceId".
	Name string
	// Reason is the default reason iOS shows in its prompt.
	Reason string
	// IOS is the Info.plist key of the reason, such as
	// NSFaceIDUsageDescription; "" for none.
	IOS string
	// Android are the manifest's permissions, such as
	// android.permission.USE_BIOMETRIC.
	Android []string
}

// IOS is a module's iOS side.
type IOS struct {
	// Class is the glue's Swift class, which conforms to TernModule, in
	// the package's ios/ folder; "" for a module without Swift.
	Class string
	// Info are entries the app's Info.plist needs, as JSON values.
	Info map[string]any
	// PrivacyAPIs are the required-reason APIs the glue uses, for the
	// app's privacy manifest (PrivacyInfo.xcprivacy): a category, such
	// as NSPrivacyAccessedAPICategoryDiskSpace, to Apple's reason codes
	// for it, such as E174.1. The App Store rejects apps that use these
	// APIs without declaring them.
	PrivacyAPIs map[string][]string `json:",omitempty"`
	// Frameworks are prebuilt .xcframeworks the glue uses: the app links
	// each, and embeds and signs those with a dynamic library. The glue
	// imports a framework's module (its module map or Swift module).
	Frameworks []Binary `json:",omitempty"`
}

// Binary is a prebuilt library a module ships or names: an iOS
// .xcframework, or an Android .aar or .jar. Give Path, or URL and SHA256.
type Binary struct {
	// Path is the library's file (.aar, .jar) or folder (.xcframework),
	// relative to the module's package directory, with forward slashes,
	// such as "frameworks/Fixture.xcframework".
	Path string `json:",omitempty"`
	// URL is where tern native downloads the library from, once, into the
	// user's cache: an .aar or .jar, or for iOS a .zip that holds one
	// .xcframework at its top level (and the Swift files). SHA256 is the
	// file's SHA-256, in hex: a download that doesn't match is an error.
	URL    string `json:",omitempty"`
	SHA256 string `json:",omitempty"`
	// Swift are Swift files compiled into the app with an .xcframework,
	// relative to the folder the .xcframework is in (or the root of the
	// .zip): the bindings a generator such as UniFFI writes next to the
	// library, which import its C module.
	Swift []string `json:",omitempty"`
}

// Android is a module's Android side.
type Android struct {
	// Class is the glue's Java class (with its package), which implements
	// land.tern.host.TernModule, in the package's android/ folder; "" for
	// a module without Java.
	Class string
	// Permissions are permissions the module always declares, such as
	// normal ones granted at install.
	Permissions []string
	// Manifest are XML elements for the manifest, Application for its
	// <application> element.
	Manifest, Application []string
	// Libraries are prebuilt .aar and .jar libraries the glue uses: their
	// classes are compiled against and dexed into the app, and an .aar's
	// native libraries (jni/<abi>/*.so), resources, assets and manifest
	// entries go into it.
	Libraries []Binary `json:",omitempty"`
}

// Check reports what is wrong with b's form (not whether its file is
// there): a relative Path with one of exts, or an https URL with a
// SHA-256, and relative Swift files.
func (b Binary) Check(exts ...string) error {
	switch {
	case b.Path != "" && b.URL != "":
		return fmt.Errorf("give a path or a URL, not both")
	case b.Path == "" && b.URL == "":
		return fmt.Errorf("give the library's path, or its URL and SHA-256")
	case b.Path != "":
		if err := relPath(b.Path); err != nil {
			return fmt.Errorf("path %q: %w", b.Path, err)
		}
		ok := false
		for _, e := range exts {
			ok = ok || strings.HasSuffix(strings.ToLower(strings.TrimSuffix(b.Path, "/")), e)
		}
		if !ok {
			return fmt.Errorf("path %q: give a %s", b.Path, strings.Join(exts, " or "))
		}
		if b.SHA256 != "" {
			return fmt.Errorf("a SHA-256 pins a URL's download; a path is used as it is")
		}
	default:
		if !strings.HasPrefix(b.URL, "https://") || strings.ContainsAny(b.URL, " \t\n") {
			return fmt.Errorf("URL %q: give an https URL", b.URL)
		}
		if !sha256Re.MatchString(b.SHA256) {
			return fmt.Errorf("URL %s: give the file's SHA-256, 64 hex digits (shasum -a 256 FILE)", b.URL)
		}
	}
	for _, s := range b.Swift {
		if err := relPath(s); err != nil || !strings.HasSuffix(s, ".swift") {
			return fmt.Errorf("the Swift file %q: give a .swift file relative to the folder the .xcframework is in", s)
		}
	}
	return nil
}

var sha256Re = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// relPath checks a relative, slash-separated path.
func relPath(p string) error {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.Contains(p, ":") {
		return fmt.Errorf("give a path relative to the package, with forward slashes")
	}
	return nil
}

// Error is an error a module function returns that JavaScript sees as a
// DOMException-like error with Name, such as NotFoundError. Errors the
// glue answers with come back as *Error.
type Error struct {
	Name    string `json:"error"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e.Message == "" {
		return e.Name
	}
	return e.Name + ": " + e.Message
}

// Errorf returns an *Error named name.
func Errorf(name, format string, args ...any) *Error {
	return &Error{Name: name, Message: fmt.Sprintf(format, args...)}
}

// Host is what a module's calls reach outside Go: the app's runtime in
// package mobile, or a test's.
type Host interface {
	// Native calls method of the module's glue with args and waits for its
	// answer (JSON) or ctx.
	Native(ctx context.Context, module, method string, args []any) (json.RawMessage, error)
	// Emit sends an event to the app's listeners.
	Emit(module, event string, value any)
	// DataDir is a directory only the app reads ("" if none).
	DataDir() string
}

// Ctx is a call's context: it ends when the app does (a reload in tern
// native dev, the app quitting), and it reaches the platform glue.
type Ctx struct {
	context.Context
	module string
	host   Host
}

// NewCtx returns a context for calls of module m through host, for
// tests and hosts.
func NewCtx(ctx context.Context, m string, host Host) *Ctx {
	return &Ctx{Context: ctx, module: m, host: host}
}

// Module returns the module's name.
func (c *Ctx) Module() string { return c.module }

// Native calls method of the module's glue (Swift on iOS, Java on Android)
// with args, which encode as JSON, and waits for its answer. A module
// without glue on the platform gets a NotSupportedError.
func (c *Ctx) Native(method string, args ...any) (json.RawMessage, error) {
	if args == nil {
		args = []any{}
	}
	return c.host.Native(c, c.module, method, args)
}

// NativeInto is Native that decodes the answer into out.
func (c *Ctx) NativeInto(out any, method string, args ...any) error {
	raw, err := c.Native(method, args...)
	if err != nil {
		return err
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// Emit sends event to the app's listeners (nativeModule(name).on), with
// value encoded as JSON. Any goroutine may emit.
func (c *Ctx) Emit(event string, value any) { c.host.Emit(c.module, event, value) }

// DataDir is a directory only the app reads, for files a module keeps;
// "" when the app has none (a test).
func (c *Ctx) DataDir() string { return c.host.DataDir() }

// Setup is how a module registers its functions and events.
type Setup struct {
	funcs    map[string]*function
	order    []string
	events   map[string]reflect.Type
	listen   func(c *Ctx, event string, on bool)
	handlers map[string]func(c *Ctx, value json.RawMessage)
	err      error
}

type function struct {
	name   string
	fn     reflect.Value
	ctx    bool // its first parameter is *Ctx
	params []reflect.Type
	result reflect.Type // nil: none
	errs   bool         // its last result is error
}

var (
	ctxType   = reflect.TypeOf((*Ctx)(nil))
	errorType = reflect.TypeOf((*error)(nil)).Elem()
	identRe   = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)
)

// Func registers fn as the module's function name. fn is a Go function
// that takes an optional *Ctx and then the JavaScript arguments, and
// returns a value, an error, or both:
//
//	func(c *module.Ctx, key string) (string, error)
//	func(a, b float64) float64
//	func(c *module.Ctx) error
//
// Arguments and results are anything encoding/json handles, structs too;
// tern native writes their TypeScript types.
func (s *Setup) Func(name string, fn any) {
	if s.err != nil {
		return
	}
	if !identRe.MatchString(name) || name == "on" {
		s.err = fmt.Errorf("function %q: use an identifier other than on", name)
		return
	}
	if _, dup := s.funcs[name]; dup {
		s.err = fmt.Errorf("function %q: registered twice", name)
		return
	}
	v := reflect.ValueOf(fn)
	t := v.Type()
	if t.Kind() != reflect.Func || t.IsVariadic() {
		s.err = fmt.Errorf("function %q: %s is not a function without variadic arguments", name, t)
		return
	}
	f := &function{name: name, fn: v}
	for i := range t.NumIn() {
		in := t.In(i)
		if in == ctxType {
			if i != 0 {
				s.err = fmt.Errorf("function %q: *module.Ctx must be the first parameter", name)
				return
			}
			f.ctx = true
			continue
		}
		if err := encodable(in); err != nil {
			s.err = fmt.Errorf("function %q: parameter %d: %w", name, i, err)
			return
		}
		f.params = append(f.params, in)
	}
	switch t.NumOut() {
	case 0:
	case 1:
		if t.Out(0) == errorType {
			f.errs = true
		} else {
			f.result = t.Out(0)
		}
	case 2:
		if t.Out(1) != errorType {
			s.err = fmt.Errorf("function %q: a second result must be an error", name)
			return
		}
		f.result, f.errs = t.Out(0), true
	default:
		s.err = fmt.Errorf("function %q: return a value, an error, or both", name)
		return
	}
	if f.result != nil {
		if err := encodable(f.result); err != nil {
			s.err = fmt.Errorf("function %q: result: %w", name, err)
			return
		}
	}
	s.funcs[name] = f
	s.order = append(s.order, name)
}

// Event declares an event the module emits, with an example of its value
// (nil for none) for its TypeScript type.
func (s *Setup) Event(name string, value any) {
	if s.err != nil {
		return
	}
	if name == "" {
		s.err = errors.New("an event needs a name")
		return
	}
	var t reflect.Type
	if value != nil {
		t = reflect.TypeOf(value)
		if err := encodable(t); err != nil {
			s.err = fmt.Errorf("event %q: %w", name, err)
			return
		}
	}
	s.events[name] = t
}

// OnListen sets what runs when the app starts (on) or stops listening to
// an event: the first listener came, or the last went. The glue hears it
// too (TernModule's listen). Use it to start work only while someone
// listens.
func (s *Setup) OnListen(fn func(c *Ctx, event string, on bool)) { s.listen = fn }

// Handle makes fn receive the glue's event instead of JavaScript: fn may
// turn the platform's value into the module's and Emit it, so that the
// logic stays in Go.
func (s *Setup) Handle(event string, fn func(c *Ctx, value json.RawMessage)) {
	if s.err == nil && event == "" {
		s.err = errors.New("Handle needs an event's name")
		return
	}
	s.handlers[event] = fn
}

// encodable reports whether encoding/json can handle t.
func encodable(t reflect.Type) error {
	switch t.Kind() {
	case reflect.Func, reflect.Chan, reflect.Complex64, reflect.Complex128, reflect.UnsafePointer:
		return fmt.Errorf("%s doesn't encode as JSON", t)
	}
	return nil
}

// Registered is a module whose Setup ran.
type Registered struct {
	*Module
	setup *Setup
}

var (
	mu       sync.Mutex
	registry = map[string]*Registered{}
)

// Register adds m to the process's modules, running its Setup. An app's
// generated package registers the modules tern.json lists; tests register
// their own. Registering a module again by the same value does nothing.
func Register(m *Module) error {
	r, err := prepare(m)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	if old := registry[m.Name]; old != nil {
		if old.Module == m {
			return nil
		}
		return fmt.Errorf("native module %q: registered twice, by different packages", m.Name)
	}
	registry[m.Name] = r
	return nil
}

// MustRegister is Register that panics on an error.
func MustRegister(m *Module) {
	if err := Register(m); err != nil {
		panic(err)
	}
}

// Unregister removes the module named name, for tests.
func Unregister(name string) {
	mu.Lock()
	delete(registry, name)
	mu.Unlock()
}

// Lookup returns the registered module named name.
func Lookup(name string) *Registered {
	mu.Lock()
	defer mu.Unlock()
	return registry[name]
}

// prepare checks m and runs its Setup.
func prepare(m *Module) (*Registered, error) {
	if m == nil {
		return nil, errors.New("native module: nil")
	}
	if !identRe.MatchString(m.Name) {
		return nil, fmt.Errorf("native module %q: its Name must be an identifier, such as battery", m.Name)
	}
	s := &Setup{funcs: map[string]*function{}, events: map[string]reflect.Type{}, handlers: map[string]func(*Ctx, json.RawMessage){}}
	if m.Setup != nil {
		m.Setup(s)
	}
	if s.err != nil {
		return nil, fmt.Errorf("native module %s: %w", m.Name, s.err)
	}
	for i, b := range m.IOS.Frameworks {
		if err := b.Check(".xcframework"); err != nil {
			return nil, fmt.Errorf("native module %s: IOS.Frameworks[%d]: %w", m.Name, i, err)
		}
	}
	for i, b := range m.Android.Libraries {
		if err := b.Check(".aar", ".jar"); err != nil {
			return nil, fmt.Errorf("native module %s: Android.Libraries[%d]: %w", m.Name, i, err)
		}
		if len(b.Swift) > 0 {
			return nil, fmt.Errorf("native module %s: Android.Libraries[%d]: Swift is for iOS frameworks", m.Name, i)
		}
	}
	seen := map[string]bool{}
	for _, p := range m.Permissions {
		if !identRe.MatchString(p.Name) || seen[p.Name] {
			return nil, fmt.Errorf("native module %s: permission %q: give each a distinct identifier as its Name", m.Name, p.Name)
		}
		seen[p.Name] = true
	}
	return &Registered{Module: m, setup: s}, nil
}

// Has reports whether the module has function name. Internal: for the
// app's runtime (docs/native/api.md).
func (r *Registered) Has(name string) bool { return r.setup.funcs[name] != nil }

// Call runs function name with args, a JSON array, and returns its
// result as JSON (nil for a function without one).
func (r *Registered) Call(c *Ctx, name string, args json.RawMessage) (out json.RawMessage, err error) {
	f := r.setup.funcs[name]
	if f == nil {
		return nil, Errorf("NotSupportedError", "%s.%s is not a function", r.Name, name)
	}
	var raw []json.RawMessage
	if len(args) > 0 {
		if err := json.Unmarshal(args, &raw); err != nil {
			return nil, Errorf("TypeError", "%s.%s: arguments: %v", r.Name, name, err)
		}
	}
	if len(raw) > len(f.params) {
		return nil, Errorf("TypeError", "%s.%s takes %d arguments, not %d", r.Name, name, len(f.params), len(raw))
	}
	in := make([]reflect.Value, 0, len(f.params)+1)
	if f.ctx {
		in = append(in, reflect.ValueOf(c))
	}
	for i, t := range f.params {
		v := reflect.New(t)
		if i < len(raw) && string(raw[i]) != "null" {
			if err := json.Unmarshal(raw[i], v.Interface()); err != nil {
				return nil, Errorf("TypeError", "%s.%s: argument %d: %v", r.Name, name, i+1, err)
			}
		}
		in = append(in, v.Elem())
	}
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("%s.%s panicked: %v", r.Name, name, p)
		}
	}()
	res := f.fn.Call(in)
	if f.errs {
		if e := res[len(res)-1]; !e.IsNil() {
			return nil, e.Interface().(error)
		}
	}
	if f.result == nil {
		return nil, nil
	}
	b, err := json.Marshal(res[0].Interface())
	if err != nil {
		return nil, fmt.Errorf("%s.%s: result: %w", r.Name, name, err)
	}
	return b, nil
}

// Listen tells the module that the app started (on) or stopped listening
// to event. Internal: for the app's runtime.
func (r *Registered) Listen(c *Ctx, event string, on bool) {
	if r.setup.listen != nil {
		r.setup.listen(c, event, on)
	}
}

// Handles reports whether the module handles the glue's event in Go.
// Internal: for the app's runtime.
func (r *Registered) Handles(event string) bool { return r.setup.handlers[event] != nil }

// Handle runs the module's handler of the glue's event.
func (r *Registered) Handle(c *Ctx, event string, value json.RawMessage) {
	if h := r.setup.handlers[event]; h != nil {
		h(c, value)
	}
}

// Describe is what tern native needs of a module at build time: the
// manifest, and its functions and events with their TypeScript types.
// Internal, as are DescFunc, DescEvent, DescribeModule and TSType: tern
// native's build uses them, and they may change in any release
// (docs/native/api.md).
type Describe struct {
	Name        string       `json:"name"`
	Permissions []Permission `json:"permissions,omitempty"`
	IOS         IOS          `json:"ios"`
	Android     Android      `json:"android"`
	Funcs       []DescFunc   `json:"funcs,omitempty"`
	Events      []DescEvent  `json:"events,omitempty"`
}

// DescFunc is a function's TypeScript signature.
type DescFunc struct {
	Name   string   `json:"name"`
	Params []string `json:"params,omitempty"`
	Result string   `json:"result"`
}

// DescEvent is an event's TypeScript value type.
type DescEvent struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// DescribeModule describes m, running its Setup.
func DescribeModule(m *Module) (Describe, error) {
	r, err := prepare(m)
	if err != nil {
		return Describe{}, err
	}
	d := Describe{Name: m.Name, Permissions: m.Permissions, IOS: m.IOS, Android: m.Android}
	for _, name := range r.setup.order {
		f := r.setup.funcs[name]
		df := DescFunc{Name: name, Result: "void"}
		for _, p := range f.params {
			df.Params = append(df.Params, TSType(p))
		}
		if f.result != nil {
			df.Result = TSType(f.result)
		}
		d.Funcs = append(d.Funcs, df)
	}
	names := make([]string, 0, len(r.setup.events))
	for n := range r.setup.events {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t := "void"
		if et := r.setup.events[n]; et != nil {
			t = TSType(et)
		}
		d.Events = append(d.Events, DescEvent{Name: n, Type: t})
	}
	return d, nil
}

var rawType = reflect.TypeOf(json.RawMessage(nil))

// TSType is the TypeScript type of t's JSON encoding.
func TSType(t reflect.Type) string { return tsType(t, map[reflect.Type]bool{}) }

func tsType(t reflect.Type, seen map[reflect.Type]bool) string {
	if t == rawType {
		return "unknown"
	}
	if t.Implements(reflect.TypeOf((*json.Marshaler)(nil)).Elem()) || reflect.PointerTo(t).Implements(reflect.TypeOf((*json.Marshaler)(nil)).Elem()) {
		if t.PkgPath() == "time" && t.Name() == "Time" {
			return "string"
		}
		return "unknown"
	}
	switch t.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Pointer:
		return tsType(t.Elem(), seen) + " | null"
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return "string" // base64
		}
		fallthrough
	case reflect.Array:
		e := tsType(t.Elem(), seen)
		if strings.ContainsAny(e, " |") {
			e = "(" + e + ")"
		}
		return e + "[]"
	case reflect.Map:
		return "Record<string, " + tsType(t.Elem(), seen) + ">"
	case reflect.Interface:
		return "unknown"
	case reflect.Struct:
		if seen[t] {
			return "unknown" // recursive
		}
		seen[t] = true
		defer delete(seen, t)
		var fields []string
		structFields(t, seen, &fields)
		if len(fields) == 0 {
			return "{}"
		}
		return "{ " + strings.Join(fields, "; ") + " }"
	}
	return "unknown"
}

func structFields(t reflect.Type, seen map[reflect.Type]bool, out *[]string) {
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				structFields(ft, seen, out)
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		if !identRe.MatchString(name) {
			b, _ := json.Marshal(name)
			name = string(b)
		}
		typ := tsType(f.Type, seen)
		if strings.Contains(opts, "string") {
			typ = "string"
		}
		opt := ""
		if strings.Contains(opts, "omitempty") || strings.Contains(opts, "omitzero") {
			opt = "?"
		}
		*out = append(*out, name+opt+": "+typ)
	}
}
