// Package native compiles the modules of an app's server build to Go, so
// pages render without the JavaScript engine (ADR 0011). The modules come
// from the Vite plugin in packages/tern/src/vite/native.ts, as ESTree.
package native

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// IRVersion is the format of .tern/native/ir.json that this package reads.
const IRVersion = 1

// IR is the server build's modules, as the Vite plugin recorded them.
type IR struct {
	Version int    `json:"version"`
	Svelte  string `json:"svelte"`
	Entry   string `json:"entry"`
	// Bundled holds the modules the bundle has; the rest were tree-shaken.
	// Nil means all of them.
	Bundled map[string]bool `json:"bundled"`
	// Env is import.meta.env in the server build.
	Env map[string]any `json:"env"`
	// FileURLs maps import.meta's asset URL placeholders to the URLs
	// the bundle has.
	FileURLs map[string]string `json:"fileUrls"`
	Modules  []struct {
		ID      string             `json:"id"`
		Imports map[string]*string `json:"imports"`
		// AST is the module's ESTree Program, which parseAST reads.
		AST json.RawMessage `json:"ast"`
		// Code is the module's source, for functions' toString.
		Code string `json:"code"`
		// Format is "cjs" for a CommonJS module; ES modules leave it out.
		// A CommonJS module's imports include the specifiers it require()s.
		Format string `json:"format,omitempty"`
		// NodeMode is set on an ES module that imports CommonJS as Node
		// does, its default export being module.exports: a .mjs file, or
		// one in a package of "type": "module". Otherwise a CommonJS
		// module marked __esModule gives its exports.default.
		NodeMode bool `json:"nodeMode,omitempty"`
	} `json:"modules"`
}

// LoadIR reads the IR file.
func LoadIR(path string) (*IR, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ir IR
	if err := json.Unmarshal(raw, &ir); err != nil {
		return nil, fmt.Errorf("native: reading %s: %w", path, err)
	}
	if ir.Version != IRVersion {
		return nil, fmt.Errorf("native: %s is version %d; this tern reads version %d", path, ir.Version, IRVersion)
	}
	return &ir, nil
}

// Node is an ESTree node. It points into the JSON it was read from: a
// large app has millions of them, and memory for little else.
type Node struct {
	Type   string
	Start  int
	End    int
	fields []field
}

// field is one of a node's, but for its type, start and end.
type field struct {
	key string
	raw string // its JSON
	// val is the *Node of an object and the []*Node of an array.
	val any
}

// parseAST reads a node and all those below it.
func parseAST(raw json.RawMessage) *Node {
	p := &astParser{s: string(raw)}
	if p.space(); p.i == len(p.s) || p.s[p.i] != '{' {
		return nil
	}
	return p.node()
}

// astParser reads JSON that encoding/json has found valid.
type astParser struct {
	s string
	i int
	// open are the fields and elements of the nodes and arrays being read:
	// kept here until their number is known.
	open  []field
	nodes []*Node
}

func (p *astParser) space() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\n' || p.s[p.i] == '\t' || p.s[p.i] == '\r') {
		p.i++
	}
}

// str moves past a string and returns what is between its quotes.
func (p *astParser) str() string {
	from := p.i + 1
	for p.i++; p.s[p.i] != '"'; p.i++ {
		if p.s[p.i] == '\\' {
			p.i++
		}
	}
	p.i++
	return p.s[from : p.i-1]
}

// value moves past a value and returns its node or nodes, if it has any.
func (p *astParser) value() any {
	switch p.s[p.i] {
	case '{':
		return p.node()
	case '[':
		return p.list()
	case '"':
		p.str()
	default: // a number, true, false or null
		for p.i < len(p.s) && !strings.ContainsRune(",]} \n\t\r", rune(p.s[p.i])) {
			p.i++
		}
	}
	return nil
}

func (p *astParser) node() *Node {
	n, first := &Node{}, len(p.open)
	p.i++
	for p.space(); p.s[p.i] != '}'; p.space() {
		if p.s[p.i] == ',' {
			p.i++
			p.space()
		}
		key := p.str()
		p.space()
		p.i++ // the colon
		p.space()
		from := p.i
		val := p.value()
		raw := p.s[from:p.i]
		switch {
		case key == "type" && raw[0] == '"':
			n.Type = raw[1 : len(raw)-1]
		case key == "start":
			n.Start, _ = strconv.Atoi(raw)
		case key == "end":
			n.End, _ = strconv.Atoi(raw)
		default:
			p.open = append(p.open, field{key, raw, val})
		}
	}
	p.i++
	n.fields = slices.Clone(p.open[first:])
	clear(p.open[first:])
	p.open = p.open[:first]
	return n
}

// list reads an array; what isn't a node in it, such as an array's hole,
// is nil.
func (p *astParser) list() []*Node {
	first := len(p.nodes)
	p.i++
	for p.space(); p.s[p.i] != ']'; p.space() {
		if p.s[p.i] == ',' {
			p.i++
			p.space()
		}
		n, _ := p.value().(*Node)
		p.nodes = append(p.nodes, n)
	}
	p.i++
	ns := slices.Clone(p.nodes[first:])
	p.nodes = p.nodes[:first]
	return ns
}

func (n *Node) field(key string) *field {
	for i := range n.fields {
		if n.fields[i].key == key {
			return &n.fields[i]
		}
	}
	return &field{}
}

// Child is a node-valued field, or nil.
func (n *Node) Child(key string) *Node {
	c, _ := n.field(key).val.(*Node)
	return c
}

// List is a list-of-nodes field; elements may be nil, for array holes.
func (n *Node) List(key string) []*Node {
	cs, _ := n.field(key).val.([]*Node)
	return cs
}

// Str is a string field.
func (n *Node) Str(key string) string {
	raw := n.field(key).raw
	if raw == "" || raw[0] != '"' {
		return ""
	}
	if strings.IndexByte(raw, '\\') < 0 {
		return raw[1 : len(raw)-1]
	}
	var s string
	_ = json.Unmarshal([]byte(raw), &s)
	return s
}

// Bool is a boolean field.
func (n *Node) Bool(key string) bool { return n.field(key).raw == "true" }

// Raw is a field's JSON, for literal values: "" without the field.
func (n *Node) Raw(key string) string { return n.field(key).raw }

// Has reports whether the node has a non-null field.
func (n *Node) Has(key string) bool {
	raw := n.field(key).raw
	return raw != "" && raw != "null"
}

// children are the nodes right below n, in the order of its fields.
// Elements of a list may be nil.
func (n *Node) children(yield func(*Node) bool) {
	for _, f := range n.fields {
		switch v := f.val.(type) {
		case *Node:
			if !yield(v) {
				return
			}
		case []*Node:
			for _, ch := range v {
				if !yield(ch) {
					return
				}
			}
		}
	}
}

// walkNodes calls fn on n and every node below it.
func walkNodes(n *Node, fn func(*Node)) {
	if n == nil {
		return
	}
	fn(n)
	for ch := range n.children {
		walkNodes(ch, fn)
	}
}
