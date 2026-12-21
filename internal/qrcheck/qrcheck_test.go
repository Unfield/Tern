package qrcheck

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"rsc.io/qr/coding"
)

var update = flag.Bool("update", false, "rewrite packages/tern/src/ui/testdata/qr-fixtures.json")

const fixtures = "../../packages/tern/src/ui/testdata/qr-fixtures.json"

// Case is one matrix: Rows are the code's rows, "1" for a dark module.
type Case struct {
	Text    string   `json:"text"`
	Level   string   `json:"level"`
	Mask    int      `json:"mask"`
	Version int      `json:"version"`
	Rows    []string `json:"rows"`
}

// Gallery is examples/ui's /qr page's first link.
const Gallery = "https://chat.keel.run/?server=matrix.example.org"

func texts() []string {
	long := strings.Repeat("Tern QR 0123456789 abcdefghijklmnopqrstuvwxyz ", 70)
	return []string{
		"",
		"a",
		"Hello, world!",
		"https://tern.land",
		"https://chat.keel.run/?server=matrix.example.com",
		"https://chat.keel.run/join/3f6c1b0e-9a4d-4c2e-8f1a-7d5b2e9c0a11",
		"otpauth://totp/Acme:ada@example.com?secret=JBSWY3DPEHPK3PXP&issuer=Acme",
		"Grüße aus München · 東京 · 🦅",
		"WIFI:T:WPA;S:Tern Office;P:correct horse battery staple;;",
		strings.Repeat("x", 100),
		strings.Repeat("0123456789", 30),
		long[:1000],
	}
}

// encode draws text in byte mode, in the smallest version that holds it,
// as rsc.io/qr's Encode does for text that isn't all digits or capitals.
func encode(text string, level coding.Level, mask int) (*Case, error) {
	enc := coding.String(text)
	v := coding.Version(coding.MinVersion)
	for ; v <= coding.MaxVersion && enc.Bits(v) > v.DataBytes(level)*8; v++ {
	}
	if v > coding.MaxVersion {
		return nil, fmt.Errorf("too long")
	}
	p, err := coding.NewPlan(v, level, coding.Mask(mask))
	if err != nil {
		return nil, err
	}
	code, err := p.Encode(enc)
	if err != nil {
		return nil, err
	}
	c := &Case{Text: text, Level: "LMQH"[level : level+1], Mask: mask, Version: int(v)}
	for y := 0; y < code.Size; y++ {
		var row strings.Builder
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				row.WriteByte('1')
			} else {
				row.WriteByte('0')
			}
		}
		c.Rows = append(c.Rows, row.String())
	}
	return c, nil
}

func cases(t *testing.T) []*Case {
	var out []*Case
	for i, text := range texts() {
		for l := coding.L; l <= coding.H; l++ {
			// Long texts at one level only, to keep the file small; each
			// text and level gets another mask, so all eight are covered.
			if len(text) > 200 && l != coding.Level(i%4) {
				continue
			}
			c, err := encode(text, l, (i+int(l))%8)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, c)
		}
	}
	// The UI gallery's invite link at level M with every mask: its e2e
	// test finds the one the page drew (examples/ui/tests/qr.spec.ts).
	for mask := range 8 {
		c, err := encode(Gallery, coding.M, mask)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	// The largest version: 2953 bytes at L.
	big := strings.Repeat("q", 2953)
	c, err := encode(big, coding.L, 5)
	if err != nil {
		t.Fatal(err)
	}
	out = append(out, c)
	return out
}

func TestFixtures(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("[\n")
	cs := cases(t)
	for i, c := range cs {
		j, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(j)
		if i < len(cs)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	if *update {
		if err := os.WriteFile(fixtures, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(fixtures)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, b.Bytes()) {
		t.Fatalf("%s is stale: go test ./internal/qrcheck -update", fixtures)
	}
}
