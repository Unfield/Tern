package js

import "testing"

// TestToESM checks the ES module view of module.exports in both of
// Rolldown's modes; the conformance case in internal/native checks Node's
// against Node.
func TestToESM(t *testing.T) {
	marked := tr.NewPlainObject()
	marked.DefineProperty("__esModule", tr.Obj("value", true))
	marked.Set("default", "D")
	marked.Set("named", "N")
	plain := tr.NewPlainObject()
	plain.Set("named", "N")
	fn := tr.NewFunction("f", 0, func(Value, []Value) Value { return Undefined })

	for _, c := range []struct {
		name     string
		mod      Value
		nodeMode bool
		def      Value
	}{
		{"marked, Node's mode", marked, true, marked},
		{"marked", marked, false, "D"},
		{"unmarked", plain, false, plain},
		{"function", fn, false, fn},
		{"null", Null, false, Null},
	} {
		ns := tr.ToESM(c.mod, c.nodeMode).(*Object)
		if got := ns.Get("default"); got != c.def {
			t.Errorf("%s: default is %v, want %v", c.name, got, c.def)
		}
		if o, ok := c.mod.(*Object); ok && o.HasOwn("named") {
			if got := ns.Get("named"); got != "N" {
				t.Errorf("%s: named is %v", c.name, got)
			}
			// The getters read module.exports when used.
			o.Set("named", "changed")
			if got := ns.Get("named"); got != "changed" {
				t.Errorf("%s: named after a change is %v", c.name, got)
			}
			o.Set("named", "N")
		}
	}
	if tr.ToESM(fn, false).(*Object).Proto() != fn.Proto() {
		t.Error("the view of a function doesn't inherit what functions do")
	}
}

// TestToCommonJS checks require() of an ES module's namespace.
func TestToCommonJS(t *testing.T) {
	ns := NewNamespace()
	tr.ExportLive(ns, "a", func() Value { return "A" })
	cjs := tr.ToCommonJS(ns).(*Object)
	if cjs.Get("a") != "A" || cjs.Get("__esModule") != true {
		t.Errorf("got a=%v __esModule=%v", cjs.Get("a"), cjs.Get("__esModule"))
	}
	if keys := cjs.OwnKeys(true, false); len(keys) != 1 || keys[0] != "a" {
		t.Errorf("enumerable keys %v, want [a]", keys)
	}
	tr.ExportLive(ns, "module.exports", func() Value { return "whole" })
	if got := tr.ToCommonJS(ns); got != "whole" {
		t.Errorf(`with a "module.exports" export, got %v`, got)
	}
}
