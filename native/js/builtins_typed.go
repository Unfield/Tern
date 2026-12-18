package js

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math"
	"math/big"
	"slices"
	"strings"
)

// ArrayBuffer, the typed arrays (BigInt64Array and BigUint64Array too)
// and DataView, as QuickJS has them.

// arrayBuffer is an ArrayBuffer's data.
type arrayBuffer struct{ data []byte }

// typedKind is one typed array type, such as Uint8Array.
type typedKind struct {
	rt   *Realm
	name string
	size int
	get  func(b []byte) float64
	put  func(b []byte, v float64)
	// big: the elements are BigInts (BigInt64Array, BigUint64Array),
	// read and written with getBig and putBig instead of get and put.
	big    bool
	getBig func(b []byte) *big.Int
	putBig func(b []byte, v *big.Int)
	proto  *Object
	ctor   *Object
}

// typedArray is the internal state of a typed array: a view of a buffer.
type typedArray struct {
	kind   *typedKind
	buffer *Object
	offset int
	length int
}

func (t *typedArray) bytes() []byte { return t.buffer.Internal.(*arrayBuffer).data }

func (t *typedArray) at(i int) Value {
	return t.kind.load(t.bytes()[t.offset+i*t.kind.size:])
}

func (t *typedArray) put(i int, v Value) {
	n := t.kind.conv(v) // converted even when out of range, as the spec says
	if i >= 0 && i < t.length {
		t.kind.store(t.bytes()[t.offset+i*t.kind.size:], n)
	}
}

// conv converts v to the kind's element type: ToBigInt for the BigInt
// arrays, ToNumber for the others.
func (k *typedKind) conv(v Value) Value {
	if k.big {
		return ToBigInt(v)
	}
	return ToNumber(v)
}

// load reads an element from b: a float64, or a *big.Int.
func (k *typedKind) load(b []byte) Value {
	if k.big {
		return k.getBig(b)
	}
	return k.get(b)
}

// store writes v, which conv converted, to b.
func (k *typedKind) store(b []byte, v Value) {
	if k.big {
		k.putBig(b, v.(*big.Int))
		return
	}
	k.put(b, v.(float64))
}

// ToBigInt converts v to a BigInt as the spec's ToBigInt does: numbers
// are a TypeError (BigInt(n) converts them).
func ToBigInt(v Value) *big.Int {
	switch x := ToPrimitive(v, "number").(type) {
	case *big.Int:
		return x
	case bool:
		return big.NewInt(int64(boolNum(x)))
	case string:
		if n, ok := stringToBigInt(x); ok {
			return n
		}
		panic(SyntaxErrorf("Cannot convert %s to a BigInt", x))
	case undefinedType, nullType, float64:
		panic(TypeErrorf("Cannot convert %s to a BigInt", ToString(x)))
	case *Symbol:
		panic(TypeErrorf("Cannot convert a Symbol value to a BigInt"))
	}
	panic(TypeErrorf("Cannot convert to a BigInt"))
}

// bigMod64 is 2^64.
var bigMod64 = new(big.Int).Lsh(big.NewInt(1), 64)

// toUint64 is ToBigUint64: v modulo 2^64.
func toUint64(v *big.Int) uint64 {
	if v.IsUint64() {
		return v.Uint64()
	}
	return new(big.Int).Mod(v, bigMod64).Uint64()
}

var le = binary.LittleEndian

func toIntN(v float64, bits uint) int64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	m := math.Mod(math.Trunc(v), math.Exp2(float64(bits)))
	return int64(m)
}

func clampUint8(v float64) byte {
	switch {
	case math.IsNaN(v) || v <= 0:
		return 0
	case v >= 255:
		return 255
	}
	return byte(math.RoundToEven(v))
}

// typedKindTemplates are the typed array types; each realm copies them
// for its own prototypes and constructors.
var typedKindTemplates = []*typedKind{
	{name: "Int8Array", size: 1, get: func(b []byte) float64 { return float64(int8(b[0])) }, put: func(b []byte, v float64) { b[0] = byte(toIntN(v, 8)) }},
	{name: "Uint8Array", size: 1, get: func(b []byte) float64 { return float64(b[0]) }, put: func(b []byte, v float64) { b[0] = byte(toIntN(v, 8)) }},
	{name: "Uint8ClampedArray", size: 1, get: func(b []byte) float64 { return float64(b[0]) }, put: func(b []byte, v float64) { b[0] = clampUint8(v) }},
	{name: "Int16Array", size: 2, get: func(b []byte) float64 { return float64(int16(le.Uint16(b))) }, put: func(b []byte, v float64) { le.PutUint16(b, uint16(toIntN(v, 16))) }},
	{name: "Uint16Array", size: 2, get: func(b []byte) float64 { return float64(le.Uint16(b)) }, put: func(b []byte, v float64) { le.PutUint16(b, uint16(toIntN(v, 16))) }},
	{name: "Int32Array", size: 4, get: func(b []byte) float64 { return float64(int32(le.Uint32(b))) }, put: func(b []byte, v float64) { le.PutUint32(b, uint32(toIntN(v, 32))) }},
	{name: "Uint32Array", size: 4, get: func(b []byte) float64 { return float64(le.Uint32(b)) }, put: func(b []byte, v float64) { le.PutUint32(b, uint32(toIntN(v, 32))) }},
	{name: "Float32Array", size: 4, get: func(b []byte) float64 { return float64(math.Float32frombits(le.Uint32(b))) }, put: func(b []byte, v float64) { le.PutUint32(b, math.Float32bits(float32(v))) }},
	{name: "Float64Array", size: 8, get: func(b []byte) float64 { return math.Float64frombits(le.Uint64(b)) }, put: func(b []byte, v float64) { le.PutUint64(b, math.Float64bits(v)) }},
	{name: "BigInt64Array", size: 8, big: true,
		getBig: func(b []byte) *big.Int { return big.NewInt(int64(le.Uint64(b))) },
		putBig: func(b []byte, v *big.Int) { le.PutUint64(b, toUint64(v)) }},
	{name: "BigUint64Array", size: 8, big: true,
		getBig: func(b []byte) *big.Int { return new(big.Int).SetUint64(le.Uint64(b)) },
		putBig: func(b []byte, v *big.Int) { le.PutUint64(b, toUint64(v)) }},
}

// NewArrayBuffer makes an ArrayBuffer holding data.
func (rt *Realm) NewArrayBuffer(data []byte) *Object {
	o := NewObject(rt.ArrayBufferPrototype)
	o.Class, o.Internal = "ArrayBuffer", &arrayBuffer{data: data}
	return o
}

func thisBuffer(v Value, name string) *arrayBuffer {
	if o, ok := v.(*Object); ok && o.Class == "ArrayBuffer" {
		return o.Internal.(*arrayBuffer)
	}
	panic(TypeErrorf("%s called on incompatible receiver", name))
}

func thisTyped(v Value) *typedArray {
	if o, ok := v.(*Object); ok && o.typedOf() != nil {
		return o.typedOf()
	}
	panic(TypeErrorf("not a TypedArray"))
}

func toIndex(v Value, what string) int {
	if v == Undefined {
		return 0
	}
	n := ToIntegerOrInfinity(v)
	if n < 0 || n > 1<<53-1 {
		panic(RangeErrorf("invalid %s", what))
	}
	if n > 1<<31 {
		panic(RangeErrorf("invalid array buffer length"))
	}
	return int(n)
}

func newTyped(k *typedKind, proto *Object, buffer *Object, offset, length int) *Object {
	o := NewObject(proto)
	o.Class = k.name
	o.mut().typed = &typedArray{kind: k, buffer: buffer, offset: offset, length: length}
	return o
}

func (rt *Realm) allocTyped(k *typedKind, length int) *Object {
	return newTyped(k, k.proto, rt.NewArrayBuffer(make([]byte, length*k.size)), 0, length)
}

// typedFrom builds a typed array of kind k from values.
func (rt *Realm) typedFrom(k *typedKind, proto *Object, vals []Value) *Object {
	o := newTyped(k, proto, rt.NewArrayBuffer(make([]byte, len(vals)*k.size)), 0, len(vals))
	for i, v := range vals {
		o.typedOf().put(i, v)
	}
	return o
}

func (t *typedArray) values() []Value {
	out := make([]Value, t.length)
	for i := range out {
		out[i] = t.at(i)
	}
	return out
}

// speciesCreate makes a typed array of the same kind as t, as the
// prototype methods that return a new array do.
func (t *typedArray) create(length int) *Object { return t.kind.rt.allocTyped(t.kind, length) }

func (rt *Realm) setupTypedArrays() {
	rt.setupArrayBuffer()

	ta := rt.NewConstructor("TypedArray", 0, func(Value, []Value) Value {
		panic(TypeErrorf("cannot be called"))
	}, func([]Value, *Object) Value { panic(TypeErrorf("cannot be called")) }, rt.TypedArrayPrototype)
	rt.setupTypedPrototype(ta)

	for _, k := range rt.typedKinds {
		k.proto = &Object{proto: rt.TypedArrayPrototype}
		k.ctor = rt.NewConstructor(k.name, 3, func(Value, []Value) Value {
			panic(TypeErrorf("constructor requires 'new'"))
		}, func(args []Value, nt *Object) Value {
			proto := OrdinaryCreateFromConstructor(nt, k.proto).proto
			return rt.constructTyped(k, proto, args)
		}, k.proto)
		k.ctor.SetProto(ta)
		k.ctor.add(prop{key: "BYTES_PER_ELEMENT", value: float64(k.size)})
		k.proto.add(prop{key: "BYTES_PER_ELEMENT", value: float64(k.size)})
		rt.Global.DefineHidden(k.name, k.ctor)
	}
	rt.setupUint8Base64(rt.typedKinds[1])
	rt.setupDataView()
}

func (rt *Realm) constructTyped(k *typedKind, proto *Object, args []Value) *Object {
	first := Arg(args, 0)
	src, ok := first.(*Object)
	if !ok {
		n := toIndex(first, "length")
		return newTyped(k, proto, rt.NewArrayBuffer(make([]byte, n*k.size)), 0, n)
	}
	if src.Class == "ArrayBuffer" {
		data := src.Internal.(*arrayBuffer).data
		off := toIndex(Arg(args, 1), "offset")
		if off%k.size != 0 {
			panic(RangeErrorf("invalid offset"))
		}
		var n int
		if l := Arg(args, 2); l != Undefined {
			n = toIndex(l, "length")
			if off+n*k.size > len(data) {
				panic(RangeErrorf("invalid length"))
			}
		} else {
			if len(data)%k.size != 0 || off > len(data) {
				panic(RangeErrorf("invalid length"))
			}
			n = (len(data) - off) / k.size
		}
		return newTyped(k, proto, src, off, n)
	}
	if st := src.typedOf(); st != nil {
		if st.kind.big != k.big {
			panic(TypeErrorf("Cannot mix BigInt and other types, use explicit conversions"))
		}
		return rt.typedFrom(k, proto, st.values())
	}
	if it, ok := src.Get(SymbolIterator).(*Object); ok && it.call != nil {
		return rt.typedFrom(k, proto, rt.Spread(src))
	}
	return rt.typedFrom(k, proto, ListFromArrayLike(src))
}

func (rt *Realm) setupArrayBuffer() {
	ctor := rt.NewConstructor("ArrayBuffer", 1, func(Value, []Value) Value {
		panic(TypeErrorf("constructor requires 'new'"))
	}, func(args []Value, nt *Object) Value {
		o := OrdinaryCreateFromConstructor(nt, rt.ArrayBufferPrototype)
		o.Class, o.Internal = "ArrayBuffer", &arrayBuffer{data: make([]byte, toIndex(Arg(args, 0), "array buffer length"))}
		return o
	}, rt.ArrayBufferPrototype)
	rt.Global.DefineHidden("ArrayBuffer", ctor)
	rt.method(ctor, "isView", 1, func(_ Value, args []Value) Value {
		o, ok := Arg(args, 0).(*Object)
		return ok && (o.typedOf() != nil || o.Class == "DataView")
	})
	p := rt.ArrayBufferPrototype
	p.DefineHidden(SymbolToStringTag, "ArrayBuffer")
	p.DefineAccessor("byteLength", rt.NewFunction("get byteLength", 0, func(t Value, _ []Value) Value {
		return float64(len(thisBuffer(t, "ArrayBuffer.prototype.byteLength").data))
	}), nil, false)
	rt.method(p, "slice", 2, func(t Value, args []Value) Value {
		d := thisBuffer(t, "ArrayBuffer.prototype.slice").data
		start := relIndex(Arg(args, 0), len(d), 0)
		end := relIndex(Arg(args, 1), len(d), len(d))
		return rt.NewArrayBuffer(append([]byte(nil), d[start:max(start, end)]...))
	})
}

func (rt *Realm) setupTypedPrototype(ctor *Object) {
	p := rt.TypedArrayPrototype
	getter := func(name string, fn func(t *typedArray) Value) {
		p.DefineAccessor(name, rt.NewFunction("get "+name, 0, func(this Value, _ []Value) Value { return fn(thisTyped(this)) }), nil, false)
	}
	getter("buffer", func(t *typedArray) Value { return t.buffer })
	getter("byteLength", func(t *typedArray) Value { return Box(float64(t.length * t.kind.size)) })
	getter("byteOffset", func(t *typedArray) Value { return Box(float64(t.offset)) })
	getter("length", func(t *typedArray) Value { return Box(float64(t.length)) })
	p.DefineAccessor(SymbolToStringTag, rt.NewFunction("get [Symbol.toStringTag]", 0, func(this Value, _ []Value) Value {
		if o, ok := this.(*Object); ok && o.typedOf() != nil {
			return o.typedOf().kind.name
		}
		return Undefined
	}), nil, false)

	rt.method(ctor, "from", 1, func(this Value, args []Value) Value {
		k := rt.kindOfCtor(this)
		src := Arg(args, 0)
		var vals []Value
		if o, ok := src.(*Object); ok {
			if it, ok := o.Get(SymbolIterator).(*Object); ok && it.call != nil {
				vals = rt.Spread(o)
			} else {
				vals = ListFromArrayLike(o)
			}
		} else {
			vals = ListFromArrayLike(rt.ToObject(src))
		}
		if f := Arg(args, 1); f != Undefined {
			fn := callback(args[1:], k.name+".from")
			for i, v := range vals {
				vals[i] = fn.invoke(Arg(args, 2), v, float64(i))
			}
		}
		return rt.typedFrom(k, k.proto, vals)
	})
	rt.method(ctor, "of", 0, func(this Value, args []Value) Value {
		k := rt.kindOfCtor(this)
		return rt.typedFrom(k, k.proto, args)
	})

	rt.method(p, "at", 1, func(this Value, args []Value) Value {
		t := thisTyped(this)
		n := ToIntegerOrInfinity(Arg(args, 0))
		if n < 0 {
			n += float64(t.length)
		}
		if n < 0 || n >= float64(t.length) {
			return Undefined
		}
		return t.at(int(n))
	})
	rt.method(p, "fill", 1, func(this Value, args []Value) Value {
		t := thisTyped(this)
		v := t.kind.conv(Arg(args, 0))
		start := relIndex(Arg(args, 1), t.length, 0)
		end := relIndex(Arg(args, 2), t.length, t.length)
		for i := start; i < end; i++ {
			t.put(i, v)
		}
		return this
	})
	rt.method(p, "set", 1, func(this Value, args []Value) Value {
		t := thisTyped(this)
		off := ToIntegerOrInfinity(Arg(args, 1))
		if off < 0 {
			panic(RangeErrorf("invalid offset"))
		}
		var vals []Value
		if o, ok := Arg(args, 0).(*Object); ok && o.typedOf() != nil {
			if o.typedOf().kind.big != t.kind.big {
				panic(TypeErrorf("Cannot mix BigInt and other types, use explicit conversions"))
			}
			vals = o.typedOf().values()
		} else {
			vals = ListFromArrayLike(rt.ToObject(Arg(args, 0)))
		}
		if off+float64(len(vals)) > float64(t.length) {
			panic(RangeErrorf("offset is out of bounds"))
		}
		for i, v := range vals {
			t.put(int(off)+i, v)
		}
		return Undefined
	})
	rt.method(p, "subarray", 2, func(this Value, args []Value) Value {
		t := thisTyped(this)
		start := relIndex(Arg(args, 0), t.length, 0)
		end := max(start, relIndex(Arg(args, 1), t.length, t.length))
		return newTyped(t.kind, t.kind.proto, t.buffer, t.offset+start*t.kind.size, end-start)
	})
	rt.method(p, "slice", 2, func(this Value, args []Value) Value {
		t := thisTyped(this)
		start := relIndex(Arg(args, 0), t.length, 0)
		end := max(start, relIndex(Arg(args, 1), t.length, t.length))
		o := t.create(end - start)
		copy(o.typedOf().bytes(), t.bytes()[t.offset+start*t.kind.size:t.offset+end*t.kind.size])
		return o
	})
	rt.method(p, "copyWithin", 2, func(this Value, args []Value) Value {
		t := thisTyped(this)
		to := relIndex(Arg(args, 0), t.length, 0)
		from := relIndex(Arg(args, 1), t.length, 0)
		end := relIndex(Arg(args, 2), t.length, t.length)
		n := min(end-from, t.length-to)
		if n > 0 {
			b, s := t.bytes(), t.kind.size
			copy(b[t.offset+to*s:], b[t.offset+from*s:t.offset+(from+n)*s])
		}
		return this
	})
	rt.method(p, "reverse", 0, func(this Value, _ []Value) Value {
		t := thisTyped(this)
		vals := t.values()
		for i, v := range vals {
			t.put(t.length-1-i, v)
		}
		return this
	})
	rt.method(p, "toReversed", 0, func(this Value, _ []Value) Value {
		t := thisTyped(this)
		vals := t.values()
		slices.Reverse(vals)
		return rt.typedFrom(t.kind, t.kind.proto, vals)
	})
	sortTyped := func(vals []Value, cmp Value) {
		if cmp != Undefined {
			if f, ok := cmp.(*Object); !ok || f.call == nil {
				panic(TypeErrorf("not a function"))
			}
			rt.sortValues(vals, cmp)
			return
		}
		if len(vals) > 0 {
			if _, ok := vals[0].(*big.Int); ok {
				slices.SortStableFunc(vals, func(a, b Value) int { return a.(*big.Int).Cmp(b.(*big.Int)) })
				return
			}
		}
		slices.SortStableFunc(vals, func(a, b Value) int {
			x, y := a.(float64), b.(float64)
			switch {
			case math.IsNaN(x) && math.IsNaN(y):
				return 0
			case math.IsNaN(x):
				return 1
			case math.IsNaN(y):
				return -1
			case x < y:
				return -1
			case x > y:
				return 1
			case x == 0 && y == 0:
				if math.Signbit(x) && !math.Signbit(y) {
					return -1
				}
				if !math.Signbit(x) && math.Signbit(y) {
					return 1
				}
			}
			return 0
		})
	}
	rt.method(p, "sort", 1, func(this Value, args []Value) Value {
		t := thisTyped(this)
		vals := t.values()
		sortTyped(vals, Arg(args, 0))
		for i, v := range vals {
			t.put(i, v)
		}
		return this
	})
	rt.method(p, "toSorted", 1, func(this Value, args []Value) Value {
		t := thisTyped(this)
		vals := t.values()
		sortTyped(vals, Arg(args, 0))
		return rt.typedFrom(t.kind, t.kind.proto, vals)
	})
	rt.method(p, "with", 2, func(this Value, args []Value) Value {
		t := thisTyped(this)
		n := ToIntegerOrInfinity(Arg(args, 0))
		if n < 0 {
			n += float64(t.length)
		}
		v := t.kind.conv(Arg(args, 1))
		if n < 0 || n >= float64(t.length) {
			panic(RangeErrorf("invalid array index"))
		}
		vals := t.values()
		vals[int(n)] = v
		return rt.typedFrom(t.kind, t.kind.proto, vals)
	})
	rt.method(p, "join", 1, func(this Value, args []Value) Value {
		t := thisTyped(this)
		sep := ","
		if s := Arg(args, 0); s != Undefined {
			sep = ToString(s)
		}
		return Join(t.values(), sep)
	})
	rt.method(p, "toLocaleString", 0, func(this Value, _ []Value) Value { return Join(thisTyped(this).values(), ",") })
	p.DefineHidden("toString", rt.ArrayPrototype.Get("toString"))

	search := func(name string, last, includes bool) {
		rt.method(p, name, 1, func(this Value, args []Value) Value {
			t := thisTyped(this)
			x := Arg(args, 0)
			n := t.length
			if n == 0 {
				if includes {
					return false
				}
				return -1.0
			}
			match := func(i int) bool {
				if includes {
					return SameValueZero(t.at(i), x)
				}
				return StrictEquals(t.at(i), x)
			}
			if last {
				from := n - 1
				if len(args) > 1 {
					f := ToIntegerOrInfinity(args[1])
					if f < 0 {
						f += float64(n)
					}
					from = int(math.Min(f, float64(n-1)))
				}
				for i := from; i >= 0; i-- {
					if match(i) {
						return float64(i)
					}
				}
				return -1.0
			}
			for i := relIndex(Arg(args, 1), n, 0); i < n; i++ {
				if match(i) {
					if includes {
						return true
					}
					return float64(i)
				}
			}
			if includes {
				return false
			}
			return -1.0
		})
	}
	search("indexOf", false, false)
	search("lastIndexOf", true, false)
	search("includes", false, true)

	// The callback methods.
	each := func(name string, fn func(t *typedArray, cb *Object, thisArg Value, this Value) Value) {
		rt.method(p, name, 1, func(this Value, args []Value) Value {
			t := thisTyped(this)
			cb := callback(args, "TypedArray.prototype."+name)
			return fn(t, cb, Arg(args, 1), this)
		})
	}
	call := func(cb *Object, thisArg Value, t *typedArray, i int, this Value) Value {
		return cb.invoke(thisArg, t.at(i), float64(i), this)
	}
	each("forEach", func(t *typedArray, cb *Object, ta Value, this Value) Value {
		for i := 0; i < t.length; i++ {
			call(cb, ta, t, i, this)
		}
		return Undefined
	})
	each("map", func(t *typedArray, cb *Object, ta Value, this Value) Value {
		o := t.create(t.length)
		for i := 0; i < t.length; i++ {
			o.typedOf().put(i, call(cb, ta, t, i, this))
		}
		return o
	})
	each("filter", func(t *typedArray, cb *Object, ta Value, this Value) Value {
		var kept []Value
		for i := 0; i < t.length; i++ {
			v := t.at(i)
			if Truthy(cb.invoke(ta, v, float64(i), this)) {
				kept = append(kept, v)
			}
		}
		return rt.typedFrom(t.kind, t.kind.proto, kept)
	})
	each("every", func(t *typedArray, cb *Object, ta Value, this Value) Value {
		for i := 0; i < t.length; i++ {
			if !Truthy(call(cb, ta, t, i, this)) {
				return false
			}
		}
		return true
	})
	each("some", func(t *typedArray, cb *Object, ta Value, this Value) Value {
		for i := 0; i < t.length; i++ {
			if Truthy(call(cb, ta, t, i, this)) {
				return true
			}
		}
		return false
	})
	find := func(name string, last, index bool) {
		each(name, func(t *typedArray, cb *Object, ta Value, this Value) Value {
			for j := 0; j < t.length; j++ {
				i := j
				if last {
					i = t.length - 1 - j
				}
				if Truthy(call(cb, ta, t, i, this)) {
					if index {
						return float64(i)
					}
					return t.at(i)
				}
			}
			if index {
				return -1.0
			}
			return Undefined
		})
	}
	find("find", false, false)
	find("findIndex", false, true)
	find("findLast", true, false)
	find("findLastIndex", true, true)
	reduce := func(name string, right bool) {
		rt.method(p, name, 1, func(this Value, args []Value) Value {
			t := thisTyped(this)
			cb := callback(args, "TypedArray.prototype."+name)
			idx := func(j int) int {
				if right {
					return t.length - 1 - j
				}
				return j
			}
			j := 0
			var acc Value
			if len(args) > 1 {
				acc = args[1]
			} else {
				if t.length == 0 {
					panic(TypeErrorf("empty array"))
				}
				acc = t.at(idx(0))
				j = 1
			}
			for ; j < t.length; j++ {
				i := idx(j)
				acc = cb.invoke(Undefined, acc, t.at(i), float64(i), this)
			}
			return acc
		})
	}
	reduce("reduce", false)
	reduce("reduceRight", true)

	iter := func(name string, item func(t *typedArray, i int) Value) *Object {
		return rt.method(p, name, 0, func(this Value, _ []Value) Value {
			t := thisTyped(this)
			i := 0
			return rt.NewIterator(func() (Value, bool) {
				if i >= t.length {
					return Undefined, false
				}
				i++
				return item(t, i-1), true
			})
		})
	}
	iter("keys", func(_ *typedArray, i int) Value { return Box(float64(i)) })
	iter("entries", func(t *typedArray, i int) Value { return rt.NewArray([]Value{float64(i), t.at(i)}) })
	values := iter("values", func(t *typedArray, i int) Value { return t.at(i) })
	p.DefineHidden(SymbolIterator, values)
}

func (rt *Realm) kindOfCtor(v Value) *typedKind {
	for _, k := range rt.typedKinds {
		if v == Value(k.ctor) {
			return k
		}
	}
	panic(TypeErrorf("not a constructor"))
}

// Uint8Array's base64 and hex methods (ES2026), which QuickJS has.
func (rt *Realm) setupUint8Base64(k *typedKind) {
	encoding := func(opts Value) *base64.Encoding {
		url := false
		if o, ok := opts.(*Object); ok {
			switch a := o.Get("alphabet"); a {
			case Undefined, "base64":
			case "base64url":
				url = true
			default:
				panic(TypeErrorf("expected 'base64' or 'base64url'"))
			}
		} else if opts != Undefined {
			panic(TypeErrorf("options must be an object"))
		}
		if url {
			return base64.URLEncoding
		}
		return base64.StdEncoding
	}
	rt.method(k.ctor, "fromBase64", 1, func(_ Value, args []Value) Value {
		s, ok := Arg(args, 0).(string)
		if !ok {
			panic(TypeErrorf("expected string"))
		}
		enc := encoding(Arg(args, 1))
		handling := "loose"
		if o, ok := Arg(args, 1).(*Object); ok {
			if h := o.Get("lastChunkHandling"); h != Undefined {
				handling = ToString(h)
			}
		}
		clean := strings.Map(func(r rune) rune {
			switch r {
			case ' ', '\t', '\n', '\f', '\r':
				return -1
			}
			return r
		}, s)
		data, err := decodeBase64(clean, enc, handling)
		if err != "" {
			panic(SyntaxErrorf("%s", err))
		}
		o := rt.allocTyped(k, len(data))
		copy(o.typedOf().bytes(), data)
		return o
	})
	rt.method(k.ctor, "fromHex", 1, func(_ Value, args []Value) Value {
		s, ok := Arg(args, 0).(string)
		if !ok {
			panic(TypeErrorf("expected string"))
		}
		data, err := hex.DecodeString(s)
		if err != nil {
			panic(SyntaxErrorf("invalid hex string"))
		}
		o := rt.allocTyped(k, len(data))
		copy(o.typedOf().bytes(), data)
		return o
	})
	rt.method(k.proto, "toBase64", 0, func(this Value, args []Value) Value {
		t := thisUint8(this, k)
		enc := encoding(Arg(args, 0))
		if o, ok := Arg(args, 0).(*Object); ok && Truthy(o.Get("omitPadding")) {
			enc = enc.WithPadding(base64.NoPadding)
		}
		return enc.EncodeToString(t.bytes()[t.offset : t.offset+t.length])
	})
	rt.method(k.proto, "toHex", 0, func(this Value, _ []Value) Value {
		t := thisUint8(this, k)
		return hex.EncodeToString(t.bytes()[t.offset : t.offset+t.length])
	})
}

func thisUint8(v Value, k *typedKind) *typedArray {
	if o, ok := v.(*Object); ok && o.typedOf() != nil && o.typedOf().kind == k {
		return o.typedOf()
	}
	panic(TypeErrorf("not a Uint8Array"))
}

// decodeBase64 decodes s, with lastChunkHandling "loose", "strict" or
// "stop-before-partial". It returns an error message on bad input.
func decodeBase64(s string, enc *base64.Encoding, handling string) ([]byte, string) {
	raw := strings.TrimRight(s, "=")
	pad := len(s) - len(raw)
	if pad > 2 || strings.Contains(raw, "=") {
		return nil, "invalid base64 string"
	}
	rem := len(raw) % 4
	if rem == 1 {
		return nil, "invalid base64 string"
	}
	switch handling {
	case "strict":
		if pad > 0 && (len(raw)+pad)%4 != 0 || pad == 0 && rem != 0 {
			return nil, "invalid base64 string"
		}
	case "stop-before-partial":
		if pad == 0 && rem != 0 {
			raw = raw[:len(raw)-rem]
		}
	case "loose":
	default:
		return nil, "invalid lastChunkHandling"
	}
	dec := enc.WithPadding(base64.NoPadding)
	if handling == "strict" {
		dec = dec.Strict() // the bits past the last byte must be zero
	}
	data, err := dec.DecodeString(raw)
	if err != nil {
		return nil, "invalid base64 string"
	}
	return data, ""
}

type dataView struct {
	buffer *Object
	offset int
	length int
}

func (rt *Realm) setupDataView() {
	ctor := rt.NewConstructor("DataView", 1, func(Value, []Value) Value {
		panic(TypeErrorf("constructor requires 'new'"))
	}, func(args []Value, nt *Object) Value {
		b, ok := Arg(args, 0).(*Object)
		if !ok || b.Class != "ArrayBuffer" {
			panic(TypeErrorf("argument must be an ArrayBuffer"))
		}
		size := len(b.Internal.(*arrayBuffer).data)
		off := toIndex(Arg(args, 1), "byteOffset")
		if off > size {
			panic(RangeErrorf("invalid byteOffset"))
		}
		n := size - off
		if l := Arg(args, 2); l != Undefined {
			n = toIndex(l, "byteLength")
			if off+n > size {
				panic(RangeErrorf("invalid byteLength"))
			}
		}
		o := OrdinaryCreateFromConstructor(nt, rt.DataViewPrototype)
		o.Class, o.Internal = "DataView", &dataView{buffer: b, offset: off, length: n}
		return o
	}, rt.DataViewPrototype)
	rt.Global.DefineHidden("DataView", ctor)
	p := rt.DataViewPrototype
	p.DefineHidden(SymbolToStringTag, "DataView")
	this := func(v Value) *dataView {
		if o, ok := v.(*Object); ok && o.Class == "DataView" {
			return o.Internal.(*dataView)
		}
		panic(TypeErrorf("not a DataView"))
	}
	p.DefineAccessor("buffer", rt.NewFunction("get buffer", 0, func(t Value, _ []Value) Value { return this(t).buffer }), nil, false)
	p.DefineAccessor("byteLength", rt.NewFunction("get byteLength", 0, func(t Value, _ []Value) Value { return Box(float64(this(t).length)) }), nil, false)
	p.DefineAccessor("byteOffset", rt.NewFunction("get byteOffset", 0, func(t Value, _ []Value) Value { return Box(float64(this(t).offset)) }), nil, false)
	for _, k := range rt.typedKinds {
		if k.name == "Uint8ClampedArray" {
			continue
		}
		name := strings.TrimSuffix(k.name, "Array")
		at := func(t Value, args []Value) (*dataView, []byte, bool) {
			d := this(t)
			i := toIndex(Arg(args, 0), "offset")
			if i+k.size > d.length {
				panic(RangeErrorf("out of bound"))
			}
			b := d.buffer.Internal.(*arrayBuffer).data[d.offset+i : d.offset+i+k.size]
			return d, b, false
		}
		rt.method(p, "get"+name, 1, func(t Value, args []Value) Value {
			_, b, _ := at(t, args)
			buf := append([]byte(nil), b...)
			if !Truthy(Arg(args, 1)) {
				slices.Reverse(buf)
			}
			return k.load(buf)
		})
		rt.method(p, "set"+name, 2, func(t Value, args []Value) Value {
			v := k.conv(Arg(args, 1))
			_, b, _ := at(t, args)
			buf := make([]byte, k.size)
			k.store(buf, v)
			if !Truthy(Arg(args, 2)) {
				slices.Reverse(buf)
			}
			copy(b, buf)
			return Undefined
		})
	}
}

// canonicalIndex reports whether key is a canonical numeric string, which
// typed arrays treat as an element access even when it is out of range,
// and the integer index if it is one.
func canonicalIndex(key PropKey) (i int, numeric, isIndex bool) {
	if n, ok := arrayIndex(key); ok {
		return n, true, true
	}
	s, ok := key.(string)
	if !ok || s == "" {
		return 0, false, false
	}
	if c := s[0]; c != '-' && c != 'I' && c != 'N' && (c < '0' || c > '9') {
		return 0, false, false
	}
	if s == "-0" {
		return 0, true, false
	}
	n := StringToNumber(s)
	if NumberToString(n) != s {
		return 0, false, false
	}
	return 0, true, false
}
