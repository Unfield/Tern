package js

// CommonJS interop, as Rolldown's runtime does it (__toESM, __toCommonJS),
// so compiled CommonJS modules behave as they do in the bundle.

// CJSModule makes a CommonJS module's module object, { exports: {} }.
func (rt *Realm) CJSModule() *Object {
	m := rt.NewPlainObject()
	m.Set("exports", rt.NewPlainObject())
	return m
}

// MissingRequire stands for require() of a module the IR doesn't have,
// such as a Node built-in: calling it raises Unsupported.
func MissingRequire(spec string) Value {
	panic(NotSupported("require(%q)", spec))
}

// ToESM is how an ES module sees a CommonJS module's module.exports: an
// object with getters for module.exports's own properties, and a default
// export. In Node's mode the default is module.exports; otherwise, for a
// module marked __esModule that has its own default, it is that.
func (rt *Realm) ToESM(mod Value, nodeMode bool) Value {
	var target *Object
	switch mod.(type) {
	case undefinedType, nullType:
		target = rt.NewPlainObject()
	default:
		target = NewObject(rt.ToObject(mod).Proto())
	}
	if nodeMode || !Truthy(mod) || !Truthy(rt.Get(mod, "__esModule")) || !rt.ToObject(mod).HasOwn("default") {
		target.add(prop{key: "default", value: mod, enumerable: true})
	}
	rt.copyProps(target, mod, "")
	return target
}

// ToCommonJS is require() of an ES module: an object marked __esModule
// with getters for the namespace's exports, or its export named
// "module.exports" if it has one.
func (rt *Realm) ToCommonJS(ns Value) Value {
	o := rt.ToObject(ns)
	if o.HasOwn("module.exports") {
		return o.Get("module.exports")
	}
	to := rt.NewPlainObject()
	to.add(prop{key: "__esModule", value: true})
	rt.copyProps(to, ns, "")
	return to
}

// copyProps is Rolldown's __copyProps: a getter on to for each own string
// key of from that to doesn't have.
func (rt *Realm) copyProps(to *Object, from Value, except string) {
	o, ok := from.(*Object)
	if !ok {
		return
	}
	for _, k := range o.OwnKeys(false, false) {
		if to.HasOwn(k) || k == PropKey(except) {
			continue
		}
		key := k
		enumerable := true
		var get *Object
		if d, ok := o.descriptor(rt, key).(*Object); ok {
			enumerable = Truthy(d.Get("enumerable"))
			if g, ok := d.Get("get").(*Object); ok && !Truthy(d.Get("configurable")) {
				get = g
			}
		}
		if get == nil {
			get = rt.NewFunction("", 0, func(Value, []Value) Value { return rt.Get(o, key) })
		}
		to.add(prop{key: key, get: get, accessor: true, enumerable: enumerable})
	}
}
