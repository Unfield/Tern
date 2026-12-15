package js

import (
	"testing"
	"unsafe"
)

// TestObjectSize keeps Object small: an app keeps a hundred thousand of
// them. Rarely used fields go in objectExt.
func TestObjectSize(t *testing.T) {
	if s := unsafe.Sizeof(Object{}); s > 128 {
		t.Fatalf("Object is %d bytes", s)
	}
}

// TestSlotsGrow: objects built the same way, as a class's instances,
// get room for exactly their properties once the first one has shown
// how many there are.
func TestSlotsGrow(t *testing.T) {
	rt := NewRealm()
	proto := rt.NewPlainObject()
	keys := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	build := func() *Object {
		o := NewObject(proto)
		for i, k := range keys {
			o.Set(k, float64(i))
		}
		return o
	}
	build()
	o := build()
	if len(o.slots) != len(keys) || cap(o.slots) != len(keys) {
		t.Fatalf("slots %d of %d", len(o.slots), cap(o.slots))
	}
	for i, k := range keys {
		if o.Get(k) != float64(i) {
			t.Fatalf("%s = %v", k, o.Get(k))
		}
	}
	// A property past the known ones grows by half, not double.
	o.Set("z", 1.0)
	if c := cap(o.slots); c > len(keys)*3/2+1 {
		t.Fatalf("cap %d", c)
	}
}

// TestFunctionConstruct: a function expression is constructible without
// a construct closure of its own.
func TestFunctionConstruct(t *testing.T) {
	rt := NewRealm()
	f := rt.NonArrow(rt.NewFunction("F", 0, func(this Value, args []Value) Value {
		this.(*Object).Set("x", 1.0)
		return Undefined
	}))
	if f.x != nil {
		t.Error("NonArrow made an objectExt")
	}
	o, ok := Construct(f).(*Object)
	if !ok || o.Get("x") != 1.0 {
		t.Fatalf("new F() = %v", o)
	}
	if !IsConstructor(f) {
		t.Error("not a constructor")
	}
}
