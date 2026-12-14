// Package ssr renders Svelte pages on the server by running the app's
// server bundle in embedded QuickJS VMs. It is pure Go: no cgo and no Node.
package ssr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Result is a rendered page.
type Result struct {
	Head string `json:"head"`
	Body string `json:"body"`
	// Skip reports that the payload is not something the server renders.
	Skip bool `json:"skip"`
}

// Renderer renders a page payload. href is the page's absolute URL.
type Renderer interface {
	Render(ctx context.Context, payload []byte, href string) (Result, error)
}

// Options configure a Pool.
type Options struct {
	// Workers is the number of VMs, and so the number of concurrent
	// renders. The default is GOMAXPROCS, at most DefaultMaxWorkers.
	Workers int
	// Timeout bounds a single render. The default is 5 seconds.
	Timeout time.Duration
	// MemoryLimit caps each VM's heap, in bytes. The default is 256 MiB.
	MemoryLimit uintptr
	// Logger receives console output from server-side code.
	Logger *slog.Logger
	// Funcs are Go functions the bundle can call while rendering, by name;
	// ctx is the render's context.
	Funcs map[string]func(ctx context.Context, args []any) (any, error)
	// MaxRenders retires a VM after this many renders and replaces it with
	// a fresh one, built in the background. It bounds memory that libraries
	// keep across renders. The default is 10,000; a negative value never
	// retires VMs.
	MaxRenders int
}

// DefaultMaxWorkers caps the default number of VMs. The VMs share the C
// runtime's allocator, which takes a global lock on every JavaScript
// function call, so throughput peaks around four concurrent renders and
// falls with more (see docs/benchmarks.md).
const DefaultMaxWorkers = 4

// ErrTimeout is returned when a render exceeds the pool's timeout.
var ErrTimeout = errors.New("ssr: render timed out")

// Templates is a kind of template the app renders on request: emails
// (src/emails) or PDF documents (src/pdfs).
type Templates int

// The kinds of templates.
const (
	Emails Templates = iota
	PDFs
)

// Dir is the folder the templates are in.
func (t Templates) Dir() string {
	if t == PDFs {
		return "src/pdfs"
	}
	return "src/emails"
}

// global is the function of the server bundle that renders them.
func (t Templates) global() string {
	if t == PDFs {
		return "__tern_pdf"
	}
	return "__tern_email"
}

// kind is the name the Vite dev server knows them by.
func (t Templates) kind() string {
	if t == PDFs {
		return "pdf"
	}
	return "email"
}

func (t Templates) errNone() error {
	if t == PDFs {
		return ErrNoPDFs
	}
	return ErrNoEmails
}

// TemplateResult is a rendered template: an HTML document and its
// <title>.
type TemplateResult struct {
	Title string `json:"title"`
	HTML  string `json:"html"`
	Error string `json:"error,omitempty"`
}

// TemplateRenderer renders the app's templates. An empty name returns
// the template names with their preview props, as JSON.
type TemplateRenderer interface {
	Template(ctx context.Context, kind Templates, name string, props []byte) (TemplateResult, []byte, error)
}

// ErrNoEmails is returned when the app has no src/emails.
var ErrNoEmails = errors.New("ssr: the app has no email templates (src/emails)")

// ErrNoPDFs is returned when the app has no src/pdfs.
var ErrNoPDFs = errors.New("ssr: the app has no PDF templates (src/pdfs)")

// errNoFunction is returned when the bundle doesn't define a template
// kind's function: the app has no such templates.
var errNoFunction = errors.New("ssr: the server bundle has no such function")

func decodeTemplate(name, out string) (TemplateResult, []byte, error) {
	if name == "" {
		return TemplateResult{}, []byte(out), nil
	}
	var res TemplateResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		return TemplateResult{}, nil, fmt.Errorf("ssr: decoding the template: %w", err)
	}
	if res.Error != "" {
		return TemplateResult{}, nil, errors.New("ssr: " + res.Error)
	}
	return res, nil, nil
}
