// Command replay replays a trace (see cmd/record) in one of Tern's own
// engines, with a stub host and no layout: only the JavaScript runs.
//
//	-engine go       the compiled bundle (examples/native-todo/core/bundle),
//	                 Tern Native's release engine, through mobile.RealmEngine
//	-engine quickjs  the bundle's source (bundle/app.js) in QuickJS, Tern
//	                 Native's dev engine, through mobile/dev
//
// Each call's time is the call into app[name] and its result as a Go
// string, with the promise jobs the engine runs after it; the result's
// length must be the recorded one. It writes the samples (µs) as JSON.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/pprof"
	"time"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"

	"nativetodo/core/bundle"

	"yardstick/trace"
)

// stub is the host the replays give the app: what package mobile's host
// answers for the calls the scenarios make (record -v prints them),
// without doing anything. Timers are not armed: the trace has the ticks
// that delivered them.
func stub(calls *int) mobile.HostFunc {
	return func(args []any) (any, error) {
		*calls++
		k, _ := args[0].(string)
		switch k {
		case "env":
			return `{"languages":["en-US"],"online":true}`, nil
		case "media":
			return false, nil
		case "notify":
			return "default", nil
		}
		return nil, nil
	}
}

// Result is what a replay writes; cmd/table reads it.
type Result struct {
	Engine    string               `json:"engine"`
	Note      string               `json:"note,omitempty"`
	Passes    int                  `json:"passes"`
	HostCalls int                  `json:"hostCalls"`
	Samples   map[string][]float64 `json:"samples"` // µs, by step
}

func main() {
	engine := flag.String("engine", "go", "go or quickjs")
	tracePath := flag.String("trace", "trace.txt", "the trace")
	source := flag.String("source", "../../examples/native-todo/core/bundle/app.js", "the bundle's source, for -engine quickjs")
	out := flag.String("o", "", "the results file (JSON); default stdout")
	warmup := flag.Int("warmup", 1, "passes over the trace before the measured ones")
	passes := flag.Int("passes", 1, "measured passes over the trace")
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile of the measured passes; samples carry the label step")
	flag.Parse()

	f, err := os.Open(*tracePath)
	if err != nil {
		log.Fatal(err)
	}
	recs, err := trace.Read(f)
	_ = f.Close()
	if err != nil {
		log.Fatal(err)
	}

	hostCalls := 0
	var newEngine func() (mobile.Engine, error)
	switch *engine {
	case "go":
		newEngine = func() (mobile.Engine, error) { return mobile.RealmEngine(bundle.New(nil)) }
	case "quickjs":
		src, err := os.ReadFile(*source)
		if err != nil {
			log.Fatal(err)
		}
		newEngine = func() (mobile.Engine, error) { return dev.NewEngine(string(src), "", nil) }
	default:
		log.Fatalf("unknown engine %q", *engine)
	}

	res := Result{Engine: *engine, Passes: *passes, Samples: map[string][]float64{}}
	stop := func() {}
	for pass := range *warmup + *passes {
		measured := pass >= *warmup
		if measured && pass == *warmup && *cpuprofile != "" {
			pf, err := os.Create(*cpuprofile)
			if err != nil {
				log.Fatal(err)
			}
			if err := pprof.StartCPUProfile(pf); err != nil {
				log.Fatal(err)
			}
			stop = func() {
				pprof.StopCPUProfile()
				if err := pf.Close(); err != nil {
					log.Fatal(err)
				}
			}
		}
		var e mobile.Engine
		cur := map[string]time.Duration{}
		for i, r := range recs {
			switch r.Kind {
			case trace.Reset:
				if e != nil {
					e.Close()
				}
				t := time.Now()
				e, err = newEngine()
				if err != nil {
					log.Fatal(err)
				}
				if err := e.(mobile.HostBinder).Bind("__tern_host", stub(&hostCalls)); err != nil {
					log.Fatal(err)
				}
				if measured {
					res.Samples["load"] = append(res.Samples["load"], us(time.Since(t)))
				}
			case trace.Call:
				var s string
				var d time.Duration
				call := func(context.Context) {
					t := time.Now()
					s, err = e.Call(r.Name, r.Args...)
					d = time.Since(t)
				}
				if *cpuprofile != "" && measured {
					pprof.Do(context.Background(), pprof.Labels("step", r.Step), call)
				} else {
					call(context.Background())
				}
				if err != nil {
					log.Fatalf("record %d (%s %v): %v", i, r.Name, r.Args, err)
				}
				if len(s) != r.Len {
					log.Fatalf("record %d (%s %v): %d bytes, the trace has %d: the engine did something else", i, r.Name, r.Args, len(s), r.Len)
				}
				if r.Step != trace.Untimed {
					cur[r.Step] += d
				}
			case trace.End:
				if measured {
					for k, v := range cur {
						res.Samples[k] = append(res.Samples[k], us(v))
					}
				}
				clear(cur)
			}
		}
		if e != nil {
			e.Close()
		}
	}
	stop()
	res.HostCalls = hostCalls
	b, err := json.MarshalIndent(res, "", " ")
	if err != nil {
		log.Fatal(err)
	}
	if *out == "" {
		fmt.Println(string(b))
		return
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		log.Fatal(err)
	}
}

func us(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e3 }
