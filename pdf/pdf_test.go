package pdf

import (
	"bytes"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const sample = `<!doctype html><html lang="de"><head><title>Rechnung Nr. 7 – Müller</title>
<style>
	body { font-size: 11pt }
	table { width: 100%; border-collapse: collapse }
	td, th { border-bottom: 1px solid #ccc; padding: 4px }
	.total { font-weight: bold; text-align: right }
</style></head><body>
<header data-pdf="header">Müller GmbH</header>
<footer data-pdf="footer">Seite <span data-pdf="page"></span> von <span data-pdf="pages"></span></footer>
<h1>Rechnung</h1>
<p>Grüße aus Köln: 1.234,56 € — <a href="https://example.com/pay">bezahlen</a>, <a href="#terms">Bedingungen</a>.</p>
<table><thead><tr><th>Posten</th><th>Betrag</th></tr></thead><tbody>
ROWS
</tbody></table>
<p class="total">Summe: 99,00 €</p>
<p id="terms" style="break-before: page">Zahlbar in 30 Tagen.</p>
</body></html>`

func sampleDoc(rows int) string {
	var b strings.Builder
	for i := range rows {
		b.WriteString("<tr><td>Position ")
		b.WriteString(strings.Repeat("x", i%5))
		b.WriteString("</td><td>1,00 €</td></tr>")
	}
	return strings.Replace(sample, "ROWS", b.String(), 1)
}

func TestDocument(t *testing.T) {
	when := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	out, err := Render(sampleDoc(80), Options{Author: "Tern", Time: when})
	if err != nil {
		t.Fatal(err)
	}
	p := readPDF(t, out)
	if len(p.pages) < 3 {
		t.Fatalf("%d pages", len(p.pages))
	}
	text := words(p.text())
	for _, want := range []string{"Grüße aus Köln: 1.234,56 € — bezahlen", "Summe: 99,00 €", "Zahlbar in 30 Tagen.", "Seite 1 von " + strconv.Itoa(len(p.pages))} {
		if !strings.Contains(text, want) {
			t.Errorf("the text has no %q", want)
		}
	}
	// The forced break: the terms are alone on the last page, under the
	// header and above the footer.
	if last := words(p.pages[len(p.pages)-1]); !strings.Contains(last, "Müller GmbH") || !strings.Contains(last, "Zahlbar") || strings.Contains(last, "Summe") {
		t.Errorf("the last page: %q", last)
	}

	var info, catalog string
	links, dests := 0, 0
	for _, o := range p.objs {
		switch {
		case strings.Contains(o, "/Producer"):
			info = o
		case strings.HasPrefix(o, "<< /Type /Catalog"):
			catalog = o
		case strings.Contains(o, "/Subtype /Link"):
			if strings.Contains(o, "/URI (https://example.com/pay)") {
				links++
			}
			if strings.Contains(o, "/Dest [") {
				dests++
			}
		}
	}
	if !strings.Contains(info, "/Title <FEFF") || !strings.Contains(info, "/Author (Tern)") || !strings.Contains(info, "(D:20261201100000Z)") {
		t.Errorf("info: %s", info)
	}
	if !strings.Contains(catalog, "/Lang (de)") {
		t.Errorf("catalog: %s", catalog)
	}
	if links != 1 || dests != 1 {
		t.Errorf("%d URI links, %d internal links", links, dests)
	}

	// The same input and time give the same bytes.
	again, err := Render(sampleDoc(80), Options{Author: "Tern", Time: when})
	if err != nil || !bytes.Equal(out, again) {
		t.Error("output isn't deterministic")
	}
	// Fonts are subset: a document is far smaller than the fonts.
	if len(out) > 60_000 {
		t.Errorf("%d bytes", len(out))
	}
}

func TestImagesEmbedded(t *testing.T) {
	src := `<html><body><img src="data:image/png;base64,` + base64.StdEncoding.EncodeToString(testPNG(8, 8, true)) + `">` +
		`<img src="data:image/jpeg;base64,` + base64.StdEncoding.EncodeToString(testJPEG()) + `"></body></html>`
	out, err := Render(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	p := readPDF(t, out)
	var dct, smask bool
	for _, o := range p.objs {
		dct = dct || strings.Contains(o, "/DCTDecode")
		smask = smask || strings.Contains(o, "/SMask")
	}
	if !dct || !smask {
		t.Errorf("JPEG passed through: %v, PNG alpha as a soft mask: %v", dct, smask)
	}
	if _, err := Render(`<img src="data:image/png;base64,AAAA">`, Options{}); err == nil {
		t.Error("a broken image rendered")
	}
}

func TestPageOptions(t *testing.T) {
	out, err := Render(`<p>x</p>`, Options{PageSize: Letter.Landscape()})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("/MediaBox [0 0 792 612]")) {
		t.Error("the page isn't Letter landscape")
	}
	out, _ = Render(`<p>x</p>`, Options{})
	if !bytes.Contains(out, []byte("/MediaBox [0 0 595.28 841.89]")) {
		t.Error("the default page isn't A4")
	}
	if _, err := Render(``, Options{}); err != nil {
		t.Errorf("an empty document: %v", err)
	}
}

// TestQPDF checks the output with qpdf, when it is installed.
func TestQPDF(t *testing.T) {
	qpdf, err := exec.LookPath("qpdf")
	if err != nil {
		t.Skip("qpdf isn't installed")
	}
	out, err := Render(sampleDoc(80), Options{})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(file, out, 0o644); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command(qpdf, "--check", file).CombinedOutput(); err != nil {
		t.Fatalf("qpdf --check: %v\n%s", err, msg)
	}
}

func FuzzRender(f *testing.F) {
	f.Add(sampleDoc(3))
	f.Add(`<div style="display:flex"><span style="flex:1">a</span><table><tr><td colspan=3>b</td></tr></table></div>`)
	f.Add(`<ul><li><p style="break-inside:avoid; white-space: pre">x  y</p></ul><style>p{margin:-5px;width:200%}</style>`)
	f.Add(`<p style="font-size:0">a</p><div style="height:5000pt">b</div><img>`)
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 4000 {
			return
		}
		_, _ = Render(src, Options{Time: time.Unix(0, 0)})
	})
}

func BenchmarkRender(b *testing.B) {
	for _, c := range []struct {
		name string
		rows int
	}{{"1page", 15}, {"10pages", 400}} {
		src := sampleDoc(c.rows)
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				out, err := Render(src, Options{})
				if err != nil {
					b.Fatal(err)
				}
				b.ReportMetric(float64(len(out)), "bytes")
			}
		})
	}
}
