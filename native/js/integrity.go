package js

import (
	"cmp"
	"slices"
)

// Property descriptors and integrity levels: Object.defineProperty, the
// delete operator, Object.preventExtensions, seal and freeze, and their
// tests. Code runs in strict mode, so what the spec lets fail throws a
// TypeError; Reflect's functions catch it to return false.

// propDesc is a property descriptor, as ToPropertyDescriptor reads one:
// each field with whether the descriptor has it.
type propDesc struct {
	value                                 Value
	get, set                              *Object
	writable, enumerable, configurable    bool
	hasValue, hasWritable, hasGet, hasSet bool
	hasEnumerable, hasConfigurable        bool
}

func (d *propDesc) accessor() bool { return d.hasGet || d.hasSet }
func (d *propDesc) data() bool     { return d.hasValue || d.hasWritable }

// toPropDesc is ToPropertyDescriptor.
func toPropDesc(o *Object) propDesc {
	var d propDesc
	if d.hasEnumerable = o.Has("enumerable"); d.hasEnumerable {
		d.enumerable = Truthy(o.Get("enumerable"))
	}
	if d.hasConfigurable = o.Has("configurable"); d.hasConfigurable {
		d.configurable = Truthy(o.Get("configurable"))
	}
	if d.hasValue = o.Has("value"); d.hasValue {
		d.value = o.Get("value")
	}
	if d.hasWritable = o.Has("writable"); d.hasWritable {
		d.writable = Truthy(o.Get("writable"))
	}
	fn := func(name string) *Object {
		switch f := o.Get(name).(type) {
		case undefinedType:
			return nil
		case *Object:
			if f.call != nil {
				return f
			}
		}
		panic(TypeErrorf("%s must be a function: %s", map[string]string{"get": "Getter", "set": "Setter"}[name], ToDisplay(o.Get(name))))
	}
	if d.hasGet = o.Has("get"); d.hasGet {
		d.get = fn("get")
	}
	if d.hasSet = o.Has("set"); d.hasSet {
		d.set = fn("set")
	}
	if d.accessor() && d.data() {
		panic(TypeErrorf("Invalid property descriptor. Cannot both specify accessors and a value or writable attribute"))
	}
	return d
}

func cannotRedefine(key PropKey) *Throw {
	return TypeErrorf("Cannot redefine property: %s", keyName(key))
}

// checkRedefine throws when d would change cur, a non-configurable
// property, in a way the spec forbids (ValidateAndApplyPropertyDescriptor).
func checkRedefine(key PropKey, cur prop, d *propDesc) {
	if cur.configurable {
		return
	}
	if d.hasConfigurable && d.configurable || d.hasEnumerable && d.enumerable != cur.enumerable {
		panic(cannotRedefine(key))
	}
	switch {
	case !d.accessor() && !d.data():
	case d.accessor() != cur.accessor:
		panic(cannotRedefine(key))
	case cur.accessor:
		if d.hasGet && d.get != cur.get || d.hasSet && d.set != cur.set {
			panic(cannotRedefine(key))
		}
	case !cur.writable:
		if d.hasWritable && d.writable || d.hasValue && !SameValue(d.value, cur.value) {
			panic(cannotRedefine(key))
		}
	}
}

// DefineProperty is Object.defineProperty with the descriptor object.
func (o *Object) DefineProperty(key PropKey, desc *Object) {
	if o.proxyOf() != nil {
		o.proxyOf().defineProperty(key, desc)
		return
	}
	d := toPropDesc(desc)
	if t := o.typedOf(); t != nil {
		if i, num, idx := canonicalIndex(key); num {
			// IntegerIndexedDefineOwnProperty: an element is a writable,
			// enumerable, configurable data property, and stays one.
			if !idx || i >= t.length || d.hasConfigurable && !d.configurable || d.hasEnumerable && !d.enumerable || d.accessor() || d.hasWritable && !d.writable {
				panic(cannotRedefine(key))
			}
			if d.hasValue {
				t.put(i, d.value)
			}
			return
		}
	}
	if o.array != nil {
		if i, ok := arrayIndex(key); ok && !d.accessor() {
			o.defineElement(i, &d)
			return
		}
		if key == "length" {
			if d.accessor() || d.hasConfigurable && d.configurable || d.hasEnumerable && d.enumerable {
				panic(cannotRedefine(key))
			}
			if d.hasValue {
				n := ToNumber(d.value)
				if l := len(*o.array); n != float64(l) || o.ext != extFrozen {
					setLength(o, d.value)
				}
			}
			if d.hasWritable && d.writable && o.ext == extFrozen {
				panic(cannotRedefine(key))
			}
			return
		}
	}
	i := o.find(key)
	if i < 0 {
		if o.ext != extOpen {
			panic(TypeErrorf("Cannot define property %s, object is not extensible", keyName(key)))
		}
		p := prop{key: key, enumerable: d.enumerable, configurable: d.configurable}
		if d.accessor() {
			p.accessor, p.get, p.set = true, d.get, d.set
		} else {
			p.value, p.writable = d.value, d.writable
			if !d.hasValue {
				p.value = Undefined
			}
		}
		o.add(p)
		return
	}
	cur := o.propAt(i)
	checkRedefine(key, cur, &d)
	n := cur
	switch {
	case d.accessor():
		if !cur.accessor {
			n = prop{key: key, accessor: true, enumerable: cur.enumerable, configurable: cur.configurable}
		}
		if d.hasGet {
			n.get = d.get
		}
		if d.hasSet {
			n.set = d.set
		}
	case d.data():
		if cur.accessor {
			n = prop{key: key, value: Undefined, enumerable: cur.enumerable, configurable: cur.configurable}
		}
		if d.hasValue {
			n.value = d.value
		}
		if d.hasWritable {
			n.writable = d.writable
		}
	}
	if d.hasEnumerable {
		n.enumerable = d.enumerable
	}
	if d.hasConfigurable {
		n.configurable = d.configurable
	}
	o.setAt(i, n)
}

// defineElement is DefineProperty for an array's element i: elements are
// writable, enumerable and configurable data properties, unless the array
// is sealed or frozen.
func (o *Object) defineElement(i int, d *propDesc) {
	a := o.array
	if i >= len(*a) || (*a)[i] == hole {
		if o.ext != extOpen {
			panic(TypeErrorf("Cannot define property %d, object is not extensible", i))
		}
		v := d.value
		if !d.hasValue {
			v = Undefined
		}
		o.Set(indexKey(i), v)
		return
	}
	checkRedefine(indexKey(i), o.elementProp(i), d)
	if d.hasValue {
		(*a)[i] = d.value
	}
}

// elementProp describes an array's element i, which is there.
func (o *Object) elementProp(i int) prop {
	return prop{key: indexKey(i), value: (*o.array)[i], enumerable: true, writable: o.ext < extFrozen, configurable: o.ext < extSealed}
}

// Delete is the delete operator in strict mode: deleting a property that
// isn't configurable throws. It returns false when a proxy's trap says
// it failed.
func (o *Object) Delete(key PropKey) bool {
	if o.proxyOf() != nil {
		return o.proxyOf().deleteProperty(key)
	}
	if o.typedOf() != nil {
		if i, num, idx := canonicalIndex(key); num {
			if idx && i < o.typedOf().length {
				panic(TypeErrorf("Cannot delete property '%d' of [object %s]", i, o.Class))
			}
			return true
		}
	}
	if o.array != nil {
		if i, ok := arrayIndex(key); ok {
			if a := *o.array; i < len(a) && a[i] != hole {
				if o.ext >= extSealed {
					panic(TypeErrorf("Cannot delete property '%d' of [object Array]", i))
				}
				a[i] = hole
				o.holes = true
			}
			return true
		}
		if key == "length" {
			panic(TypeErrorf("Cannot delete property 'length' of [object Array]"))
		}
	}
	i := o.find(key)
	if i < 0 {
		return true
	}
	if o.shape.attrs[i]&attrConfigurable == 0 {
		class := o.Class
		if class == "" {
			class = "Object"
		}
		panic(TypeErrorf("Cannot delete property '%s' of #<%s>", keyName(key), class))
	}
	o.removeAt(i)
	return true
}

// removeAt takes away the own property in slot i, whatever its
// attributes.
func (o *Object) removeAt(i int) {
	o.reshape()
	s := o.shape
	s.keys = slices.Delete(s.keys, i, i+1)
	s.attrs = slices.Delete(s.attrs, i, i+1)
	s.index = nil
	o.slots = slices.Delete(o.slots, i, i+1)
	o.touched()
}

// setProtoOf is Object.setPrototypeOf: a non-extensible object's
// prototype can't change.
func (o *Object) setProtoOf(p *Object) {
	if p != o.proto && o.ext != extOpen && o.proxyOf() == nil {
		panic(TypeErrorf("#<%s> is not extensible", cmp.Or(o.Class, "Object")))
	}
	o.SetProto(p)
}

// close raises o's integrity level to level. o gets a shape of its own,
// which inline caches never remember, so that no cached transition adds
// a property to it.
func (o *Object) close(level uint8) {
	o.sh()
	o.ext = max(o.ext, level)
	o.reshape()
	o.touched()
}

// PreventExtensions is Object.preventExtensions: no property can be
// added to o from now on. It reports false when a proxy's trap refused.
func (o *Object) PreventExtensions() bool {
	if p := o.proxyOf(); p != nil {
		return p.preventExtensions()
	}
	o.close(extClosed)
	return true
}

// IsExtensible is Object.isExtensible.
func (o *Object) IsExtensible() bool {
	if p := o.proxyOf(); p != nil {
		return p.isExtensible()
	}
	return o.ext == extOpen
}

// Freeze is Object.freeze.
func (o *Object) Freeze() { o.setIntegrity(true) }

// Seal is Object.seal.
func (o *Object) Seal() { o.setIntegrity(false) }

// setIntegrity is SetIntegrityLevel: sealed, or frozen.
func (o *Object) setIntegrity(frozen bool) {
	if p := o.proxyOf(); p != nil {
		if !p.preventExtensions() {
			panic(TypeErrorf("'preventExtensions' on proxy: trap returned falsish"))
		}
		for _, k := range p.ownKeys(false, true) {
			d := p.rt.NewPlainObject()
			d.Define("configurable", false)
			if frozen {
				if cur, ok := p.ownDescriptor(k).(*Object); ok && !cur.Has("get") && !cur.Has("set") {
					d.Define("writable", false)
				}
			}
			p.defineProperty(k, d)
		}
		return
	}
	if t := o.typedOf(); t != nil && t.length > 0 {
		// Its elements can't be made read-only or permanent.
		what := "seal"
		if frozen {
			what = "freeze"
		}
		panic(TypeErrorf("Cannot %s array buffer views with elements", what))
	}
	level := extSealed
	if frozen {
		level = extFrozen
	}
	o.close(level)
	for i, a := range o.shape.attrs {
		if frozen && a&attrAccessor == 0 {
			a &^= attrWritable
		}
		o.shape.attrs[i] = a &^ attrConfigurable
	}
}

// IsFrozen is Object.isFrozen.
func (o *Object) IsFrozen() bool { return o.testIntegrity(true) }

// IsSealed is Object.isSealed.
func (o *Object) IsSealed() bool { return o.testIntegrity(false) }

// testIntegrity is TestIntegrityLevel: whether o is sealed, or frozen.
func (o *Object) testIntegrity(frozen bool) bool {
	if p := o.proxyOf(); p != nil {
		if p.isExtensible() {
			return false
		}
		for _, k := range p.ownKeys(false, true) {
			d, ok := p.ownDescriptor(k).(*Object)
			if !ok {
				continue
			}
			if Truthy(d.Get("configurable")) || frozen && Truthy(d.Get("writable")) {
				return false
			}
		}
		return true
	}
	if o.ext == extOpen {
		return false
	}
	if t := o.typedOf(); t != nil && t.length > 0 {
		return false // its elements are writable and configurable
	}
	if o.array != nil {
		if frozen && o.ext < extFrozen {
			return false // its length is writable
		}
		if o.ext < extSealed && slices.ContainsFunc(*o.array, func(v Value) bool { return v != hole }) {
			return false
		}
	}
	s := o.sh()
	for _, a := range s.attrs {
		if a&attrConfigurable != 0 || frozen && a&(attrAccessor|attrWritable) == attrWritable {
			return false
		}
	}
	return true
}
