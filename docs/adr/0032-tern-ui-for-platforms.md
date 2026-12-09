# 0032. Tern UI for platform dashboards, and a code editor

- Status: Accepted
- Date: 2026-12-09

## Context

[ADR 0031](0031-tern-ui-for-developer-tools.md) gave Tern UI the parts a developer dashboard is made of. Building a hosting platform on Tern shows what is still written by hand on almost every page: choosing a time range, filtering a list, saying how long ago something happened, how much of a quota is used, what a JSON payload holds, where a request spent its time, the command to install something, and the steps of a setup. Settings pages also need to edit code: configuration, environment files, SQL and short scripts.

For editing there were three choices: our own editor on top of a `<textarea>`, Monaco, or CodeMirror 6.

- A `<textarea>` under highlighted code is small and keeps native editing, but stops there: no folding, no multiple cursors, no lint markers, and every feature after that is ours to get right across browsers and input methods.
- Monaco is VS Code's editor, with TypeScript's language service. It is several megabytes with web workers, does not support phones, and renders nothing on the server.
- CodeMirror 6 is modular, a few hundred kilobytes for the languages a dashboard edits, works on phones and with screen readers, has an escape from the Tab key's indentation, and needs nothing from the Content Security Policy beyond the inline styles Tern's default already allows.

## Decision

Tern UI gets, held to the rules of ADR 0031 (WAI-ARIA patterns, the keyboard, axe in light and dark mode, rendered on the server, ordinary form fields where they post):

- **Time:** `DateRangePicker` with presets, `RelativeTime`, `Duration`, and `CronInput`, which accepts what Tern's job scheduler accepts and says when it runs next.
- **Dashboards:** `FilterBar`, filters as chips that post as a query; `UsageMeter`, a quota with its thresholds; `Heatmap`, activity by day.
- **Inspecting:** `JsonViewer`, `TraceWaterfall`, `Snippet`, a command with a copy button and its package-manager variants, and `Terminal`, a command line with history and ANSI output. It is not a terminal emulator: no cursor addressing, no full-screen programs.
- **Flows:** `Stepper`, `Checklist` and `Banner`.
- **`CodeEditor` on CodeMirror 6**, from its own entry, `@ternkit/tern/ui/editor`, so apps that don't edit code bundle none of it. The server renders a `<textarea>` with the code, and beside it the code highlighted by Tern's own highlighter; CodeMirror loads in the browser and takes over. Until then, and without JavaScript, the field is a textarea that posts like any other. The editor takes its colors from the `--tern-*` variables, its texts from Tern's translations, and shows lint markers from errors the server returns.

## Consequences

- A platform dashboard built on Tern gets these pieces accessible and themed alike, with examples and tests in `examples/ui`.
- `@ternkit/tern` depends on the CodeMirror packages. Installing it fetches them; only apps that import `@ternkit/tern/ui/editor` load them, and only on pages with an editor.
- The editor is for configuration and short code, not an IDE: there is no language service. An app that needs one uses Monaco itself.
- Between the server's render and CodeMirror taking over, the code shows highlighted by Tern's highlighter, which colors less than CodeMirror; the colors settle once it loads.
