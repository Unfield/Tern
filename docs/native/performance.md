# Performance

What Tern Native costs at start, per update, while scrolling and in memory, how those numbers are measured, and where it is still slow. The side-by-side measurement against a React Native twin of the same app is on its own page: [Compared with React Native](react-native.md).

All numbers come from `examples/native-todo`: a todo list of 500 todos, a screen with a text field above 1000 rows, and a form. They are medians unless noted. The CHANGELOG has the history of how they got here.

## Where the time goes

A release build runs the app's Svelte code compiled to Go, on the main thread, inside each call from the host. An update is one pass: the Svelte update, the layout of what changed, the diff against the views the host has, and the patches (see [How it works](how-it-works.md)). For small updates most of that is JavaScript run as Go; layout and patches are a small part because layout is incremental and only visible rows have views (see [Long lists](lists.md)).

The development engine, QuickJS, runs the same bundle 6 to 17 times slower than the compiled Go. That is fine for development and is never in a release build.

## Headless, per step

`go test -bench . ./core` in `examples/native-todo`, Apple M4, the whole step (JavaScript, applying the operations, layout and patches), with the JavaScript part reported separately as `js-µs/op`:

| Step | Whole step | JavaScript in it |
|---|---:|---:|
| Type a character above the 1000 rows | 61 µs | 26 µs |
| Tick a todo of 500 | 252 µs | 165 µs |
| Delete the first todo of 500 | 1.47 ms | 1.38 ms |
| Open the 1000-row tab: first frame's rows | 5.0 ms | 2.5 ms |
| Open the 1000-row tab: the other 980 rows, on later ticks | 52.5 ms | |

## Compiled Go, Hermes and QuickJS

`bench/hermes-yardstick` replays the same recorded calls into the same bundle in three engines, JavaScript only (no layout, no host), Apple M4:

| Step | Tern (compiled Go) | Hermes (bytecode) | QuickJS (dev) |
|---|---:|---:|---:|
| Delete a todo of 500 | 1.25 ms | 6.21 ms | 21.6 ms |
| Tick a todo of 500 | 157 µs | 556 µs | 1.65 ms |
| Type above 1000 rows | 24.6 µs | 30.2 µs | 174 µs |
| Open the 1000-row tab (first rows) | 2.07 ms | 2.63 ms | 12.6 ms |
| The other 980 rows | 36.2 ms | 81.9 ms | 311 ms |
| Mount on the 1000-row tab | 2.80 ms | 3.69 ms | 19.7 ms |
| New engine and load the bundle | 589 µs | 778 µs | 30.6 ms |

Hermes here is React Native 0.89's, release flavor, from a small C++ host. Its README has the method and the percentiles.

## On devices

From the React Native comparison (Release builds, see [Compared with React Native](react-native.md) for the method, percentiles and caveats):

| | iPhone 15 Pro | iOS Simulator | Android emulator |
|---|---|---|---|
| Cold start to the first frame, 3 todos | 108 ms | 365 ms | 117 ms ("Fully drawn") |
| Tick a todo of 500, input to commit | 12.2 ms | 2.4 ms | 24.2 ms (to the drawn frame) |
| Type a character, 1000 rows, input to commit | 13.9 ms | 8.1 ms | 11.2 ms (to the drawn frame) |
| Scroll 1000 rows | 0 dropped frames at 120 Hz, 13% of a core | 6.5% of a core | 15% of a core |
| Memory at idle | 20.4 MB | 25.9 MB | 44.1 MB PSS |
| Memory after the bench | 70.9 MB | 81 MB | 93 MB PSS |
| App size | 5.8 MB zipped | 5.9 MB zipped | 9.6 MB APK (arm64) |

The iPhone column predates the start-up and long-list changes in that page; preliminary runs after them put the start on the 1000-row tab at 129 ms instead of 214 ms. The Simulator runs on the Mac's CPU at 60 Hz and the emulator is a virtual machine, so their absolute times are not a phone's; where the iPhone disagrees with the Simulator, the iPhone is right. There are no Android phone numbers yet.

## Builds and the development loop

| | iOS | Android |
|---|---|---|
| Clean release build, Go build cache warm | 17 s | 10 s |
| Clean release build, empty Go build cache | 32 s | 26 s |
| Incremental release build, one string changed | 14 s | 8.6 s |
| Save to screen in `tern native dev` | about 100–150 ms (Simulator) | 160–200 ms (emulator) |

An incremental build compiles the whole bundle's Go package and runs `gomobile bind` again, so it isn't much faster than a clean one. In development no native build runs: see [Development](development.md). The first `tern native dev` builds the dev host, which takes a few minutes with a cold Go build cache.

## Memory

Almost all of a Tern Native app's memory is Go's heap: the element tree, computed styles and the compiled app's objects. The views are a small part, because only visible rows have them. The host runs Go's collector at `GOGC=50` instead of Go's default 100 and returns freed memory to the system shortly after a call that allocated a lot; both hosts give memory back when the system asks (`didReceiveMemoryWarning`, `onTrimMemory`). On Android the Go runtime is linked with `madvdontneed=1`, so freed pages stop counting to the process's PSS.

`TestMemory` in `examples/native-todo/core` fails if the 1000-row screen keeps more than 30 MB of Go heap; it keeps about 22 MB.

## Animations

Transitions and animations cost one update when they start, not one per frame. The renderer runs a Svelte transition's `css` once per distinct transition and parameters (up to 61 frames of CSS, sent once and then by number); Go reads the frames for the element's size as its view is added or removed. The host then animates by itself (Core Animation on iOS, a `ValueAnimator` on Android), so a 400 ms slide runs no Go and no JavaScript while it plays. An outro that keeps its element in layout ends with one more update, when its timer fires. On Android the animator runs on the main thread and a `slide` that resizes a view lays that view out each frame; on iOS everything runs in the render server.

## Known slow spots

- **Deleting from a long `$state` array.** Deleting the first of 500 todos is Svelte's own work: the `splice` through the array's `$state` proxy runs a `has`, `get` and `set` trap for each of the 499 todos after it and reruns their effects. It is about 1.4 ms on an M4, more on a phone, and a phone whose cores are clocked down after a pause takes several times longer for the same code. A list that doesn't need deep reactivity (`$state.raw`) avoids most of it.
- **Cold start on iOS.** Tern's own start is about 12 ms of the iPhone's 108 ms; the rest is the process start, the Go runtime and UIKit's tab and navigation bars before the first frame. A comparable React Native app started in 87 ms.
- **Memory at idle.** The Go runtime, the compiled bundle and the layout engine are loaded up front: a small app starts at about 20 MB on an iPhone, where the React Native twin uses 15 MB.
- **Opening a large screen.** A long `{#each}` renders 20 items at once and the rest 40 per tick, but the element tree then holds all of them and lays them out; only the views are windowed (see [Long lists](lists.md)).

## How to measure your app

- **Headless benchmarks.** Compile the bundle into a package of your app with [`tern native bundle -o core/bundle`](cli.md#tern-native-bundle) and drive it through package `mobile` in Go benchmarks, as `examples/native-todo/core` does (`go test -bench . ./core`). `mobile.Timing` splits a step into JavaScript and the rest. Go's `-cpuprofile` works as for any Go code.
- **In the app.** Launch with `-TernVerbose YES` (iOS) or `--ez TernVerbose true` (Android): the host logs the time from process start to the first screen, and for each event and tick its time, its number of patches and Go's statistics. See [Development](development.md#launch-arguments).
- **native-todo's own bench.** `examples/native-todo`'s `TernSetup` reads `-bench` (iOS launch argument, Android `--es args -bench`): it starts with 500 todos, then opens the 1000 rows, types, ticks and scrolls for 8 seconds, and logs the timings, frames and memory. It is that app's code, a template for your own.
- **Against React Native.** `bench/native-vs-rn` measures both apps with the same probe; see [Compared with React Native](react-native.md#reproducing).
