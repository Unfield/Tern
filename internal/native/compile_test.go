package native

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCompileIR compiles $TERN_NATIVE_IR and writes the Go to
// $TERN_NATIVE_OUT, a directory imported as $TERN_NATIVE_IMPORT, for working on the compiler with a real app.
func TestCompileIR(t *testing.T) {
	in, out := os.Getenv("TERN_NATIVE_IR"), os.Getenv("TERN_NATIVE_OUT")
	if in == "" || out == "" {
		t.Skip("set TERN_NATIVE_IR and TERN_NATIVE_OUT")
	}
	ir, err := LoadIR(in)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Compile(ir, Options{Package: "native", ImportPath: os.Getenv("TERN_NATIVE_IMPORT")})
	if res != nil {
		_ = os.MkdirAll(out, 0o755)
		_ = os.WriteFile(filepath.Join(out, "native.go"), res.Source, 0o644)
		for name, src := range res.Files {
			_ = os.MkdirAll(filepath.Dir(filepath.Join(out, name)), 0o755)
			_ = os.WriteFile(filepath.Join(out, name), src, 0o644)
		}
		t.Logf("%d modules, %d problems", res.Modules, len(res.Problems))
		for _, p := range res.Problems {
			t.Logf("  %s", p)
		}
		for _, m := range res.Mismatches {
			t.Logf("  intrinsic not used: %s", m)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

// TestNumberLiteralOverflow: JSON has no Infinity, so the IR's value of a
// literal too large for a double (1e400, a minifier's Infinity) is null;
// the compiler reads its source instead.
func TestNumberLiteralOverflow(t *testing.T) {
	for raw, want := range map[string]string{"1e400": "js.Inf", "null": "js.Null", "1_000": "float64(1000.0)"} {
		var n Node
		if err := n.UnmarshalJSON([]byte(`{"type":"Literal","value":null,"raw":"` + raw + `"}`)); err != nil {
			t.Fatal(err)
		}
		v, ok := literalValue(&n)
		if got := goLiteral(v); !ok || got != want {
			t.Errorf("%s: %s, want %s", raw, got, want)
		}
	}
}
