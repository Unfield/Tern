# 0034. Tern Native: Svelte components as native iOS views, compiled to Go

- Status: Proposed
- Date: 2026-12-14

## Context

Tern apps are Svelte pages with a Go server. People who want the same app on a phone today have two roads, and both leave the web behind or leave native behind:

- **React Native / Expo**: native views, a good developer experience, but a separate component world (`<View>`, `<Text>`, `StyleSheet`) that doesn't run as a web page without a translation layer, and a JavaScript engine on the device.
- **A web view shell** (`spike/mobile`): the Tern app as it is, with its Go server in-process. Cheap and offline-capable, but it feels like a web page: scrolling, keyboard and gestures are the browser's, and App Store guideline 4.2 is a risk.

Svelte 5.36 added custom renderers (`experimental.customRenderer`), which let the client runtime render into any tree. `spike/custom-renderer` showed that Tern's JS→Go compiler (`internal/native`) compiles that runtime to Go and drives it without an engine. Tern also has a pure-Go HTML/CSS layouter (`pdf`, [ADR 0033](0033-pdf-generation.md)) that knows the cascade, block and inline flow, flex and tables.

Put together, that is a third road: write ordinary Svelte (HTML elements and a CSS subset) that runs on the web as it does today, and on a phone as native views, with no WebView and no JavaScript engine on the device.

## Phase 0 (spike, `examples/native-todo`)

A todo app (`div`, `h1`, `p`, `span`, `ul/li`, `button`, `input` with `value`/`oninput`, `{#each}`, `$state`/`$derived`, a `<style>` block with flex, gap, padding, colors, radius, fonts) runs unchanged in a browser and as a UIKit app in the iOS Simulator:

```
App.svelte ─vite, customRenderer─▶ app.js ─internal/native─▶ Go (gomobile framework)
   Svelte runtime (Go) ──ops──▶ mirror tree (html.Node) ──pdf.Layout──▶ views ──diff──▶ patches (JSON)
   ──▶ Swift: UIScrollView, UIView, UIControl, UITextField, UILabel ──events──▶ Go (main thread, synchronous)
```

Measured (details and caveats in `examples/native-todo/SPIKE.md`):

- Start to first frame ~300 ms (warm, simulator), 20 MB memory; the Go mount takes 2 ms.
- Interactions on a small tree: 0.1–0.7 ms in Go, 1–10 patches. On a 500-row list: 8–9 ms, almost all of it full re-layout.
- Scrolling 500 rows (3382 flat views): 0 dropped frames at 60 Hz; scrolling doesn't touch Go.
- 10 MB device binary, 3.9 MB zipped.
- Native text input stays native: the field is never re-created and the caret doesn't move.

Phase 0 also found a quadratic path in `native/js` (iterating a Proxy read the whole array at every step: 56 ms instead of 3 ms per click on a 500-item `$state` list), fixed on the spike branch with a conformance case.

Known gaps: `bind:` on elements is a compile error for custom renderers; layout is not incremental; the view hierarchy is flat; text is measured with the Go fonts, not the system font; no navigation, images, gestures beyond tap, animations, accessibility beyond button labels, or Android.

## Decision

Pursue Tern Native as an **experiment**, iOS only, gated by numbers. It doesn't ship in a release, and nothing in `kit` or the public API depends on it, until Phase 1 meets its targets.

Architecture, as in Phase 0:

- **Components are plain Svelte.** HTML elements and a documented CSS subset; no native component set to learn. What the native target can't do is a compile-time or `tern check` error, not a runtime surprise.
- **Go owns state and layout.** Svelte's client runtime, compiled to Go, runs the components; a mirror of the tree is laid out with the `pdf` layouter's cascade and flex/text layout (extracted into a shared internal package when it stops being a spike); the host gets patches.
- **The host is thin.** Swift maps a handful of view kinds to UIKit, applies frames and styles, and sends events back. Go runs synchronously on the main thread inside each call, so input and the resulting patch land in the same run-loop turn.
- **Dev and release differ only in the engine.** `tern native dev` runs the bundle in QuickJS on the device for hot reload; release builds use the compiled Go.

Phase 1 steps, each with a measurement: upstream the `native/js` fix; `tern native dev` with QuickJS hot reload; incremental layout, nested views and list virtualization; the system font through a CoreText measuring callback; navigation mapped to `UINavigationController`; a typed client for the Tern backend's loads and actions. Phase 1 succeeds if the tutorial app (Shelf) runs natively on a real iPhone with start under 400 ms, typing in a 1000-row list under 4 ms in Go, and 120 Hz scrolling without dropped frames.

## Phase 1, milestone 1

The reusable parts left `examples/`: `@ternkit/tern/native` (renderer, `createNativeApp`, `buildNative`), `internal/layout` (the layouter, now shared by `pdf` and native; `pdf`'s API and output are unchanged), `mobile` (Go side) and `mobile/ios/TernNative` (Swift host). Layout is incremental, the host's views are nested, scroll containers become `UIScrollView`s that only have views for visible rows, `system-ui` is measured with CoreText, and the native build rewrites `bind:value`, `bind:checked` and `bind:group`, which resolves the `bind:` consequence below. Typing on a 1000-row screen takes 0.12 ms in Go on a Mac (9.7 ms with full layout); deleting the first of 500 rows takes 11 patches instead of 1310. See [docs/native.md](../native.md).

## Phase 1, milestone 2

Development and release builds are commands now. `tern native dev` runs the app in a generic dev host, built once per machine and signed with the user's team, like Expo Go but built locally. The dev host runs the bundle in QuickJS (`modernc.org/quickjs`, pure Go, so no system JavaScript engine and nothing new in the host) and fetches it from the dev server; Vite rebuilds on save and the server tells the app over server-sent events. Both engines sit behind `mobile.Engine`, so layout, patches and the Swift host are shared, and a test checks that they make the same patches for the native-todo flow. Save to visible on the Simulator: 55–90 ms (Vite 25–40 ms, the app 30–50 ms). QuickJS costs about 4× compiled Go on Svelte's part (ticking one of 500 todos: 1.7 ms against 0.44 ms; mounting 500: 148 ms against 36 ms), which is fine in development and is why release builds stay compiled.

`tern native build` replaces the example's shell scripts: Vite, the JS→Go compiler, a generated Go module with the gomobile package, an XcodeGen project around the shared Swift host and a shared app entry (`mobile/ios/TernApp`), `gomobile bind` and `xcodebuild` with automatic signing; for a device also an `.ipa`. App settings live in tern.json's `mobile` section. Apps need no Swift; an optional `TernSetup` class hooks into the start. XcodeGen stays a dependency: writing `.pbxproj` files by hand is possible but not worth it yet.

Not done: `tern new` doesn't add a native entry, component state doesn't survive a reload, and the dev host on an iPhone was built, signed and installed but not run, because the phone was locked. Device numbers are still open.

## Consequences

- If it works, Tern is the only framework where the same Svelte page renders on the server, hydrates in the browser and runs as native views, with the backend in the same language as the native core.
- The web stays the source of truth for how a component looks. Where the Go layouter and the browser disagree, the native app looks different; the CSS subset has to be documented and tested against Chromium.
- It depends on an experimental Svelte API. If Svelte changes or drops `customRenderer`, Phase 0's work on the layouter and the host is still usable, but the component side needs another way in.
- `bind:` on elements doesn't compile for custom renderers. The native build rewrites `bind:value`, `bind:checked` and `bind:group` into attributes and handlers (milestone 1); other element bindings still don't work natively.
- The `pdf` package gains a second user. Its layout code has to stay target-neutral (no PDF types below `pages.go`), which ADR 0033 already asked for.
- Android is not part of the decision; it needs its own host and its own measurements.
