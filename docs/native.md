# Tern Native (experimental)

Tern Native runs an ordinary Svelte 5 app, made of HTML elements and a subset of CSS, as a native iOS app. There is no web view, and a release build has no JavaScript engine. The Svelte code is compiled to Go, Go lays out the elements with CSS, and a small Swift host shows the result as UIKit views.

In development, `tern native dev` runs the same code in a JavaScript engine (QuickJS, in Go) inside a dev host app, so a change shows in about 80 ms without a native build.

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
| `mobile/dev/` | Development: the QuickJS engine, the dev protocol's client and the dev host's Go side. |
| `mobile/ios/TernApp/` | The app entry every app shares: a window with a `TernHostController`. |
| `internal/nativeapp/` | `tern native dev`, `build` and `bundle`: the dev server, Vite, project generation, gomobile, XcodeGen and xcodebuild. |
| `examples/native-todo/` | An app that uses all of the above: Svelte source, `tern.json`, `core` (headless runs of the compiled bundle), `ios/NativeTodo` (a `TernSetup` for measurements). |

## An app

An app has a native entry, a small JS file:

```js
// src/native.js
import { createNativeApp } from '@ternkit/tern/native';
import App from './App.svelte';
createNativeApp(App);
```

The entry must not export anything: in development it runs as a script.

Its native settings are the `mobile` section of `tern.json`:

```json
{
  "mobile": {
    "name": "Todos",
    "bundleId": "com.example.todos",
    "entry": "src/native.js",
    "props": { "todos": [] },
    "version": "1.0",
    "build": "1",
    "ios": { "team": "ABCDE12345", "deploymentTarget": "17.0", "sources": ["ios/Extra"] }
  }
}
```

| Key | Meaning |
|---|---|
| `name` | The name on the home screen. Default: the directory's name. |
| `bundleId` | The bundle identifier. `tern native build` needs it. |
| `entry` | The native entry. Default: `src/native.js`. |
| `props` | The root component's props. |
| `version`, `build` | `CFBundleShortVersionString` and `CFBundleVersion`. Default: `1.0` and `1`. |
| `ios.team` | The Apple developer team that signs builds for an iPhone. `-team` overrides it. |
| `ios.deploymentTarget` | The lowest iOS version. Default: `17.0`. |
| `ios.sources` | The app's own Swift files or folders, if any (see below). |

The app's go.mod needs Tern as a tool, as for `tern dev`. `tern native build` and `tern native dev` also need Xcode, [XcodeGen](https://github.com/yonaskolb/XcodeGen) and Node with `@ternkit/tern` installed. They add nothing to the app's go.mod: gomobile runs in a generated module.

To add a native app to an existing Tern project, add `src/native.js`, a `mobile` section in `tern.json`, and `.tern/` to `.gitignore` if it isn't there. `tern new` doesn't do this yet.

An app needs no Swift. Every app is the Swift host (`mobile/ios/TernNative`) plus a small app entry (`mobile/ios/TernApp`) that shows one `TernHostController`. To set the host up, for example to pick props from launch arguments or to log, an app adds Swift sources (`ios.sources`) with a class named `TernSetup`:

```swift
import Foundation

final class TernSetup: NSObject, TernAppSetup {
    static func setUp(_ host: TernHostController) {
        host.verbose = ProcessInfo.processInfo.arguments.contains("-verbose")
    }
}
```

## Development: tern native dev

```bash
go tool tern native dev                    # the booted iPhone Simulator
go tool tern native dev -sim "iPhone 17"   # a Simulator by name or UDID
go tool tern native dev -device "My iPhone" -team ABCDE12345
```

`tern native dev` starts a dev server, builds the bundle with Vite in watch mode, and runs the **dev host** on the Simulator or an iPhone. Save a component and the app shows the change about 60–90 ms later, without a native build:

1. Vite rebuilds the bundle (25–40 ms) and the server tells the dev host, over server-sent events.
2. The dev host fetches the bundle (`GET /__tern/native/bundle`, with the CSS, a source map and the props), starts it in a new QuickJS VM, mounts it, and swaps it for the running app (Go, 30–40 ms).
3. The host replaces its views with the new app's (`reset` patch).

The window size, the fonts and the page's scroll offset stay. A scroll view keeps its offset if the new app has a scroll view at the same place in the tree. Component state starts over.

The dev host runs the bundle in [QuickJS](https://pkg.go.dev/modernc.org/quickjs), a JavaScript engine written in Go, instead of compiled Go. Both run behind the same interface (`mobile.Engine`), so layout, patches and the Swift host are the same as in a release build, and `examples/native-todo/core` checks that both engines make the same patches for the same steps. QuickJS is slower (see Numbers), which is fine for development.

The dev host is generic: it has no app in it. `tern native dev` builds it once into the user cache directory (`~/Library/Caches/tern/native/devhost`), signed with your team for an iPhone, and builds it again only when Tern's sources change. The first build takes a minute or two; after that, `tern native dev` starts in a few seconds. `-rebuild-host` forces a build, `-build-host` only builds. Its bundle identifier is `land.tern.devhost`, plus the team for an iPhone (bundle identifiers are unique across teams); `-host-id` sets another.

Errors show on a red screen in the app and in the terminal:

- A build error (Svelte, Vite) with its file, line and the lines around it. The app keeps running underneath; the next build that works replaces it.
- An exception in the app's JavaScript, at mount or in an event handler, with the message, the component's file and line, and the stack, mapped through the source map.

`console.log`, `warn` and `error` in the app go to the terminal. So does a line for each reload, with its time.

On an iPhone the dev host reaches the Mac over the local network: `tern native dev` listens on all interfaces and passes the Mac's address (`-lan` overrides it). iOS asks once for permission to use the local network. The port is fixed (`-port`, default 8790), so the dev host also finds the server at `<computer>.local:8790` when it's opened from the home screen.

## Release builds: tern native build

```bash
go tool tern native build                              # the Simulator: dist/ios/iphonesimulator/Todos.app
go tool tern native build -device -team ABCDE12345     # an iPhone: dist/ios/iphoneos/Todos.app and Todos.ipa
```

It runs these steps, in `.tern/native/ios`:

1. Vite builds the bundle (`buildNative`), and Tern's JS→Go compiler compiles it to a Go package, `bundle`.
2. It generates a Go module (`ternnativeapp`, with Tern replaced by the app's copy), the gomobile package `ternnative` with tern.json's props, and an XcodeGen `project.yml` with the Swift host, the app entry and `ios.sources`.
3. `gomobile bind` builds `Ternnative.xcframework`, for this Mac's architecture on the Simulator. If Xcode's path has a space in it, which gomobile can't handle, it goes through an `xcrun` that names Xcode by a link without one.
4. XcodeGen and `xcodebuild` build the app, Release by default (`-debug`), with automatic signing for a device.

An `.ipa` for a device is the app zipped in `Payload/`, as for ad hoc and development installs. Install with `xcrun devicectl device install app --device <id> dist/ios/iphoneos/Todos.app`.

`tern native bundle -o core/bundle` runs only step 1, into a package of the app's, for headless tests and measurements: `bundle.go` (`New`), `css.go` (`CSS`), `app.css` and `app.js`. `examples/native-todo/core` uses it.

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
| `reset` | Removes every view: a reload in the dev host. The page keeps its offset. |
| `offset` | Scrolls a scroll view, after a reload. |

When a row is deleted from a list of 500, the rows below it don't each get a patch. One `shift` moves them all, and the delete costs about 11 patches in total.

## Long lists

Inside a scroll view, only rows that are visible, plus a margin of one screen height above and below, get views. While the user scrolls, the host reports the scroll offset to Go every quarter screen. Go then adds views for rows that come into view and removes views for rows that have left. A list of 1000 rows has about 210 views, and at most about 320 while scrolling. No attribute or component is needed: any element with `overflow: auto` or `scroll` works this way. The host reuses removed views.

## Numbers

### Development

Save to visible in `tern native dev` on the iOS Simulator (M4 Mac, native-todo, from the start of Vite's build to the views on screen): 55–90 ms. Vite's build takes 25–40 ms; in the app, fetching the bundle (230 KB, plus its source map) takes 5–12 ms, starting QuickJS and mounting 15–30 ms, and replacing the views 5–10 ms. The first start of `tern native dev` with a built dev host takes a few seconds; building the dev host takes 10–20 s with Go's build cache warm, a few minutes cold.

The bundle in QuickJS compared with compiled Go, headless on the M4 (`go test -bench Engines ./core` in examples/native-todo, layout included):

| | Compiled Go | QuickJS |
|---|---|---|
| Tick a todo in a list of 500 | 0.44 ms | 1.7 ms |
| Type in the field on the 1000-row screen | 0.12 ms | 0.22 ms |
| Start and mount 500 todos | 36 ms | 148 ms |

### Release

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
- `examples/native-todo/core`: the same steps with the compiled bundle and with the bundle in QuickJS make the same patches (`TestEnginesMatch`), and the app keeps a bounded number of nodes while todos come and go (`TestNodesBounded`). `make test` and CI run them.
- `mobile`: `Bridge.Reload` with a reset, scroll offsets kept and a failing bundle that leaves the old app running.
- `mobile/dev`: the QuickJS engine, errors mapped through a source map, and the dev protocol end to end (start, change notification, reload, failed build, reload report).
- `internal/nativeapp`: the generated go.mod, gomobile package and project.yml against golden files, the dev host's package compiled against Tern, and tern.json's `mobile` section.
- `packages/tern/src/native/bind.test.ts`: the `bind:` rewrite, including a component compiled for both the web and native, and its source map.
