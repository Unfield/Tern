# 0031. Tern UI for developer tools and dashboards

- Status: Accepted
- Date: 2026-12-09

## Context

Tern UI has the controls, overlays, charts, tables and account screens most apps need. Apps that show developers their own systems, such as a hosting dashboard, a CI page or an admin console, keep writing the same few components by hand: a log that streams, code with a copy button, environment variables with secrets, the steps of a deployment, a file tree, a diff. Written by hand, they are usually the least accessible part of the app: logs that a screen reader can't reach, trees without arrow keys, copy buttons that say nothing when they work.

## Decision

Tern UI gets the components such dashboards are made of, held to the same rules as the rest: WAI-ARIA patterns, the keyboard, axe in CI in light and dark mode, no CSS framework, rendered on the server, and ordinary form elements where they post.

- **Text and code:** `CopyButton`, which announces that it copied; `CodeBlock`, with highlighting for the languages dashboards show (Go, JavaScript and TypeScript, JSON, YAML, shell, SQL, HTML and CSS), line numbers, marked lines and a file name; `Diff`, the lines that changed between two texts as `<ins>` and `<del>`.
- **Status:** `StatusDot`, a state with its label, never color alone; `Timeline`, the steps of a process as an ordered list with the current step marked.
- **Inputs:** `NumberInput` with step buttons; `TagsInput`, several values under one name (`[]string` in Go); `FileUpload`, a drop zone around a native file input that still posts without JavaScript; `KeyValueEditor`, pairs posted as two repeated names, with masked secrets and pasting of `.env` text.
- **Large content:** `VirtualList`, which renders only the rows in view; `LogViewer` on top of it, with ANSI colors, search, line numbers and following new lines until the user scrolls up; `Tree`, the ARIA tree view, for files and nested resources.
- **Highlighting is our own.** A small tokenizer per language, run on the server like the rest of the page, rather than a highlighter package: those are large, and most run regular expressions per grammar that are slow in a server render. It marks comments, strings, numbers, keywords and names, which is what reading code in a dashboard needs.

## Consequences

- A dashboard built on Tern gets these components accessible and themed, from the same tokens as the rest of Tern UI.
- Highlighting is good enough to read, not an editor's: there is no grammar for every language and no semantic coloring. An app that needs more renders its own highlighted HTML.
- `VirtualList` needs rows of one height; content with rows of varying height renders normally or pages.
- More components to keep: each comes with its example and its tests in `examples/ui`.
