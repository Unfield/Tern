package native

import (
	"encoding/json"
	"maps"
	"os"
	"strings"
	"testing"
)

// groupsIR is the modules of the conformance case about packages.
func groupsIR(t *testing.T) *IR {
	t.Helper()
	raw, err := os.ReadFile("testdata/conformance.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Cases []struct {
			Name string
			IR   *IR
		}
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	for _, c := range data.Cases {
		if c.Name == "groups" {
			return c.IR
		}
	}
	t.Fatal("no case groups")
	return nil
}

func compileSplit(t *testing.T, ir *IR, size int) *Result {
	t.Helper()
	res, err := Compile(ir, Options{Package: "main", Prefix: "tern", Tag: "tern_native", ImportPath: "app/gen", GroupSize: size})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func packages(res *Result) (goFiles []string) {
	for name := range res.Files {
		if strings.HasSuffix(name, ".go") {
			goFiles = append(goFiles, name)
		}
	}
	return goFiles
}

// TestSplit: modules that import each other in a circle share a package,
// the others get their own when it is full.
func TestSplit(t *testing.T) {
	small, big := compileSplit(t, groupsIR(t), 1), compileSplit(t, groupsIR(t), 0)
	// main, the circle, lib, messages and lazy.
	if got := packages(small); len(got) != 5 {
		t.Errorf("size 1: %d packages, want 5: %v", len(got), got)
	}
	if got := packages(big); len(got) != 1 {
		t.Errorf("the default size: %d packages, want 1: %v", len(got), got)
	}
	if !strings.Contains(string(small.Source), "//go:build tern_native\n") {
		t.Error("the main file lacks its build tag")
	}
}

// TestOneFile: without an import path, everything is in one file, as the
// native app's bundle is.
func TestOneFile(t *testing.T) {
	res, err := Compile(groupsIR(t), Options{Package: "bundle", GroupSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != 0 || !strings.Contains(string(res.Source), "package bundle\n") || strings.Contains(string(res.Source), "embed") {
		t.Errorf("%d more files, and a source that starts %.200s", len(res.Files), res.Source)
	}
}

// TestSplitStable: the same modules give the same code, and a change in one
// module changes only its package, so Go's build cache has the others.
func TestSplitStable(t *testing.T) {
	first := compileSplit(t, groupsIR(t), 1)
	for range 5 {
		if again := compileSplit(t, groupsIR(t), 1); string(again.Source) != string(first.Source) || !maps.EqualFunc(again.Files, first.Files, func(a, b []byte) bool { return string(a) == string(b) }) {
			t.Fatal("two compilations of the same modules differ")
		}
	}
	ir := groupsIR(t)
	for i, m := range ir.Modules {
		if m.ID == "lib.js" {
			ir.Modules[i].Code += "\n// changed"
		}
	}
	changed := compileSplit(t, ir, 1)
	var differ []string
	for name, src := range changed.Files {
		if string(src) != string(first.Files[name]) {
			differ = append(differ, name)
		}
	}
	if len(differ) != 1 || !strings.HasSuffix(differ[0], "/sources.gz") {
		t.Errorf("a changed comment in lib.js changed %v, want its sources.gz", differ)
	}
}
