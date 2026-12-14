package mobile

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// op is one renderer operation: a JSON array of numbers and strings,
// such as [7, 12, "class", "row"]. Element i is num[i] or str[i].
type op struct {
	num [4]int
	str [4]string
	n   int
}

// parseOps parses a JSON array of operations. It is a small scanner:
// mounting a long list makes tens of thousands of operations, and
// encoding/json into []any took most of the time it took to apply them.
func parseOps(s string) ([]op, error) {
	p := opParser{s: s}
	p.space()
	if !p.eat('[') {
		return nil, p.fail("expected [")
	}
	var out []op
	p.space()
	if p.eat(']') {
		return out, nil
	}
	for {
		p.space()
		if !p.eat('[') {
			return nil, p.fail("expected [")
		}
		var o op
		for {
			p.space()
			if p.eat(']') {
				break
			}
			if o.n > 0 && !p.eat(',') {
				return nil, p.fail("expected ,")
			}
			p.space()
			if o.n >= len(o.num) {
				return nil, p.fail("too many values")
			}
			if p.i < len(p.s) && p.s[p.i] == '"' {
				str, err := p.string()
				if err != nil {
					return nil, err
				}
				o.str[o.n] = str
			} else {
				v, err := p.number()
				if err != nil {
					return nil, err
				}
				o.num[o.n] = v
			}
			o.n++
		}
		out = append(out, o)
		p.space()
		if p.eat(']') {
			return out, nil
		}
		if !p.eat(',') {
			return nil, p.fail("expected ,")
		}
	}
}

type opParser struct {
	s string
	i int
}

func (p *opParser) fail(msg string) error {
	return fmt.Errorf("mobile: operations at %d: %s", p.i, msg)
}

func (p *opParser) space() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\n' || p.s[p.i] == '\t' || p.s[p.i] == '\r') {
		p.i++
	}
}

func (p *opParser) eat(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *opParser) number() (int, error) {
	start := p.i
	for p.i < len(p.s) && (p.s[p.i] == '-' || p.s[p.i] == '.' || p.s[p.i] == 'e' || p.s[p.i] == 'E' || p.s[p.i] == '+' || (p.s[p.i] >= '0' && p.s[p.i] <= '9')) {
		p.i++
	}
	if start == p.i {
		if len(p.s)-p.i >= 4 && p.s[p.i:p.i+4] == "null" {
			p.i += 4
			return 0, nil
		}
		return 0, p.fail("expected a number")
	}
	if v, err := strconv.Atoi(p.s[start:p.i]); err == nil {
		return v, nil
	}
	f, err := strconv.ParseFloat(p.s[start:p.i], 64)
	if err != nil {
		return 0, p.fail("bad number")
	}
	return int(f), nil
}

func (p *opParser) string() (string, error) {
	start := p.i
	p.i++
	plain := true
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case '\\':
			plain = false
			p.i += 2
			continue
		case '"':
			p.i++
			if plain {
				return p.s[start+1 : p.i-1], nil
			}
			var out string
			if err := json.Unmarshal([]byte(p.s[start:p.i]), &out); err != nil {
				return "", p.fail("bad string")
			}
			return out, nil
		}
		p.i++
	}
	return "", p.fail("unterminated string")
}
