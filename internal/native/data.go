package native

import (
	"encoding/json"
	"math"
	"strings"

	"github.com/Unfield/Tern/native/js"
)

// dataSize is how many values a literal of plain data has before it
// compiles to a string the realm parses instead of code that builds it. A
// locale's messages are thousands of them in one expression, which the Go
// compiler is slow on and takes much memory for.
const dataSize = 40

// data compiles a large object or array literal of plain data at a module's
// top level, where it is evaluated once. Elsewhere literals stay code: they
// can run often, and code is faster the second time.
func (c *Compiler) data(s *scope, n *Node) (string, bool) {
	if s.fn == nil || !s.fn.module {
		return "", false
	}
	var b strings.Builder
	size := 0
	if !writeData(&b, n, &size) || size < dataSize {
		return "", false
	}
	return "js.Value(js.JSONData(" + quote(b.String()) + "))", true
}

// writeData writes n as JSON that JSON.parse gives the literal's value
// for, or reports that there is none. size counts the values in it.
func writeData(b *strings.Builder, n *Node, size *int) bool {
	if n == nil { // a hole
		return false
	}
	*size++
	switch n.Type {
	case "Literal":
		v, ok := literalValue(n)
		if !ok {
			return false
		}
		if f, isNum := v.(float64); isNum && math.IsInf(f, 0) {
			return false
		}
		raw := n.Raw("value")
		if raw == "" {
			raw = "null"
		}
		b.WriteString(raw)
		return true
	case "UnaryExpression":
		arg := n.Child("argument")
		if n.Str("operator") != "-" || arg.Type != "Literal" {
			return false
		}
		if v, _ := literalValue(arg); v != nil {
			if _, isNum := v.(float64); isNum {
				b.WriteByte('-')
				return writeData(b, arg, size)
			}
		}
		return false
	case "ArrayExpression":
		b.WriteByte('[')
		for i, e := range n.List("elements") {
			if i > 0 {
				b.WriteByte(',')
			}
			if !writeData(b, e, size) {
				return false
			}
		}
		b.WriteByte(']')
		return true
	case "ObjectExpression":
		b.WriteByte('{')
		for i, p := range n.List("properties") {
			if p.Type != "Property" || p.Str("kind") != "init" || p.Bool("computed") || p.Bool("method") {
				return false
			}
			if i > 0 {
				b.WriteByte(',')
			}
			k := p.Child("key")
			switch k.Type {
			case "Identifier":
				if k.Str("name") == "__proto__" { // sets the prototype
					return false
				}
				key, _ := json.Marshal(k.Str("name"))
				b.Write(key)
			case "Literal":
				v, ok := literalValue(k)
				if !ok || v == "__proto__" {
					return false
				}
				if _, isStr := v.(string); isStr {
					b.WriteString(k.Raw("value"))
				} else {
					key, _ := json.Marshal(js.ToString(v))
					b.Write(key)
				}
			default:
				return false
			}
			b.WriteByte(':')
			if !writeData(b, p.Child("value"), size) {
				return false
			}
		}
		b.WriteByte('}')
		return true
	}
	return false
}
