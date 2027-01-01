# Internals

This page is for working on Tern Native itself, or for debugging an app at the level of views and patches: where the code is, the protocol between Go and the hosts, the hosts' launch arguments and the tests. All of it is experimental and changes without notice. [How it works](how-it-works.md) is the overview.

## Where the code is

| Where | What |
|---|---|
| `packages/tern/src/native/` | `@ternkit/tern/native`: the renderer (`renderer.ts`), `createNativeApp` and `createNativeRouter` (`index.ts`), the native router (`router.svelte.ts`), its screens (`Screen.svelte`, with the offline banner), page data (`pages.ts`) and forms (`forms.ts`), progressive `{#each}` (`each.ts`), `fetch` and its classes (`web.ts`, `requests.ts`, `blob.ts`), timers (`timers.ts`), the web's device APIs (`webapis.ts`), notifications and native modules (`notifications.ts`, `modules.ts`) and the native `@ternkit/tern/device` (`device.ts`). `@ternkit/tern/native/build`: `buildNative` and `watchNative` (`build.ts`), the `bind:` rewrite (`bind.ts`) and the compatibility rewrites (`compat.ts`). |
| `packages/tern/src/device/` | `@ternkit/tern/device` as the browser sees it: `haptics`, `pan`, `notifications`, `pushManager`, `nativeModule`, `secureStorage`, and the types of the native-only events. |
| `internal/native/`, `native/js/` | Tern's JS→Go compiler and the runtime its output runs on; the same pair renders Tern's web pages on the server. Conformance tests against Node are in `internal/native/testdata/conformance/`. |
| `internal/layout/` | The CSS layout engine: cascade, box tree, block, inline, flex, grid and table layout, positioning, SVG shapes, and the incremental layout (`live.go`) that `mobile` uses. `pdf` uses the same package for pages. |
| `mobile/` | The Go side of an app: `App` (operations, element tree, layout, views, screens, events, `app.go`, `views.go`), the navigation chrome (`chrome.go`), controls (`controls.go`), gestures (`gestures.go`), the top layer (`layers.go`), accessibility and live regions (`a11y.go`, `live.go`), the host function behind `fetch` and timers (`runtime.go`), page data and the page cache (`pagedata.go`), device requests and storage (`device.go`), the app's own language (`language.go`), native modules' calls (`modules.go`), notifications and Android's Web Push keys (`notify.go`), the cookie jar and image cookies (`cookies.go`), the keyboard and scrolling and measuring from script (`scroll.go`), `<iframe>` web views and their messages (`frames.go`), resize and intersection observers (`observe.go`), `:active` and `:focus` (`states.go`), text fields' keyboard hints (`keyboard.go`), deep links (`links.go`), memory tuning (`memory.go`), crash reports (`crash.go`), the app's log (`log.go`), and `Bridge` (`bridge.go`), the string-and-number API gomobile binds. |
| `mobile/module/` | The native module API: `Module`, `Setup`, `Ctx` and the registry. Standard library only. |
| `mobile/modules/` | Tern's own native modules: `securestorage` (Go, `ios/` Swift, `android/` Java). |
| `mobile/dev/` | Development: the QuickJS engine, the dev protocol's client and the dev host's Go side. |
| `mobile/ios/TernNative/` | The Swift host: `TernHost.swift` (`TernHostController`: the navigation stacks, tabs, bars and the patch loop), `TernViews.swift` (the view classes and the image loader), `TernGestures.swift`, `TernLayers.swift` (sheets, alerts, popovers), `TernAccessibility.swift`, `TernDevice.swift` (device APIs), `TernNotifications.swift`, `TernModules.swift` (the native modules' base class and registry), `TernCrashes.swift` (the crash handlers), `TernLog.swift` (the log, to os_log), `TernMac.swift` (Mac Catalyst: the window's smallest size and the menu bar) and `SystemFonts.swift`. |
| `mobile/ios/TernApp/` | The app entry every iOS app shares: a window with a `TernHostController`, and the `TernAppSetup` hook. |
| `mobile/android/TernNative/` | The Java host (package `land.tern.host`): `TernActivity`, `TernHost` (stacks, bars, tabs and the patch loop), `TernScreen`, the view classes (`TernViews.java`, `TernView.java`, `AbsLayout.java`, `Frames.java`), the patch parser (`Patches.java`), `Gestures.java`, `Layers.java`, `A11y.java`, `SystemFonts.java`, `TernImages.java`, `TernDevice.java`, notifications (`TernNotifications.java`, `TernNotificationReceiver.java`, `TernPushReceiver.java` for UnifiedPush), `TernModule.java` and `TernModules.java`, `TernCrashes.java` (the uncaught exception handler), `TernLog.java` (the log, to Logcat), and `Icons.java`, the Material icons for SF Symbol names. |
| `internal/nativeapp/` | `tern native`: the dev server and dev host (`dev.go`, `server.go`, `android_dev.go`), the bundle (`bundle.go`), the app config and its checks (`config.go`), project generation (`gen.go`: go.mod, the gomobile package, XcodeGen's `project.yml`, the Info.plist; `plist.go`; icons and launch screens in `assets.go`; the privacy manifest in `privacy.go`), native modules (`modules.go`), gomobile, XcodeGen and xcodebuild (`xcode.go`), the APK (`android.go`), store builds (`ios_release.go`, `aab.go`, `android_release.go`), the store checks (`doctor.go`), uploads (`submit.go`) and host tests (`hosttest.go`). |
| `cmd/tern/mobile.go` | The `tern native` command and its flags. |
| `examples/native-todo/` | A one-component app with a native module (`native/battery`), `core` (headless runs and benchmarks of the compiled bundle), `cmd/headless`, and `TernSetup` classes for measurements in `ios/NativeTodo` and `android`. |

## Operations

The renderer records what Svelte does as operations, each a kind and a fixed number of arguments, drained as one flat array per update (`[0, 5, "div", 4, 1, 5, 0]` is a create and an insert), so a long list needs no array per operation:

| Kind | Arguments | Meaning |
|---|---|---|
| 0 | id, tag | create an element |
| 1 | id, text | create a text node |
| 2 | id | create a comment |
| 3 | id | create a fragment |
| 4 | parent, id, anchor | insert before anchor (0: append); a fragment moves its children |
| 5 | id | remove |
| 6 | id, text | set text |
| 7 | id, name, value | set an attribute |
| 8 | id, name | remove an attribute |
| 9 | id, type | listen to an event |
| 10 | id, type | stop listening |
| 11 | screen, root, url | open a screen with root as its body |
| 12 | screen | close a screen |
| 13 | screen, url | a screen shows another URL |
| 14 | id | focus an element |
| 15 | 0, url | open a URL in the system browser |
| 16 | 0, tabs | show a tab bar (JSON) |
| 17 | screen, tab | the next screen opens in that tab's stack |
| 18 | tab | show a tab |
| 19 | 0, what | haptic feedback, or `vibrate:200,100,200` |
| 20 | id | the refresh that fired on id is done |
| 21 | id, api, args | ask the host for something only it can do (a position, the clipboard, the share sheet, a file) |
| 22 | id, spec | scroll: `{k: "to"\|"by", x, y, smooth}` on an element's own scroll view (id 0: the page), or `{k: "into", block, inline, smooth}` to scroll an element into view |
| 23 | id, start, end | select a text field's text (end −1: to its end) |
| 24 | id, kind, spec | an element's transition (`in`, `out`) or animation (`flip`): JSON the first time a spec is sent, then `#n`, the nth spec sent; `""` removes it (see [Motion](#motion)) |

Measuring doesn't wait for the next update: `getBoundingClientRect()` and the size getters call the host function (`measure`), and Go applies the operations recorded so far, lays out and answers. `ResizeObserver` and `IntersectionObserver` register with the host function's `observe`; Go checks the observed elements after each layout and scroll and sends `resize` and `intersect` events with the host's tick. A link that opened the app comes the same way, as `open`.

`renderer.ts` has the list as the source of truth; `OP_ARGS` gives each kind's argument count.

## The host's calls into Go

The host holds a `Bridge` (`mobile/bridge.go`), whose methods take and return strings and numbers so that gomobile can bind them. The main ones:

| Call | When |
|---|---|
| `Prepare` | As early as possible: runs the bundle's modules on another goroutine while the host sets up its window. |
| `SetFonts`, `SetServer`, `SetCacheDir`, `SetLanguages`, `SetLocale`, `SetPreferences`, `SetOnline` | Before or during the run: the system fonts and a text-measuring callback, the app's server and data directory, the cache directory for page data, the user's languages and region format (`Intl`'s default locale), text size, Reduce Motion and contrast, the network. |
| `Start(width, height, props)` | Mounts the app; returns the first patches. |
| `Event(id, type, detail)` | A tap, input, change, key, focus or gesture on an element. `tern:active` with `{"on": true}` or `false` is a finger going down on a tappable view or up (for `:active`; on a link, it also preloads the link's data). |
| `Scroll`, `ScrollScreen` | A scroll view's (or a screen's page's) offset changed: views for rows that come into view. |
| `Tick` | The host's waker fired: timers, responses, device answers and the rest of a long list are delivered. |
| `Back(id)`, `SelectTab(i)` | The user went back to a screen, or chose a tab. |
| `SetDark`, `Resize` | The appearance or the viewport changed. |
| `SetSafeArea(top, right, bottom, left)` | How far the status bar and a transparent navigation bar reach into the page, for `env(safe-area-inset-*)`. |
| `SetStatusBar(top)` | The status bar's height, for `env(safe-area-inset-top)` on a screen whose navigation bar is hidden. |
| `Keyboard(h)` | The keyboard covers the bottom `h` points of the page (0: it closed), measured from the viewport's bottom (the tab bar's top, or the bottom safe area's): Go lays the page out above it and scrolls the focused field into view. |
| `OpenURL(url)` | A link opened the app (its scheme, a universal link or an App Link); before `Start`, it is kept until the app mounts. |
| `ImageCookies(url)` | The `Cookie` header for an image request: the jar's cookies for the URL if it is on the app's server, else empty. The hosts ask on every request and every redirect hop. |
| `Answer(id, json)`, `Emit(module, event, json)` | A device API or module glue answered a request, or a module's glue sent an event. |
| `Reload` | The dev host has a new bundle: the app starts over with its screens and scroll offsets kept. |
| `Stats`, `Memory`, `TrimMemory` | Measurements, and giving memory back when the system asks. |

Every call returns patches as JSON. An `App` isn't safe for concurrent use: the host calls it from its main thread only.

## Views

A view is a JSON object; `t` is its kind:

| Kind | What |
|---|---|
| `box` | A view with a background, border, corner radius and clipping. |
| `scroll` | A scroll view: a box whose children scroll. |
| `button` | A `<button>`. |
| `input`, `textarea` | A text field, a growing text view. |
| `check`, `switch`, `range`, `date`, `select` | A checkbox or radio button (drawn by the host), a switch, a slider, a date or time picker, a select's button and menu. |
| `text` | A run of text on a baseline. |
| `rect` | A filled rectangle: an underline, a line-through, an inline background. |
| `image` | An `<img>`. |
| `web` | An `<iframe>`: a web view that loads `u`, or `doc` (`srcdoc`) with `u` as its base URL; `wf` its flags from `sandbox`, `allow` and `loading` (mobile/frames.go), `rp` the `Referer` of its first request. |
| `shape` | One shape of an inline `<svg>`, as an outline of M, L, C and Z commands. |

Coordinates are CSS pixels (points) from the parent view's top left; a scroll view's children are in its content's coordinates. The fields:

| Field | Meaning |
|---|---|
| `n` | The element's id, for events. |
| `x`, `y`, `w`, `h` | The frame. |
| `c` | The background; for text, its color. |
| `r`, `rc` | The largest corner radius, and which corners have one (1 top left, 2 top right, 4 bottom right, 8 bottom left). |
| `bw`, `bc`, `be` | The border's width and color when all sides match; else `be`, each side's width and color. |
| `fd`, `hd`, `cl`, `nh` | 1 − opacity, `visibility: hidden`, clipping, `pointer-events: none`. |
| `sx`, `sy`, `cw`, `ch` | A scroll view's axes and its content's size. |
| `s`, `b`, `f`, `z` | Text and its baseline, font and size; an input's value. |
| `ls` | Text's `letter-spacing`, after each character, which `w` includes. |
| `ls` | Text's `letter-spacing`, after each character, which `w` includes. |
| `fg`, `p`, `ph`, `it`, `on` | An input's text color, padding, placeholder, type, and whether a checkbox is checked. |
| `kb`, `ek`, `ac`, `ro` | A text field's keyboard (from `inputmode` or the type), return key (`enterkeyhint`), autofill field name (`autocomplete`), and `readonly`. |
| `cp`, `cr`, `sc` | A text field's `autocapitalize` (`none`, `sentences`, `words`, `characters`), `autocorrect` and `spellcheck` (`on`, `off`); absent for the type's default. |
| `tap` | The element listens for `click`. |
| `u`, `fit` | An image's URL and `object-fit`. |
| `o`, `rg`, `off` | A select's options and selected index, a range's `min max step`, a date's `min max`; a disabled control. |
| `sw`, `cm`, `lp`, `rf`, `pan` | Swipe actions and context menu items (lines of tab-separated fields, see `mobile/gestures.go`), a `contextmenu` listener for long presses, the node a pull to refresh fires on, pointer listeners for drags. |
| `sp` | Seconds per turn of a spinning view (a CSS animation that rotates it). |
| `ca` | A CSS animation (`@keyframes`) the view plays: `@ repeat fill` (repeat `inf` or `1`; fill `none`, `forwards`, `backwards` or `both`), then `;`-separated channels as in `an` (`o`, `x`, `y`, `sx`, `sy`, `r`, with duration, delay and samples). Go has made the iterations and directions into the samples. The host restarts it only when it changes. |
| `pl` | A `<select>` with `appearance: none`. |
| `sh` | `box-shadow`'s outer shadows, the first on top, separated by `;`: `x y blur spread r g b a` each. |
| `tf` | On a `text` view, SVG text's turn about its baseline's start. Otherwise, the transform other than its translation (which `x` and `y` include): `sx sy rotate skew ox oy`, rotation in degrees, skew the tangent of `skewX`'s angle, about the origin `ox`, `oy` from the view's top left. |
| `gr` | The background's gradient, over `c`: `L x0 y0 x1 y1` or `R cx cy rx ry` in fractions of the view, then `position r g b a` per stop. On a `shape`, its fill. |
| `ol` | The outline: `width offset r g b a`. |
| `sk` | `position: sticky`: `top max`, the view stays `top` points below its scroll view's visible top, moving at most `max` points down from where it is. |
| `role`, `a11y`, `ax`, `lv`, `av`, `ad`, `ar`, `as` | Accessibility: the role, the name, flags, a heading's level, the value, the hint, a range's `min max now`, an item's `position size`. |

`ax` is a sum of flags: element 1, hidden 2, modal 4, checked 8, mixed 16, selected 32, expanded 64, collapsed 128, pressed 256, toggle 512, disabled 1024, invalid 2048, required 4096, current 8192, adjustable 16384, vertical 32768, landmark 65536. [Accessibility](accessibility.md) explains them.

## Patches

Each patch has an `op`; patches of a view name its screen (`s`), and keys (`k`) are unique across screens.

| Op | Effect |
|---|---|
| `add` | Creates view `k` with `v` under parent `p` (`""` is the page), above sibling `after`. |
| `set` | Changes view `k` to `v`. |
| `del` | Removes view `k` and its subtree; with `an`, after playing it. |
| `anim` | Plays `an` on view `k`, which takes no touches and keeps the last frame until a `del`: an outro. |
| `move` | Puts view `k` above sibling `after` in `p`. |
| `shift` | Moves `p`'s children `from` through `to` by `dx`, `dy`: a deleted row moves the rows below it in one patch. |
| `page` | The page's content size and background, and `n`, the node a pull to refresh of the page fires on. |
| `fill` | The color the host paints the screen below the viewport with (the home indicator's area, under the tab bar; on iOS also behind the keyboard, whose top corners are round): what an element fixed at the viewport's bottom, such as a composer, shows at its bottom edge, or, on a page no taller than the viewport, what the page paints across its bottom edge. With `type: "top"`, the color the page paints across its top edge, for the area above the page and the navigation bar. No `bg`: none. |
| `reset` | Removes every screen and view: a reload in the dev host, after which the app opens its screens again. |
| `offset` | Scrolls a scroll view, or the page, to `dx`, `dy`: after a reload, from script, or for the keyboard. Type `smooth` animates. |
| `screen` | Opens screen `s` for `url`, pushed on tab `tab`'s stack. |
| `close` | Closes a screen. |
| `title` | Sets a screen's title. |
| `url` | A screen shows another URL (a page rendered in place). |
| `bar` | A screen's navigation bar items. |
| `tabs`, `tab` | Shows the tab bar; shows a tab. |
| `scheme` | The app is laid out light or dark now; the bars and controls follow. |
| `look` | The app's appearance (type `system`, `dark` or `light`) and tint (title, `#rrggbbaa` or empty), from `mobile.appearance` and `mobile.tint`. |
| `navbar` | Screen `s`'s navigation bar: type empty (visible), `inline` (a small title), `hidden` or `transparent`. |
| `post` | Delivers `arg`, a message as JSON (`{data, origin}`), to web view `k`'s page if its origin is `title` (or `title` is `*`): `iframe.contentWindow.postMessage`, renderer operation 27. The page's `window.parent.postMessage` comes back as the event `tern:message` on the iframe, with `{data, origin, target}`. |
| `focus` | Gives a text field the keyboard, or with type `a11y` moves only the screen reader's focus. |
| `blur` | Text field `k` gives up the keyboard: `element.blur()`, renderer operation 28. |
| `select` | Selects text field `k`'s text: `arg` is `start end` in UTF-16 offsets, end −1 for its end. |
| `announce` | A live region's text to announce, `polite` or `assertive`. |
| `open` | Opens a URL in the system browser. |
| `haptic`, `vibrate` | Haptic feedback (`light`, `medium`, `heavy`, `selection`, `success`, `warning`, `error`); a vibration pattern. |
| `refreshed` | Ends the pull to refresh that fired on node `n`. |
| `device` | Request `n` to a platform API (`title`), with `arg` as JSON; the host answers with `Bridge.Answer`. Native module calls travel this way too. |
| `layer`, `unlayer` | Shows, moves or removes a top-layer element: a sheet, an alert, a popover or a fixed element (see [Tern UI on native](ui.md)). |

### Motion

`add`, `anim`, `del`, `set` and `shift` may carry `an`, an animation the host runs by itself: entries separated by `;`, each `channel duration delay values`, in seconds, the values sampled evenly over the duration (comma-separated). On `add` (an intro), `anim` and `del` (outros) the channels are keyframes: `o` a factor of the view's opacity, `x` and `y` a translation in points, `sx` and `sy` scale, `r` rotation in degrees, `h` and `w` the part of the height or width that shows. On `set` and `shift` they are progress from the old value (0) to the new (1): `po` opacity, `pc` the background color, `pt` the transform, `pf` the frame.

The renderer sends a Svelte transition (op 24) as the CSS its `css` function writes for each frame, run against a neutral element (`packages/tern/src/native/motion.ts`); Go (`mobile/motion.go`, `layout.MotionChannels`) reads the frames for the element's size when the transition plays. An outro without `height` or `width` keeps the element in Go's tree until a timer ends it; one with them (`slide`) takes it out of layout at once, and every view that moves in that update moves with the outro's height as its progress (`pf`). `animate:` is sent as its easing and its durations at a few distances; CSS transitions come from the frame's `Look.Transition`. With reduced motion only `o`, `po` and `pc` are sent.

Run `go run ./cmd/headless -v` in `examples/native-todo` to print the patches of a scripted session.

## Incremental layout

Layout keeps each element's box between updates. When an element's attributes, text or children change, it is marked dirty; the next pass lays out again only the dirty elements and their ancestors. Each box remembers its result for the width it was given, so a clean subtree is reused, and siblings below a change are moved, not laid out again.

Two more things to know:

- Elements with the same parent style, tag and attributes share one computed style. Selectors that look at siblings or children (`:nth-child`, `:first-child`, `:empty`, `+`, `~`) are tested for the elements they could match, and which of them match is part of what must be the same (`internal/layout/siblings.go`). An element's siblings are laid out again only when that changes for them; an `<ol>`'s children always are.
- A change of the viewport's size lays out everything again.

`TestIncrementalMatchesFull` in `mobile` applies random edits (insert, remove, move, restyle, text, scroll) and checks after each that the views equal those of a full layout. `FullLayout(true)` on an `App` (and `cmd/headless -full`) lays out from scratch on every change, for comparisons.

## The dev protocol

`tern native dev` serves the protocol under `/__tern/native` on its port (8790 by default):

| Request | Answer |
|---|---|
| `GET /__tern/native/bundle` | The current bundle as JSON: `version`, `js`, `map` (the source map), `css`, `props`, `server`, `name`, and `error` for a failed build. |
| `GET /__tern/native/events` | Server-sent events: the bundle's version, once on connecting and after every build or failed build. |
| `POST /__tern/native/log` | A log entry from the app (console output, errors, the time a reload took), printed in the terminal. |

The bundle is one ES module that exports nothing. A release build compiles it as a module; the dev host runs it in a strict function, so that in both its top-level names stay its own and never become globals. `createNativeApp` and `createNativeRouter` install the functions the host calls as the global `__tern_app`, a name an app's code doesn't use (an app's module may well have an `app` of its own).

The dev host loads the bundle in a new QuickJS VM, mounts it with the old app's navigation state and swaps it in (`Bridge.Reload`); a bundle that fails leaves the old app running behind the error screen.

## Launch arguments and scripts

The hosts read a few launch arguments, in any build. On iOS they are arguments (`xcrun simctl launch booted <bundle id> -TernServer http://127.0.0.1:5173`); on Android they are intent extras (`adb shell am start -n <application id>/land.tern.host.TernActivity --es TernServer http://10.0.2.2:5173`).

| iOS | Android | Meaning |
|---|---|---|
| `-TernServer URL` | `--es TernServer URL` | The app's server, instead of `mobile.server`. |
| `-TernVerbose YES` | `--ez TernVerbose true` | Log timings and the time to the first screen. |
| `-TernScript "step;step"` | `--es TernScript "step;step"` | Run steps one second apart, for screenshots and host tests. Ignored by store builds (`ternnative.Scripts()` is false). |
| (any) | `--es args "-bench -todos 500"` | Arguments for the app's `TernSetup` (`host.arguments()`); on iOS, `TernSetup` reads `ProcessInfo`'s arguments. |

Script steps:

| Step | Does |
|---|---|
| `fill:N=text` | Puts text into the Nth text field of the top screen at once. |
| `type:Text` | Types Text into the focused field, a letter at a time; fails when the field loses the keyboard. |
| `tap:Text`, `tap:Text@N` | Taps the button or link that shows Text (the Nth match, from 0). |
| `back` | Goes back. |
| `tab:N` | Shows tab N. |
| `bar:Text` | Taps a navigation bar item or menu item. |
| `swipe:Text`, `lead:Text` | Opens the trailing or leading swipe actions of the row that shows Text. |
| `press:Text` | Scrolls the text Text into view and long-presses it: the box around it opens its context menu or fires `contextmenu` on the text's element. |
| `edge:Label` | Checks that the scroll container around Label reaches the screen's bottom edge, its end clear of the home indicator or navigation bar. |
| `refresh` | Pulls to refresh. |
| `scroll:Y`, `scroll:end` | Scrolls the page to Y points, or to its end. |
| `wait:S` | Waits S seconds more. |
| `ax` | Logs what VoiceOver or TalkBack reads on screen, in order. |
| `activate:Label`, `increment:Label`, `decrement:Label` | Does what the screen reader's actions do to the element read as Label. |
| `expect:Text`, `absent:Text` | Waits until an element the screen reader reads (label, value, hint; on Android also the state and the sheets' and alerts' windows) contains Text, or until none does. |
| `crash:go`, `crash:host` | Panics in Go (`ternnative.Crash`), or stops in Swift (`fatalError`) or Java (an uncaught `IllegalStateException`). Logs `script: crashing` first. |

A step that finds nothing (no field, nothing that shows the text, no bar item, a check that doesn't hold) tries again every 250 ms for up to 10 seconds; then it logs `script: FAIL <step>: <what was missing>` and the screen reader's view of the screen, and the script goes on. After the last step the host logs `script: done, N failed`. `tern native test` (`internal/nativeapp/hosttest.go`) reads these lines: on iOS from `xcrun simctl launch --console-pty`, on Android from `adb logcat` (tags `tern`, `AndroidRuntime`, `GoLog`), and it tells a crash from a stopped app by the console closing (iOS) or the process going away (`adb shell pidof`).

## Tests

The hosts themselves are tested by the **Native hosts** workflow (`.github/workflows/native-hosts.yml`) on every pull request and every push. On `main` the tests are skipped when they already passed on the same code, `CHANGELOG.md` aside (`scripts/native-hosts-needed.sh`). On iOS `examples/ui` runs on a macOS runner of its own, next to the other examples. In each job `scripts/native-host-tests.sh` builds `examples/shelf` and `examples/ui` and serves them on ports 5181 and 5182 (shelf on an empty database), and runs `tern native test` for `examples/native-todo`, `examples/shelf` and `examples/ui`, with the scripts in their `tests/native`:

- **native-todo**: adds a todo, switches tabs and filters; panics in Go, crashes the host, and checks on the next starts that both crash reports reach `crashes.pending()` and that `crashes.remove()` deletes them.
- **shelf**: signs up against the server, saves a link, opens it, marks it read, goes back, searches in the second tab.
- **ui**: a form the server checks, a sheet that opens and closes, the tabs.

The iOS job runs on `macos-latest` with the newest iPhone Simulator it has; the Android job on `ubuntu-latest` with an x86_64 Android 15 emulator (Google APIs image) under KVM, the emulator and image cached. `tern native test` builds each app for the emulator's ABI (x86_64; phones and the emulator on Apple silicon are arm64). Each job uploads the scripts' logs and screenshots. A failed step, a crash no script asked for, or a script that doesn't end fails the job. The Android job takes about 10 minutes; the iOS job about 40, most of it compiling (gomobile bind of examples/ui's bundle takes 9 minutes on the 3-core macOS runner). GitHub's macOS runners are scarce, so the iOS job may also wait in the queue; it is apart from CI so that it doesn't hold the rest up. The same script runs on a Mac (see CONTRIBUTING.md).

Everything below runs headless with `go test` or Vitest; no simulator is needed.

- **`mobile`.** Crash reports: a real panic in a child process leaves a report, raw files of each kind become reports (a host's `SIGABRT` next to a Go crash is dropped, the newest 20 are kept), `mobile.crashReports` posts them with the cookies and keeps what the server refused or couldn't get; incremental layout against full layout; deleting from long lists (a bounded number of patches); windowing a 1000-row list while scrolling; the operation parser; the host function's HTTP and timers against an `httptest` server; page data streamed line by line, and the page cache (kept on disk, emptied when the cookies change, `Tern-Native-Cache: no-store`, its size limit, a proxy's 502, the phone offline); cookies kept across runs and the cookies image requests get; keyboard avoidance, scrolling and measuring from script, observers; `:active` and `:focus` styles; keyboard hints; deep link paths; images, screens, titles, tabs, bar items, dark mode and controls; gestures, pull to refresh and haptics; the top layer; accessibility, live regions and focus; `Bridge.Reload` keeping scroll offsets and surviving a failing bundle.
- **`internal/layout`.** Positioning, grid, baselines, inline SVG, `display: contents`, `display-mode: native`, `prefers-color-scheme`, `box-shadow`; `pdf`'s tests check that pages don't change.
- **`internal/native`.** The compiler against Node on conformance programs, including the fast paths for calls, property caches, `Map` and `Set`.
- **`mobile/dev`.** The QuickJS engine, errors through source maps, and the dev protocol end to end.
- **`internal/nativeapp`.** Generated files against golden files (go.mod, the gomobile package, `project.yml`, `ExportOptions.plist`, the privacy manifest), the app config's checks, icons, modules, signing checks against fake keychains and profiles, the App Bundle's layout byte for byte, the store checks, and `submit` against fake App Store Connect and Google Play servers. Tests that need the Android SDK run only where it is installed.
- **`packages/tern/src/native`.** The `bind:` and compatibility rewrites, the renderer's events, dialogs and popovers, device APIs, notifications and modules.
- **`examples/native-todo/core`.** The app's flow through the compiled bundle, the same steps through the compiled bundle and QuickJS making the same patches (`TestEnginesMatch`, `TestEnginesFetchAndTimers`), bounded node counts, memory (`TestMemory`), the form, gestures, device APIs, modules and notifications, plus benchmarks (`go test -bench . ./core`). `make test` runs them.
- **`examples/shelf` and `examples/ui`.** `TestNative` runs each app with pages headless in QuickJS against its own server: sign-up and sign-in, links, actions, swipe actions, tabs, the bar's menu, reloads that keep the stack, kept cookies, a streamed value that shows after its page, a press that preloads a link's data, the cache when the server is down (and at start), loading again when back online, and the cache emptied by signing out; in `examples/ui`, sheets, alerts, menus, the calendar and every page. They need `go tool tern build` first, so `make test` doesn't run them.
