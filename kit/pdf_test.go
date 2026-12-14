package kit

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"github.com/Unfield/Tern/internal/ssr"
	"github.com/Unfield/Tern/pdf"
)

// fakeTemplates renders PDF templates without a JavaScript engine.
type fakeTemplates struct{}

func (fakeTemplates) Template(_ context.Context, kind ssr.Templates, name string, props []byte) (ssr.TemplateResult, []byte, error) {
	if kind != ssr.PDFs {
		return ssr.TemplateResult{}, nil, ssr.ErrNoEmails
	}
	var p struct {
		Number string `json:"number"`
	}
	_ = json.Unmarshal(props, &p)
	return ssr.TemplateResult{
		Title: "Invoice " + p.Number,
		HTML:  `<html><body><h1>Invoice ` + p.Number + `</h1><img src="/logo.png"></body></html>`,
	}, nil, nil
}

func TestRenderPDF(t *testing.T) {
	m := testManifest()
	m.Routes = append(m.Routes, RouteDef{ID: "/invoice.pdf", Access: Public, Endpoint: map[string]HandlerFunc{
		"GET": func(c *Ctx) error { return c.PDF("Invoice", map[string]string{"number": "7"}, "INV 7.pdf") },
	}})
	var loaded []string
	a, logs := newTestApp(t, m, WithPDFOptions(pdf.Options{Author: "Acme", Images: func(src string) ([]byte, error) {
		loaded = append(loaded, src)
		return pngPixel, nil
	}}))
	a.templateOnce.Do(func() { a.templates = fakeTemplates{} })

	rec := do(t, a, http.MethodGet, "/invoice.pdf", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, logs)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("content type %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="INV 7.pdf"` {
		t.Errorf("content disposition %q", cd)
	}
	body := rec.Body.Bytes()
	if !bytes.HasPrefix(body, []byte("%PDF-1.7")) {
		t.Fatalf("not a PDF: %.20q", body)
	}
	// The template's title is the document's, next to the app's options.
	if !bytes.Contains(body, []byte("/Author (Acme)")) || !bytes.Contains(body, []byte("/Title (Invoice 7)")) {
		t.Error("the metadata is missing")
	}
	if strings.Join(loaded, ",") != "/logo.png" {
		t.Errorf("images loaded: %q", loaded)
	}
}

func TestPDFImagesFromStatic(t *testing.T) {
	a, _ := newTestApp(t, testManifest())
	if _, err := a.pdfImage(context.Background(), "https://example.com/x.png"); err == nil {
		t.Error("a remote image loaded")
	}
	if _, err := a.pdfImage(context.Background(), "/missing.png"); err == nil {
		t.Error("a missing file loaded")
	}
}

// pngPixel is a 1x1 PNG.
var pngPixel = func() []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1)))
	return b.Bytes()
}()
