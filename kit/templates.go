package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/Unfield/Tern/internal/emailcheck"
	"github.com/Unfield/Tern/internal/ssr"
)

// renderTemplate renders an email or PDF template with props, which are
// passed to the component as JSON.
func (a *App) renderTemplate(ctx context.Context, kind ssr.Templates, name string, props any) (ssr.TemplateResult, error) {
	r, err := a.templateRenderer()
	if err != nil {
		return ssr.TemplateResult{}, err
	}
	if props == nil {
		props = map[string]any{}
	}
	raw, err := json.Marshal(props)
	if err != nil {
		return ssr.TemplateResult{}, fmt.Errorf("kit: encoding the props of %s/%s: %w", kind.Dir(), name, err)
	}
	res, _, err := r.Template(ctx, kind, name, raw)
	return res, err
}

// templateRenderer returns what renders emails and PDFs: the renderer
// pages use, or one of its own when server rendering is off for pages.
func (a *App) templateRenderer() (ssr.TemplateRenderer, error) {
	a.templateOnce.Do(func() {
		switch r := a.ssr.(type) {
		case *ssr.Dev:
			a.templates = r
			return
		case *ssr.Pool:
			a.templates = r
			return
		case ssr.TemplateRenderer:
			a.templates = r // the native renderer: compiled templates, the engine when it must
			return
		case *ssr.Cache:
			if p, ok := r.Next().(ssr.TemplateRenderer); ok {
				a.templates = p
				return
			}
		}
		if a.m.Native != nil && a.opts.native && os.Getenv("TERN_NATIVE") != "0" {
			r, err := ssr.NewNative(a.m.Native, a.m.ServerBundle, ssr.Options{Workers: 1, Logger: a.logger}, ssr.NativeOptions{})
			if err != nil {
				a.templatesErr = err
				return
			}
			if c, ok := r.(io.Closer); ok {
				a.closers = append(a.closers, c)
			}
			if t, ok := r.(ssr.TemplateRenderer); ok {
				a.templates = t
				return
			}
		}
		if a.m.ServerBundle == "" {
			a.templatesErr = errors.New("kit: emails and PDFs need the server bundle; build the app with tern build")
			return
		}
		pool, err := ssr.NewPool(a.m.ServerBundle, ssr.Options{Workers: 1, Logger: a.logger})
		if err != nil {
			a.templatesErr = err
			return
		}
		a.closers = append(a.closers, pool)
		a.templates = pool
	})
	return a.templates, a.templatesErr
}

// templatePreviews serves /__tern/emails and /__tern/pdfs under tern dev:
// a list of the templates, and each rendered with the props of its
// `export const preview`.
func (a *App) templatePreviews(w http.ResponseWriter, r *http.Request, kind ssr.Templates) {
	prefix, title := "/__tern/emails", "Emails"
	if kind == ssr.PDFs {
		prefix, title = "/__tern/pdfs", "PDFs"
	}
	rend, err := a.templateRenderer()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	name := strings.Trim(strings.TrimPrefix(r.URL.Path, prefix), "/")
	_, raw, err := rend.Template(r.Context(), kind, "", nil)
	if errors.Is(err, ssr.ErrNoEmails) || errors.Is(err, ssr.ErrNoPDFs) {
		http.Error(w, "No templates: add Svelte components to "+kind.Dir()+".", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var previews map[string]json.RawMessage
	_ = json.Unmarshal(raw, &previews)
	if name == "" {
		names := make([]string, 0, len(previews))
		for n := range previews {
			names = append(names, n)
		}
		slices.Sort(names)
		var b strings.Builder
		fmt.Fprintf(&b, `<!doctype html><meta charset="utf-8"><title>%[1]s</title><body style="font:15px system-ui;margin:2rem"><h1>%[1]s</h1><p>Templates in %[2]s, with the props from their <code>export const preview</code>.</p><ul>`, title, kind.Dir())
		alt := "text"
		if kind == ssr.PDFs {
			alt = "html"
		}
		for _, n := range names {
			fmt.Fprintf(&b, `<li><a href="%[1]s/%[2]s">%[2]s</a> · <a href="%[1]s/%[2]s?%[3]s">%[3]s</a></li>`, prefix, html.EscapeString(n), alt)
		}
		b.WriteString("</ul>")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(b.String()))
		return
	}
	props, ok := previews[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if kind == ssr.PDFs {
		a.pdfPreview(w, r, name, props)
		return
	}
	e, err := a.RenderEmail(r.Context(), name, props)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.URL.Query().Has("text") {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprintf(w, "Subject: %s\n\n%s\n", e.Subject, e.Text)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(withBanner(e.HTML, emailBanner(name, e))))
}

var bodyTag = regexp.MustCompile(`(?i)<body[^>]*>`)

// withBanner puts banner at the start of doc's body.
func withBanner(doc, banner string) string {
	if loc := bodyTag.FindStringIndex(doc); loc != nil {
		return doc[:loc[1]] + banner + doc[loc[1]:]
	}
	return banner + doc
}

// emailBanner shows the subject and size of a previewed email, and what
// would break in common mail clients.
func emailBanner(name string, e Email) string {
	var b strings.Builder
	size := float64(len(e.HTML)) / 1024
	fmt.Fprintf(&b, `<div style="font:13px/1.5 system-ui,sans-serif;color:#18181b;background:#fef3c7;padding:8px 12px">Subject: <b>%s</b> · %.1f KB · <a href="/__tern/emails/%s?text" style="color:inherit">text</a> · <a href="/__tern/emails" style="color:inherit">all emails</a>`,
		html.EscapeString(e.Subject), size, html.EscapeString(name))
	if warnings := emailcheck.Check(e.HTML); len(warnings) > 0 {
		b.WriteString(`<ul style="margin:4px 0 0;padding-left:20px;color:#92400e">`)
		for _, w := range warnings {
			fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(w))
		}
		b.WriteString("</ul>")
	}
	b.WriteString("</div>")
	return b.String()
}
