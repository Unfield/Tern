# How it works

A Tern Native app is your Svelte code compiled to Go, a layout engine that applies your CSS, and a small native host per platform that shows the result as native views. This page follows a component from source to screen. [Internals](internals.md) has the protocol and the code's layout in detail.

## The pipeline

```
Svelte components (your .svelte files)
  └─ compiled for @ternkit/tern/native's custom renderer, bundled by Vite      JavaScript bundle
       └─ Tern's JS→Go compiler (internal/native)                               Go package
            └─ package mobile: element tree → CSS layout → views → patches       Go, in the app binary
                 └─ the host: UIKit views (Swift) or Android views (Java)
```

1. **Svelte, for a custom renderer.** `@ternkit/tern/native/build` (`buildNative`) bundles the app's native entry with Vite. Svelte compiles each component for Tern's renderer instead of the DOM. The renderer keeps no document: every change Svelte makes is recorded as an operation, such as "create element 5 `div`", "insert 5 into 4", "set attribute" or "set text", and the operations of one update are drained as one flat array.
2. **JavaScript to Go.** Tern's JS→Go compiler (`internal/native`, with the runtime in `native/js`) turns the whole bundle into a Go package: your components, Svelte's runtime and its reactivity run as Go code. The same compiler renders Tern's web pages on the server. JavaScript it can't compile is listed by `tern native build` ("running one throws an InternalError", which the device log shows: see [Development](development.md#the-devices-log)).
3. **Layout.** Package `mobile` replays the operations on a tree of elements, applies the CSS (the components' scoped styles plus a user-agent sheet), and lays the tree out with `internal/layout`, the same CSS layout engine that [PDF documents](../pdf.md) use. Layout is incremental: only what changed is laid out again.
4. **Views and patches.** `mobile` turns the laid-out boxes into a tree of views, compares it with what the host already shows, and sends only the differences as patches: add a view, change one, remove one, move a run of siblings, open a screen, set a title.
5. **The host.** A Swift host (`mobile/ios/TernNative`) or a Java host (`mobile/android/TernNative`) applies the patches to native views and sends events back: taps, text input, checkbox changes, the return key, scroll offsets, back, tab switches. Go handles each event, Svelte updates, and the answer is the next set of patches.

Go is linked into the app with gomobile: an XCFramework on iOS, an AAR's `libgojni.so` on Android. Nothing runs in a separate process or over a network inside the app.

## One update, step by step

A tap on a "Done" button in a list:

1. The host's view for the `<button>` gets the touch and calls into Go with the element's id and `click`.
2. Go dispatches a `click` event to the element in the compiled bundle. Your `onclick` handler runs, `$state` changes, and Svelte updates the elements that depend on it, recording operations.
3. `mobile` applies the operations to its element tree and marks the changed elements dirty. Layout runs for those elements and their ancestors; a clean subtree keeps its boxes, and siblings below a change are moved rather than laid out again.
4. The new views are compared with the old ones. A ticked checkbox might be one `set` patch; deleting a row from a long list is a `del` and one `shift` for every row below it.
5. The call returns the patches as JSON; the host applies them before the frame is drawn.

All of this happens on the main thread, inside the host's call. A small update takes well under a millisecond of Go (see [Performance](performance.md)). Work that finishes later, such as a `fetch` response, a timer or the rest of a long list, wakes the host, which calls Go again on the main thread with a "tick" that delivers it and returns its patches. On iOS, ticks run when the main run loop is about to sleep, after Core Animation has committed the frame, so queued work never holds back the frame of the event that queued it. On Android they are messages on the main looper.

## Views

Views are nested like the elements. Every element laid out as a box (a block, a flex or grid item, a table cell, a button, an input) gets a view, with a frame relative to its parent. Inline elements such as `<span>` don't: their text runs, underlines and backgrounds become views inside the box that contains them. Text is measured by the host's own fonts (CoreText on iOS, `Paint.measureText` on Android) so that lines break where the platform draws them.

An element with `overflow: auto` or `scroll` becomes a native scroll view, and inside it only the rows on screen, plus a margin, get views: see [Long lists](lists.md). Form fields become platform controls (`UITextField`, `UISwitch`, `UIDatePicker`, `EditText`, …): see [Controls and forms](controls.md).

## Development and release run the same code

The JavaScript runs behind one interface, `mobile.Engine`, with two implementations:

| | Release build | `tern native dev` |
|---|---|---|
| Engine | The bundle compiled to Go, linked into the app | [QuickJS](https://pkg.go.dev/modernc.org/quickjs), a JavaScript engine written in Go, in the dev host |
| The bundle | Built once, part of the binary | Fetched from `tern native dev` after every save |
| JavaScript engine in the app | None | QuickJS |
| Rebuild after a change | Vite, the compiler, gomobile and Xcode or the APK build | Vite only (25–40 ms), then a reload in the running app |

Everything after the engine, the renderer's operations, layout, patches and the host, is the same code in both. `examples/native-todo/core` runs the same steps through both engines and checks that they make the same patches. QuickJS is slower than compiled Go (about 7 to 10 times for mounting a long list), which is fine for development; a release build never contains it, and `tern native build -release` checks the binary for it.

The dev host is one generic app per machine ("Tern Dev"), not a build of your app: it has the host, package `mobile` and QuickJS, and loads your bundle over HTTP. That is why a change needs no native build. Native modules are the exception, since their Swift and Java are compiled into the host: see [Development](development.md).

## One component for the web and the app

The same `.svelte` files build for the browser and for the native renderer. The native build adjusts what a custom renderer can't take, so that pages written for the web compile:

- **`bind:`.** Svelte refuses element bindings when it compiles for a custom renderer. The native build rewrites `bind:value`, `bind:checked`, `bind:group` and `bind:files` into an attribute and an event handler before Svelte sees them; the web build keeps real bindings. `bind:this` works as on the web.
- **Compatibility rewrites.** `<svelte:head>` becomes an element the layout hides (its `<title>` names the screen), `<svelte:window>`, `<svelte:document>` and `<svelte:body>` are dropped, transitions and animations become attributes the renderer sends to Go as their frames' CSS (see [Motion](styling.md#motion)), and `{@html}` shows its text. [iOS and Android](platforms.md) lists them.
- **Swapped modules.** Wherever `@ternkit/tern`'s router, forms or `@ternkit/tern/device` are imported, in your code, in Tern UI or in Tern itself, the native build uses their native versions. `goto`, `page`, `enhance` and the rest have the same API.
- **Native variants.** A component or module that has to differ can have a sibling: `Card.native.svelte` replaces `Card.svelte`, `+page.native.svelte` a page, and `crypto.native.ts` the app's `crypto.ts`, in the native build only.

What differs in looks is usually CSS: `@media (display-mode: native)` matches only in the app, so a stylesheet can hide a web header or a back link there and leave the web unchanged.

The app has no DOM to reach into. The renderer implements the parts of the DOM that components commonly use (`querySelector`, `closest`, `classList`, `dataset`, `focus()`, `addEventListener`, dialogs and popovers, constraint validation), and web APIs such as `fetch`, timers, `localStorage`, `navigator.geolocation` and `Notification` are implemented natively. Size bindings (`bind:clientWidth`, `clientHeight`, `offsetWidth`, `offsetHeight`, `contentRect` and the box-size bindings) are measured with Go's layout: after each layout that changes the element's size, the bound value updates, as a browser's `ResizeObserver` does; the next section says what measuring from script does. See [Styling and layout](styling.md) for what the layout supports.

### Measuring and scrolling

Go lays every element out, so measuring asks Go. A call such as `getBoundingClientRect()` is a synchronous call into Go: Go applies the operations the script has made so far, lays out what changed and answers from the layout.

- `getBoundingClientRect()` is in viewport coordinates, with the page's and the scroll views' offsets taken off, as in a browser. `clientWidth`, `clientHeight`, `offsetWidth`, `offsetHeight`, `offsetTop`, `offsetLeft`, `scrollWidth`, `scrollHeight`, `scrollTop` and `scrollLeft` read the same layout.
- `scrollTo()`, `scrollBy()`, `scrollIntoView()` and setting `scrollTop` move the page or a scroll view, smoothly with `behavior: 'smooth'`, and fire `scroll`.
- `ResizeObserver` calls back after a layout that changed an observed element's size, and once when it starts observing.
- `IntersectionObserver` calls back when an observed element crosses one of its thresholds within its root (the viewport or a scroll view), with `rootMargin`, after layout and after scrolling. Elements a scroll view hasn't made views for still count: Go knows where they are.

A screen's elements are laid out before its components mount, so an effect can measure on the first run.


## Apps with pages

An app with pages (`src/routes`) needs no native entry. The native build runs `tern gen` and generates `.tern/native/entry.js`, which starts the native router (`createNativeRouter`) on the app's route tree, with the tabs from `tern.json`. The router:

- opens `/` at start, and pushes a screen for each link or `goto` to another path; each screen is one page with its layouts, mounted on a root of its own with its own views and scroll offset;
- loads each screen's data from the app's server, from the same `__data.json` endpoint the web client uses for client-side navigation, so `Load` functions in Go run unchanged;
- posts forms to the same actions, as `use:enhance` does on the web, and follows their redirects;
- turns the first `<h1>` of a stack's first screen, or the page's `<title>`, into the navigation bar's title.

The server is an ordinary Tern server: the same binary serves the web and the app. [Pages and navigation](navigation.md) and [Data, forms and sign-in](data.md) have the rules.

## Memory

Go's garbage collector is tuned for a phone: a bridge sets `GOGC=50` instead of Go's default 100, turns the heap profiler off, and a moment after a call that allocated a lot (mounting a long list), returns the heap's unused memory to the system. When the system asks for memory (`didReceiveMemoryWarning`, `onTrimMemory`), the hosts drop the views kept for reuse and return the Go heap's free memory too.

## Where to read the code

| Part | Code |
|---|---|
| Renderer, native router, forms, web APIs, `buildNative` | `packages/tern/src/native/` |
| `@ternkit/tern/device` (gestures, haptics, notifications, modules) | `packages/tern/src/device/` |
| JS→Go compiler and its runtime | `internal/native/`, `native/js/` |
| Layout engine | `internal/layout/` |
| Element tree, views, patches, the host function, device APIs | `mobile/` |
| iOS and Android hosts | `mobile/ios/TernNative/`, `mobile/android/TernNative/` |
| `tern native` | `internal/nativeapp/`, `cmd/tern/mobile.go` |

[Internals](internals.md) describes each in more detail.
