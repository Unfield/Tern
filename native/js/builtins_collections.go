package js

import (
	"hash/maphash"
	"math"
	"math/big"
	"unsafe"
)

// Map and Set keep insertion order; keys compare with SameValueZero.
//
// An ordered is the entries in insertion order, and an open-addressing
// hash table of indexes into them. A deleted entry stays in place as
// deleted, so iterators, which hold an index, see the entries after it;
// clear starts over (gen).
type ordered struct {
	ents []entry
	// table holds, per slot, the entry's index plus one in the low 32
	// bits and the key's hash's high 32 bits above them; 0 is an empty
	// slot, tombstone one whose entry was deleted. Its length is a power
	// of two, at most three quarters used.
	table []uint64
	live  int
	used  int // slots that aren't empty: live entries and tombstones
	// gen counts clears: an iterator from before one starts over, at
	// the entries added since.
	gen int
}

type entry struct{ k, v Value }

const tombstone = 1<<32 - 1

var hashSeed = maphash.MakeSeed()

// hashKey hashes a key so that keys equal under SameValueZero hash alike:
// objects and symbols by identity, strings and BigInts by content, numbers
// by value with -0 as +0 and one NaN.
func hashKey(k Value) uint64 {
	e := (*eface)(unsafe.Pointer(&k))
	var x uint64
	switch e.typ {
	case objectType, symbolType:
		x = uint64(uintptr(e.data))
	case stringType:
		return maphash.String(hashSeed, *(*string)(e.data))
	case float64Type:
		f := *(*float64)(e.data)
		switch {
		case f == 0:
			f = 0
		case f != f:
			f = math.NaN()
		}
		x = math.Float64bits(f)
	default:
		switch v := k.(type) {
		case bool:
			if v {
				x = 1
			} else {
				x = 2
			}
		case *big.Int:
			return maphash.String(hashSeed, v.String())
		default:
			x = uint64(uintptr(e.typ)) // undefined, null: one of each
		}
	}
	// splitmix64's finalizer.
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

func newOrdered(size int) *ordered {
	m := &ordered{}
	if size > 0 {
		m.ents = make([]entry, 0, size)
		m.table = make([]uint64, tableSize(size))
	}
	return m
}

// tableSize is the table length for n entries: a power of two at least
// twice n.
func tableSize(n int) int {
	size := 8
	for size < 2*n {
		size *= 2
	}
	return size
}

var deleted = &Symbol{"deleted"}

// find returns key's entry's index, or -1, and its slot or the first free
// slot (-1 if the table is empty).
func (m *ordered) find(k Value, h uint64) (int, int) {
	if len(m.table) == 0 {
		return -1, -1
	}
	mask := uint64(len(m.table) - 1)
	hi := h >> 32
	free := -1
	for i := h & mask; ; i = (i + 1) & mask {
		t := m.table[i]
		switch {
		case t == 0:
			if free < 0 {
				free = int(i)
			}
			return -1, free
		case t&tombstone == tombstone:
			if free < 0 {
				free = int(i)
			}
		case t>>32 == hi:
			if e := int(t&tombstone) - 1; SameValueZero(m.ents[e].k, k) {
				return e, int(i)
			}
		}
	}
}

func (m *ordered) get(k Value) (Value, bool) {
	if e, _ := m.find(k, hashKey(k)); e >= 0 {
		return m.ents[e].v, true
	}
	return Undefined, false
}

func (m *ordered) set(k, v Value) {
	h := hashKey(k)
	e, slot := m.find(k, h)
	if e >= 0 {
		m.ents[e].v = v
		return
	}
	if f, ok := k.(float64); ok && f == 0 {
		k = 0.0 // -0 is stored as +0
	}
	if slot < 0 || (m.table[slot] == 0 && (m.used+1)*4 > len(m.table)*3) {
		m.rehash(m.live + 1)
		_, slot = m.find(k, h)
	}
	if m.table[slot] == 0 {
		m.used++
	}
	m.table[slot] = h>>32<<32 | uint64(len(m.ents)+1)
	m.ents = append(m.ents, entry{k, v})
	m.live++
}

// rehash makes a table for n live entries, without the tombstones.
func (m *ordered) rehash(n int) {
	m.table = make([]uint64, tableSize(n))
	m.used = 0
	mask := uint64(len(m.table) - 1)
	for e := range m.ents {
		if m.ents[e].k == Value(deleted) {
			continue
		}
		h := hashKey(m.ents[e].k)
		i := h & mask
		for m.table[i] != 0 {
			i = (i + 1) & mask
		}
		m.table[i] = h>>32<<32 | uint64(e+1)
		m.used++
	}
}

func (m *ordered) del(k Value) bool {
	e, slot := m.find(k, hashKey(k))
	if e < 0 {
		return false
	}
	m.table[slot] = tombstone
	m.ents[e] = entry{deleted, Undefined}
	m.live--
	return true
}

func (m *ordered) clear() {
	clear(m.ents)
	m.ents = m.ents[:0]
	clear(m.table)
	m.live, m.used = 0, 0
	m.gen++
}

// cursor visits entries added during iteration too, as Map iteration
// does: each call returns the next entry's key and value.
func (m *ordered) cursor() func() (k, v Value, ok bool) {
	i, gen := 0, m.gen
	return func() (Value, Value, bool) {
		if gen != m.gen {
			i, gen = 0, m.gen // cleared: what is there now was added since
		}
		for i < len(m.ents) {
			e := m.ents[i]
			i++
			if e.k == Value(deleted) {
				continue
			}
			return e.k, e.v, true
		}
		return Undefined, Undefined, false
	}
}

// iterate is a cursor's keys, values or [key, value] entries.
func (m *ordered) iterate(rt *Realm, kind string) func() (Value, bool) {
	next := m.cursor()
	switch kind {
	case "keys":
		return func() (Value, bool) { k, _, ok := next(); return k, ok }
	case "values":
		return func() (Value, bool) { _, v, ok := next(); return v, ok }
	}
	return func() (Value, bool) {
		k, v, ok := next()
		if !ok {
			return Undefined, false
		}
		return rt.NewArray([]Value{k, v}), true
	}
}

func (rt *Realm) setupCollections() {
	collection := func(name string, isSet, weak bool) {
		proto := &Object{proto: rt.ObjectPrototype}
		proto.DefineHidden(SymbolToStringTag, name)
		this := func(v Value) *ordered {
			if o, ok := v.(*Object); ok && o.Class == name {
				if m, ok := o.Internal.(*ordered); ok { // a proxy has the class, not the data
					return m
				}
			}
			panic(TypeErrorf("Method %s.prototype called on incompatible receiver", name))
		}
		ctor := rt.NewConstructor(name, 0, nil, func(args []Value, nt *Object) Value {
			o := OrdinaryCreateFromConstructor(nt, proto)
			it := Arg(args, 0)
			size := 0
			if a, ok := it.(*Object); ok && a.array != nil {
				size = len(*a.array) // a hint: new Set(array) is common
			}
			m := newOrdered(size)
			o.Class, o.Internal = name, m
			if !IsNullish(it) {
				rt.ForOf(it, func(e Value) bool {
					if isSet {
						m.set(e, e)
					} else {
						m.set(rt.Get(e, "0"), rt.Get(e, "1"))
					}
					return true
				})
			}
			return o
		}, proto)
		rt.Global.DefineHidden(name, ctor)
		// Map's and Set's own methods are fast (see fastCall), not
		// WeakMap's and WeakSet's: the class is checked there.
		fast := func(kind uint8) uint8 {
			if weak {
				return 0
			}
			return kind
		}
		has, del := fastMapHas, fastMapDelete
		if isSet {
			has, del = fastSetHas, fastSetDelete
		}
		rt.fastMethod(proto, "has", 1, fast(has), func(t Value, args []Value) Value { _, ok := this(t).get(Arg(args, 0)); return ok })
		rt.fastMethod(proto, "delete", 1, fast(del), func(t Value, args []Value) Value { return this(t).del(Arg(args, 0)) })
		if isSet {
			rt.fastMethod(proto, "add", 1, fast(fastSetAdd), func(t Value, args []Value) Value { this(t).set(Arg(args, 0), Arg(args, 0)); return t })
		} else {
			rt.fastMethod(proto, "get", 1, fast(fastMapGet), func(t Value, args []Value) Value { v, _ := this(t).get(Arg(args, 0)); return v })
			rt.fastMethod(proto, "set", 2, fast(fastMapSet), func(t Value, args []Value) Value { this(t).set(Arg(args, 0), Arg(args, 1)); return t })
		}
		if weak {
			return
		}
		rt.method(proto, "clear", 0, func(t Value, _ []Value) Value { this(t).clear(); return Undefined })
		proto.DefineAccessor("size", rt.NewFunction("get size", 0, func(t Value, _ []Value) Value { return Box(float64(this(t).live)) }), nil, false)
		rt.method(proto, "forEach", 1, func(t Value, args []Value) Value {
			f := callback(args, "forEach")
			next := this(t).cursor()
			for {
				k, v, ok := next()
				if !ok {
					return Undefined
				}
				f.invoke(Arg(args, 1), v, k, t)
			}
		})
		rt.method(proto, "keys", 0, func(t Value, _ []Value) Value { return rt.NewIterator(this(t).iterate(rt, "keys")) })
		vals := rt.method(proto, "values", 0, func(t Value, _ []Value) Value { return rt.NewIterator(this(t).iterate(rt, "values")) })
		ents := rt.method(proto, "entries", 0, func(t Value, _ []Value) Value {
			if isSet {
				next := this(t).iterate(rt, "keys")
				return rt.NewIterator(func() (Value, bool) {
					k, ok := next()
					if !ok {
						return Undefined, false
					}
					return rt.NewArray([]Value{k, k}), true
				})
			}
			return rt.NewIterator(this(t).iterate(rt, "entries"))
		})
		if isSet {
			proto.DefineHidden(SymbolIterator, vals)
			if !weak {
				rt.setValues = vals
			}
		} else {
			proto.DefineHidden(SymbolIterator, ents)
			if !weak {
				rt.mapEntries = ents
			}
		}
	}
	collection("Map", false, false)
	collection("Set", true, false)
	collection("WeakMap", false, true)
	collection("WeakSet", true, true)
}
