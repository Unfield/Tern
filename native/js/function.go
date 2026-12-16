package js

// FnInfo is what a function knows about itself: its name, its length (the
// number of declared parameters) and, for compiled functions, its source
// text, which toString returns. Compiled code has one per function in its
// source, shared by every closure made from it.
type FnInfo struct {
	Name   string
	Length int
	// Src, Module, Start and End locate the source text: UTF-16 offsets
	// into one module of Src.
	Src                *Sources
	Module, Start, End int
}

// Source is the function's source text, or "" for a built-in.
func (f *FnInfo) Source() string {
	if f.Src == nil {
		return ""
	}
	u := Units(f.Src.Module(f.Module))
	if f.Start < 0 || f.End > len(u) || f.Start > f.End {
		return ""
	}
	return FromUnits(u[f.Start:f.End])
}

// NewFunction makes a function object.
func (rt *Realm) NewFunction(name string, length int, fn func(this Value, args []Value) Value) *Object {
	return rt.NewFunctionOf(&FnInfo{Name: name, Length: length}, fn)
}

// NewFunctionOf makes a function object described by info.
func (rt *Realm) NewFunctionOf(info *FnInfo, fn func(this Value, args []Value) Value) *Object {
	return &Object{proto: rt.FunctionPrototype, call: fn, Class: "Function", realm: rt, fnLazy: lazyNameLength, fn: info}
}

// NewConstructor makes a function that new can call, with a prototype
// object whose constructor is the function. construct receives the new
// target, for subclasses.
func (rt *Realm) NewConstructor(name string, length int, call func(this Value, args []Value) Value, construct func(args []Value, newTarget *Object) Value, proto *Object) *Object {
	if call == nil {
		call = func(Value, []Value) Value {
			panic(TypeErrorf("Class constructor %s cannot be invoked without 'new'", name))
		}
	}
	f := rt.NewFunction(name, length, call)
	f.mut().construct = construct
	if proto == nil {
		proto = rt.NewPlainObject()
	}
	f.add(prop{key: "prototype", value: proto, writable: true})
	proto.DefineHidden("constructor", f)
	return f
}

// SetConstruct makes an existing function a constructor.
func (o *Object) SetConstruct(fn func(args []Value, newTarget *Object) Value) { o.mut().construct = fn }

// IsConstructor reports whether new can call v.
func IsConstructor(v Value) bool {
	o, ok := v.(*Object)
	return ok && o.constructOf() != nil
}

// Arg returns args[i], or undefined.
func Arg(args []Value, i int) Value {
	if i < len(args) {
		return args[i]
	}
	return Undefined
}

// argStack holds the arguments of the calls in progress. A call copies
// its arguments here and pops them when it returns, so argument lists
// don't each need an allocation: callees that keep their arguments past
// the call (rest parameters, arguments objects, Array.of…) copy them.

// invoke calls a function object with arguments from its realm's stack.
// It has no defer: a panic leaves the call's arguments and depth behind,
// and whoever recovers it unwinds the stack to its Mark (Try does).
func (o *Object) invoke(this Value, args ...Value) Value {
	rt := o.realm
	if rt == nil {
		return o.call(this, append([]Value(nil), args...))
	}
	// push, by hand: Go doesn't inline it here.
	rt.fuel--
	if rt.fuel < 0 || rt.depth >= MaxDepth {
		rt.checkpoint() // panics, or refuels
	}
	rt.depth++
	base := len(rt.argStack)
	st := rt.argStack
	for _, a := range args { //nolint:staticcheck // S1011: append(st, args...) calls memmove, slower for a few arguments
		st = append(st, a)
	}
	rt.argStack = st
	v := o.call(this, st[base:len(st):len(st)])
	rt.leave(base)
	return v
}

// constructArgs calls a constructor with arguments from its realm's stack.
func (o *Object) constructArgs(args []Value, newTarget *Object) Value {
	rt := o.realm
	if rt == nil {
		return o.constructOf()(append([]Value(nil), args...), newTarget)
	}
	base := rt.push(args)
	v := o.constructOf()(rt.argStack[base:len(rt.argStack):len(rt.argStack)], newTarget)
	rt.leave(base)
	return v
}

// push enters a call: it copies the call's arguments to the stack and
// returns where they start. Arguments are few, so a loop beats copy's
// call.
func (rt *Realm) push(args []Value) int {
	rt.fuel--
	if rt.fuel < 0 || rt.depth >= MaxDepth {
		rt.checkpoint()
	}
	rt.depth++
	base := len(rt.argStack)
	st := rt.argStack
	for _, a := range args { //nolint:staticcheck // S1011: append(st, args...) calls memmove, slower for a few arguments
		st = append(st, a)
	}
	rt.argStack = st
	return base
}

// MaxDepth is how deep calls may nest before a RangeError, as engines
// have: Go's stack would otherwise overflow, which ends the process.
const MaxDepth = 10000

// fuelPerCheck is how many calls and loop turns run between two looks at
// the interrupt flag: an atomic load on every call costs more than the
// call's other bookkeeping.
const fuelPerCheck = 1024

// checkpoint stops interrupted code and runaway recursion, and refuels.
func (rt *Realm) checkpoint() {
	rt.fuel = fuelPerCheck
	if rt.interrupted.Load() {
		panic(ErrInterrupted)
	}
	if rt.depth >= MaxDepth {
		panic(RangeErrorf("Maximum call stack size exceeded"))
	}
}

// leave returns from a call: it pops the call's arguments. They stay in
// the stack's array until a call overwrites them, which saves clearing
// them on every return; when the outermost call returns, the stale part
// is cleared, so that it keeps nothing alive between calls from Go.
func (rt *Realm) leave(base int) {
	rt.depth--
	rt.argStack = rt.argStack[:base]
	if base == 0 {
		rt.clearStale()
	}
}

// clearStale clears the arguments of returned calls, up to the first
// empty slot: arguments are never nil, so the rest was never used or is
// cleared already.
func (rt *Realm) clearStale() {
	st := rt.argStack[len(rt.argStack):cap(rt.argStack)]
	for i := range st {
		if st[i] == nil {
			return
		}
		st[i] = nil
	}
}

// A Mark is where a realm's calls stand: Unwind returns to it after a
// panic that left calls without returning. Code that recovers a panic
// from JavaScript and goes on using the realm unwinds to the mark it took
// before (Try does, for catch and finally).
type Mark struct{ depth, sp int }

// Mark returns where the realm's calls stand.
func (rt *Realm) Mark() Mark {
	return Mark{rt.depth - rt.frame.depth, len(rt.argStack) - rt.frame.sp}
}

// Unwind drops the calls a panic left behind since m.
func (rt *Realm) Unwind(m Mark) {
	d, sp := m.depth+rt.frame.depth, m.sp+rt.frame.sp
	if sp > len(rt.argStack) || d > rt.depth {
		return // nothing to drop
	}
	rt.depth = d
	clear(rt.argStack[sp:])
	rt.argStack = rt.argStack[:sp]
}

// Call calls f with a this value.
func Call(f Value, this Value, args ...Value) Value {
	o, ok := f.(*Object)
	if !ok || o.call == nil {
		panic(TypeErrorf("%s is not a function", describeForError(f)))
	}
	return o.invoke(this, args...)
}

// CallMethod is obj[key](...args), with obj as this.
func (rt *Realm) CallMethod(obj Value, key PropKey, args ...Value) Value {
	f := rt.Get(obj, key)
	o, ok := f.(*Object)
	if !ok || o.call == nil {
		panic(TypeErrorf("%s.%s is not a function", describeForError(obj), keyName(key)))
	}
	return o.invoke(obj, args...)
}

// Construct is the new operator.
func Construct(f Value, args ...Value) Value {
	o, ok := f.(*Object)
	if !ok || o.constructOf() == nil {
		panic(TypeErrorf("%s is not a constructor", describeForError(f)))
	}
	return o.constructArgs(args, o)
}

// ConstructWith is construct with an explicit new target, for super(...).
func ConstructWith(f Value, newTarget *Object, args ...Value) Value {
	o, ok := f.(*Object)
	if !ok || o.constructOf() == nil {
		panic(TypeErrorf("Super constructor %s is not a constructor", describeForError(f)))
	}
	return o.constructArgs(args, newTarget)
}

// OrdinaryCreateFromConstructor makes the object a constructor builds: its
// prototype is newTarget.prototype, or fallback.
func OrdinaryCreateFromConstructor(newTarget *Object, fallback *Object) *Object {
	if p, ok := newTarget.Get("prototype").(*Object); ok {
		return NewObject(p)
	}
	return NewObject(fallback)
}

func describeForError(v Value) string {
	switch x := v.(type) {
	case undefinedType:
		return "undefined"
	case nullType:
		return "null"
	case string:
		return `"` + x + `"`
	case *Object:
		if x.call != nil {
			if n, ok := x.GetOwn("name"); ok {
				if s, ok := n.(string); ok && s != "" {
					return s
				}
			}
			return "function"
		}
		if x.array != nil {
			return "array"
		}
		return "object"
	case *Symbol:
		return "Symbol(" + x.Description + ")"
	}
	return ToString(v)
}

// Enter is what a call does before a direct call's body runs (see
// internal/native): the depth and interrupt checks, without arguments.
func (rt *Realm) Enter() {
	rt.fuel--
	if rt.fuel < 0 || rt.depth >= MaxDepth {
		rt.checkpoint()
	}
	rt.depth++
}

// Exit is what a direct call does after its body returns.
func (rt *Realm) Exit() { rt.depth-- }
