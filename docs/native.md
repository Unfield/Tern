# Tern Native (experimental)

Tern Native runs an ordinary Svelte 5 app, made of HTML elements and a subset of CSS, as a native iOS app. There is no web view and no JavaScript engine on the device. The Svelte code is compiled to Go, Go lays out the elements with CSS, and a small Swift host shows the result as UIKit views.

Everything here is experimental. Nothing in `kit` depends on it, and its APIs change without notice. [ADR 0034](adr/0034-tern-native.md) records the decision. `examples/native-todo` is the reference app.

## How it works

```
Svelte component
  └─ @ternkit/tern/native (custom renderer, bind: rewrite)    JS bundle
       └─ Tern's JS→Go compiler                                 Go package
            └─ package mobile: element tree → CSS layout → views → patches
                 └─ mobile/ios/TernNative (Swift): UIKit views
```

1. **Svelte.** The component is compiled for a custom renderer (`@ternkit/tern/native`). The renderer records each change it makes as an operation, for example "create element", "insert", "set attribute" or "set text".
2. **Go.** `buildNative` bundles the app with esbuild. Tern's JS→Go compiler turns the bundle into a Go package. Svelte's runtime, reactivity and the app's code run as Go code.
3. **Layout.** Package `mobile` applies the operations to an element tree and lays the tree out with `internal/layout`, which is the CSS layouter that `pdf` also uses. It then compares the result with what the host already shows and sends only the differences, as patches.
4. **Host.** The Swift host in `mobile/ios/TernNative` applies the patches to a tree of UIKit views. It sends taps, text input, checkbox changes, the return key and scroll offsets back to Go.

Go runs on the main thread, inside each call from Swift. A tap that changes one row takes well under a millisecond in Go (see Numbers).

## Layout of the code

| Where | What |
|---|---|
| `packages/tern/src/native/` | `@ternkit/tern/native`: the renderer and `createNativeApp(App)`. `@ternkit/tern/native/build`: `buildNative()` and the `bind:` rewrite. |
| `internal/layout/` | The CSS layouter: cascade, box tree, block, inline, flex and table layout. Used by `pdf` (pages) and by `mobile` (live layout, see below). |
| `mobile/` | The Go side: `App` (operations, events, layout, view diff) and `Bridge`, which is the small API an app exposes to gomobile. |
| `mobile/ios/TernNative/` | The Swift host: `TernHostController` and `SystemFonts`. An app's Xcode project compiles these files. |
| `examples/native-todo/` | An app that uses all of the above: Svelte source, `core` (the bundle and options), `ternnative` (the gomobile package), `ios` (the Xcode project, built with XcodeGen). |

## An app

The native entry is a small JS file:

```js
// src/native.js
import { createNativeApp } from '@ternkit/tern/native';
import App from './App.svelte';
createNativeApp(App);
```

The build script bundles it and writes the components' CSS:

```js
// build.mjs
import { buildNative } from '@ternkit/tern/native/build';
await buildNative({ root: import.meta.dirname, entry: 'src/native.js', outDir: 'dist/native', cssOut: 'core/app.css' });
```

`examples/native-todo/gen.sh` runs the build and compiles the bundle to Go. The Go side wraps it in a `mobile.Bridge`, and gomobile exposes that bridge to Swift. The gomobile package must be named `ternnative`, because the Swift host imports the framework as `Ternnative`:

```go
package ternnative

var bridge = mobile.NewBridge(core.Options())

func Start(width, height float64, props string) (string, error) { return bridge.Start(width, height, props) }
func Event(id int, typ, detail string) (string, error)          { return bridge.Event(id, typ, detail) }
// SetFonts, Scroll, Resize, Stats, FontCount, FontKey, FontData likewise.
```

On iOS, an app shows a `TernHostController` and sets its `props`, the JSON its root component gets. `examples/native-todo/ios/build.sh` does everything from the Svelte source to a signed app.

## What is supported

The CSS and HTML are those of [PDF documents](pdf.md), plus the following:

- **Elements.** Block, inline, flex and table layout, lists, `<button>`, `<input>` (text, number, email, password, checkbox, radio) and `<textarea>` (single line for now). Other elements lay out like `<div>` or `<span>`.
- **Events.** `onclick` on any element, `oninput` and `onchange` on inputs, and `onkeydown` with `key: "Enter"` for the return key.
- **`bind:`.** `bind:value`, `bind:checked` and `bind:group` work on `<input>`, `<textarea>` and `<select>`. Svelte doesn't allow `bind:` on elements when it compiles for a custom renderer, so the native build rewrites these bindings into an attribute and an event handler before Svelte sees them. The same component keeps real bindings on the web. `bind:this` works as it does on the web. Other bindings, such as `bind:clientWidth`, are rejected.
- **Viewport units.** `vw`, `vh`, `vmin` and `vmax` refer to the safe area of the screen. Use `height: 100vh` on the app's outer element to fill the screen.
- **`overflow`.** An element with `overflow: auto` or `scroll` (also `overflow-x` and `overflow-y`) becomes a `UIScrollView`. In a flex column it shrinks to the space that is left, so `flex: 1; overflow-y: auto` makes a scrolling list under a fixed header. `overflow: hidden` clips its children.
- **Boxes.** Background color, borders (UIKit borders when all sides match, otherwise per side), `border-radius` (per corner) and `opacity`.
- **Fonts.** `font-family: system-ui` and `-apple-system` use the system font (SF Pro on iOS) at every weight, in normal and italic. Go measures the text through a CoreText callback in the host, so lines break where UIKit draws them. Other families use the Go fonts, which the host registers. Headless runs without a host measure the system font with the Go fonts.

Not supported yet: images, `position`, transforms, animations and transitions, `<select>` as a native picker, multi-line `<textarea>`, focus and blur events, keyboard avoidance beyond scrolling the page, dark mode, accessibility beyond labels and the header trait, and Android.

## Incremental layout

Layout keeps each element's box between updates. When an element's attributes, text or children change, `mobile` marks it dirty. The next layout pass lays out again only the dirty elements and their ancestors. Each box remembers its last result for the width it was given, so a clean subtree is reused as it was, and siblings below a changed element are moved, not laid out again. Computed styles are shared between elements that have the same parent style and the same attributes.

Typing in a field on a screen with 1000 rows lays out about 40 µs of work instead of 9 ms. Two things lay out more than the changed element:

- A change that can affect a structural selector (`:nth-child`, `:first-child`, `+`, `~`) or an `<ol>`'s numbering marks the element's siblings dirty too.
- A change to the viewport size lays out everything again.

`TestIncrementalMatchesFull` in `mobile` applies random edits (insert, remove, move, restyle, text, scroll) to a tree and checks after each one that the views match a full layout of the same tree.

## Views and patches

The host's views are nested like the elements. Each view's frame is relative to its parent. Every element that is laid out as a box (block, flex item, table cell, button, input) gets a view. Inline elements such as `<span>` don't: their text runs, underlines and backgrounds become views inside the view of the box that contains them.

A patch is one of the following:

| Patch | Effect |
|---|---|
| `add` | Creates a view under a parent, after a sibling. |
| `set` | Changes a view's properties. |
| `del` | Removes a view and its children. |
| `move` | Moves a view to another position among its siblings. |
| `shift` | Moves a run of siblings by the same offset. |
| `page` | Sets the page size and background. |

When a row is deleted from a list of 500, the rows below it don't each get a patch. One `shift` moves them all, and the delete costs about 11 patches in total.

## Long lists

Inside a scroll view, only rows that are visible, plus a margin of one screen height above and below, get views. While the user scrolls, the host reports the scroll offset to Go every quarter screen. Go then adds views for rows that come into view and removes views for rows that have left. A list of 1000 rows has about 210 views, and at most about 320 while scrolling. No attribute or component is needed: any element with `overflow: auto` or `scroll` works this way. The host reuses removed views.

## Numbers

These numbers come from `examples/native-todo`. The todo screen has 500 todos and the list screen has 1000 rows. "Before" means layout from scratch on every change, which is what Phase 0 did; `go run ./cmd/headless -full` measures it.

Headless on an M4 Mac (`go run ./cmd/headless -n 500`):

| | Before | Now |
|---|---|---|
| Toggle a todo | 8.5 ms | 0.77 ms |
| Type in the todo field | 15 ms | 0.12 ms |
| Add a todo | 10.7 ms | 3.0 ms |
| Delete the first todo | 12.4 ms (1310 patches in Phase 0) | 4.5 ms, 11 patches |
| Type in the field on the 1000-row screen | 9.7 ms | 0.12 ms |
| Tick a row on the 1000-row screen | 10.9 ms | 0.93 ms |
| Scroll the 1000 rows by 120 pt | | 0.05 ms, about 20 patches |
| Mount 500 todos | 47 ms | 56 ms (JS 41 ms) |

iOS Simulator (iPhone 17, Release build, `-bench`):

| | |
|---|---|
| First frame | 350–430 ms after process start (3 and 500 todos) |
| Memory | 24 MB (3 todos), 66 MB (500 todos), 119 MB with the 1000-row screen open |
| Type on the 1000-row screen | 0.47 ms in Go, 0.69 ms with UIKit |
| Delete the first of 500 todos | 4.6 ms in Go, 12 patches |
| Scroll the 1000 rows top to bottom and back in 8 s | 480 frames at 60 Hz, 0 dropped |

The simulator runs at 60 Hz, so it can't show whether scrolling holds 120 Hz on ProMotion. Device numbers (iPhone 15 Pro) for this milestone are still to be measured; `examples/native-todo/SPIKE.md` says how.

Most of the remaining time when a list is mounted or filtered is Svelte's own work running as compiled Go (the "js" column). For example, showing all 500 todos again after filtering spends 14 ms of its 21 ms there.

## Tests

Everything runs headless with `go test`. No simulator is needed.

- `mobile`: random edits compared with a full layout, deleting the first of 500 rows (at most 6 patches besides the deleted row's), windowing a 1000-row list while scrolling, and the operation parser.
- `internal/layout` and `pdf`: the layouter's tests. `pdf` produces the same files it did before the layout was moved out of it.
- `examples/native-todo/core`: the app's flow through the compiled bundle (add with `bind:value`, toggle, filter, delete, the 1000-row screen, typing, ticking), plus benchmarks (`go test -bench . ./core`).
- `packages/tern/src/native/bind.test.ts`: the `bind:` rewrite, including a component compiled for both the web and native.
