package native

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Unfield/Tern/native/js"
)

var binaryOps = map[string]string{
	"+": "js.Add", "-": "js.Sub", "*": "js.Mul", "/": "js.Div", "%": "js.Mod", "**": "js.Pow",
	"&": "js.BitAnd", "|": "js.BitOr", "^": "js.BitXor", "<<": "js.Shl", ">>": "js.Shr", ">>>": "js.UShr",
}

var compareOps = map[string]string{
	"==": "js.LooseEquals", "===": "js.StrictEquals", "<": "js.Less", ">": "js.Greater", "<=": "js.LessEq", ">=": "js.GreaterEq",
	"in": "js.In", "instanceof": "js.InstanceOf",
}

// literalValue decodes a Literal's value exactly, keeping lone surrogates.
func literalValue(n *Node) (js.Value, bool) {
	raw := n.Raw("value")
	if n.Has("regex") || n.Has("bigint") {
		return nil, false
	}
	if string(raw) == "null" || raw == nil {
		// JSON has no Infinity: a number literal too large for a double,
		// such as 1e400 (how minifiers write Infinity), arrives as null.
		if r := n.Str("raw"); r != "" && r != "null" {
			if f, ok := numberLiteral(r); ok {
				return f, true
			}
		}
		return js.Null, true
	}
	v, err := compileRealm.ParseJSON(string(raw))
	if err != nil {
		return nil, false
	}
	return v, true
}

// numberLiteral parses a number literal's source, as 1e400 or 0x1F.
func numberLiteral(raw string) (float64, bool) {
	r := strings.ReplaceAll(raw, "_", "")
	if f, err := strconv.ParseFloat(r, 64); err == nil || math.IsInf(f, 0) {
		return f, true
	}
	if i, err := strconv.ParseInt(r, 0, 64); err == nil {
		return float64(i), true
	}
	return 0, false
}

func goNumber(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "js.Inf"
	case math.IsInf(f, -1):
		return "js.NegInf"
	case math.IsNaN(f):
		return "js.NaN"
	case f == 0 && math.Signbit(f):
		return "js.NegZero"
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return "float64(" + s + ")"
}

func goLiteral(v js.Value) string {
	switch x := v.(type) {
	case string:
		return quote(x)
	case float64:
		return goNumber(x)
	case bool:
		return strconv.FormatBool(x)
	}
	return "js.Null"
}

// cond is a Go boolean for a JavaScript condition.
func (c *Compiler) cond(s *scope, n *Node) string {
	switch n.Type {
	case "BinaryExpression":
		op := n.Str("operator")
		if e, ok := c.equality(s, n); ok {
			return e
		}
		if op == "&" {
			return fmt.Sprintf("js.BitAndTruthy(%s, %s)", c.pinned(s, n.Child("left"), []*Node{n.Child("right")}), c.expr(s, n.Child("right")))
		}
		l, r := c.pinned(s, n.Child("left"), []*Node{n.Child("right")}), c.expr(s, n.Child("right"))
		switch op {
		case "!=":
			return fmt.Sprintf("!js.LooseEquals(%s, %s)", l, r)
		case "!==":
			return fmt.Sprintf("!js.StrictEquals(%s, %s)", l, r)
		}
		if f, ok := compareOps[op]; ok {
			return fmt.Sprintf("%s(%s, %s)", f, l, r)
		}
	case "UnaryExpression":
		if n.Str("operator") == "!" {
			return "!(" + c.cond(s, n.Child("argument")) + ")"
		}
	case "LogicalExpression":
		switch n.Str("operator") {
		case "&&":
			return "(" + c.cond(s, n.Child("left")) + " && " + c.cond(s, n.Child("right")) + ")"
		case "||":
			return "(" + c.cond(s, n.Child("left")) + " || " + c.cond(s, n.Child("right")) + ")"
		}
	case "Literal":
		if v, ok := literalValue(n); ok {
			return strconv.FormatBool(js.Truthy(v))
		}
	}
	return "js.Truthy(" + c.expr(s, n) + ")"
}

var goNumberLit = regexp.MustCompile(`^float64\([-+0-9.eE]+\)$`)

// equality specializes a comparison with a literal, the most common kind:
// x === null, x !== undefined, x === 0, x === "a", typeof x === "f",
// (flags & BIT) !== 0. A type check and a Go comparison replace
// StrictEquals on two interfaces, and a bitwise and isn't boxed.
func (c *Compiler) equality(s *scope, n *Node) (string, bool) {
	op := n.Str("operator")
	strict := op == "===" || op == "!=="
	if !strict && op != "==" && op != "!=" {
		return "", false
	}
	not := ""
	if op == "!==" || op == "!=" {
		not = "!"
	}
	left, right := n.Child("left"), n.Child("right")
	if constant(left) && !constant(right) {
		left, right = right, left // a literal on the left, as in null === x
	}
	if !constant(right) {
		return "", false
	}
	r := c.expr(s, right)
	if strict && goNumberLit.MatchString(r) && left.Type == "BinaryExpression" && left.Str("operator") == "&" {
		a, b := left.Child("left"), left.Child("right")
		return fmt.Sprintf("%sjs.BitAndIs(%s, %s, %s)", not, c.pinned(s, a, []*Node{b}), c.expr(s, b), r), true
	}
	var e string
	switch {
	case r == "js.Null" || r == "js.Undefined":
		l := c.expr(s, left)
		switch {
		case !strict:
			e = "js.IsNullish(" + l + ")"
		case r == "js.Null":
			e = "js.IsNull(" + l + ")"
		default:
			e = "js.IsUndefined(" + l + ")"
		}
	case !strict:
		return "", false
	case goNumberLit.MatchString(r):
		e = fmt.Sprintf("js.IsNumber(%s, %s)", c.expr(s, left), r)
	case r == "true" || r == "false":
		e = fmt.Sprintf("js.IsBool(%s, %s)", c.expr(s, left), r)
	case strings.HasPrefix(r, `"`) && right.Type == "Literal":
		l := c.expr(s, left)
		switch {
		case strings.HasPrefix(l, "js.TypeofValue("):
			e = "(js.Typeof(" + strings.TrimPrefix(l, "js.TypeofValue(") + " == " + r + ")" // Go strings
		case strings.HasPrefix(l, "js.Value(js.TypeofGlobal("):
			e = "(" + strings.TrimSuffix(strings.TrimPrefix(l, "js.Value("), ")") + " == " + r + ")" // Go strings
		default:
			e = fmt.Sprintf("js.IsString(%s, %s)", l, r)
		}
	default:
		return "", false
	}
	return not + e, true
}

// constant reports whether n is a literal, undefined, void 0 or a
// negative number: what equality compares with.
func constant(n *Node) bool {
	switch n.Type {
	case "Literal":
		return !n.Has("regex") && !n.Has("bigint")
	case "Identifier":
		return n.Str("name") == "undefined"
	case "UnaryExpression":
		op, arg := n.Str("operator"), n.Child("argument")
		return (op == "void" || op == "-") && arg.Type == "Literal" && !arg.Has("regex") && !arg.Has("bigint")
	}
	return false
}

// namedExpr compiles an expression that names an anonymous function or
// class, as `const f = () => {}` names it "f".
func (c *Compiler) namedExpr(s *scope, n *Node, name string) string {
	switch n.Type {
	case "ArrowFunctionExpression", "FunctionExpression":
		if n.Child("id") == nil {
			return c.function(s, n, name)
		}
	case "ClassExpression":
		if n.Child("id") == nil {
			return c.class(s, n, name)
		}
	}
	return c.expr(s, n)
}

// iife wraps statements that compute a value.
func iife(body string) string { return "func() js.Value {\n" + body + "}()" }

func (c *Compiler) expr(s *scope, n *Node) string {
	switch n.Type {
	case "Identifier":
		return c.ident(s, n)
	case "Literal":
		if n.Has("regex") {
			re := n.Child("regex")
			return fmt.Sprintf("js.RegExpLiteral(%s, %s)", quote(re.Str("pattern")), quote(re.Str("flags")))
		}
		if n.Has("bigint") {
			return fmt.Sprintf("js.BigIntLit(%s)", quote(n.Str("bigint")))
		}
		v, ok := literalValue(n)
		if !ok {
			c.problem(n, "a literal it can't read")
			return "js.Fail(\"literal\")"
		}
		return goLiteral(v)
	case "TemplateLiteral":
		return c.template(s, n)
	case "TaggedTemplateExpression":
		q := n.Child("quasi")
		var cooked, raws []string
		for _, el := range q.List("quasis") {
			v := el.Child("value")
			if v.Has("cooked") {
				cv, _ := compileRealm.ParseJSON(string(v.Raw("cooked")))
				cooked = append(cooked, quote(js.ToString(cv)))
			} else {
				cooked = append(cooked, "js.Undefined")
			}
			rv, _ := compileRealm.ParseJSON(string(v.Raw("raw")))
			raws = append(raws, quote(js.ToString(rv)))
		}
		args := []string{fmt.Sprintf("js.TemplateObject(%d, []js.Value{%s}, []string{%s})", c.site(), join(cooked), join(raws))}
		for _, e := range q.List("expressions") {
			args = append(args, c.expr(s, e))
		}
		return c.callWith(s, n.Child("tag"), args, false)
	case "ThisExpression":
		return c.thisExpr(s, n)
	case "ArrayExpression":
		if e, ok := c.data(s, n); ok {
			return e
		}
		return c.array(s, n.List("elements"))
	case "ObjectExpression":
		if e, ok := c.data(s, n); ok {
			return e
		}
		return c.object(s, n)
	case "FunctionExpression", "ArrowFunctionExpression":
		name := ""
		if id := n.Child("id"); id != nil {
			name = id.Str("name")
		}
		return c.function(s, n, name)
	case "ClassExpression":
		name := ""
		if id := n.Child("id"); id != nil {
			name = id.Str("name")
		}
		return c.class(s, n, name)
	case "UnaryExpression":
		return c.unary(s, n)
	case "UpdateExpression":
		return c.update(s, n)
	case "BinaryExpression":
		op := n.Str("operator")
		if f, ok := binaryOps[op]; ok {
			right := n.Child("right")
			return fmt.Sprintf("%s(%s, %s)", f, c.pinned(s, n.Child("left"), []*Node{right}), c.expr(s, right))
		}
		if n.Child("left").Type == "PrivateIdentifier" {
			return fmt.Sprintf("js.PrivateIn(%s, %s)", c.privateKey(s, n.Child("left")), c.expr(s, n.Child("right")))
		}
		return "js.Value(" + c.cond(s, n) + ")"
	case "LogicalExpression":
		t := c.temp("t")
		l, r := c.expr(s, n.Child("left")), c.expr(s, n.Child("right"))
		switch n.Str("operator") {
		case "&&":
			return iife(fmt.Sprintf("%s := %s\nif !js.Truthy(%s) {\nreturn %s\n}\nreturn %s\n", t, l, t, t, r))
		case "||":
			return iife(fmt.Sprintf("%s := %s\nif js.Truthy(%s) {\nreturn %s\n}\nreturn %s\n", t, l, t, t, r))
		default: // ??
			return iife(fmt.Sprintf("%s := %s\nif !js.IsNullish(%s) {\nreturn %s\n}\nreturn %s\n", t, l, t, t, r))
		}
	case "ConditionalExpression":
		return iife(fmt.Sprintf("if %s {\nreturn %s\n}\nreturn %s\n", c.cond(s, n.Child("test")), c.expr(s, n.Child("consequent")), c.expr(s, n.Child("alternate"))))
	case "AssignmentExpression":
		w := &writer{}
		v := c.assign(w, s, n)
		return iife(w.String() + "return " + v + "\n")
	case "SequenceExpression":
		w := &writer{}
		exprs := n.List("expressions")
		for _, e := range exprs[:len(exprs)-1] {
			c.exprStatement(w, s, e)
		}
		return iife(w.String() + "return " + c.expr(s, exprs[len(exprs)-1]) + "\n")
	case "MemberExpression":
		if n.Child("object").Type == "Super" {
			return fmt.Sprintf("js.SuperGet(%s, %s, %s)", s.fn.superProtoExpr(c, n), c.memberKey(s, n), c.thisExpr(s, n))
		}
		if n.Child("property").Type == "PrivateIdentifier" {
			return fmt.Sprintf("js.PrivateGet(%s, %s)", c.expr(s, n.Child("object")), c.privateKey(s, n.Child("property")))
		}
		if e, _, ok := c.namespaceMember(s, n); ok {
			return e
		}
		obj := c.expr(s, n.Child("object"))
		if !n.Bool("computed") {
			return fmt.Sprintf("js.GetIC(%s, %s, %s)", c.ic(), obj, quote(n.Child("property").Str("name")))
		}
		p := n.Child("property")
		if p.Type == "Literal" {
			if v, ok := literalValue(p); ok {
				if str, ok := v.(string); ok {
					return fmt.Sprintf("js.GetIC(%s, %s, %s)", c.ic(), obj, quote(str))
				}
			}
		}
		if !trivial(p) {
			obj = pin(obj)
		}
		return fmt.Sprintf("js.GetV(%s, %s)", obj, c.expr(s, p))
	case "ChainExpression":
		w := &writer{}
		v := c.chain(w, s, n.Child("expression"))
		return iife(w.String() + "return " + v + "\n")
	case "CallExpression":
		return c.call(s, n)
	case "NewExpression":
		args := c.args(s, n.List("arguments"))
		return fmt.Sprintf("js.Construct(%s%s)", c.pinned(s, n.Child("callee"), n.List("arguments")), args)
	case "YieldExpression":
		g := s.fn.generator
		if g == "" {
			c.problem(n, "yield outside a generator")
			return "js.Fail(\"yield\")"
		}
		v := "js.Undefined"
		if a := n.Child("argument"); a != nil {
			v = c.expr(s, a)
		}
		if s.fn.asyncGen {
			if n.Bool("delegate") {
				c.problem(n, "yield* in an async generator")
				return "js.Fail(\"yield*\")"
			}
			return fmt.Sprintf("%s.AsyncYield(%s)", g, v)
		}
		if n.Bool("delegate") {
			return fmt.Sprintf("%s.YieldStar(%s)", g, v)
		}
		return fmt.Sprintf("%s.Yield(%s)", g, v)
	case "AwaitExpression":
		if !s.fn.async {
			c.problem(n, "await outside an async function")
			return "js.Fail(\"await\")"
		}
		return fmt.Sprintf("%s.Await(%s)", s.fn.generator, c.expr(s, n.Child("argument")))
	case "ImportExpression":
		if src := n.Child("source"); src != nil && src.Type == "Literal" {
			if dep := c.resolveModule(c.cur, src.Str("value")); dep != nil {
				if dep.cjs {
					return fmt.Sprintf("js.Value(r.DynamicImport(func() js.Value {\nr.Load%d()\nreturn js.ToESM(%s, %t)\n}))", dep.index, cjsExports(dep), c.cur.nodeMode)
				}
				return fmt.Sprintf("js.Value(r.DynamicImport(func() js.Value {\nr.Load%d()\nreturn r.Ns%d()\n}))", dep.index, dep.index)
			}
		}
		// A module no bundle has, such as a Node built-in: the promise
		// rejects, in a job, as the engine's does.
		return fmt.Sprintf("js.Value(r.FailedImport(%s))", c.expr(s, n.Child("source")))
	case "MetaProperty":
		if n.Child("meta").Str("name") == "import" && n.Child("property").Str("name") == "meta" {
			return c.importMeta()
		}
		if n.Child("meta").Str("name") == "new" && n.Child("property").Str("name") == "target" {
			f := s.fn
			for f != nil && f.arrow {
				f = f.parent
			}
			switch {
			case f == nil || f.module:
				return "js.Undefined"
			case f.classCtor:
				return "js.Value(newTarget)"
			case f.newTargetVar != "":
				return f.newTargetVar
			}
			return "js.Undefined" // a method: never constructed
		}
		c.problem(n, "%s.%s", n.Child("meta").Str("name"), n.Child("property").Str("name"))
		return "js.Fail(\"meta property\")"
	case "ParenthesizedExpression":
		return c.expr(s, n.Child("expression"))
	}
	c.problem(n, "the %s expression", n.Type)
	return "js.Fail(" + quote(n.Type) + ")"
}

// importMeta is import.meta as the server bundle has it: the build's env
// and the final URLs of the assets the module references.
func (c *Compiler) importMeta() string {
	lit := func(v any) string {
		switch x := v.(type) {
		case string:
			return quote(x)
		case bool:
			return strconv.FormatBool(x)
		case float64:
			return "float64(" + strconv.FormatFloat(x, 'g', -1, 64) + ")"
		}
		return "js.Undefined"
	}
	keys := func(m map[string]any) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	var env []string
	for _, k := range keys(c.ir.Env) {
		env = append(env, quote(k), lit(c.ir.Env[k]))
	}
	parts := []string{`"url"`, quote("file:///" + c.cur.id), `"env"`, "r.Obj(" + strings.Join(env, ", ") + ")"}
	urls := map[string]any{}
	for k, v := range c.ir.FileURLs {
		urls[k] = v
	}
	for _, k := range keys(urls) {
		parts = append(parts, quote(k), lit(urls[k]))
	}
	return "js.Value(r.Obj(" + strings.Join(parts, ", ") + "))"
}

// globalRead reads an undeclared name from globalThis, with a cache.
func (c *Compiler) globalRead(name string) string {
	c.group.globalRefs++
	return fmt.Sprintf("js.GlobalGetCached(&globals[%d], %s)", c.group.globalRefs-1, quote(name))
}

// ic allocates an inline cache for one property access.
func (c *Compiler) ic() string {
	c.group.ics++
	return fmt.Sprintf("&ics[%d]", c.group.ics-1)
}

func (c *Compiler) site() int {
	c.tmp++
	return c.tmp
}

func (c *Compiler) template(s *scope, n *Node) string {
	quasis := n.List("quasis")
	exprs := n.List("expressions")
	var parts []string
	for i, q := range quasis {
		cv, _ := compileRealm.ParseJSON(string(q.Child("value").Raw("cooked")))
		if str := js.ToString(cv); str != "" {
			parts = append(parts, quote(str))
		}
		if i < len(exprs) {
			parts = append(parts, "js.ToString("+c.expr(s, exprs[i])+")")
		}
	}
	if len(parts) == 0 {
		return `""`
	}
	if len(parts) == 1 && !strings.HasPrefix(parts[0], "js.ToString(") {
		return "js.Value(" + parts[0] + ")" // a constant: Go boxes it without allocating
	}
	// Boxed from the realm's slabs: most of a render's HTML is template literals.
	return "r.Str(" + strings.Join(parts, " + ") + ")"
}

func (c *Compiler) ident(s *scope, n *Node) string {
	name := n.Str("name")
	if name == "undefined" && s.lookup(name) == nil {
		return "js.Undefined"
	}
	if name == "arguments" && s.lookup(name) == nil {
		f := s.fn
		for f != nil && f.arrow {
			f = f.parent
		}
		if f == nil || f.module {
			c.problem(n, "arguments outside a function")
			return "js.Undefined"
		}
		f.usesArguments = true
		return f.argumentsVar
	}
	if b := s.lookup(name); b != nil {
		return b.expr
	}
	return c.globalRead(name)
}

func (c *Compiler) thisExpr(s *scope, _ *Node) string {
	f := s.fn
	for f != nil && f.arrow {
		f = f.parent
	}
	if f == nil {
		return "js.Undefined"
	}
	if f.module {
		return f.this // undefined in an ES module, exports in CommonJS
	}
	if f.thisVar != "" {
		return fmt.Sprintf("js.CheckThis(%s)", f.thisVar)
	}
	return f.this
}

func (c *Compiler) array(s *scope, elems []*Node) string {
	var parts []string
	spread, holes := false, false
	for _, e := range elems {
		switch {
		case e == nil:
			parts = append(parts, "js.Hole")
			holes = true
		case e.Type == "SpreadElement":
			spread = true
			parts = append(parts, "...")
		default:
			parts = append(parts, c.expr(s, e))
		}
	}
	for i := range parts {
		for _, later := range elems[i+1:] {
			if later != nil && !trivial(later) {
				parts[i] = pin(parts[i])
				break
			}
		}
	}
	newArray := "js.NewArray"
	if holes {
		newArray = "js.NewArrayWithHoles"
	}
	if !spread {
		return "js.Value(" + newArray + "([]js.Value{" + join(parts) + "}))"
	}
	expr := "[]js.Value{}"
	for i, e := range elems {
		if e != nil && e.Type == "SpreadElement" {
			expr = fmt.Sprintf("append(%s, js.Spread(%s)...)", expr, c.expr(s, e.Child("argument")))
		} else {
			expr = fmt.Sprintf("append(%s, %s)", expr, parts[i])
		}
	}
	return "js.Value(" + newArray + "(" + expr + "))"
}

func propKey(c *Compiler, s *scope, p *Node) (string, string) {
	k := p.Child("key")
	if p.Bool("computed") {
		return fmt.Sprintf("js.ToPropertyKey(%s)", c.expr(s, k)), ""
	}
	switch k.Type {
	case "Identifier":
		return quote(k.Str("name")), k.Str("name")
	case "Literal":
		v, _ := literalValue(k)
		ks := js.ToString(v)
		return quote(ks), ks
	case "PrivateIdentifier":
		return "", "#" + k.Str("name")
	}
	return quote(""), ""
}

func (c *Compiler) object(s *scope, n *Node) string {
	props := n.List("properties")
	simple := true
	for _, p := range props {
		if p.Type != "Property" || p.Str("kind") != "init" || p.Bool("computed") || p.Bool("method") {
			simple = false
			break
		}
		if _, name := propKey(c, s, p); name == "__proto__" {
			simple = false
			break
		}
	}
	if simple {
		var kv []string
		for i, p := range props {
			key, name := propKey(c, s, p)
			v := c.namedExpr(s, p.Child("value"), name)
			for _, later := range props[i+1:] {
				if !trivial(later.Child("value")) {
					v = pin(v)
					break
				}
			}
			kv = append(kv, key, v)
		}
		if len(kv) == 0 {
			return "js.Value(js.Obj())"
		}
		return "js.Value(js.ObjAt(" + c.ic() + ", " + join(kv) + "))"
	}
	w := &writer{}
	o := c.temp("o")
	w.line("%s := js.NewPlainObject()", o)
	for _, p := range props {
		if p.Type == "SpreadElement" {
			w.line("js.CopyDataProperties(%s, %s)", o, c.expr(s, p.Child("argument")))
			continue
		}
		key, name := propKey(c, s, p)
		if name == "__proto__" && !p.Bool("computed") && !p.Bool("shorthand") && p.Str("kind") == "init" && !p.Bool("method") {
			w.line("js.SetProtoFromLiteral(%s, %s)", o, c.expr(s, p.Child("value")))
			continue
		}
		val := p.Child("value")
		switch p.Str("kind") {
		case "get", "set":
			k := c.temp("k")
			w.line("%s := %s", k, key)
			fn := c.methodFunction(s, val, p.Str("kind")+" "+name, o, "")
			if p.Str("kind") == "get" {
				w.line("%s.DefineAccessor(%s, js.AsObject(%s), nil, true)", o, k, fn)
			} else {
				w.line("%s.DefineAccessor(%s, nil, js.AsObject(%s), true)", o, k, fn)
			}
		default:
			if p.Bool("method") {
				w.line("%s.Define(%s, %s)", o, key, c.methodFunction(s, val, name, o, ""))
			} else {
				w.line("%s.Define(%s, %s)", o, key, c.namedExpr(s, val, name))
			}
		}
	}
	return iife(w.String() + "return " + o + "\n")
}

func (c *Compiler) unary(s *scope, n *Node) string {
	arg := n.Child("argument")
	switch op := n.Str("operator"); op {
	case "!":
		return "js.Value(!" + c.cond(s, arg) + ")"
	case "-":
		if arg.Type == "Literal" {
			if v, ok := literalValue(arg); ok {
				if f, ok := v.(float64); ok {
					return goNumber(-f)
				}
			}
		}
		return "js.Neg(" + c.expr(s, arg) + ")"
	case "+":
		return "js.Plus(" + c.expr(s, arg) + ")"
	case "~":
		return "js.BitNot(" + c.expr(s, arg) + ")"
	case "typeof":
		if arg.Type == "Identifier" && s.lookup(arg.Str("name")) == nil && arg.Str("name") != "undefined" && arg.Str("name") != "arguments" {
			return fmt.Sprintf("js.Value(js.TypeofGlobal(%s))", quote(arg.Str("name")))
		}
		return "js.TypeofValue(" + c.expr(s, arg) + ")"
	case "void":
		if arg.Type == "Literal" {
			return "js.Undefined"
		}
		return iife("_ = " + c.expr(s, arg) + "\nreturn js.Undefined\n")
	case "delete":
		switch arg.Type {
		case "MemberExpression":
			obj := c.expr(s, arg.Child("object"))
			return fmt.Sprintf("js.Value(js.Delete(%s, %s))", obj, c.memberKey(s, arg))
		case "ChainExpression":
			c.problem(n, "delete of an optional chain")
			return "js.Fail(\"delete ?.\")"
		}
		return iife("_ = " + c.expr(s, arg) + "\nreturn true\n")
	}
	c.problem(n, "the %s operator", n.Str("operator"))
	return "js.Fail(\"unary\")"
}

// memberKey is a member expression's property key, as a Go PropKey.
func (c *Compiler) memberKey(s *scope, n *Node) string {
	if !n.Bool("computed") {
		return quote(n.Child("property").Str("name"))
	}
	return "js.ToPropertyKey(" + c.expr(s, n.Child("property")) + ")"
}

func (c *Compiler) privateKey(s *scope, n *Node) string {
	name := "#" + n.Str("name")
	if b := s.lookup(name); b != nil {
		return b.expr
	}
	c.problem(n, "the private name %s outside its class", name)
	return "js.UnknownPrivate"
}

// exprStatement compiles an expression for its effect.
func (c *Compiler) exprStatement(w *writer, s *scope, n *Node) {
	switch n.Type {
	case "AssignmentExpression":
		c.assign(w, s, n)
		return
	case "UpdateExpression":
		c.updateStatement(w, s, n)
		return
	case "SequenceExpression":
		for _, e := range n.List("expressions") {
			c.exprStatement(w, s, e)
		}
		return
	case "CallExpression":
		w.line("_ = %s", c.call(s, n))
		return
	case "Literal":
		return // "use strict" and other directives
	}
	w.line("_ = %s", c.expr(s, n))
}

// compileRealm decodes literals while compiling.
var compileRealm = js.NewRealm()
