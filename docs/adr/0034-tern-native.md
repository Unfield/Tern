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

The reusable parts left `examples/`: `@ternkit/tern/native` (renderer, `createNativeApp`, `buildNative`), `internal/layout` (the layouter, now shared by `pdf` and native; `pdf`'s API and output are unchanged), `mobile` (Go side) and `mobile/ios/TernNative` (Swift host). Layout is incremental, the host's views are nested, scroll containers become `UIScrollView`s that only have views for visible rows, `system-ui` is measured with CoreText, and the native build rewrites `bind:value`, `bind:checked` and `bind:group`, which resolves the `bind:` consequence below. Typing on a 1000-row screen takes 0.12 ms in Go on a Mac (9.7 ms with full layout); deleting the first of 500 rows takes 11 patches instead of 1310. See [Tern Native](../native/README.md).

## Phase 1, milestone 2

Development and release builds are commands now. `tern native dev` runs the app in a generic dev host, built once per machine and signed with the user's team, like Expo Go but built locally. The dev host runs the bundle in QuickJS (`modernc.org/quickjs`, pure Go, so no system JavaScript engine and nothing new in the host) and fetches it from the dev server; Vite rebuilds on save and the server tells the app over server-sent events. Both engines sit behind `mobile.Engine`, so layout, patches and the Swift host are shared, and a test checks that they make the same patches for the native-todo flow. Save to visible on the Simulator: 55–90 ms (Vite 25–40 ms, the app 30–50 ms). QuickJS costs about 4× compiled Go on Svelte's part (ticking one of 500 todos: 1.7 ms against 0.44 ms; mounting 500: 148 ms against 36 ms), which is fine in development and is why release builds stay compiled.

`tern native build` replaces the example's shell scripts: Vite, the JS→Go compiler, a generated Go module with the gomobile package, an XcodeGen project around the shared Swift host and a shared app entry (`mobile/ios/TernApp`), `gomobile bind` and `xcodebuild` with automatic signing; for a device also an `.ipa`. App settings live in tern.json's `mobile` section. Apps need no Swift; an optional `TernSetup` class hooks into the start. XcodeGen stays a dependency: writing `.pbxproj` files by hand is possible but not worth it yet.

Not done: `tern new` doesn't add a native entry, component state doesn't survive a reload, and the dev host on an iPhone was built, signed and installed but not run, because the phone was locked. Device numbers are still open.

## Phase 1, milestone 3

A Tern app with pages runs natively. Without a native entry, the native build starts a native router on the app's route tree (the client manifest `tern gen` writes): each page is a screen of its own, with its own element tree, layout and views, in a `UINavigationController`. Links and `goto` push, a link to a lower screen pops to it, a query change renders in place, back pops and reloads a screen that an action made stale, and titles come from `<svelte:head><title>`. The router has the web router's exports, and the native build swaps it in wherever the web's is imported, so `goto`, `invalidateAll`, `applyAction`, `page` and `use:enhance` keep working in the app, in Tern's UI components and in Tern itself.

Data comes from the same server and endpoints as the web's client-side navigation: `__data.json` for loads and the action endpoints with `x-tern-action` for forms. `fetch`, timers and the base URL go through one host function that package `mobile` binds in both engines, backed by `net/http` and Go timers; results arrive through a waker and `Tick` on the main thread. A test checks that both engines make the same patches for a fetch and a timer. Cookies live in a jar that keeps persistent cookies in the app's container. The app sends neither `Origin` nor `Sec-Fetch-Site`, so Tern's CSRF protection (Go's `CrossOriginProtection`) treats it as the non-browser client it is: no server change, no allowance for native apps, and nothing about the web's defaults changes.

Shelf runs on the Simulator unchanged, with a `mobile` section in tern.json: sign-in and sign-up, the list with search, add form and filters, a pushed link page, its actions, back. For that the native side learned what Shelf's pages and Tern's UI use: images (`UIImageView`, async loading and caching, sizes from attributes or CSS), link taps, focus, screen media queries, `oklch`, `oklab` and `color-mix`, a DOM subset on the renderer's nodes (`querySelector`, `closest`, `FormData` from a form), and source rewrites for what Svelte's custom renderer rejects (`<svelte:head>`, `<svelte:window>`, transitions, `{@html}`, `on:`). Two layout bugs showed up: intrinsic widths took a percentage `max-width` as 0, and a single-line flex container ignored its `min-height` for alignment. A `.native.svelte` variant mechanism exists for components that can't work natively; Shelf needs none. Still missing for Shelf to look like the web: `position`, SVG, and Shelf's header under the navigation bar.

Numbers (Simulator, Release, warm start): first frame 338–347 ms after process start for native-todo, 339–372 ms for Shelf's first screen including two requests to the local server; typing on the 1000-row screen 0.47 ms median in Go (0.12 ms headless on the Mac); scrolling the 1000 rows for 8 s, 480 frames at 60 Hz, 0 dropped, 1.8 ms work per frame. The iPhone 15 Pro was locked again, so the release build is installed but nothing was measured on it.

**Gate verdict.** Typing passes with a wide margin (0.47 ms on the Simulator against 4 ms). Start passes on the Simulator (about 350 ms against 400 ms) and should hold on an A17 Pro, but the gate is on a device and isn't measured. 120 Hz scrolling can't be judged: the Simulator runs at 60 Hz, where nothing drops with 15 ms to spare per frame; the app opts into ProMotion and the bench counts frames at the display's rate, so the device run is the only thing missing. Phase 1 therefore passes two gates on the Simulator and none on a device yet. Phase 2 should start with a device run (unlocked phone, ten minutes), and then turn to what real apps need next: `position` and SVG in the layouter, tab bars, dark mode, a native header instead of the app's own, multi-line text input and pickers, and Android's host.

## Phase 2, milestone 1

**Memory.** The 1000-row native-todo kept 156 MB on the Simulator after the bench (143 MB on the iPhone 15 Pro), nearly all of it Go's heap: per-row copies of derived styles, large drawing records in every frame, maps per box, 192-byte JS objects, the renderer's per-node objects and per-operation arrays, and substrings that kept the operations' JSON alive. Sharing derived styles and frame paint, smaller memos and JS objects, slot growth by shape, class constructors that make their body once, a flat operation array, the production build of Svelte, and a bridge that runs Go's GC at `GOGC=50` and returns freed memory a moment after a large call bring it to 74 MB after the bench and 65 MB two seconds later on the Simulator (Go heap live: 52 → 25 MB), with typing, ticking and scrolling as fast as before. The phone was unavailable to `devicectl` for the whole milestone, so the device number (estimated at 60–68 MB) is still open.

**Positioning.** `position: relative`, `absolute`, `fixed` (against the screen, scrolling with the page) and `sticky` (in the flow) are part of the live layout only: pages lay every box out as static, as before, so PDF output is byte-identical (the `pdf` tests prove it). Absolute boxes are kept apart from the flow by the box builder and laid out after their parent's content, with their frames under their DOM parent's. z-index sorts a frame's children, and a positive z-index lifts ancestors that aren't stacking contexts, which is how a dropdown ends up over the rest of the page with UIKit's sibling-only ordering. Views get touches outside their bounds unless they clip. A one-column CSS grid is laid out as a flex column (for `place-items: center`). Inline blocks and inline flex boxes now sit on their content's baseline in live layout. This fixed the "button labels too high" report: Tern's `<Button>` inside a `<form>` stood on the form's text baseline, and the form grew by the font's descent. Inside the button the label was already centered.

**SVG.** An inline `<svg>` is a replaced box whose shapes become `CAShapeLayer`s. Go parses the path data (arcs are converted to cubic curves), applies `viewBox` and `transform`, and resolves fill and stroke from attributes and CSS (`currentColor` too). Swift gets absolute `M`/`L`/`C`/`Z` commands. Shelf's search, password and back icons, and its checkbox, draw.

**The app's header.** The navigation bar shows the page's title, so an app's own top bar repeats it. Instead of guessing which element that is, Tern Native matches `@media (display-mode: native)`, which browsers never match. An app hides or slims its header there, and the web output is unchanged. Shelf keeps its account links as a line above the page. Dark mode: the host now stays light, because the pages lay out with `prefers-color-scheme: light` and a dark navigation bar over them showed white titles on a light page. Real dark mode is milestone 2.

## Phase 2, milestone 2

**Dark mode.** The phone's appearance is a media feature like the viewport's size: the host watches the window's trait (`registerForTraitChanges`), calls `SetDark`, and Go lays every screen out again with `prefers-color-scheme: dark` matching, then sends a `scheme` patch that the bars, status bar and controls follow. An app without dark rules stays light, bars included, which avoids milestone 1's white titles over a light page. The user agent's control colors have dark variants, as browsers' do.

**Tabs come from `tern.json`.** `mobile.tabs` lists the tabs' paths, titles and SF Symbols. Alternatives were a layout-level declaration (an export or an attribute on a layout) or deriving tabs from top-level routes. Both put native-only structure into the route tree, which the web doesn't have, and the host needs the tabs before the first page has loaded. `tern.json` is where the app's other native settings live, and it keeps the web output unchanged. Each tab is its own `UINavigationController` and its own router stack; a link to another tab's page switches tabs and pops it to its root, as iOS apps do, and an action's redirect to a tab's page does too (after signing in, Shelf's "/" is the root of the Shelf tab again, not a screen pushed over the sign-in page).

**Bar items come from the page.** `data-native-bar` on an element moves its links and buttons into the navigation bar (`menu` for one button with a menu, `leading` for the leading side, `data-native-icon` for SF Symbols). The account links are part of the layout's data and markup, so they belong in the page rather than in configuration; an attribute keeps them in one place for both targets, the web ignores it, and a tap is a click on the original element, so links, forms and actions work unchanged. A user agent `!important` rule hides the element natively.

**Large titles come from the first `<h1>`.** A stack's first screen shows its page's first `<h1>` as the large title and doesn't draw it; pushed screens keep the `<title>`. The `<h1>` is the page's own heading, which is what an iOS large title is, while `<title>` is written for a browser tab and often carries the app's name. Pushed pages keep their `<h1>` in the content, because there it is usually more than a title (Shelf's link page). Shelf's header is now hidden natively, and the account menu is a bar button.

**Controls.** `<select>` is a menu button, `<textarea>` a growing `UITextView`, `range` a `UISlider`, `checkbox switch` a `UISwitch`, and `date`/`time`/`datetime-local` a compact `UIDatePicker`, each with its binding and events. Plain checkboxes and radios stay drawn by the layout.

**Baselines.** `align-items: baseline` was treated as `flex-start`, which is why Shelf's domains sat above their titles. Flex rows now align first baselines in live layout; pages keep the old behavior so PDF output stays byte-identical. A form's `reset` went back to the first value the user typed rather than the rendered one, so Shelf's add form kept its address after saving; it now resets to the value the field was created with.

Not done: the device bench (the phone was unavailable to `devicectl`), `<select multiple>`, and native rendering of plain checkboxes and radios. Memory after the bench is 77 MB on the Simulator against 74 MB after milestone 1, with the same typing and scrolling numbers.

## Phase 2, milestone 3 (Android)

**An Android host with Android views, not Compose.** Go sends a stream of imperative patches: add this view at this frame, set these properties, move, delete. Android's view system takes that directly, as UIKit does: a `ViewGroup` that places its children at Go's frames, and platform widgets for text fields, switches, sliders and pickers. Compose would need the patches turned back into state for a declarative tree, which it would then diff again; that is a second reconciler on top of Svelte's, and Compose's layout would have to be overridden everywhere, since Go already did the layout. The host is about 4,000 lines of Java in `mobile/android/TernNative`, structured like the Swift host (`TernHost`, `TernScreen` per route, `TernViews`, `SystemFonts`).

**Java and platform widgets only.** The host uses no AndroidX, Material Components or Kotlin. Those come through Gradle and Maven, and the host needs only what the platform has: `EditText`, `Switch`, `SeekBar`, `PopupMenu`, `DatePickerDialog`, `ScrollView`, `ImageView`, `Path`. The navigation bar and the tab bar are the host's own small views rather than `Toolbar` and `BottomNavigationView`, which keeps the look under the host's control in light and dark. Icons for SF Symbol names are Material icons' path data in the source (Apache 2.0), for the common names; [iOS and Android](../native/platforms.md#icons) lists the mapping.

**No Gradle.** `tern native build -android` runs `gomobile bind -target android/arm64` and then the SDK's own tools: `javac` (against `android.jar` and the build tools' lambda stubs), `d8`, `aapt2 link`, `zipalign` and `apksigner`, with a debug keystore made by `keytool` in the user cache. Gradle would download its distribution, the Android Gradle plugin and their dependencies on first use, a few hundred megabytes, and it would need a project tree per app. The direct build needs only the SDK, is the same for every app, and takes 2–3 seconds after `gomobile bind`. The cost: no resource merging, no AndroidX, no R8 shrinking, and no App Bundles. An app that needs them later can take the generated AAR into a Gradle project.

**The Go side is shared.** The gomobile package is the same, with one addition (`Server()`, so the host can rewrite a server on the Mac's loopback to the emulator's `10.0.2.2`). Text measurement goes through the same `Fonts` callback, answered with `Paint.measureText` in Roboto. The one platform difference in Go is the cookie jar: Go's jar sends `Secure` cookies over plain HTTP only to localhost, and in the emulator the dev server is at `10.0.2.2`, so on Android the jar treats that address as loopback. Without it, Shelf's session cookie was dropped after signing in.

**Dev host.** `tern native dev -android` installs `land.tern.devhost` with `adb` and passes the dev server's URL as an intent extra: `10.0.2.2` in the emulator, `adb reverse` and `127.0.0.1` for a phone over USB. The app's server is rewritten the same way. The dev host loads the bundle on a background thread, not the main thread, so a slow or absent dev server never blocks the UI; while it loads, events are dropped and ticks, scheme and size changes wait. The waiting screen and its retry are as on iOS.

**Scope.** arm64 only (Apple silicon emulators and current phones), minSdk 30 (Android 11), portrait. native-todo and Shelf run unchanged in the emulator: lists, adding, ticking, deleting, the 1000 virtualized rows, the form controls, sign-up and sign-in against the dev server, a link's page with back, marking it read, the tabs, the account menu and dark mode. The bench in the emulator: first frame 187–218 ms with 500 todos, typing 0.5–0.6 ms median in Go, 8 s of scrolling at 60 Hz without a dropped frame, 99–103 MB PSS after the bench (PSS includes the Android runtime, so it doesn't compare directly with iOS's footprint).

Not done: release signing and App Bundles, other ABIs, accessibility beyond content descriptions, the large title collapsing on scroll, the predictive back animation, and numbers from an Android phone.

## Consequences

- If it works, Tern is the only framework where the same Svelte page renders on the server, hydrates in the browser and runs as native views, with the backend in the same language as the native core.
- The web stays the source of truth for how a component looks. Where the Go layouter and the browser disagree, the native app looks different; the CSS subset has to be documented and tested against Chromium.
- It depends on an experimental Svelte API. If Svelte changes or drops `customRenderer`, Phase 0's work on the layouter and the host is still usable, but the component side needs another way in.
- `bind:` on elements doesn't compile for custom renderers. The native build rewrites `bind:value`, `bind:checked` and `bind:group` into attributes and handlers (milestone 1); other element bindings still don't work natively.
- The `pdf` package gains a second user. Its layout code has to stay target-neutral (no PDF types below `pages.go`), which ADR 0033 already asked for.
- Android has its own host (milestone 3, Java and platform views). Each host has to follow the patch format; a change to the patches is a change to both hosts.
