package native

import "fmt"

// CommonJS modules compile as the bundler runs them: the module's code is
// a function's body, run once when first imported or required, with
// module, exports, require and this (module.exports) as its parameters.
// ES modules see module.exports through js.ToESM and CommonJS modules see
// ES modules through js.ToCommonJS, Rolldown's __toESM and __toCommonJS,
// so a page renders as the bundle does.

// declareCommonJS adds a CommonJS module's parameters to its scope.
func (c *Compiler) declareCommonJS(m *module, field func(name, kind string)) {
	m.scope.fn.cjs = true
	m.scope.fn.this = m.goVar + "." + goIdent("*this*")
	// *module* is the module object require() reads module.exports from,
	// whatever the code does with the name module.
	for _, name := range []string{"*module*", "*this*", "module", "exports", "require"} {
		field(name, "var")
	}
	m.scope.names["require"].kind = "require"
}

// commonJSPrelude sets a CommonJS module's parameters, before its code.
func (c *Compiler) commonJSPrelude(w *writer, m *module) {
	mod := m.goVar + "." + goIdent("*module*")
	w.line("%s = js.CJSModule()", mod)
	w.line("%s = %s", m.goVar+"."+goIdent("module"), mod)
	w.line("%s = %s", m.goVar+"."+goIdent("exports"), cjsExports(m))
	w.line("%s = %s", m.goVar+"."+goIdent("*this*"), m.goVar+"."+goIdent("exports"))
	// require as a value, such as require(name): bundlers leave it to
	// Node's require, which Tern's engine hasn't either, so calling it
	// falls back.
	w.line("%s = js.Value(js.NewFunction(\"require\", 1, func(_ js.Value, args []js.Value) js.Value {\nreturn js.MissingRequire(js.ToString(js.Arg(args, 0)))\n}))", m.goVar+"."+goIdent("require"))
}

// cjsExports is the Go expression of a CommonJS module's module.exports.
func cjsExports(m *module) string {
	return fmt.Sprintf("js.Get(%s.%s, \"exports\")", m.goVar, goIdent("*module*"))
}

// interopFor is the field of m holding its ES module view of the CommonJS
// module dep, added the first time it is asked for.
func (c *Compiler) interopFor(m, dep *module) string {
	if e, ok := m.interop[dep]; ok {
		return e
	}
	if m.interop == nil {
		m.interop = map[*module]string{}
	}
	name := fmt.Sprintf("*cjs%d*", dep.index)
	m.scope.names[name] = &binding{expr: m.goVar + "." + goIdent(name), kind: "const", assign: true}
	m.interop[dep] = m.scope.names[name].expr
	m.interopOrder = append(m.interopOrder, dep)
	return m.interop[dep]
}

// requireSpec is the specifier of require("spec"), a call with one string.
func requireSpec(n *Node) (string, bool) {
	if n.Type != "CallExpression" {
		return "", false
	}
	callee, args := n.Child("callee"), n.List("arguments")
	if callee == nil || callee.Type != "Identifier" || callee.Str("name") != "require" || len(args) != 1 || args[0].Type != "Literal" {
		return "", false
	}
	v, ok := literalValue(args[0])
	spec, isStr := v.(string)
	return spec, ok && isStr
}

// requireCall compiles require("spec") to the required module's exports,
// where require is a CommonJS module's or, in an ES module, undeclared:
// bundlers resolve both.
func (c *Compiler) requireCall(s *scope, n *Node) (string, bool) {
	spec, ok := requireSpec(n)
	if !ok {
		return "", false
	}
	b := s.lookup("require")
	if b != nil && b.kind != "require" {
		return "", false // a require of the code's own
	}
	if _, recorded := c.cur.imports[spec]; !recorded && b == nil {
		return "", false
	}
	return c.requireOf(c.cur, spec), true
}

// requireOf is the Go expression of require(spec) in m.
func (c *Compiler) requireOf(m *module, spec string) string {
	if dep := c.resolveModule(m, spec); dep != nil {
		dep.isRequired = true
		return fmt.Sprintf("r.require%d()", dep.index)
	}
	// Not in the IR, such as a Node built-in, or left out of the bundle:
	// calling it raises Unsupported, so the page falls back to the engine.
	return fmt.Sprintf("js.MissingRequire(%s)", quote(spec))
}

// requireFunc writes require() of a module: it runs the module once, then
// gives module.exports, or an ES module's js.ToCommonJS view.
func (c *Compiler) requireFunc(m *module) string {
	value := fmt.Sprintf("js.ToCommonJS(r.ns%d())", m.index)
	if m.cjs {
		value = cjsExports(m)
	}
	return fmt.Sprintf("func (r *realm) require%d() js.Value {\n\tr.load%d()\n\treturn %s\n}\n\n", m.index, m.index, value)
}
