// Package trace reads and writes the yardstick's call traces: the calls
// package mobile makes into an app's JavaScript (app.mount, app.event,
// app.flush, app.tick) while it runs the native-todo scenarios, so that
// each engine can replay exactly the same calls without layout or a host.
//
// The format is text, one record per line, so that the C++ Hermes host
// reads it without a JSON parser:
//
//	R                              a fresh engine: load the bundle again
//	C <step> <len> <name> <arg>... call app[name](args); len is the byte
//	                               length of its result (UTF-8), which a
//	                               replay checks; step "-" is not timed
//	E                              end of a sample: each step timed since
//	                               the last E is one sample
//
// Fields are separated by tabs. An argument is n<number> or s<string>;
// strings hold no tabs or newlines (the recorder checks).
package trace

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Kind is a record's kind.
type Kind byte

// The record kinds.
const (
	Reset Kind = 'R'
	Call  Kind = 'C'
	End   Kind = 'E'
)

// Untimed is the step of a call that no sample counts.
const Untimed = "-"

// Record is one line of a trace.
type Record struct {
	Kind Kind
	Step string // Call: what the call's time counts towards
	Len  int    // Call: the result's length in bytes
	Name string // Call: app[Name]
	Args []any  // Call: float64 or string
}

// Write writes recs to w.
func Write(w io.Writer, recs []Record) error {
	bw := bufio.NewWriter(w)
	for _, r := range recs {
		switch r.Kind {
		case Reset, End:
			fmt.Fprintf(bw, "%c\n", r.Kind)
		case Call:
			fmt.Fprintf(bw, "C\t%s\t%d\t%s", r.Step, r.Len, r.Name)
			for _, a := range r.Args {
				switch v := a.(type) {
				case float64:
					fmt.Fprintf(bw, "\tn%s", strconv.FormatFloat(v, 'g', -1, 64))
				case int:
					fmt.Fprintf(bw, "\tn%d", v)
				case string:
					if strings.ContainsAny(v, "\t\n\r") {
						return fmt.Errorf("trace: argument %q has a tab or newline", v)
					}
					fmt.Fprintf(bw, "\ts%s", v)
				default:
					return fmt.Errorf("trace: argument of type %T", a)
				}
			}
			_ = bw.WriteByte('\n')
		default:
			return fmt.Errorf("trace: record kind %q", r.Kind)
		}
	}
	return bw.Flush()
}

// Read reads a trace.
func Read(r io.Reader) ([]Record, error) {
	var out []Record
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		switch Kind(f[0][0]) {
		case Reset, End:
			out = append(out, Record{Kind: Kind(f[0][0])})
		case Call:
			if len(f) < 4 {
				return nil, fmt.Errorf("trace line %d: short call", n)
			}
			l, err := strconv.Atoi(f[2])
			if err != nil {
				return nil, fmt.Errorf("trace line %d: %w", n, err)
			}
			rec := Record{Kind: Call, Step: f[1], Len: l, Name: f[3]}
			for _, a := range f[4:] {
				if a == "" {
					return nil, fmt.Errorf("trace line %d: empty argument", n)
				}
				switch a[0] {
				case 'n':
					v, err := strconv.ParseFloat(a[1:], 64)
					if err != nil {
						return nil, fmt.Errorf("trace line %d: %w", n, err)
					}
					rec.Args = append(rec.Args, v)
				case 's':
					rec.Args = append(rec.Args, a[1:])
				default:
					return nil, fmt.Errorf("trace line %d: argument %q", n, a)
				}
			}
			out = append(out, rec)
		default:
			return nil, fmt.Errorf("trace line %d: %q", n, line)
		}
	}
	return out, sc.Err()
}
