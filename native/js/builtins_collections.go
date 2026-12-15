package js

import (
	"math/big"
)

// Map and Set keep insertion order; keys compare with SameValueZero.
type ordered struct {
	keys   []Value
	values []Value
	index  map[any]int
	live   int
	// gen counts clears: an iterator from before one starts over, at
	// the entries added since.
	gen int
}

// Keys in an ordered's index that aren't the value itself: NaN is one
// key, and so is each BigInt value. Strings, numbers and objects are
// their own keys, without an allocation, as Svelte's proxies look up
// their sources by property name on every access.
type (
	nanKey    struct{}
	bigIntKey string
)

func mapKey(v Value) any {
	switch x := v.(type) {
	case float64:
		if x == 0 {
			return 0.0 // -0 and +0 are one key
		}
		if x != x {
			return nanKey{}
		}
	case *big.Int:
		return bigIntKey(x.String()) // equal BigInts are one key
	}
	return v
}

func newOrdered(size int) *ordered {
	return &ordered{index: make(map[any]int, size), keys: make([]Value, 0, size), values: make([]Value, 0, size)}
}

var deleted = &Symbol{"deleted"}

func (m *ordered) get(k Value) (Value, bool) {
	if i, ok := m.index[mapKey(k)]; ok {
		return m.values[i], true
	}
	return Undefined, false
}

func (m *ordered) set(k, v Value) {
	key := mapKey(k)
	if i, ok := m.index[key]; ok {
		m.values[i] = v
		return
	}
	if f, ok := k.(float64); ok && f == 0 {
		k = 0.0
	}
	m.index[key] = len(m.keys)
	m.keys = append(m.keys, k)
	m.values = append(m.values, v)
	m.live++
}

func (m *ordered) del(k Value) bool {
	key := mapKey(k)
	i, ok := m.index[key]
	if !ok {
		return false
	}
	delete(m.index, key)
	m.keys[i] = deleted
	m.values[i] = Undefined
	m.live--
	return true
}

func (m *ordered) clear() {
	clear(m.keys)
	clear(m.values)
	m.keys, m.values = m.keys[:0], m.values[:0]
	clear(m.index)
	m.live = 0
	m.gen++
}

// iterate visits entries added during iteration too, as Map iteration does.
func (m *ordered) iterate(rt *Realm, kind string) func() (Value, bool) {
	i, gen := 0, m.gen
	return func() (Value, bool) {
		if gen != m.gen {
			i, gen = 0, m.gen // cleared: what is there now was added since
		}
		for i < len(m.keys) {
			k, v := m.keys[i], m.values[i]
			i++
			if k == deleted {
				continue
			}
			switch kind {
			case "keys":
				return k, true
			case "values":
				return v, true
			}
			return rt.NewArray([]Value{k, v}), true
		}
		return Undefined, false
	}
}

func (rt *Realm) setupCollections() {
	collection := func(name string, isSet, weak bool) {
		proto := &Object{proto: rt.ObjectPrototype}
		proto.DefineHidden(SymbolToStringTag, name)
		this := func(v Value) *ordered {
			if o, ok := v.(*Object); ok && o.Class == name {
				return o.Internal.(*ordered)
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
		rt.method(proto, "has", 1, func(t Value, args []Value) Value { _, ok := this(t).get(Arg(args, 0)); return ok })
		rt.method(proto, "delete", 1, func(t Value, args []Value) Value { return this(t).del(Arg(args, 0)) })
		if isSet {
			rt.method(proto, "add", 1, func(t Value, args []Value) Value { this(t).set(Arg(args, 0), Arg(args, 0)); return t })
		} else {
			rt.method(proto, "get", 1, func(t Value, args []Value) Value { v, _ := this(t).get(Arg(args, 0)); return v })
			rt.method(proto, "set", 2, func(t Value, args []Value) Value { this(t).set(Arg(args, 0), Arg(args, 1)); return t })
		}
		if weak {
			return
		}
		rt.method(proto, "clear", 0, func(t Value, _ []Value) Value { this(t).clear(); return Undefined })
		proto.DefineAccessor("size", rt.NewFunction("get size", 0, func(t Value, _ []Value) Value { return float64(this(t).live) }), nil, false)
		rt.method(proto, "forEach", 1, func(t Value, args []Value) Value {
			f := callback(args, "forEach")
			m := this(t)
			next := m.iterate(rt, "entries")
			for {
				e, ok := next()
				if !ok {
					return Undefined
				}
				kv := *e.(*Object).array
				f.invoke(Arg(args, 1), unhole(kv[1]), unhole(kv[0]), t)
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
		} else {
			proto.DefineHidden(SymbolIterator, ents)
		}
	}
	collection("Map", false, false)
	collection("Set", true, false)
	collection("WeakMap", false, true)
	collection("WeakSet", true, true)
}
