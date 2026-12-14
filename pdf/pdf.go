// Package pdf turns HTML and CSS into PDF documents, in Go: no browser,
// no external programs. It is made for documents an app generates, such
// as invoices, reports and certificates, written as HTML with a subset of
// CSS: block and inline flow, flexbox, tables, lists, images, fonts, page
// breaks, and headers and footers repeated on every page.
//
// In a Tern app, write the document as a Svelte component in src/pdfs and
// render it with kit's App.RenderPDF; this package does the layout. It
// does not import kit and works on its own:
//
//	doc, err := pdf.Render(`<h1>Hello</h1><p>World</p>`, pdf.Options{})
//
// Elements with data-pdf="header" or data-pdf="footer" repeat at the top
// and bottom of every page, and elements with data-pdf="page" or
// data-pdf="pages" show the page number and the page count. See
// docs/pdf.md for the HTML and CSS that are supported.
package pdf

import (
	"bytes"
	"fmt"
	"io"
	"time"

	"github.com/Unfield/Tern/internal/layout"
)

// Units for page sizes and margins, which are in points (1/72 inch).
const (
	Point      = 1.0
	Inch       = 72.0
	Millimeter = 72 / 25.4
)

// Size is a page size in points.
type Size struct {
	Width, Height float64
}

// Page sizes.
var (
	A3     = Size{297 * Millimeter, 420 * Millimeter}
	A4     = Size{210 * Millimeter, 297 * Millimeter}
	A5     = Size{148 * Millimeter, 210 * Millimeter}
	Letter = Size{8.5 * Inch, 11 * Inch}
	Legal  = Size{8.5 * Inch, 14 * Inch}
)

// Landscape returns the size turned on its side.
func (s Size) Landscape() Size {
	if s.Width < s.Height {
		return Size{s.Height, s.Width}
	}
	return s
}

// Margins are the space around a page's content, in points.
type Margins struct {
	Top, Right, Bottom, Left float64
}

// Options control a render. The zero value renders A4 pages with 20 mm
// margins and the built-in Go fonts.
type Options struct {
	// PageSize is used unless the document's CSS has an @page size. The
	// default is A4.
	PageSize Size
	// Margins are used unless the document's CSS has an @page margin. The
	// default is 20 mm on every side. Headers and footers are inside the
	// margins.
	Margins *Margins

	// Title is the document title; the default is the HTML's <title>.
	Title    string
	Author   string
	Subject  string
	Keywords string
	// Creator names the program that made the document.
	Creator string
	// Time is the creation date in the metadata; the default is now. Set
	// it for output that is the same byte for byte on every render.
	Time time.Time

	// Fonts adds fonts that font-family can name, next to the built-in
	// Go fonts (families "Go" and "Go Mono"). Text in a family that isn't
	// registered uses Go; glyphs a font lacks come from another font that
	// has them.
	Fonts []Font

	// Images loads the src of an <img> that isn't a data: URL, such as
	// "/logo.png". Without it such images are an error. PNG, JPEG, GIF
	// and WebP are supported.
	Images func(src string) ([]byte, error)
}

// Render lays out the HTML document src and returns it as a PDF.
func Render(src string, opts Options) ([]byte, error) {
	var b bytes.Buffer
	if err := Write(&b, src, opts); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Write lays out the HTML document src and writes it to w as a PDF.
func Write(w io.Writer, src string, opts Options) error {
	fonts := make([]layout.Font, len(opts.Fonts))
	for i, f := range opts.Fonts {
		fonts[i] = layout.Font(f)
	}
	lo := layout.Options{PageSize: layout.Size(opts.PageSize), Fonts: fonts, Images: opts.Images}
	if opts.Margins != nil {
		m := layout.Margins(*opts.Margins)
		lo.Margins = &m
	}
	fs, err := layout.NewFontSet(fonts)
	if err != nil {
		return err
	}
	d, err := layout.ParseDocument(src, &lo, fs)
	if err != nil {
		return err
	}
	doc := &document{Document: d, opts: &opts}
	if _, err := w.Write(doc.write(d.Paginate())); err != nil {
		return fmt.Errorf("pdf: %w", err)
	}
	return nil
}

// Font is a TrueType font for documents to use by its family name in
// font-family.
type Font struct {
	// Family is the name CSS uses, such as "Inter". Names match without
	// regard to case.
	Family string
	// Weight is the CSS weight: 400 is regular, 700 bold. Zero means 400.
	Weight int
	// Italic marks an italic or oblique face.
	Italic bool
	// Data is the font file: TrueType outlines (.ttf, or .otf with glyf
	// tables). Fonts with CFF outlines are not supported.
	Data []byte
}

// The families of the built-in Go fonts. DefaultFamily is used for text
// whose font-family names no registered family.
const (
	DefaultFamily = "Go"
	MonoFamily    = "Go Mono"
)
