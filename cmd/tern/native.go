package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Unfield/Tern/internal/native"
)

// nativeFile registers the server renderer compiled to Go with the app's
// manifest: part of the main package, it imports the packages in nativeDir.
const nativeFile = "tern_native.gen.go"

// nativeDir has the packages the server renderer compiles to. The go
// command leaves directories that start with a dot out of ./..., so go vet
// and go test don't work through generated code.
const nativeDir = ".tern/native/go"

// nativeTag is the build tag that adds the compiled renderer to a build.
// Only tern build sets it: go test, go vet, tern dev and editors would
// spend minutes compiling what they don't need.
const nativeTag = "tern_native"

// nativeIR is where the Vite plugin records the server build's modules.
const nativeIR = ".tern/native/ir.json"

// nativeReport lists what native rendering leaves to the JavaScript engine.
const nativeReport = ".tern/native/report.txt"

// engineFree is whether the compiler left nothing to the JavaScript
// engine, so the binary can be built without it.
var engineFree bool

// compileNative compiles the server build to Go. It doesn't fail the
// build: without the file, pages render with the JavaScript engine as
// before.
func compileNative(log io.Writer) (string, error) {
	engineFree = false
	ir, err := native.LoadIR(nativeIR)
	if err != nil {
		return "skipped: " + err.Error(), nil //nolint:nilerr // the engine renders instead
	}
	app, err := appImportPath()
	if err != nil {
		return "skipped: " + err.Error(), nil //nolint:nilerr // the engine renders instead
	}
	res, err := native.Compile(ir, native.Options{Package: "main", Prefix: "tern", Register: "ternManifest.Native", Tag: nativeTag, ImportPath: app + "/" + nativeDir})
	if err != nil {
		fmt.Fprintln(log, err)
		return "skipped: the compiler failed, see " + nativeReport, writeReport(res, err)
	}
	for name, src := range res.Files {
		file := filepath.Join(filepath.FromSlash(nativeDir), filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(file, src, 0o644); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(nativeFile, res.Source, 0o644); err != nil {
		return "", err
	}
	if err := writeReport(res, nil); err != nil {
		return "", err
	}
	if len(res.Problems) == 0 {
		engineFree = true
		return fmt.Sprintf("%d modules", res.Modules), nil
	}
	return fmt.Sprintf("%d modules; %d constructs use the JavaScript engine, see %s", res.Modules, len(res.Problems), nativeReport), nil
}

// appImportPath is the import path of the app's main package, in the
// current directory.
func appImportPath() (string, error) {
	out, err := exec.Command("go", "list", "-e", "-find", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		return "", fmt.Errorf("go list: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// removeNative removes an earlier build's renderer.
func removeNative() {
	_ = os.Remove(nativeFile)
	_ = os.RemoveAll(filepath.FromSlash(nativeDir))
	_ = os.Remove(".tern/native/sources.gz") // where Tern before 1.63 kept them
}

func writeReport(res *native.Result, compileErr error) error {
	if err := os.MkdirAll(filepath.Dir(nativeReport), 0o755); err != nil {
		return err
	}
	f, err := os.Create(nativeReport)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	fmt.Fprintln(f, "Native rendering (ADR 0011): what the compiler left to the JavaScript engine.")
	fmt.Fprintln(f, "A page renders with the engine when it runs one of these.")
	fmt.Fprintln(f)
	if compileErr != nil {
		fmt.Fprintln(f, "The compiler failed:", compileErr)
	}
	if res == nil {
		return nil
	}
	for _, p := range res.Problems {
		fmt.Fprintln(f, p)
	}
	for _, m := range res.Mismatches {
		fmt.Fprintln(f, "intrinsic not used:", m)
	}
	return nil
}
