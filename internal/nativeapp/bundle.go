package nativeapp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Unfield/Tern/internal/codegen"
	"github.com/Unfield/Tern/internal/native"
)

// The scripts tern runs with Node, in the app's directory, so that
// @ternkit/tern resolves from the app's node_modules. Options come in
// TERN_NATIVE_OPTS; events go to stdout as lines that start with
// eventPrefix.
const (
	eventPrefix = "@@tern-native "

	buildScript = `
import { buildNative } from '@ternkit/tern/native/build';
const o = JSON.parse(process.env.TERN_NATIVE_OPTS);
const r = await buildNative({ ...o, root: process.cwd(), log: false });
process.stdout.write('` + eventPrefix + `' + JSON.stringify({ type: 'built', css: r.css }) + '\n');
`

	watchScript = `
import { watchNative } from '@ternkit/tern/native/build';
const o = JSON.parse(process.env.TERN_NATIVE_OPTS);
const send = (e) => process.stdout.write('` + eventPrefix + `' + JSON.stringify(e) + '\n');
await watchNative({
	...o,
	root: process.cwd(),
	onStart: () => send({ type: 'start' }),
	onBuild: (_r, ms) => send({ type: 'built', ms }),
	onError: (e) => send({ type: 'error', ...e }),
});
// Stop with tern: it closes stdin.
process.stdin.on('end', () => process.exit(0));
process.stdin.resume();
`
)

// nodeEvent is a line from a script.
type nodeEvent struct {
	Type    string  `json:"type"`
	MS      float64 `json:"ms"`
	CSS     string  `json:"css"`
	Message string  `json:"message"`
	File    string  `json:"file"`
	Line    int     `json:"line"`
	Column  int     `json:"column"`
	Frame   string  `json:"frame"`
}

// describe formats a build error as the terminal and the error screen
// show it.
func (e nodeEvent) describe() string {
	var b strings.Builder
	if e.File != "" {
		b.WriteString(e.File)
		if e.Line > 0 {
			fmt.Fprintf(&b, ":%d:%d", e.Line, e.Column)
		}
		b.WriteString("\n")
	}
	b.WriteString(strings.TrimSpace(e.Message))
	if e.Frame != "" {
		b.WriteString("\n\n")
		b.WriteString(strings.TrimRight(e.Frame, "\n"))
	}
	return b.String()
}

func nodeCommand(appDir, script string, opts map[string]any) (*exec.Cmd, error) {
	if _, err := os.Stat(filepath.Join(appDir, "node_modules", "@ternkit", "tern")); err != nil {
		return nil, errors.New("@ternkit/tern is not installed: run your package manager's install command (npm install, pnpm install, …) first")
	}
	o, err := json.Marshal(opts)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("node", "--input-type=module", "-e", script)
	cmd.Dir = appDir
	cmd.Env = append(os.Environ(), "TERN_NATIVE_OPTS="+string(o))
	return cmd, nil
}

// readEvents passes the script's events to fn and its other output to w.
func readEvents(r io.Reader, w io.Writer, fn func(nodeEvent)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		line := sc.Text()
		if s, ok := strings.CutPrefix(line, eventPrefix); ok {
			var e nodeEvent
			if json.Unmarshal([]byte(s), &e) == nil {
				fn(e)
				continue
			}
		}
		fmt.Fprintln(w, line)
	}
}

// BundleResult is what Bundle wrote.
type BundleResult struct {
	// Modules is how many modules were compiled; Problems are what the
	// compiler couldn't do (the app panics when it gets there).
	Modules  int
	Problems []string
	// Size is the Go file's size in bytes.
	Size int
}

// Bundle builds the app's native bundle with Vite and compiles it to the
// Go package in dir: bundle.go (package bundle), the CSS as bundle.CSS
// (css.go, app.css) and app.js, the bundle, for tools and tests. log gets
// Vite's output.
func Bundle(appDir string, c Config, dir string, log io.Writer) (*BundleResult, error) {
	tmp, err := os.MkdirTemp("", "tern-native-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := genRoutes(appDir); err != nil {
		return nil, err
	}
	cmd, err := nodeCommand(appDir, buildScript, map[string]any{"entry": c.Entry, "outDir": tmp})
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = io.MultiWriter(&stderr, log)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("node: %w", err)
	}
	var built *nodeEvent
	readEvents(out, log, func(e nodeEvent) { built = &e })
	if err := cmd.Wait(); err != nil || built == nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && err != nil {
			msg = err.Error()
		}
		return nil, fmt.Errorf("building the native bundle failed:\n%s", msg)
	}
	ir, err := native.LoadIR(filepath.Join(tmp, "ir.json"))
	if err != nil {
		return nil, err
	}
	pkg := filepath.Base(dir)
	res, err := native.Compile(ir, native.Options{Package: pkg})
	if err != nil {
		return nil, fmt.Errorf("compiling the bundle to Go: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	js, err := os.ReadFile(filepath.Join(tmp, "app.js"))
	if err != nil {
		return nil, err
	}
	css, skipped := inlineFonts(built.CSS, filepath.Join(appDir, "static"))
	fmt.Fprint(log, fontWarnings(skipped))
	cssGo := "// Code generated by tern native. DO NOT EDIT.\n\npackage " + pkg + "\n\nimport _ \"embed\"\n\n// CSS is the components' scoped CSS.\n//\n//go:embed app.css\nvar CSS string\n"
	files := map[string][]byte{
		"bundle.go": res.Source,
		"css.go":    []byte(cssGo),
		"app.css":   []byte(css),
		"app.js":    js,
	}
	for name, b := range files {
		if err := writeIfChanged(filepath.Join(dir, name), b); err != nil {
			return nil, err
		}
	}
	r := &BundleResult{Modules: res.Modules, Size: len(res.Source)}
	for _, p := range res.Problems {
		r.Problems = append(r.Problems, fmt.Sprint(p))
	}
	return r, nil
}

// genRoutes runs tern gen for an app with pages (src/routes): the native
// router's entry imports its client manifest.
func genRoutes(appDir string) error {
	if fi, err := os.Stat(filepath.Join(appDir, "src", "routes")); errors.Is(err, os.ErrNotExist) || (err == nil && !fi.IsDir()) {
		return nil
	} else if err != nil {
		return err
	}
	if _, err := codegen.Generate(appDir); err != nil {
		return fmt.Errorf("tern gen: %w", err)
	}
	return nil
}
