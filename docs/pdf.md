# PDF documents

Write invoices, reports and certificates as Svelte components, and Tern turns them into PDF files. The component renders on the server like a page; the `pdf` package lays out the HTML and writes the PDF in Go. There is no browser, no external service and no cgo.

## A template

PDF templates are Svelte components in `src/pdfs/`. Props are passed as JSON. The `<title>` becomes the document title:

```svelte
<!-- src/pdfs/Invoice.svelte -->
<script module lang="ts">
	// Props for the preview at /__tern/pdfs/Invoice.
	export const preview = { number: 'INV-7', customer: 'Ada', lines: [{ description: 'Design', amount: 1200 }] };
</script>

<script lang="ts">
	import { Document, PageFooter, PageNumber, PageCount } from '@ternkit/tern/pdf';

	let { number, customer, lines }: { number: string; customer: string; lines: { description: string; amount: number }[] } = $props();
</script>

<Document title="Invoice {number}" size="A4" margin="20mm">
	<PageFooter>Page <PageNumber /> of <PageCount /></PageFooter>

	<h1>Invoice {number}</h1>
	<p>Billed to {customer}</p>
	<table>
		<thead><tr><th>Description</th><th class="num">Amount</th></tr></thead>
		<tbody>
			{#each lines as line}
				<tr><td>{line.description}</td><td class="num">€{line.amount.toFixed(2)}</td></tr>
			{/each}
		</tbody>
	</table>
</Document>

<style>
	table { width: 100%; border-collapse: collapse; }
	td, th { padding: 4pt; border-bottom: 0.5pt solid #ddd; }
	.num { text-align: right; }
</style>
```

Render it from Go:

```go
out, err := app.RenderPDF(ctx, "Invoice", inv) // []byte
```

Or answer a request with it, from an endpoint:

```go
// src/routes/invoices/id.param.integer/pdf/server.go
func GET(ctx *kit.Ctx) error {
	inv, err := loadInvoice(ctx, ctx.Param("id"))
	if err != nil {
		return err
	}
	return ctx.PDF("Invoice", inv, inv.Number+".pdf") // "" shows it in the browser instead
}
```

`ctx.PDF` sets `Content-Type: application/pdf` and, with a file name, `Content-Disposition: attachment`. Link to it with `<a href="..." download>` so the client router doesn't try to open it as a page.

The examples/dashboard app has a complete invoice: `src/pdfs/Invoice.svelte` and the endpoint `/api/projects/{id}/invoice.pdf`.

## Options

`kit.WithPDFOptions` sets the options every PDF of the app uses:

```go
app, err := kit.New(manifest, kit.WithPDFOptions(pdf.Options{
	PageSize: pdf.Letter,
	Author:   "Acme Inc.",
	Fonts: []pdf.Font{
		{Family: "Inter", Weight: 400, Data: interRegular},
		{Family: "Inter", Weight: 700, Data: interBold},
	},
}))
```

| Option | Default |
|---|---|
| `PageSize` | `pdf.A4`. Also `A3`, `A5`, `Letter`, `Legal`, `Size.Landscape()`, or any `pdf.Size` in points. |
| `Margins` | 20 mm on each side |
| `Title` | the document's `<title>` |
| `Author`, `Subject`, `Keywords`, `Creator` | empty |
| `Time` | now. Set it to get the same bytes for the same input, for example in tests. |
| `Fonts` | the Go fonts only |
| `Images` | in an app: files of the static folder by their path, such as `/logo.png` |

A CSS `@page { size: ...; margin: ... }` rule in the document takes precedence over `PageSize` and `Margins`. The `Document` component writes one.

## Without an app

The `pdf` package doesn't depend on the rest of Tern. Give it HTML from anywhere:

```go
out, err := pdf.Render(`<h1>Hello</h1><p>Grüße aus Köln</p>`, pdf.Options{Title: "Hello"})
err = pdf.Write(w, html, opts) // to an io.Writer
```

## Pages, headers and footers

- **Page breaks:** content flows onto as many pages as it needs. Lines, images and table rows move to the next page whole. A paragraph leaves at least two lines at the bottom of a page and takes at least two to the next one.
- **Forced breaks:** `break-before: page`, `break-after: page` (or `page-break-before: always`, `page-break-after: always`), or the `PageBreak` component.
- **Keeping things together:** `break-inside: avoid` moves an element to the next page when it doesn't fit, unless it is taller than a page.
- **Tables:** rows are not split across pages unless a row is taller than a page. The `<thead>` repeats at the top of each page the table continues on.
- **Headers and footers:** an element with `data-pdf="header"` repeats at the top of every page, and one with `data-pdf="footer"` at the bottom. They are taken out of the flow, and the body fits between them. The `PageHeader` and `PageFooter` components write the attribute.
- **Page numbers:** inside a header or footer, an element with `data-pdf="page"` shows the page number, and one with `data-pdf="pages"` the number of pages. The `PageNumber` and `PageCount` components write these. Elsewhere they are empty.

## Components

`@ternkit/tern/pdf` has a few components. They only write HTML and CSS, so plain HTML does the same:

| Component | Writes |
|---|---|
| `Document` | `<title>` from `title`, and `@page` from `size` (`A4`, `Letter`, `"210mm 297mm"`...), `margin` and `landscape` |
| `PageHeader`, `PageFooter` | `<header data-pdf="header">`, `<footer data-pdf="footer">`, with any attributes you pass |
| `PageNumber`, `PageCount` | `<span data-pdf="page">`, `<span data-pdf="pages">` |
| `PageBreak` | `<div style="break-after: page">` |

## Fonts

- The Go fonts are built in: `Go` (regular, medium, bold, italic) is the default for every family that isn't registered, and `Go Mono` is used for `monospace`, `Courier`, `Menlo`, `Consolas` and similar names.
- Register TrueType fonts (`.ttf`, with `glyf` outlines) in `pdf.Options.Fonts`. `font-family` picks the first family in its list that is registered; `font-weight` and `font-style` pick the closest face, as browsers do. CFF-based OpenType fonts (most `.otf` files) are not supported.
- Fonts are embedded with only the glyphs the document uses, so a document with a few pages is usually 20 to 40 KB.
- Text stays selectable and searchable: copying gives the original characters, including accents, umlauts and `€`.
- A character missing from the chosen font comes from another registered font that has it. A character no font has (most emoji, for example) shows as an empty box.
- There is no text shaping: scripts that need it (Arabic, Indic scripts) and right-to-left text don't render correctly. Kerning and ligatures aren't applied.

## Images

`<img>` supports PNG, JPEG, GIF and WebP, with transparency.

- `data:` URLs always work.
- Other sources go to `pdf.Options.Images`, which returns the file's bytes. In an app, the default loads files of the static folder by their path, such as `/logo.png`: from Vite under `tern dev`, from the binary after `tern build`. Remote URLs don't load unless your `Images` function fetches them.
- `width` and `height` (attributes or CSS) size an image; with one of them, the other keeps the aspect ratio. Without either, an image is its pixel size at 96 pixels per inch, shrunk to fit its container.
- JPEG files are embedded as they are. Other formats are decoded and compressed.

## Supported HTML

| Elements | Notes |
|---|---|
| `div`, `section`, `article`, `header`, `footer`, `main`, `aside`, `nav`, `address`, `figure`, `blockquote`, `pre` | blocks |
| `p`, `h1`–`h6` | with the default sizes and margins of browsers |
| `span`, `strong`, `b`, `em`, `i`, `u`, `s`, `small`, `code`, `kbd`, `sub`, `sup`, `br` | inline text; `sub` and `sup` are smaller but not raised or lowered |
| `a` | `href` becomes a link in the PDF; `href="#id"` jumps to the element with that `id` |
| `ul`, `ol`, `li` | markers: disc, circle, square, decimal, lower/upper alpha and roman; `start` and `type` on `ol` |
| `table`, `thead`, `tbody`, `tfoot`, `tr`, `th`, `td`, `caption` | `colspan`, column widths from content or `width`; `rowspan` is not supported |
| `img`, `hr` | |
| `style`, `title` | `<style>` anywhere in the document applies; `<title>` is the title |

`<script>`, `<svg>`, `<canvas>`, forms and media render nothing. `<svg>` is a common surprise: use a PNG instead.

## Supported CSS

Styles come from `<style>` elements (Svelte's scoped styles included) and `style` attributes.

**Selectors:** type, `.class`, `#id`, `*`, attributes (`[a]`, `[a=v]`, `^=`, `$=`, `*=`, `~=`), compound selectors, descendant (` `), child (`>`), sibling (`+`, `~`), `:first-child`, `:last-child`, `:only-child`, the `-of-type` variants, `:nth-child()`, `:nth-last-child()`, `:not()`, `:is()`, `:where()`, `:root`, `:empty`. Selectors with pseudo-elements (`::before`) or other pseudo-classes (`:hover`) are skipped. Specificity and `!important` work as in browsers.

**At-rules:** `@media print` and `@media all` apply, `@media screen` doesn't. `@page` sets the size and margins. `@supports`, `@layer` and `@container` blocks apply as if they weren't there.

**Values:** lengths in `px` (1px = 0.75pt), `pt`, `pc`, `mm`, `cm`, `in`, `em`, `rem`, `%`, and `calc()`, `min()`, `max()` and `clamp()` (any number of terms, `*` and `/` by numbers, nested, percentages mixed with lengths in `calc()`); colors as hex, `rgb()`, `hsl()`, names and `transparent`; custom properties with `var()`; `inherit`, `initial` and `unset`.

| Properties | Notes |
|---|---|
| `display` | `block`, `inline`, `inline-block`, `flex`, `inline-flex`, `grid`, `inline-grid`, `table` and its parts, `list-item`, `contents`, `none` |
| `margin`, `padding` and their sides | margins collapse as in browsers; `auto` centers a block |
| `width`, `height`, `min-*`, `max-*`, `box-sizing` | |
| `border`, `border-top`..., `border-width`, `-style`, `-color`, `border-radius` | styles `solid`, `dashed`, `dotted`, `double` (as solid), `none` |
| `background`, `background-color` | colors only; background images are ignored |
| `color`, `font`, `font-family`, `font-size`, `font-weight`, `font-style`, `line-height` | |
| `text-align` | `left`, `right`, `center`, `justify` |
| `text-decoration` | `underline`, `line-through`, `none` |
| `text-transform`, `letter-spacing`, `text-indent`, `vertical-align` | `vertical-align` for table cells and inline blocks: `top`, `middle`, `bottom` |
| `white-space` | `normal`, `nowrap`, `pre`, `pre-wrap`, `pre-line` |
| `flex-direction`, `flex-wrap`, `flex`, `flex-grow`, `flex-shrink`, `flex-basis`, `gap`, `justify-content`, `align-items`, `align-self` | `order` and `align-content` aren't supported for flex |
| `grid-template-columns`, `grid-template-rows`, `grid-template-areas`, `grid-template`, `grid-auto-columns`, `grid-auto-rows`, `grid-auto-flow`, `row-gap`, `column-gap` | see [Grid](#grid) |
| `grid-column`, `grid-row`, `grid-area` and their `-start`/`-end` longhands | line numbers (negative ones too), `span N`, area names |
| `justify-items`, `justify-self`, `align-content`, `place-items`, `place-self`, `place-content` | grid alignment; `place-*` set the `align-*` and `justify-*` longhands, so `place-items` on a flex container sets its `align-items` |
| `border-collapse`, `border-spacing` | |
| `list-style`, `list-style-type`, `list-style-position` | |
| `break-before`, `break-after`, `break-inside`, `page-break-*` | |
| `visibility` | |

Other properties are ignored, among them `position`, `float`, `transform`, `opacity`, `box-shadow`, `overflow`, `background-image` and `::before`/`::after` content. Lay out with flex, grid and tables instead.

### Grid

CSS Grid lays out as in browsers, with the track sizing algorithm of the CSS Grid spec: tracks sized by their items' min-content and max-content widths and heights, items spanning several tracks, `fr` tracks with their automatic minimum (`1fr` is `minmax(auto, 1fr)`, so a long word widens its column; `minmax(0, 1fr)` doesn't), and auto tracks stretched into the space left.

- **Tracks:** lengths, percentages, `fr`, `auto`, `min-content`, `max-content`, `minmax()`, `fit-content()`, `min()`/`max()`/`clamp()` of lengths and percentages (`minmax(min(16rem, 100%), 1fr)`), `repeat()` with a count, and `repeat(auto-fill, …)` and `repeat(auto-fit, …)`, whose empty tracks collapse. Line names in brackets are skipped.
- **Placement:** line numbers, negative ones counted from the end, `span N`, `grid-area` with line numbers or an area's name, and areas' implicit lines (`main-start`). Items without a position flow by `grid-auto-flow` (`row`, `column`, `dense`) into implicit tracks sized by `grid-auto-rows` and `grid-auto-columns`.
- **Alignment:** `justify-items`, `align-items`, `justify-self`, `align-self` (stretch, start, end, center, and auto margins), and `justify-content` and `align-content` with free space (start, end, center, `space-between`, `space-around`, `space-evenly`).
- **Pages:** a grid breaks between its rows, as a table does: a row that doesn't fit on the page starts the next one, unless it is taller than a page. Items are drawn row by row.
- **Not supported:** subgrid, masonry, named lines (`[name]`, `span name`), the `grid` shorthand's `auto-flow` forms, the `order` property, and baseline alignment, which aligns at the start.

**Text:** lines break at spaces, after hyphens, at soft hyphens (`&shy;`, which shows a hyphen where the line breaks) and at zero-width spaces. A word longer than its line is broken between letters.

## Development

- `/__tern/pdfs` lists every template under `tern dev`, and `/__tern/pdfs/<Name>` shows one as a PDF with its `preview` props. Add `?html` to see the HTML the layout reads.
- Templates update as you edit them; new templates appear without a restart.
- Check what a PDF holds in tests by rendering it with a fixed `Time`: the output is then the same bytes every time.

## Performance

A one-page invoice takes about 2 ms to lay out and write, and a ten-page one about 12 ms, on an Apple M-series laptop, plus the time to render the Svelte component. Fonts are parsed once per process.
