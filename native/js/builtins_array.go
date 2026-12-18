package js

import (
	"math"
	"slices"
	"strings"
	"unsafe"
)

// NewArray makes an array holding elems (which it keeps).
func (rt *Realm) NewArray(elems []Value) *Object {
	if elems == nil {
		elems = []Value{}
	}
	// One allocation for the object and its elements' slice header.
	x := &arrayObject{o: Object{proto: rt.ArrayPrototype, Class: "Array"}, elems: elems}
	x.o.array = &x.elems
	return &x.o
}

type arrayObject struct {
	o     Object
	elems []Value
}

// IsArray is Array.isArray.
func IsArray(v Value) bool {
	o, ok := v.(*Object)
	return ok && o.array != nil
}

// search is indexOf: the first index from from on whose element is ===
// x, or -1. Svelte's runtime searches its arrays of signals and effects
// for an object on every dependency it tracks, so an object is compared
// by pointer, without StrictEquals' type switch for each element.
func search(a []Value, from int, x Value) int {
	switch v := x.(type) {
	case *Object:
		return searchWords(a, from, x)
	case string:
		for i := from; i < len(a); i++ {
			if s, ok := a[i].(string); ok && s == v {
				return i
			}
		}
	case float64:
		for i := from; i < len(a); i++ {
			if f, ok := a[i].(float64); ok && f == v {
				return i
			}
		}
	default:
		for i := from; i < len(a); i++ {
			if StrictEquals(a[i], x) {
				return i
			}
		}
	}
	return -1
}

// searchWords is search for a pointer (an *Object): equal values have
// the same two words, so it compares those, eight elements' pointers a
// step, without a type switch. Svelte's dependency tracking searches arrays of a
// thousand signals for each of a thousand (includes in its loops over
// a reaction's dependencies), which makes this the hot loop of a list
// update.
func searchWords(a []Value, from int, x Value) int {
	if from >= len(a) {
		return -1
	}
	w := unsafe.Slice((*eface)(unsafe.Pointer(unsafe.SliceData(a))), len(a))
	v := *(*eface)(unsafe.Pointer(&x))
	d := v.data
	i := from
	for ; i+8 <= len(w); i += 8 {
		q := w[i : i+8 : i+8]
		if q[0].data == d || q[1].data == d || q[2].data == d || q[3].data == d || q[4].data == d || q[5].data == d || q[6].data == d || q[7].data == d {
			break
		}
	}
	for ; i < len(w); i++ {
		if w[i].data == v.data && w[i].typ == v.typ {
			return i
		}
	}
	return -1
}

// spreadable is IsConcatSpreadable: Symbol.isConcatSpreadable if the
// value sets it, else whether it is an array (a Proxy of one too).
func spreadable(v Value) bool {
	o, ok := v.(*Object)
	if !ok {
		return false
	}
	if s := o.Get(symbolIsConcatSpreadable); s != Undefined {
		return Truthy(s)
	}
	return isArray(v)
}

// isArray is IsArray as Array.isArray sees it: a Proxy of an array is an
// array too (the spec's IsArray), as Svelte's $state arrays are.
func isArray(v Value) bool {
	for {
		o, ok := v.(*Object)
		if !ok {
			return false
		}
		if o.array != nil {
			return true
		}
		p := o.proxyOf()
		if p == nil {
			return false
		}
		p.live()
		v = p.target
	}
}

// Elems returns an array's elements, which the caller may read but not keep.
func (o *Object) Elems() []Value {
	if o.array == nil {
		return nil
	}
	if o.holes {
		out := make([]Value, len(*o.array))
		for i, v := range *o.array {
			out[i] = unhole(v)
		}
		return out
	}
	return *o.array
}

// Push appends to an array.
func (o *Object) Push(v ...Value) { *o.array = append(*o.array, v...) }

// elems reads an array or array-like as a slice, for the generic methods.
func (rt *Realm) elems(this Value) []Value {
	o := rt.ToObject(this)
	if o.array != nil {
		if o.holes {
			out := make([]Value, len(*o.array))
			for i, v := range *o.array {
				out[i] = unhole(v)
			}
			return out
		}
		return *o.array
	}
	return ListFromArrayLike(o)
}

// rawElems is elems with holes kept, for the methods that skip missing
// elements.
func (rt *Realm) rawElems(this Value) []Value {
	o := rt.ToObject(this)
	if o.array != nil {
		return *o.array
	}
	return ListFromArrayLike(o)
}

// newHoley makes an array whose elements may include holes.
func (rt *Realm) newHoley(elems []Value) *Object {
	a := rt.NewArray(elems)
	for _, v := range elems {
		if v == hole {
			a.holes = true
			break
		}
	}
	return a
}

// NewArrayWithHoles makes an array literal with elisions, like [1, , 3]:
// Hole marks each missing element.
func (rt *Realm) NewArrayWithHoles(elems []Value) *Object { return rt.newHoley(elems) }

// Hole is the element of an elision in an array literal.
var Hole = hole

func callback(args []Value, name string) *Object {
	f, ok := Arg(args, 0).(*Object)
	if !ok || f.call == nil {
		panic(TypeErrorf("%s: %s is not a function", name, describeForError(Arg(args, 0))))
	}
	return f
}

func relIndex(v Value, length int, def int) int {
	if v == Undefined {
		return def
	}
	n := ToIntegerOrInfinity(v)
	if n < 0 {
		n += float64(length)
		if n < 0 {
			return 0
		}
		return int(n)
	}
	if n > float64(length) {
		return length
	}
	return int(n)
}

func (rt *Realm) setupArray() {
	rt.ArrayCtor = rt.NewConstructor("Array", 1, nil, func(args []Value, nt *Object) Value {
		a := rt.newArrayFor(args)
		if nt != nil && nt != rt.ArrayCtor {
			// A subclass's instance: its prototype is the subclass's.
			if p, ok := nt.Get("prototype").(*Object); ok {
				a.proto = p
			}
		}
		return a
	}, rt.ArrayPrototype)
	rt.ArrayCtor.call = func(_ Value, args []Value) Value { return rt.ArrayCtor.constructOf()(args, rt.ArrayCtor) }
	rt.ArrayPrototype.array = &[]Value{}
	rt.method(rt.ArrayCtor, "isArray", 1, func(_ Value, args []Value) Value { return isArray(Arg(args, 0)) })
	rt.method(rt.ArrayCtor, "of", 0, func(_ Value, args []Value) Value { return rt.NewArray(append([]Value(nil), args...)) })
	rt.method(rt.ArrayCtor, "from", 1, func(_ Value, args []Value) Value {
		src := Arg(args, 0)
		var mapFn *Object
		if f, ok := Arg(args, 1).(*Object); ok && f.call != nil {
			mapFn = f
		} else if Arg(args, 1) != Undefined {
			panic(TypeErrorf("%s is not a function", describeForError(Arg(args, 1))))
		}
		var out []Value
		if IsNullish(src) {
			panic(TypeErrorf("%s is not iterable", ToString(src)))
		}
		if _, iterable := rt.iteratorFor(src); iterable {
			rt.ForOf(src, func(v Value) bool { out = append(out, v); return true })
		} else {
			o := rt.ToObject(src)
			n := int(ToIntegerOrInfinity(o.Get("length")))
			out = make([]Value, n)
			for i := range out {
				out[i] = o.Get(indexKey(i))
			}
		}
		if mapFn != nil {
			for i, v := range out {
				out[i] = mapFn.invoke(Arg(args, 2), v, float64(i))
			}
		}
		return rt.NewArray(out)
	})

	p := rt.ArrayPrototype
	rt.method(p, "at", 1, func(this Value, args []Value) Value {
		a := rt.elems(this)
		i := int(ToIntegerOrInfinity(Arg(args, 0)))
		if i < 0 {
			i += len(a)
		}
		if i < 0 || i >= len(a) {
			return Undefined
		}
		return a[i]
	})
	rt.method(p, "concat", 1, func(this Value, args []Value) Value {
		var out []Value
		for _, a := range append([]Value{rt.ToObject(this)}, args...) {
			switch {
			case !spreadable(a):
				out = append(out, a)
			case IsArray(a):
				out = append(out, *a.(*Object).array...)
			default:
				out = append(out, rt.rawElems(a)...)
			}
		}
		return rt.newHoley(out)
	})
	// skipping is for the methods that skip missing elements: their
	// callbacks never see a hole.
	skipping := func(name string, fn func(f *Object, thisArg Value, a []Value, arr Value) Value) {
		rt.method(p, name, 1, func(this Value, args []Value) Value {
			return fn(callback(args, name), Arg(args, 1), rt.rawElems(this), this)
		})
	}
	rt.method(p, "every", 1, func(this Value, args []Value) Value {
		f := callback(args, "every")
		if o, ok := genericOf(this); ok {
			return genericSome(o, f, Arg(args, 1), false)
		}
		a, t, arr := rt.rawElems(this), Arg(args, 1), this
		for i := 0; i < len(a); i++ {
			if a[i] == hole {
				continue
			}
			if !Truthy(f.invoke(t, a[i], float64(i), arr)) {
				return false
			}
		}
		return true
	})
	rt.method(p, "some", 1, func(this Value, args []Value) Value {
		f := callback(args, "some")
		if o, ok := genericOf(this); ok {
			return genericSome(o, f, Arg(args, 1), true)
		}
		a, t, arr := rt.rawElems(this), Arg(args, 1), this
		for i := 0; i < len(a); i++ {
			if a[i] == hole {
				continue
			}
			if Truthy(f.invoke(t, a[i], float64(i), arr)) {
				return true
			}
		}
		return false
	})
	skipping("filter", func(f *Object, t Value, a []Value, arr Value) Value {
		var out []Value
		for i := 0; i < len(a); i++ {
			v := a[i]
			if v == hole {
				continue
			}
			if Truthy(f.invoke(t, v, float64(i), arr)) {
				out = append(out, v)
			}
		}
		return rt.NewArray(out)
	})
	skipping("map", func(f *Object, t Value, a []Value, arr Value) Value {
		out := make([]Value, len(a))
		for i := 0; i < len(a); i++ {
			if a[i] == hole {
				out[i] = hole // map keeps the holes
				continue
			}
			out[i] = f.invoke(t, a[i], float64(i), arr)
		}
		return rt.newHoley(out)
	})
	skipping("forEach", func(f *Object, t Value, a []Value, arr Value) Value {
		for i := 0; i < len(a); i++ {
			if a[i] != hole {
				f.invoke(t, a[i], float64(i), arr)
			}
		}
		return Undefined
	})
	rt.method(p, "find", 1, func(this Value, args []Value) Value {
		f := callback(args, "find")
		if o, ok := genericOf(this); ok {
			return genericFind(o, f, Arg(args, 1), false, false)
		}
		a, t, arr := rt.elems(this), Arg(args, 1), this
		for i := 0; i < len(a); i++ {
			if Truthy(f.invoke(t, a[i], float64(i), arr)) {
				return a[i]
			}
		}
		return Undefined
	})
	rt.method(p, "findIndex", 1, func(this Value, args []Value) Value {
		f := callback(args, "findIndex")
		if o, ok := genericOf(this); ok {
			return genericFind(o, f, Arg(args, 1), false, true)
		}
		a, t, arr := rt.elems(this), Arg(args, 1), this
		for i := 0; i < len(a); i++ {
			if Truthy(f.invoke(t, a[i], float64(i), arr)) {
				return Box(float64(i))
			}
		}
		return -1.0
	})
	rt.method(p, "findLast", 1, func(this Value, args []Value) Value {
		f := callback(args, "findLast")
		if o, ok := genericOf(this); ok {
			return genericFind(o, f, Arg(args, 1), true, false)
		}
		a, t, arr := rt.elems(this), Arg(args, 1), this
		for i := len(a) - 1; i >= 0; i-- {
			if Truthy(f.invoke(t, a[i], float64(i), arr)) {
				return a[i]
			}
		}
		return Undefined
	})
	rt.method(p, "findLastIndex", 1, func(this Value, args []Value) Value {
		f := callback(args, "findLastIndex")
		if o, ok := genericOf(this); ok {
			return genericFind(o, f, Arg(args, 1), true, true)
		}
		a, t, arr := rt.elems(this), Arg(args, 1), this
		for i := len(a) - 1; i >= 0; i-- {
			if Truthy(f.invoke(t, a[i], float64(i), arr)) {
				return Box(float64(i))
			}
		}
		return -1.0
	})
	skipping("flatMap", func(f *Object, t Value, a []Value, arr Value) Value {
		var out []Value
		for i := 0; i < len(a); i++ {
			if a[i] == hole {
				continue
			}
			r := f.invoke(t, a[i], float64(i), arr)
			if isArray(r) {
				out = append(out, rt.elems(r)...)
			} else {
				out = append(out, r)
			}
		}
		return rt.NewArray(out)
	})
	reduce := func(name string, right bool) {
		rt.method(p, name, 1, func(this Value, args []Value) Value {
			f := callback(args, name)
			a := rt.rawElems(this)
			i, end, step := 0, len(a), 1
			if right {
				i, end, step = len(a)-1, -1, -1
			}
			var acc Value
			if len(args) >= 2 {
				acc = args[1]
			} else {
				for i != end && a[i] == hole {
					i += step
				}
				if i == end {
					panic(TypeErrorf("Reduce of empty array with no initial value"))
				}
				acc = a[i]
				i += step
			}
			for ; i != end; i += step {
				if a[i] != hole {
					acc = f.invoke(Undefined, acc, a[i], float64(i), this)
				}
			}
			return acc
		})
	}
	reduce("reduce", false)
	reduce("reduceRight", true)
	rt.method(p, "fill", 1, rt.onCopy(copyChanged, func(this Value, args []Value) Value {
		o := rt.ToObject(this)
		a := *o.array
		start := relIndex(Arg(args, 1), len(a), 0)
		end := relIndex(Arg(args, 2), len(a), len(a))
		for i := start; i < end; i++ {
			a[i] = Arg(args, 0)
		}
		return o
	}))
	var flatten func(out, a []Value, depth float64) []Value
	flatten = func(out, a []Value, depth float64) []Value {
		for _, v := range a {
			if v == hole {
				continue
			}
			if depth >= 1 && isArray(v) {
				out = flatten(out, rt.rawElems(v), depth-1)
			} else {
				out = append(out, v)
			}
		}
		return out
	}
	rt.method(p, "flat", 0, func(this Value, args []Value) Value {
		depth := 1.0
		if d := Arg(args, 0); d != Undefined {
			depth = ToIntegerOrInfinity(d)
		}
		return rt.NewArray(flatten(nil, rt.rawElems(this), depth))
	})
	rt.fastMethod(p, "includes", 1, fastIncludes, func(this Value, args []Value) Value {
		if o, ok := genericOf(this); ok {
			return genericIncludes(o, args)
		}
		return includes(rt.elems(this), args)
	})
	rt.fastMethod(p, "indexOf", 1, fastIndexOf, func(this Value, args []Value) Value {
		if o, ok := genericOf(this); ok {
			return genericIndexOf(o, args)
		}
		return indexOf(rt.rawElems(this), args) // a hole matches nothing
	})
	rt.method(p, "lastIndexOf", 1, func(this Value, args []Value) Value {
		if o, ok := genericOf(this); ok {
			return genericLastIndexOf(o, args)
		}
		a := rt.rawElems(this) // a hole matches nothing
		from := len(a) - 1
		if len(args) > 1 {
			from = relIndex(args[1], len(a), 0)
			if from >= len(a) {
				from = len(a) - 1
			}
		}
		for i := from; i >= 0; i-- {
			if StrictEquals(a[i], Arg(args, 0)) {
				return Box(float64(i))
			}
		}
		return -1.0
	})
	rt.method(p, "join", 1, func(this Value, args []Value) Value {
		sep := ","
		if s := Arg(args, 0); s != Undefined {
			sep = ToString(s)
		}
		return Join(rt.elems(this), sep)
	})
	rt.method(p, "toString", 0, func(this Value, _ []Value) Value {
		if o, ok := this.(*Object); ok && o.array == nil {
			// The spec's steps: this.join() if it has one (a Proxy of an
			// array, as Svelte's $state arrays are), else Object's.
			if j, ok := o.Get("join").(*Object); ok && j.call != nil {
				return j.invoke(this)
			}
			return rt.ObjectToString(this)
		}
		return Join(rt.elems(this), ",")
	})
	rt.method(p, "toLocaleString", 0, func(this Value, _ []Value) Value { return Join(rt.elems(this), ",") })
	rt.arrayPush = rt.fastMethod(p, "push", 1, fastPush, rt.generic(genericPush, func(this Value, args []Value) Value {
		return push(rt.ToObject(this), args)
	}))
	rt.method(p, "pop", 0, rt.generic(func(o *Object, _ []Value) Value { return genericPop(o) }, func(this Value, _ []Value) Value {
		o := rt.ToObject(this)
		a := *o.array
		if len(a) == 0 {
			return Undefined
		}
		v := a[len(a)-1]
		*o.array = a[:len(a)-1]
		return v
	}))
	rt.method(p, "shift", 0, rt.generic(func(o *Object, _ []Value) Value { return genericShift(o) }, func(this Value, _ []Value) Value {
		o := rt.ToObject(this)
		a := *o.array
		if len(a) == 0 {
			return Undefined
		}
		v := a[0]
		*o.array = append([]Value(nil), a[1:]...)
		return v
	}))
	rt.method(p, "unshift", 1, rt.generic(genericUnshift, func(this Value, args []Value) Value {
		o := rt.ToObject(this)
		*o.array = append(append([]Value(nil), args...), *o.array...)
		return Box(float64(len(*o.array)))
	}))
	rt.method(p, "slice", 2, func(this Value, args []Value) Value {
		a := rt.rawElems(this)
		start := relIndex(Arg(args, 0), len(a), 0)
		end := relIndex(Arg(args, 1), len(a), len(a))
		if start >= end {
			return rt.NewArray(nil)
		}
		return rt.newHoley(append([]Value(nil), a[start:end]...))
	})
	rt.fastMethod(p, "splice", 2, fastSplice, rt.generic(rt.genericSplice, func(this Value, args []Value) Value {
		return rt.spliceArray(rt.ToObject(this), args)
	}))
	rt.method(p, "toSpliced", 2, func(this Value, args []Value) Value {
		kept, _ := splice(rt.elems(this), args)
		return rt.NewArray(kept)
	})
	rt.method(p, "reverse", 0, rt.onCopy(copyReverse, func(this Value, _ []Value) Value {
		o := rt.ToObject(this)
		slices.Reverse(*o.array)
		return o
	}))
	rt.method(p, "toReversed", 0, func(this Value, _ []Value) Value {
		a := append([]Value(nil), rt.elems(this)...)
		slices.Reverse(a)
		return rt.NewArray(a)
	})
	rt.method(p, "sort", 1, rt.onCopy(copyAll, func(this Value, args []Value) Value {
		o := rt.ToObject(this)
		a := *o.array
		if o.holes {
			// Holes go last, after undefined.
			kept := a[:0:0]
			n := 0
			for _, v := range a {
				if v != hole {
					kept = append(kept, v)
				} else {
					n++
				}
			}
			rt.sortValues(kept, Arg(args, 0))
			for range n {
				kept = append(kept, hole)
			}
			copy(a, kept)
			return o
		}
		rt.sortValues(a, Arg(args, 0))
		return o
	}))
	rt.method(p, "toSorted", 1, func(this Value, args []Value) Value {
		a := append([]Value(nil), rt.elems(this)...)
		rt.sortValues(a, Arg(args, 0))
		return rt.NewArray(a)
	})
	rt.method(p, "with", 2, func(this Value, args []Value) Value {
		a := append([]Value(nil), rt.elems(this)...)
		i := int(ToIntegerOrInfinity(Arg(args, 0)))
		if i < 0 {
			i += len(a)
		}
		if i < 0 || i >= len(a) {
			panic(RangeErrorf("Invalid index : %d", i))
		}
		a[i] = Arg(args, 1)
		return rt.NewArray(a)
	})
	keys := func(this Value, _ []Value) Value {
		a := rt.elems(this)
		i := 0
		return rt.NewIterator(func() (Value, bool) {
			if i >= len(a) {
				return Undefined, false
			}
			i++
			return Box(float64(i - 1)), true
		})
	}
	values := func(this Value, _ []Value) Value {
		o := rt.ToObject(this)
		i := 0
		return rt.NewIterator(func() (Value, bool) {
			if o.array != nil {
				a := *o.array
				if i >= len(a) {
					return Undefined, false
				}
				i++
				return unhole(a[i-1]), true
			}
			// An array-like, such as a Proxy of an array: read the length
			// and one element per step, as the spec does, not the whole
			// list (which made a for-of over a $state array quadratic).
			if float64(i) >= ToIntegerOrInfinity(o.Get("length")) {
				return Undefined, false
			}
			i++
			return o.Get(indexKey(i - 1)), true
		})
	}
	rt.method(p, "keys", 0, keys)
	vf := rt.method(p, "values", 0, values)
	p.DefineHidden(SymbolIterator, vf)
	rt.method(p, "entries", 0, func(this Value, _ []Value) Value {
		a := rt.elems(this)
		i := 0
		return rt.NewIterator(func() (Value, bool) {
			if i >= len(a) {
				return Undefined, false
			}
			i++
			return rt.NewArray([]Value{float64(i - 1), a[i-1]}), true
		})
	})
}

// Join is Array.prototype.join: undefined and null become "".
func Join(a []Value, sep string) string {
	var b strings.Builder
	for i, v := range a {
		if i > 0 {
			b.WriteString(sep)
		}
		if !IsNullish(v) {
			b.WriteString(ToString(v))
		}
	}
	return b.String()
}

// sortValues is the stable sort of Array.prototype.sort: undefined last,
// then by the comparator, or by UTF-16 strings.
func (rt *Realm) sortValues(a []Value, cmp Value) {
	f, hasCmp := cmp.(*Object)
	if cmp != Undefined && (!hasCmp || f.call == nil) {
		panic(TypeErrorf("The comparison function must be either a function or undefined"))
	}
	slices.SortStableFunc(a, func(x, y Value) int {
		switch {
		case x == Undefined && y == Undefined:
			return 0
		case x == Undefined:
			return 1
		case y == Undefined:
			return -1
		}
		if hasCmp {
			n := ToNumber(f.invoke(Undefined, x, y))
			switch {
			case n < 0:
				return -1
			case n > 0:
				return 1
			}
			return 0
		}
		return rt.CompareStrings(ToString(x), ToString(y))
	})
}

// NewIterator makes an iterator object from a next function.
func (rt *Realm) NewIterator(next func() (Value, bool)) *Object {
	if rt.listIteratorPrototype == nil {
		// The built-in iterators' own prototype, as %ArrayIteratorPrototype%
		// is: its prototype is Iterator.prototype.
		rt.setupListIterator()
	}
	it := NewObject(rt.listIteratorPrototype)
	it.Internal = next
	return it
}

// listNext is the next method of NewIterator's iterators, which their
// prototype has: one function for them all.
func (rt *Realm) setupListIterator() {
	rt.listIteratorPrototype = NewObject(rt.IteratorPrototype)
	rt.listNext = rt.method(rt.listIteratorPrototype, "next", 0, func(this Value, _ []Value) Value {
		o, ok := this.(*Object)
		var next func() (Value, bool)
		if ok {
			next, ok = o.Internal.(func() (Value, bool))
		}
		if !ok || o.proto == nil {
			panic(TypeErrorf("next method called on incompatible receiver %s", describeForError(this)))
		}
		v, more := next()
		return rt.ObjAt(&rt.iterResultIC, "value", v, "done", !more)
	})
}

func (rt *Realm) setupIteratorPrototype() {
	f := rt.NewFunction("[Symbol.iterator]", 0, func(this Value, _ []Value) Value { return this })
	rt.iteratorSelf = f
	rt.IteratorPrototype.DefineHidden(SymbolIterator, f)
}

// iteratorFor returns a Go iterator for v's for…of, and whether v is iterable.
func (rt *Realm) iteratorFor(v Value) (func() (Value, bool), bool) {
	switch x := v.(type) {
	case string:
		rs := []rune(x)
		i := 0
		return func() (Value, bool) {
			if i >= len(rs) {
				return Undefined, false
			}
			i++
			return string(rs[i-1]), true
		}, true
	case *Object:
		if x.array != nil && x.Get(SymbolIterator) == rt.ArrayValues() {
			i := 0
			return func() (Value, bool) {
				a := *x.array
				if i >= len(a) {
					return Undefined, false
				}
				i++
				return unhole(a[i-1]), true
			}, true
		}
		if next, ok := x.Internal.(func() (Value, bool)); ok && x.proto == rt.IteratorPrototype {
			return next, true
		}
		if g, ok := x.Internal.(*Gen); ok && x.Get("next") == rt.genNext && x.Get(SymbolIterator) == rt.iteratorSelf {
			return genIterator(x, g), true
		}
		m, ok := x.Get(SymbolIterator).(*Object)
		if !ok || m.call == nil {
			return nil, false
		}
		if c, ok := x.Internal.(*ordered); ok && (x.Class == "Map" || x.Class == "Set") && (m == rt.mapEntries || m == rt.setValues) {
			// A Map's or Set's own iteration: no iterator object.
			if m == rt.mapEntries {
				return c.iterate(rt, "entries"), true
			}
			return c.iterate(rt, "values"), true
		}
		it := m.invoke(x)
		if io, ok := it.(*Object); ok {
			if next, ok := io.Internal.(func() (Value, bool)); ok && (io.proto == rt.IteratorPrototype || (io.proto == rt.listIteratorPrototype && rt.listNext != nil && io.Get("next") == Value(rt.listNext))) {
				return next, true // a built-in iterator, whose next isn't replaced
			}
		}
		nextFn := rt.Get(it, "next")
		return func() (Value, bool) {
			r := Call(nextFn, it)
			if Truthy(rt.Get(r, "done")) {
				return Undefined, false
			}
			return rt.Get(r, "value"), true
		}, true
	}
	return nil, false
}

// ArrayValues is Array.prototype.values, to tell built-in iteration apart.
func (rt *Realm) ArrayValues() Value {
	if rt.arrayValues == nil {
		rt.arrayValues = rt.ArrayPrototype.Get("values")
	}
	return rt.arrayValues
}

// ForOf runs fn for each value of a for…of over v, until fn returns false.
func (rt *Realm) ForOf(v Value, fn func(Value) bool) {
	next, ok := rt.iteratorFor(v)
	if !ok {
		panic(TypeErrorf("%s is not iterable", describeForError(v)))
	}
	for {
		x, ok := next()
		if !ok || !fn(x) {
			return
		}
	}
}

// Spread collects the values of v, for [...v] and f(...v).
func (rt *Realm) Spread(v Value) []Value {
	if o, ok := v.(*Object); ok && o.array != nil && o.Get(SymbolIterator) == rt.ArrayValues() {
		if o.holes {
			return rt.elems(o)
		}
		return append([]Value(nil), *o.array...)
	}
	var out []Value
	rt.ForOf(v, func(x Value) bool { out = append(out, x); return true })
	return out
}

var _ = math.Inf

// PushPlain is v.push(x) for an array whose push is the built-in one,
// for Go code that appends where JavaScript would call push. It reports
// false, doing nothing, for anything else, which the caller then calls.
func (rt *Realm) PushPlain(ic *IC, v, x Value) bool {
	o, ok := v.(*Object)
	if !ok || o.array == nil || o.proxyOf() != nil || o.ext != extOpen {
		return false
	}
	if f, ok := rt.GetIC(ic, o, "push").(*Object); !ok || f != rt.arrayPush {
		return false
	}
	*o.array = append(*o.array, x)
	return true
}

// onCopy makes a mutating method work on array-likes and proxies, such as
// Svelte's $state arrays in the client runtime: the method runs on a copy
// of the elements, which are then written back through the object's own
// [[Get]] and [[Set]]. Real arrays take the fast path.
// generic runs fn for an array and slow for other objects (and for
// primitives, as objects).
func (rt *Realm) generic(slow func(o *Object, args []Value) Value, fn func(this Value, args []Value) Value) func(this Value, args []Value) Value {
	return func(this Value, args []Value) Value {
		if o, ok := this.(*Object); ok && o.array != nil && o.ext == extOpen {
			return fn(this, args)
		}
		// Not extensible, sealed or frozen arrays too: the generic
		// algorithm's writes and deletes check what they may do.
		return slow(rt.ToObject(this), args)
	}
}

// What onCopy writes back, as the spec's algorithms write: fill only its
// range, reverse every element once there are two, sort every element.
// (Writing unchanged elements matters to a frozen array: they throw.)
const (
	copyChanged = iota
	copyReverse
	copyAll
)

func (rt *Realm) onCopy(writes int, fn func(this Value, args []Value) Value) func(this Value, args []Value) Value {
	return func(this Value, args []Value) Value {
		o, ok := this.(*Object)
		if !ok || o.array != nil && o.ext == extOpen {
			return fn(this, args)
		}
		old := ListFromArrayLike(o)
		tmp := rt.NewArray(slices.Clone(old)) // old stays as it was, to compare
		r := fn(tmp, args)
		elems := tmp.Elems()
		all := writes == copyAll || writes == copyReverse && len(old) > 1
		for i, v := range elems {
			if !all && i < len(old) && SameValue(v, old[i]) {
				continue
			}
			o.Set(indexKey(i), v)
		}
		for i := len(elems); i < len(old); i++ {
			o.Delete(indexKey(i))
		}
		if o.array == nil || len(elems) != len(old) {
			// An array's length changes only with it: reverse, sort and
			// fill don't write it.
			o.Set("length", float64(len(elems)))
		}
		if r == Value(tmp) {
			return o // reverse, sort and fill return this
		}
		return r
	}
}

// The bodies of the built-in array methods CallIC calls directly (see
// fastCall), for arrays.

func includes(a []Value, args []Value) Value {
	x := Arg(args, 0)
	from := relIndex(Arg(args, 1), len(a), 0)
	if f, ok := x.(float64); !ok || f == f {
		// Not NaN: SameValueZero is ===.
		return search(a, from, x) >= 0
	}
	for i := from; i < len(a); i++ {
		if SameValueZero(a[i], x) {
			return true
		}
	}
	return false
}

func indexOf(a []Value, args []Value) Value {
	return Box(float64(search(a, relIndex(Arg(args, 1), len(a), 0), Arg(args, 0))))
}

func push(o *Object, args []Value) Value {
	if o.ext != extOpen {
		panic(TypeErrorf("Cannot add property %d, object is not extensible", len(*o.array)))
	}
	*o.array = append(*o.array, args...)
	return Box(float64(len(*o.array)))
}

func (rt *Realm) spliceArray(o *Object, args []Value) Value {
	kept, removed := splice(*o.array, args)
	*o.array = kept
	return rt.NewArray(removed)
}

func splice(a []Value, args []Value) (kept, removed []Value) {
	start := relIndex(Arg(args, 0), len(a), 0)
	del := len(a) - start
	switch {
	case len(args) == 0:
		del = 0
	case len(args) >= 2:
		del = int(max(0, min(ToIntegerOrInfinity(args[1]), float64(len(a)-start))))
	}
	removed = append([]Value(nil), a[start:start+del]...)
	var items []Value
	if len(args) > 2 {
		items = args[2:]
	}
	kept = append(append(append([]Value(nil), a[:start]...), items...), a[start+del:]...)
	return kept, removed
}

// newArrayFor is what new Array(...args) makes.
func (rt *Realm) newArrayFor(args []Value) *Object {
	if len(args) == 1 {
		if n, ok := args[0].(float64); ok {
			l := int(n)
			if float64(l) != n || l < 0 {
				panic(RangeErrorf("Invalid array length"))
			}
			out := make([]Value, l)
			for i := range out {
				out[i] = hole
			}
			a := rt.NewArray(out)
			a.holes = l > 0
			return a
		}
	}
	return rt.NewArray(append([]Value(nil), args...))
}
