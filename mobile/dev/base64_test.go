package dev_test

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Unfield/Tern/mobile/dev"
)

// TestBlobDataURL checks that a PNG's data: URL, as URL.createObjectURL
// makes it (toBase64 in @ternkit/tern/native's blob.ts), comes out of
// QuickJS whole: through JSON, as the renderer's operations do.
func TestBlobDataURL(t *testing.T) {
	src, err := os.ReadFile("../../packages/tern/src/native/blob.ts")
	if err != nil {
		t.Fatal(err)
	}
	// toBase64 as written there, without its types.
	s := string(src)
	start := strings.Index(s, "export function toBase64")
	end := strings.Index(s[start:], "\n}\n") + start + 3
	fn := strings.NewReplacer("export ", "", "(b: Uint8Array): string", "(b)", "]!", "]").Replace(s[start:end])
	for _, file := range []string{"avatar.png", "gradient.png"} {
		png, err := os.ReadFile("../../examples/ui/static/" + file)
		if err != nil {
			t.Fatal(err)
		}
		ints := make([]int, len(png))
		for i, b := range png {
			ints[i] = int(b)
		}
		arr, _ := json.Marshal(ints)
		js := "const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';\n" + fn +
			"\nglobalThis.__tern_app = { go() { return JSON.stringify([7, 1, 'src', 'data:image/png;base64,' + toBase64(new Uint8Array(" + string(arr) + "))]); } };"
		e, err := dev.NewEngine(js, "", func(string, string) {})
		if err != nil {
			t.Fatal(err)
		}
		out, err := e.Call("go")
		e.Close()
		if err != nil {
			t.Fatal(err)
		}
		var op []any
		if err := json.Unmarshal([]byte(out), &op); err != nil {
			t.Fatal(err)
		}
		if want := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png); op[3] != want {
			t.Errorf("%s: the data: URL differs from Go's base64", file)
		}
	}
}
