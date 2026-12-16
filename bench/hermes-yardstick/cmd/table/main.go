// Command table reads the replays' results (JSON, from cmd/replay and
// hermes-host) and prints a Markdown table: per step, each engine's
// median time with the 10th–90th percentile and the number of samples,
// and the first engine's speed relative to each other one.
//
//	go run ./cmd/table go.json hermes-hbc.json hermes-source.json quickjs.json
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

type result struct {
	Engine  string               `json:"engine"`
	Note    string               `json:"note"`
	Samples map[string][]float64 `json:"samples"`
}

// steps are the rows, in order, with what each is.
var steps = []struct{ key, label string }{
	{"delete500", "Delete500: delete a todo of 500"},
	{"toggle500", "Toggle500: tick a todo of 500"},
	{"type1000", "Type1000: type above 1000 rows"},
	{"openrows.open", "OpenRows: open the 1000-row tab (first rows)"},
	{"openrows.settle", "OpenRows: the other rows (timer ticks)"},
	{"mountrows.mount", "MountRows: mount on the 1000-row tab"},
	{"mountrows.settle", "MountRows: the other rows (timer ticks)"},
	{"load", "Load: new engine + evaluate the bundle"},
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: table result.json...")
	}
	var rs []result
	for _, p := range os.Args[1:] {
		b, err := os.ReadFile(p)
		if err != nil {
			log.Fatal(err)
		}
		var r result
		if err := json.Unmarshal(b, &r); err != nil {
			log.Fatalf("%s: %v", p, err)
		}
		rs = append(rs, r)
	}
	var head, rule strings.Builder
	head.WriteString("| Step |")
	rule.WriteString("|---|")
	for _, r := range rs {
		fmt.Fprintf(&head, " %s |", r.Engine)
		rule.WriteString("---:|")
	}
	for _, r := range rs[1:] {
		fmt.Fprintf(&head, " %s ÷ %s |", r.Engine, rs[0].Engine)
		rule.WriteString("---:|")
	}
	fmt.Println(head.String())
	fmt.Println(rule.String())
	for _, s := range steps {
		fmt.Printf("| %s |", s.label)
		meds := make([]float64, len(rs))
		for i, r := range rs {
			v := r.Samples[s.key]
			if len(v) == 0 {
				fmt.Print(" – |")
				continue
			}
			med, p10, p90 := stats(v)
			meds[i] = med
			fmt.Printf(" **%s** (%s–%s, n=%d) |", dur(med), dur(p10), dur(p90), len(v))
		}
		for i := range rs[1:] {
			if meds[0] == 0 || meds[i+1] == 0 {
				fmt.Print(" – |")
				continue
			}
			fmt.Printf(" %.2f× |", meds[i+1]/meds[0])
		}
		fmt.Println()
	}
}

// stats returns the median and the 10th and 90th percentiles.
func stats(v []float64) (med, p10, p90 float64) {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	q := func(p float64) float64 {
		i := p * float64(len(s)-1)
		lo := int(i)
		if lo+1 >= len(s) {
			return s[lo]
		}
		return s[lo] + (i-float64(lo))*(s[lo+1]-s[lo])
	}
	return q(.5), q(.1), q(.9)
}

// dur formats µs.
func dur(us float64) string {
	switch {
	case us >= 10000:
		return fmt.Sprintf("%.1f ms", us/1000)
	case us >= 1000:
		return fmt.Sprintf("%.2f ms", us/1000)
	case us >= 100:
		return fmt.Sprintf("%.0f µs", us)
	default:
		return fmt.Sprintf("%.1f µs", us)
	}
}
