package js

import (
	"math"
	"math/big"
	"strconv"
	"unsafe"
)

// Get is v[key] for any value: objects, and primitives through their
// prototypes.
func (rt *Realm) Get(v Value, key PropKey) Value {
	switch x := v.(type) {
	case *Object:
		return x.Get(key)
	case string:
		if key == "length" {
			return Box(float64(rt.Len16(x)))
		}
		if i, ok := arrayIndex(key); ok {
			if u := rt.UnitAt(x, i); u >= 0 {
				return rt.charAt(x, i)
			}
			return Undefined
		}
		return rt.StringPrototype.GetFrom(key, v)
	case float64:
		return rt.NumberPrototype.GetFrom(key, v)
	case bool:
		return rt.BooleanPrototype.GetFrom(key, v)
	case *Symbol:
		if key == "description" {
			return x.Description
		}
		return rt.SymbolPrototype.GetFrom(key, v)
	case *big.Int:
		return rt.BigIntPrototype.GetFrom(key, v)
	case undefinedType, nullType:
		panic(TypeErrorf("Cannot read properties of %s (reading '%s')", ToString(v), keyName(key)))
	}
	panic(TypeErrorf("unknown value of Go type %T", v))
}

// asciiChars holds the one-character ASCII strings as Values.
var asciiChars = func() (out [128]Value) {
	for i := range out {
		out[i] = string(rune(i))
	}
	return
}()

func (rt *Realm) charAt(s string, i int) Value {
	if rt.isASCII(s) {
		return asciiChars[s[i]]
	}
	u := rt.units16(s)[i]
	if u < 128 {
		return asciiChars[u]
	}
	return FromUnits([]uint16{u})
}

// GetV is v[k] where k is any value, with a fast path for array indexes.
func (rt *Realm) GetV(v Value, k Value) Value {
	if str, ok := v.(string); ok {
		if n, ok := k.(float64); ok {
			if i := int(n); float64(i) == n && i >= 0 {
				if rt.UnitAt(str, i) >= 0 {
					return rt.charAt(str, i)
				}
				return Undefined
			}
		}
	}
	if o, ok := v.(*Object); ok && o.typedOf() != nil {
		if n, ok := k.(float64); ok {
			if i := int(n); float64(i) == n && i >= 0 && i < o.typedOf().length {
				return o.typedOf().at(i)
			}
		}
	}
	if o, ok := v.(*Object); ok && o.array != nil {
		if n, ok := k.(float64); ok {
			if i := int(n); float64(i) == n && i >= 0 {
				if a := *o.array; i < len(a) && a[i] != hole {
					return a[i]
				}
				return o.proto.Get(NumberToString(n))
			}
		}
	}
	return rt.Get(v, ToPropertyKey(k))
}

// GetOptional is v?.[key]: undefined when v is nullish.
func (rt *Realm) GetOptional(v Value, key PropKey) Value {
	if IsNullish(v) {
		return Undefined
	}
	return rt.Get(v, key)
}

// Set is v[key] = val in strict mode code.
func Set(v Value, key PropKey, val Value) {
	o, ok := v.(*Object)
	if !ok {
		if IsNullish(v) {
			panic(TypeErrorf("Cannot set properties of %s (setting '%s')", ToString(v), keyName(key)))
		}
		panic(TypeErrorf("Cannot create property '%s' on %s '%s'", keyName(key), Typeof(v), ToString(v)))
	}
	o.Set(key, val)
}

// SetV is v[k] = val where k is any value.
func SetV(v Value, k Value, val Value) {
	if o, ok := v.(*Object); ok && o.typedOf() != nil {
		if n, ok := k.(float64); ok {
			if i := int(n); float64(i) == n && i >= 0 && i < o.typedOf().length {
				o.typedOf().put(i, val)
				return
			}
		}
	}
	if o, ok := v.(*Object); ok && o.array != nil && o.ext == extOpen {
		if n, ok := k.(float64); ok {
			if i := int(n); float64(i) == n && i >= 0 && i < len(*o.array) {
				(*o.array)[i] = val
				return
			}
		}
	}
	Set(v, ToPropertyKey(k), val)
}

// Add is the + operator.
func (rt *Realm) Add(a, b Value) Value {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return rt.box.Num(x + y)
		}
	}
	if x, ok := a.(string); ok {
		if y, ok := b.(string); ok {
			return rt.box.Str(rt.Concat(x, y))
		}
	}
	pa, pb := ToPrimitive(a, "default"), ToPrimitive(b, "default")
	if sa, ok := pa.(string); ok {
		return rt.box.Str(rt.Concat(sa, ToString(pb)))
	}
	if sb, ok := pb.(string); ok {
		return rt.box.Str(rt.Concat(ToString(pa), sb))
	}
	if x, y, ok := bigints(pa, pb); ok {
		return new(big.Int).Add(x, y)
	}
	return rt.box.Num(ToNumber(pa) + ToNumber(pb))
}

// Sub is the - operator.
func Sub(a, b Value) Value {
	x, y, bx, by, isBig := operands(a, b)
	if isBig {
		return new(big.Int).Sub(bx, by)
	}
	return Box(x - y)
}

// Mul is the * operator.
func Mul(a, b Value) Value {
	x, y, bx, by, isBig := operands(a, b)
	if isBig {
		return new(big.Int).Mul(bx, by)
	}
	return Box(x * y)
}

// Div is the / operator.
func Div(a, b Value) Value {
	x, y, bx, by, isBig := operands(a, b)
	if isBig {
		if by.Sign() == 0 {
			panic(RangeErrorf("Division by zero"))
		}
		return new(big.Int).Quo(bx, by) // truncates toward zero, as JavaScript does
	}
	return Box(x / y)
}

// Mod is the % operator: the result has the dividend's sign.
func Mod(a, b Value) Value {
	x, y, bx, by, isBig := operands(a, b)
	if isBig {
		if by.Sign() == 0 {
			panic(RangeErrorf("Division by zero"))
		}
		return new(big.Int).Rem(bx, by) // the dividend's sign
	}
	if math.IsInf(y, 0) && !math.IsInf(x, 0) {
		return Box(x)
	}
	if i, j := int64(x), int64(y); float64(i) == x && float64(j) == y && j != 0 && i > -1<<53 && i < 1<<53 && j > -1<<53 && j < 1<<53 {
		// Integers, as i % n mostly has: no division of floats.
		if r := i % j; r != 0 || !math.Signbit(x) {
			return Box(float64(r))
		}
		return NegZero // the dividend's sign, as -4 % 2 is -0
	}
	return Box(math.Mod(x, y))
}

// Pow is **, where JavaScript differs from math.Pow: 1 ** NaN and
// (-1) ** ±Infinity are NaN.
func Pow(a, b Value) Value {
	x, y, bx, by, isBig := operands(a, b)
	if isBig {
		if by.Sign() < 0 {
			panic(RangeErrorf("Exponent must be non-negative"))
		}
		return new(big.Int).Exp(bx, by, nil)
	}
	if math.IsNaN(y) {
		return math.NaN()
	}
	if math.Abs(x) == 1 && math.IsInf(y, 0) {
		return math.NaN()
	}
	return Box(math.Pow(x, y))
}

// Neg is unary -.
func Neg(a Value) Value {
	if b, ok := ToPrimitive(a, "number").(*big.Int); ok {
		return new(big.Int).Neg(b)
	}
	return Box(-ToNumber(a))
}

// Plus is unary +.
func Plus(a Value) Value { return Box(ToNumber(a)) }

// BitAnd is &.
func BitAnd(a, b Value) Value {
	if i, j, ok := int32s(a, b); ok {
		return Box(float64(i & j))
	}
	if x, y, ok := bigintOperands(a, b); ok {
		return new(big.Int).And(x, y)
	}
	return Box(float64(ToInt32(a) & ToInt32(b)))
}

// int32s is the bitwise operators' common case: two numbers that are
// int32s already, as flags are.
func int32s(a, b Value) (int32, int32, bool) {
	x, ok := a.(float64)
	if !ok {
		return 0, 0, false
	}
	y, ok := b.(float64)
	if !ok {
		return 0, 0, false
	}
	i, j := int32(x), int32(y)
	return i, j, float64(i) == x && float64(j) == y
}

// BitAndIs is (a & b) === n for a number literal n, without boxing the
// result: Svelte tests its flags this way all the time.
func BitAndIs(a, b Value, n float64) bool {
	if i, j, ok := int32s(a, b); ok {
		return float64(i&j) == n
	}
	if _, _, ok := bigintOperands(a, b); ok {
		return false // a BigInt is never === a number
	}
	return float64(ToInt32(a)&ToInt32(b)) == n
}

// BitAndTruthy is a & b as a condition.
func BitAndTruthy(a, b Value) bool {
	if i, j, ok := int32s(a, b); ok {
		return i&j != 0
	}
	if x, y, ok := bigintOperands(a, b); ok {
		return new(big.Int).And(x, y).Sign() != 0
	}
	return ToInt32(a)&ToInt32(b) != 0
}

// BitOr is |.
func BitOr(a, b Value) Value {
	if i, j, ok := int32s(a, b); ok {
		return Box(float64(i | j))
	}
	if x, y, ok := bigintOperands(a, b); ok {
		return new(big.Int).Or(x, y)
	}
	return Box(float64(ToInt32(a) | ToInt32(b)))
}

// BitXor is ^.
func BitXor(a, b Value) Value {
	if i, j, ok := int32s(a, b); ok {
		return Box(float64(i ^ j))
	}
	if x, y, ok := bigintOperands(a, b); ok {
		return new(big.Int).Xor(x, y)
	}
	return Box(float64(ToInt32(a) ^ ToInt32(b)))
}

// BitNot is ~.
func BitNot(a Value) Value {
	if b, ok := ToPrimitive(a, "number").(*big.Int); ok {
		return new(big.Int).Not(b)
	}
	return Box(float64(^ToInt32(a)))
}

// Shl is <<.
func Shl(a, b Value) Value {
	if x, y, ok := bigintOperands(a, b); ok {
		return shiftBig(x, y)
	}
	return Box(float64(ToInt32(a) << (ToUint32(b) & 31)))
}

// Shr is >>.
func Shr(a, b Value) Value {
	if x, y, ok := bigintOperands(a, b); ok {
		return shiftBig(x, new(big.Int).Neg(y))
	}
	return Box(float64(ToInt32(a) >> (ToUint32(b) & 31)))
}

// UShr is >>>.
func UShr(a, b Value) Value { return Box(float64(ToUint32(a) >> (ToUint32(b) & 31))) }

// StrictEquals is ===.
func StrictEquals(a, b Value) bool {
	// By the interfaces' words: values of different types are never
	// equal, and objects, symbols, undefined and null are equal by type
	// and pointer, without the runtime's equality call.
	ea, eb := (*eface)(unsafe.Pointer(&a)), (*eface)(unsafe.Pointer(&b))
	if ea.typ != eb.typ {
		return false
	}
	switch ea.typ {
	case objectType, symbolType:
		return ea.data == eb.data
	case float64Type:
		return *(*float64)(ea.data) == *(*float64)(eb.data) // NaN != NaN, and 0 == -0
	case stringType:
		return *(*string)(ea.data) == *(*string)(eb.data)
	case undefinedTyp, nullTyp:
		return true
	}
	if x, ok := a.(*big.Int); ok {
		return x.Cmp(b.(*big.Int)) == 0
	}
	return a == b
}

// SameValueZero is SameValueZero, for includes and Map keys.
func SameValueZero(a, b Value) bool {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return x == y || (math.IsNaN(x) && math.IsNaN(y))
		}
		return false
	}
	return StrictEquals(a, b)
}

// SameValue is Object.is.
func SameValue(a, b Value) bool {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			if x == 0 && y == 0 {
				return math.Signbit(x) == math.Signbit(y)
			}
			return x == y || (math.IsNaN(x) && math.IsNaN(y))
		}
		return false
	}
	return StrictEquals(a, b)
}

// LooseEquals is ==.
func LooseEquals(a, b Value) bool {
	switch {
	case sameType(a, b):
		return StrictEquals(a, b)
	case IsNullish(a) && IsNullish(b):
		return true
	case IsNullish(a) || IsNullish(b):
		return false
	}
	if eq, ok := looseBigInt(a, b); ok {
		return eq
	}
	switch x := a.(type) {
	case float64:
		if s, ok := b.(string); ok {
			return x == StringToNumber(s)
		}
	case string:
		if y, ok := b.(float64); ok {
			return StringToNumber(x) == y
		}
	case bool:
		return LooseEquals(boolNum(x), b)
	}
	if y, ok := b.(bool); ok {
		return LooseEquals(a, boolNum(y))
	}
	_, aObj := a.(*Object)
	_, bObj := b.(*Object)
	if bObj && !aObj { // a is a string, number or symbol here
		return LooseEquals(a, ToPrimitive(b, "default"))
	}
	if aObj && !bObj {
		return LooseEquals(ToPrimitive(a, "default"), b)
	}
	return false
}

func boolNum(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func sameType(a, b Value) bool {
	switch a.(type) {
	case float64:
		_, ok := b.(float64)
		return ok
	case string:
		_, ok := b.(string)
		return ok
	case bool:
		_, ok := b.(bool)
		return ok
	case undefinedType:
		return b == Undefined
	case nullType:
		return b == Null
	case *Object:
		_, ok := b.(*Object)
		return ok
	case *Symbol:
		_, ok := b.(*Symbol)
		return ok
	case *big.Int:
		_, ok := b.(*big.Int)
		return ok
	}
	return false
}

// lessThan is IsLessThan: it returns -1 for undefined (a NaN was involved),
// 0 for false and 1 for true.
func (rt *Realm) lessThan(a, b Value, leftFirst bool) int {
	var pa, pb Value
	if leftFirst {
		pa, pb = ToPrimitive(a, "number"), ToPrimitive(b, "number")
	} else {
		pb, pa = ToPrimitive(b, "number"), ToPrimitive(a, "number")
	}
	if sa, ok := pa.(string); ok {
		if sb, ok := pb.(string); ok {
			if rt.CompareStrings(sa, sb) < 0 {
				return 1
			}
			return 0
		}
	}
	if r, ok := lessBigInt(pa, pb); ok {
		return r
	}
	x, y := ToNumber(pa), ToNumber(pb)
	if math.IsNaN(x) || math.IsNaN(y) {
		return -1
	}
	if x < y {
		return 1
	}
	return 0
}

// Less is <.
func (rt *Realm) Less(a, b Value) bool {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return x < y
		}
	}
	return rt.lessThan(a, b, true) == 1
}

// Greater is >.
func (rt *Realm) Greater(a, b Value) bool {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return x > y
		}
	}
	return rt.lessThan(b, a, false) == 1
}

// LessEq is <=.
func (rt *Realm) LessEq(a, b Value) bool {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return x <= y
		}
	}
	return rt.lessThan(b, a, false) == 0
}

// GreaterEq is >=.
func (rt *Realm) GreaterEq(a, b Value) bool {
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return x >= y
		}
	}
	return rt.lessThan(a, b, true) == 0
}

// InstanceOf is instanceof.
func (rt *Realm) InstanceOf(v Value, ctor Value) bool {
	c, ok := ctor.(*Object)
	if !ok || c.call == nil {
		panic(TypeErrorf("Right-hand side of 'instanceof' is not callable"))
	}
	if h, ok := c.Get(symbolHasInstance).(*Object); ok && h.call != nil && h != rt.defaultHasInstance {
		return Truthy(h.invoke(c, v))
	}
	o, ok := v.(*Object)
	if !ok {
		return false
	}
	proto, ok := c.Get("prototype").(*Object)
	if !ok {
		panic(TypeErrorf("Function has non-object prototype in instanceof check"))
	}
	for p := o.proto; p != nil; p = p.proto {
		if p == proto {
			return true
		}
	}
	return false
}

var symbolHasInstance = &Symbol{"Symbol.hasInstance"}

// symbolIsConcatSpreadable is Symbol.isConcatSpreadable, which concat reads.
var symbolIsConcatSpreadable = &Symbol{"Symbol.isConcatSpreadable"}

// In is the in operator.
func In(key Value, obj Value) bool {
	o, ok := obj.(*Object)
	if !ok {
		panic(TypeErrorf("Cannot use 'in' operator to search for '%s' in %s", ToString(key), ToString(obj)))
	}
	return o.Has(ToPropertyKey(key))
}

// Delete is the delete operator on v[key].
func Delete(v Value, key PropKey) bool {
	o, ok := v.(*Object)
	if !ok {
		if IsNullish(v) {
			panic(TypeErrorf("Cannot convert undefined or null to object"))
		}
		return true
	}
	if !o.Delete(key) {
		// Only a proxy's trap says no: strict mode code throws.
		panic(TypeErrorf("'deleteProperty' on proxy: trap returned falsish for property '%s'", keyName(key)))
	}
	return true
}

// Nullish is a ?? b's test.
func Nullish(v Value) bool { return IsNullish(v) }

// Itoa formats an integer index as a property key.
func Itoa(i int) string {
	if i >= 0 && i < len(smallInts) {
		return smallInts[i]
	}
	return strconv.Itoa(i)
}

// Inc is x + 1 for x++ and ++x.
func Inc(v Value) Value {
	if x, ok := v.(float64); ok {
		return Box(x + 1)
	}
	if b, ok := ToPrimitive(v, "number").(*big.Int); ok {
		return new(big.Int).Add(b, big.NewInt(1))
	}
	return Box(ToNumber(v) + 1)
}

// Dec is x - 1 for x-- and --x.
func Dec(v Value) Value {
	if x, ok := v.(float64); ok {
		return Box(x - 1)
	}
	if b, ok := ToPrimitive(v, "number").(*big.Int); ok {
		return new(big.Int).Sub(b, big.NewInt(1))
	}
	return Box(ToNumber(v) - 1)
}

// V is v. Compiled code wraps a variable read in it to keep the read in
// order with the calls around it (see internal/native).
func V(v Value) Value { return v }
