package native

import (
	"fmt"
	"strings"
)

// Direct calls. A module's top-level function declaration that nothing
// assigns to is always the same function: calls of it by name compile to
// a call of a Go method with one parameter per JavaScript parameter, not
// a call through the function object (a type check, the argument stack
// and an indirect call). The function object stays, for every other use,
// and calls the same method.
//
// Only plain functions qualify: not generators or async functions, with
// plain parameters (no defaults, patterns or rest), not reading arguments
// or new.target, not replaced by an intrinsic, in an ES module.

// directFn is a function calls compile to directly.
type directFn struct {
	method string // the Go method: (this, params...) js.Value
	call   string // the method a call uses: (params...) js.Value, with the call's bookkeeping
	params int
}

// declareDirect marks the module's functions that calls may reach directly.
func (c *Compiler) declareDirect(m *module) {
	if m.cjs {
		return
	}
	body := m.ast.List("body")
	decls := map[string]int{}
	var fns []*Node
	for _, n := range body {
		d := n
		if n.Type == "ExportNamedDeclaration" || n.Type == "ExportDefaultDeclaration" {
			if x := n.Child("declaration"); x != nil {
				d = x
			}
		}
		for _, name := range declaredNames(d) {
			decls[name]++
		}
		if d.Type == "FunctionDeclaration" && d.Child("id") != nil {
			fns = append(fns, d)
		}
	}
	for _, name := range varNames(body) {
		decls[name]++
	}
	assigned := assignedNames(m.ast)
	for _, fn := range fns {
		name := fn.Child("id").Str("name")
		b := m.scope.names[name]
		if b == nil || b.kind != "func" || decls[name] != 1 || assigned[name] || !directEligible(fn) || hasIntrinsic(m, name) {
			continue
		}
		id := fmt.Sprintf("%d_%s", m.index, goIdent(name))
		b.direct = &directFn{method: "Fn" + id, call: "Call" + id, params: len(fn.List("params"))}
	}
}

// directEligible reports whether a function's own code allows direct calls.
func directEligible(fn *Node) bool {
	if fn.Bool("generator") || fn.Bool("async") || usesNewTarget(fn) {
		return false
	}
	for _, p := range fn.List("params") {
		if p.Type != "Identifier" {
			return false
		}
	}
	return !readsArguments(fn.Child("body"))
}

// readsArguments reports whether code reads arguments, its own or, from
// an arrow, its function's. Nested functions' are left out.
func readsArguments(n *Node) bool {
	found := false
	walkAST(n, func(x *Node) bool {
		switch x.Type {
		case "FunctionDeclaration", "FunctionExpression", "ClassDeclaration", "ClassExpression":
			return false
		case "Identifier":
			if x.Str("name") == "arguments" {
				found = true
			}
		}
		return !found
	})
	return found
}

func hasIntrinsic(m *module, name string) bool {
	for _, in := range intrinsics {
		if in.function == name && strings.HasSuffix(m.id, in.module) {
			return true
		}
	}
	return false
}

// assignedNames lists the identifiers code assigns to anywhere, in any
// scope: =, op=, ++ and --, destructuring and for…in/of targets.
func assignedNames(root *Node) map[string]bool {
	out := map[string]bool{}
	walkAST(root, func(n *Node) bool {
		switch n.Type {
		case "AssignmentExpression":
			for _, name := range patternNames(n.Child("left")) {
				out[name] = true
			}
		case "UpdateExpression":
			if a := n.Child("argument"); a != nil && a.Type == "Identifier" {
				out[a.Str("name")] = true
			}
		case "ForInStatement", "ForOfStatement":
			if l := n.Child("left"); l != nil && l.Type != "VariableDeclaration" {
				for _, name := range patternNames(l) {
					out[name] = true
				}
			}
		}
		return true
	})
	return out
}

// walkAST calls visit on n and, while visit returns true, its children.
func walkAST(n *Node, visit func(*Node) bool) {
	if n == nil || !visit(n) {
		return
	}
	for key, raw := range n.fields {
		if len(raw) == 0 {
			continue
		}
		switch raw[0] {
		case '{':
			walkAST(n.Child(key), visit)
		case '[':
			for _, ch := range n.List(key) {
				walkAST(ch, visit)
			}
		}
	}
}

// directCall compiles a call of a direct function, or reports that the
// call can't be one: spread arguments, or more arguments than parameters
// (they would be evaluated and dropped; the call goes the usual way).
func (c *Compiler) directCall(s *scope, callee *Node, nodes []*Node) (string, bool) {
	if callee.Type != "Identifier" {
		return "", false
	}
	b := s.lookup(callee.Str("name"))
	if b == nil || b.direct == nil || len(nodes) > b.direct.params {
		return "", false
	}
	for _, a := range nodes {
		if a.Type == "SpreadElement" {
			return "", false
		}
	}
	args := strings.TrimPrefix(c.args(s, nodes), ", ")
	for i := len(nodes); i < b.direct.params; i++ {
		if args != "" {
			args += ", "
		}
		args += "js.Undefined"
	}
	return fmt.Sprintf("r.%s(%s)", b.direct.call, args), true
}

// directMethods writes a direct function's methods: the function's body
// with its parameters as Go parameters, and the call, which does what
// invoke does for other calls: depth, interrupts.
func (c *Compiler) directMethods(d *directFn, this string, params []string, body string) {
	ps := strings.Join(params, ", ")
	decl := ""
	if len(params) > 0 {
		decl = ", " + ps + " js.Value"
	}
	fmt.Fprintf(&c.group.direct, "func (r *Realm) %s(%s js.Value%s) js.Value {\n%s}\n\n", d.method, this, decl, body)
	var as []string
	for i := range params {
		as = append(as, fmt.Sprintf("a%d", i))
	}
	adecl := ""
	if len(as) > 0 {
		adecl = strings.Join(as, ", ") + " js.Value"
	}
	targs := "js.Undefined"
	if len(as) > 0 {
		targs += ", " + strings.Join(as, ", ")
	}
	fmt.Fprintf(&c.group.direct, "func (r *Realm) %s(%s) js.Value {\n\tr.Enter()\n\tv := r.%s(%s)\n\tr.Exit()\n\treturn v\n}\n\n", d.call, adecl, d.method, targs)
}
