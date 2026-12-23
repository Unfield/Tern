package dev_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Unfield/Tern/mobile/dev"
)

// TestConformance runs JavaScript semantics cases of the compiler's
// conformance test (internal/native/testdata) in the dev engine, as
// tern native dev runs a bundle, and checks globalThis.out against what
// Node computed: a release build (the bundle compiled to Go) and the
// dev host must agree. These are the cases where QuickJS and Node agree.
func TestConformance(t *testing.T) {
	raw, err := os.ReadFile("../../internal/native/testdata/conformance.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Cases []struct {
			Name string
			Want string
			IR   struct {
				Modules []struct{ Code string }
			}
		}
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	run := map[string]bool{"data_url": true, "integrity": true, "queue_microtask": true}
	ran := 0
	for _, c := range data.Cases {
		if !run[c.Name] {
			continue
		}
		ran++
		t.Run(c.Name, func(t *testing.T) {
			code := c.IR.Modules[0].Code + "\nglobalThis.__tern_app = { out: () => JSON.stringify(globalThis.out) };\n"
			e, err := dev.NewEngine(code, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			defer e.Close()
			got, err := e.Call("out")
			if err != nil {
				t.Fatal(err)
			}
			if got != c.Want {
				t.Errorf("\n got %s\nwant %s", got, c.Want)
			}
		})
	}
	if ran != len(run) {
		t.Errorf("ran %d of the %d cases", ran, len(run))
	}
}
