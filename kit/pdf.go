package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Unfield/Tern/internal/ssr"
	"github.com/Unfield/Tern/pdf"
)

// ErrNoPDFs is returned by RenderPDF when the app has no src/pdfs.
var ErrNoPDFs = ssr.ErrNoPDFs

// WithPDFOptions sets the options RenderPDF and the /__tern/pdfs preview
// lay documents out with: fonts, the page size and margins, metadata.
// Without Images, an <img> loads a file of the app's static folder by
// its path, such as /logo.png.
func WithPDFOptions(o pdf.Options) Option {
	return func(opts *options) { opts.pdf = o }
}

// RenderPDF renders the PDF template src/pdfs/<name>.svelte with props,
// which are passed to the component as JSON, and lays it out as a PDF.
// The template's <svelte:head><title> is the document title:
//
//	<script lang="ts">
//		let { number, lines }: { number: string; lines: Line[] } = $props();
//	</script>
//
//	<svelte:head><title>Invoice {number}</title></svelte:head>
//	<footer data-pdf="footer">Page <span data-pdf="page"></span></footer>
//	<h1>Invoice {number}</h1>
//
// Templates render with the same engine as pages; their styles are
// included in the HTML. Under tern dev they update as you edit them, and
// /__tern/pdfs previews them. See the pdf package for the HTML and CSS
// that are supported.
func (a *App) RenderPDF(ctx context.Context, name string, props any) ([]byte, error) {
	res, err := a.renderTemplate(ctx, ssr.PDFs, name, props)
	if err != nil {
		return nil, err
	}
	o := a.opts.pdf
	if o.Title == "" {
		o.Title = res.Title
	}
	if o.Images == nil {
		o.Images = func(src string) ([]byte, error) { return a.pdfImage(ctx, src) }
	}
	out, err := pdf.Render(res.HTML, o)
	if err != nil {
		return nil, fmt.Errorf("kit: %s/%s: %w", ssr.PDFs.Dir(), name, err)
	}
	return out, nil
}

// PDF renders src/pdfs/<name>.svelte with props, as App.RenderPDF does,
// and writes it as the response. With a filename, browsers download the
// file under that name; without, they show it. It is meant for
// endpoints.
func (c *Ctx) PDF(name string, props any, filename string) error {
	out, err := c.app.RenderPDF(c, name, props)
	if err != nil {
		return err
	}
	disposition := "inline"
	if filename != "" {
		disposition = mime.FormatMediaType("attachment", map[string]string{"filename": filename})
	}
	w := c.Writer()
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.Itoa(len(out)))
	_, err = w.Write(out)
	return err
}

// pdfImage loads an image a PDF template refers to by its path: a file
// of the static folder, served by Vite under tern dev and embedded in the
// binary after tern build.
func (a *App) pdfImage(ctx context.Context, src string) ([]byte, error) {
	u, err := url.Parse(src)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/") {
		return nil, errors.New("only data: URLs and paths of the app's own files, such as /logo.png, load without pdf.Options.Images")
	}
	p := u.Path
	if base := a.m.BasePath; base != "" {
		p = strings.TrimPrefix(p, base)
	}
	if a.dev != nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.dev.vite.JoinPath(a.m.BasePath, p).String(), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("the Vite dev server answered %s", resp.Status)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	}
	if a.assets != nil {
		if f, ok := a.assets.files[p]; ok {
			return f.read(a.assets.fsys)
		}
	}
	return nil, errors.New("no such file in the app's static folder")
}

// pdfPreview serves a PDF template rendered with its preview props, or
// with ?html the HTML it lays out.
func (a *App) pdfPreview(w http.ResponseWriter, r *http.Request, name string, props json.RawMessage) {
	if r.URL.Query().Has("html") {
		res, err := a.renderTemplate(r.Context(), ssr.PDFs, name, props)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(res.HTML))
		return
	}
	out, err := a.RenderPDF(r.Context(), name, props)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name + ".pdf"}))
	_, _ = w.Write(out)
}
