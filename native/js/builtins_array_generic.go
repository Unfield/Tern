package js

// The spec's steps for array methods called on an object that isn't an
// array, such as a Proxy of one (Svelte's $state arrays): they read and
// write only the elements the method touches, through the object's
// own [[Get]], [[Set]], [[HasProperty]] and [[Delete]], so a Proxy's
// traps run as often, and in the order, they would in an engine. Each
// returns ok false when this is an array, for the fast paths.

func genericOf(this Value) (*Object, bool) {
	o, ok := this.(*Object)
	if !ok || o.array != nil {
		return nil, false
	}
	return o, true
}

// lengthOf is LengthOfArrayLike.
func lengthOf(o *Object) int {
	n := ToIntegerOrInfinity(o.Get("length"))
	if n <= 0 {
		return 0
	}
	if n > 1<<53-1 {
		n = 1<<53 - 1
	}
	return int(n)
}

func setLen(o *Object, n int) { o.Set("length", float64(n)) }

// move copies element from to to, or deletes to if from is missing.
func move(o *Object, from, to int) {
	if k := indexKey(from); o.Has(k) {
		o.Set(indexKey(to), o.Get(k))
	} else {
		o.Delete(indexKey(to))
	}
}

func genericPush(o *Object, items []Value) Value {
	n := lengthOf(o)
	for _, v := range items {
		o.Set(indexKey(n), v)
		n++
	}
	setLen(o, n)
	return Box(float64(n))
}

func genericPop(o *Object) Value {
	n := lengthOf(o)
	if n == 0 {
		setLen(o, 0)
		return Undefined
	}
	k := indexKey(n - 1)
	v := o.Get(k)
	o.Delete(k)
	setLen(o, n-1)
	return v
}

func genericShift(o *Object) Value {
	n := lengthOf(o)
	if n == 0 {
		setLen(o, 0)
		return Undefined
	}
	first := o.Get("0")
	for k := 1; k < n; k++ {
		move(o, k, k-1)
	}
	o.Delete(indexKey(n - 1))
	setLen(o, n-1)
	return first
}

func genericUnshift(o *Object, items []Value) Value {
	n := lengthOf(o)
	if c := len(items); c > 0 {
		for k := n; k > 0; k-- {
			move(o, k-1, k+c-1)
		}
		for i, v := range items {
			o.Set(indexKey(i), v)
		}
	}
	setLen(o, n+len(items))
	return Box(float64(n + len(items)))
}

func (rt *Realm) genericSplice(o *Object, args []Value) Value {
	n := lengthOf(o)
	start := relIndex(Arg(args, 0), n, 0)
	del := 0
	switch {
	case len(args) == 0:
	case len(args) == 1:
		del = n - start
	default:
		d := ToIntegerOrInfinity(args[1])
		if d > 0 {
			del = int(min(d, float64(n-start)))
		}
	}
	var items []Value
	if len(args) > 2 {
		items = args[2:]
	}
	if isArray(o) {
		// ArraySpeciesCreate reads it; the result is a plain array here.
		o.Get("constructor")
	}
	removed := make([]Value, del)
	holes := false
	for k := 0; k < del; k++ {
		if key := indexKey(start + k); o.Has(key) {
			removed[k] = o.Get(key)
		} else {
			removed[k], holes = hole, true
		}
	}
	var out *Object
	if holes {
		out = rt.newHoley(removed)
	} else {
		out = rt.NewArray(removed)
	}
	c := len(items)
	switch {
	case c < del:
		for k := start; k < n-del; k++ {
			move(o, k+del, k+c)
		}
		for k := n; k > n-del+c; k-- {
			o.Delete(indexKey(k - 1))
		}
	case c > del:
		for k := n - del; k > start; k-- {
			move(o, k+del-1, k+c-1)
		}
	}
	for i, v := range items {
		o.Set(indexKey(start+i), v)
	}
	setLen(o, n-del+c)
	return out
}

func genericIndexOf(o *Object, args []Value) Value {
	n := lengthOf(o)
	x := Arg(args, 0)
	for k := relIndex(Arg(args, 1), n, 0); k < n; k++ {
		if key := indexKey(k); o.Has(key) && StrictEquals(o.Get(key), x) {
			return Box(float64(k))
		}
	}
	return -1.0
}

func genericLastIndexOf(o *Object, args []Value) Value {
	n := lengthOf(o)
	if n == 0 {
		return -1.0
	}
	from := n - 1
	if len(args) > 1 {
		f := ToIntegerOrInfinity(args[1])
		if f < 0 {
			f += float64(n)
		}
		if f < 0 {
			return -1.0
		}
		from = int(min(f, float64(n-1)))
	}
	x := Arg(args, 0)
	for k := from; k >= 0; k-- {
		if key := indexKey(k); o.Has(key) && StrictEquals(o.Get(key), x) {
			return Box(float64(k))
		}
	}
	return -1.0
}

func genericIncludes(o *Object, args []Value) Value {
	n := lengthOf(o)
	x := Arg(args, 0)
	for k := relIndex(Arg(args, 1), n, 0); k < n; k++ {
		if SameValueZero(o.Get(indexKey(k)), x) {
			return true
		}
	}
	return false
}

// genericFind is find, findIndex, findLast and findLastIndex: every
// element is read, holes as undefined, until the callback says yes.
func genericFind(o *Object, f *Object, t Value, last, index bool) Value {
	n := lengthOf(o)
	for i := 0; i < n; i++ {
		k := i
		if last {
			k = n - 1 - i
		}
		v := o.Get(indexKey(k))
		if Truthy(f.invoke(t, v, float64(k), o)) {
			if index {
				return Box(float64(k))
			}
			return v
		}
	}
	if index {
		return -1.0
	}
	return Undefined
}

// genericSome is some (want true) and every (want false): it skips
// missing elements and stops at the first answer.
func genericSome(o *Object, f *Object, t Value, want bool) Value {
	n := lengthOf(o)
	for k := 0; k < n; k++ {
		key := indexKey(k)
		if !o.Has(key) {
			continue
		}
		if Truthy(f.invoke(t, o.Get(key), float64(k), o)) == want {
			return want
		}
	}
	return !want
}
