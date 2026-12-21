# Tern UI

A gallery of `@ternkit/tern/ui`: every component, in light and dark mode, and a form validated by a Go action. The browser tests check keyboard behavior and run axe accessibility audits on each page.

```bash
pnpm install
go tool tern dev
```

`src/locales` has an empty `en.json` and `de.json`: they turn on translations, so Tern's own texts are German on German pages (from the browser's language or the `locale` cookie). The Emoji picker page switches between the two.

See [docs/ui.md](../../docs/ui.md).
