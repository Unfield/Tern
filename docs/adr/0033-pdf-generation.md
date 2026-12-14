# 0033. PDF documents from Svelte templates, laid out in Go

- Status: Accepted
- Date: 2026-12-14

## Context

Apps send invoices, reports and certificates as PDF files. Writing them with a drawing API (place this text at these coordinates) is slow work and hard to change, and it means a second way to describe what a page looks like next to the Svelte components the app already has. Emails had the same problem, and Tern solved it by rendering Svelte components in `src/emails/` on the server ([guide: Email](../guide.md#email)).

A PDF needs one more step than an email: something has to lay the content out on pages. We looked at three ways to do that:

- **A headless browser** (Chrome through the DevTools protocol, or a service built on it). It supports all of CSS, but it is a large binary to install and keep patched, it needs a sandbox, memory and a process per render, and it doesn't run where a Tern app often runs: a single static binary in a small container or on a host without a browser. Tern apps don't need Docker or external services, and this would bring both back.
- **A Svelte custom renderer** that turns components into layout calls instead of HTML. Svelte 5's custom renderers only run in the browser: on the server they render nothing. A spike that ran one in the client build inside the server's JavaScript engine was about 15 times slower than server rendering, and it would have meant a second component model with its own elements.
- **Server rendering, then a layout engine in Go.** The component renders to HTML exactly as emails do; a Go package parses the HTML and CSS and lays it out. The supported CSS is a subset, but the subset documents need is small and well understood: blocks, text, flex rows, tables, page breaks.

## Decision

PDF templates are Svelte components in `src/pdfs/`. They go through the pipeline emails use, and a new top-level package, `pdf`, turns the HTML into a PDF.

**The pipeline is shared, not copied.** Emails and PDFs are both "templates": a folder of components rendered with JSON props to a title and HTML. The email-specific pieces became general ones:

- `internal/ssr`: `EmailRenderer` became `TemplateRenderer`, with a `Templates` kind (`ssr.Emails`, `ssr.PDFs`). The QuickJS pool, the native renderer and the dev renderer implement it once.
- The generated server entry exports `renderEmail` and `renderPDF`, both made by `createTemplateRenderer` in `@ternkit/tern/server` (formerly `email.ts`). Native rendering compiles both folders like any other component.
- The Vite plugin's dev endpoint is `/__tern/template` and takes the kind; it inlines CSS for both folders.
- `kit`: `/__tern/emails` and `/__tern/pdfs` are one preview handler; `tern dev` regenerates the entry when a template is added or removed in either folder.

`RenderEmail` and the `mail` package keep their API.

**The `pdf` package** depends only on `golang.org/x/net/html` and `golang.org/x/image`, and doesn't import `kit`, so it works on its own: `pdf.Render(html, pdf.Options{})`.

- CSS: a cascade with specificity, `!important`, inheritance, custom properties and the selectors Svelte's scoped styles produce, with a browser-like default stylesheet.
- Layout: block flow with margin collapsing, inline text with line breaking, inline blocks, flex (row and column, with grow, shrink and wrapping), tables with automatic column widths, lists and images.
- Pages: the body is laid out in one tall column, cut into page-sized bands. Lines, images, table rows and elements with `break-inside: avoid` that would cross a band move down to the next one; boxes that span bands are drawn on each page. Headers and footers (`data-pdf="header"`, `data-pdf="footer"`) are laid out separately for every page, so they can show the page number (`data-pdf="page"`) and count (`data-pdf="pages"`). Attributes were chosen over CSS paged-media features (`@page` margin boxes, `counter(page)`, `position: running()`), which need generated content and more of the CSS Paged Media spec than a template author should have to learn.
- Fonts: TrueType fonts are embedded as CIDFontType2 with Identity-H encoding, subset to the glyphs used, with a ToUnicode map so text can be copied and searched. The Go fonts are built in, so a PDF renders the same on every machine with no font configuration.
- Output: PDF 1.7 with compressed streams. With a fixed `Options.Time`, the same input gives the same bytes.

`kit` adds `App.RenderPDF`, `Ctx.PDF` and `WithPDFOptions`, and loads `<img src="/logo.png">` from the app's static files by default.

## Consequences

- PDFs need nothing installed and render in milliseconds, in the same process, on every platform Go builds for. A one-page invoice takes about 2 ms after the component renders, and its file is about 20 KB.
- Templates are ordinary Svelte components: they can import other components, use the same props types as pages, and be previewed under `tern dev`.
- Only a subset of CSS works. `position`, `float`, `transform`, grid, `::before`/`::after`, background images and SVG are not supported, and there is no complex text shaping (Arabic, Indic scripts), right-to-left text, kerning or hyphenation dictionaries. docs/pdf.md lists what is supported; unsupported properties are ignored instead of failing, so a template degrades rather than breaks. Each of these can be added to the layout engine later without changing the API.
- CFF-based OpenType fonts (most `.otf` files) can't be embedded yet; TrueType fonts can.
- Tern now maintains a layout engine. It is tested with unit tests for the CSS, line breaking, pagination, tables and fonts, structural tests that parse the PDFs it writes, and a fuzz test.
