# Hermes yardstick

How fast is Tern Native's own JavaScript execution, next to Hermes (React
Native's engine), on the same Svelte bundle and the same work? This runs
`examples/native-todo`'s bundle in three engines, JavaScript only, with
no layout and no host:

- **Tern, compiled Go**: the bundle compiled to Go by `internal/native`
  (`examples/native-todo/core/bundle`), on `native/js`, through
  `mobile.RealmEngine`, as a release build runs it.
- **Hermes**: React Native 0.89's Hermes (260318099.0.9) through JSI,
  from a small C++ host (`hermes/host.cpp`), the bundle as Hermes
  bytecode (`hermesc -O -emit-binary`) and as plain source.
- **QuickJS**: Tern Native's dev engine (`mobile/dev`, modernc.org's
  QuickJS in pure Go) on the bundle's source.

## How it works

The scenarios are those of the Go benchmarks in
`examples/native-todo/core` (MountRows, OpenRows, Toggle500, Type1000,
Delete500). `cmd/record` runs them through package `mobile` with the
compiled bundle, layout and all, and writes down every call `mobile`
makes into the app's JavaScript (`app.mount`, `app.event`, `app.flush`,
`app.tick`, with their arguments) and the length of each result: a
trace. Every engine then replays exactly that trace:

- the calls go to the global `app` as `mobile` makes them;
- `__tern_host`, the one host function the bundle calls, is a stub
  that answers as `mobile`'s host does for the calls these scenarios
  make (`env`, `media`, `notify`; `null` otherwise) and arms no timers:
  the trace has the `tick` calls that delivered them;
- each call's result must be as long, byte for byte, as when it was
  recorded, or the replay stops. All three engines pass this on every
  call, so they do the same work.

A step's time (one sample) is the sum of its calls. A call's time is:
calling `app[name]` with its arguments, the promise jobs the engine runs
after it (`RunJobs`, `ExecutePendingJobs`, `drainMicrotasks`), and its
result (a JSON string of operations) as a native string (Go string,
`std::string`). Nothing else: no parsing of the operations, no layout,
no patches.

| Step | What is timed |
|---|---|
| Delete500 | `event` (tap on a todo's delete action) + `flush`, 500 todos; a todo is added back between samples, not timed |
| Toggle500 | `event` (tick a todo) + `flush`, 500 todos |
| Type1000 | `event` (`input` on the note field above the 1000-row list) + `flush` |
| OpenRows open | `event` (tap the "1000 Zeilen" tab, from 500 todos) + `flush`: the first 20 rows |
| OpenRows / MountRows settle | the `tick` + `flush` calls that render the other 980 rows, 40 per timer |
| MountRows mount | `mount` + `flush` in a fresh engine, on the 1000-row tab |
| Load | a new engine and evaluating the bundle in it (Hermes: `evaluateJavaScript` of bytecode or source) |

Each tool makes one warm-up pass over the trace, then `PASSES` measured
passes (3; QuickJS 1). The table gives the median, the 10th–90th
percentile and n (samples).

### The Hermes it uses

The Hermes the native-vs-rn bench's CocoaPods install unpacked
(`…/Pods/External/hermes-engine/…/destroot`) is the **debug** flavor: its
`hermesvm` is byte-identical to `hermes-ios-260318099.0.9-debug.tar.gz`.
The release tarball, which a Release build of the React Native app uses,
sits next to it in `/Volumes/980 1TB/.cache/rn-bench/ReactNative-prebuilt`;
`hermes/Makefile` unpacks that (nothing is downloaded) and builds the host
against its JSI headers and macOS `hermesvm.framework`. The table uses the
release flavor; the debug flavor's numbers are in the last column, and are
about the same. Runtime config as React Native's new architecture: the
microtask queue on, everything else default (no JIT: React Native doesn't
turn it on, iOS doesn't allow it, and turning it on in this build changes
nothing). Hermes's GC is not a factor: over 3000 delete-and-add cycles it
did 620 collections that took about 50 ms in all.

## Build and run

Needs Go, clang and make (no cmake, no ninja); everything it writes goes
to `OUT` (default `/Volumes/980 1TB/.cache/hermes-yardstick`).

```sh
cd bench/hermes-yardstick
./run.sh                # build, record, replay in every engine, print the table (~10 min)
PROFILE=1 ./run.sh      # also profile Delete500 in the compiled bundle (see below)
```

By hand:

```sh
OUT="/Volumes/980 1TB/.cache/hermes-yardstick"
make -C hermes                                    # hermes-host-release and app.hbc in OUT
go build -o "$OUT/record" ./cmd/record && go build -o "$OUT/replay" ./cmd/replay
"$OUT/record" -n 300 -o "$OUT/trace.txt"          # -only delete500 for one scenario; -v prints the host calls
"$OUT/replay" -engine go -trace "$OUT/trace.txt" -passes 3 -o "$OUT/go.json"
"$OUT/replay" -engine quickjs -trace "$OUT/trace.txt" -o "$OUT/quickjs.json"
"$OUT/hermes-host-release" -bundle "$OUT/app.hbc" -trace "$OUT/trace.txt" -engine hermes-hbc -passes 3 -o "$OUT/hermes-hbc.json"
"$OUT/hermes-host-release" -bundle ../../examples/native-todo/core/bundle/app.js -trace "$OUT/trace.txt" -engine hermes-source -passes 3 -o "$OUT/hermes-source.json"
go run ./cmd/table "$OUT/go.json" "$OUT/hermes-hbc.json" "$OUT/hermes-source.json" "$OUT/quickjs.json"
```

The bundle must be current: `examples/native-todo/core/bundle/app.js` is
the source of `bundle.go` (`TestEnginesMatch` checks that they agree).

## Results

Apple M4 (MacBook), macOS, nothing else running, 2026-12-16, after the
runtime changes on branch `runtime-calls` (see "What changed since",
below). JavaScript only, as above. Bold: median; in brackets: 10th–90th
percentile, n.

| Step | Tern, compiled Go | Hermes, bytecode | Hermes, source | QuickJS (dev) | Hermes bc ÷ Tern | Hermes src ÷ Tern | QuickJS ÷ Tern | Hermes debug flavor, bytecode |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Delete500: delete a todo of 500 | **1.25 ms** (1.21–1.31 ms, n=900) | **6.21 ms** (5.98–6.30 ms, n=900) | **7.94 ms** (7.81–8.02 ms, n=900) | **21.6 ms** (21.3–21.9 ms, n=300) | 4.96× | 6.34× | 17.3× | 5.41 ms |
| Toggle500: tick a todo of 500 | **157 µs** (151–166 µs, n=900) | **556 µs** (551–616 µs, n=900) | **864 µs** (855–880 µs, n=900) | **1.65 ms** (1.64–1.67 ms, n=300) | 3.55× | 5.51× | 10.5× | 555 µs |
| Type1000: type above 1000 rows | **24.6 µs** (21.5–28.1 µs, n=900) | **30.2 µs** (29.5–32.6 µs, n=900) | **68.9 µs** (67.4–70.8 µs, n=900) | **174 µs** (172–177 µs, n=300) | 1.23× | 2.80× | 7.1× | 31.4 µs |
| OpenRows: open the 1000-row tab (first rows) | **2.07 ms** (2.00–2.41 ms, n=90) | **2.63 ms** (2.59–2.71 ms, n=90) | **4.36 ms** (4.14–4.72 ms, n=90) | **12.6 ms** (12.4–13.0 ms, n=30) | 1.27× | 2.11× | 6.1× | 2.60 ms |
| OpenRows: the other 980 rows (timer ticks) | **36.2 ms** (35.2–37.4 ms, n=90) | **81.9 ms** (80.3–82.7 ms, n=90) | **117.3 ms** (116.0–118.3 ms, n=90) | **311 ms** (309–345 ms, n=30) | 2.26× | 3.24× | 8.6× | 75.0 ms |
| MountRows: mount on the 1000-row tab | **2.80 ms** (2.43–3.17 ms, n=90) | **3.69 ms** (3.65–3.76 ms, n=90) | **15.9 ms** (15.7–16.7 ms, n=90) | **19.7 ms** (19.5–19.9 ms, n=30) | 1.32× | 5.69× | 7.0× | 3.53 ms |
| MountRows: the other 980 rows (timer ticks) | **36.6 ms** (35.5–37.4 ms, n=90) | **83.6 ms** (81.6–84.6 ms, n=90) | **122.5 ms** (121.6–123.4 ms, n=90) | **328 ms** (326–330 ms, n=30) | 2.29× | 3.35× | 9.0× | 76.6 ms |
| Load: new engine + evaluate the bundle | **589 µs** (555–649 µs, n=102) | **778 µs** (738–836 µs, n=102) | **19.5 ms** (19.1–20.1 ms, n=102) | **30.6 ms** (30.5–30.7 ms, n=34) | 1.32× | 33× | 52× | 743 µs |

The bundle changed too: the renderer's `forget` (below) no longer writes
to every removed node, which also made Hermes open the 1000-row tab
faster (3.22 → 2.63 ms). Before the runtime changes (main at `74befea`,
the earlier bundle), Tern took 1.65 ms for Delete500, 174 µs for
Toggle500, 26.0 µs for Type1000, 4.60 ms to open the 1000-row tab (Hermes
3.22 ms), 44.8 and 45.1 ms for the other rows, 3.18 ms to mount and
579 µs to load.

Hermes bytecode is the better Hermes everywhere (source is 1.3–4.4×
slower, and 25× slower to load: it compiles the bundle on the device).

### The same steps with layout and patches

The Go benchmarks in `examples/native-todo/core` now also report the
JavaScript part of what they time (`js-µs/op`, from `mobile.Timing.JS`:
the calls into the bundle and their promise jobs, plus parsing the
operations they return, in Go). Same machine, `go test -bench
'OpenRows|MountRows|Delete500|Type1000|Toggle500' -count 6 ./core`,
medians (spread ±0–3% unless noted), before (`74befea`) → after:

| Benchmark | Whole step (JS + apply + layout + patches) | JavaScript in it | Replay above (JS only) |
|---|---:|---:|---:|
| Delete500 (del-µs/op) | 1.86 → 1.47 ms | 1.77 → 1.38 ms | 1.65 → 1.25 ms |
| Toggle500 | 272 → 252 µs | 186 → 165 µs | 174 → 157 µs |
| Type1000 | 62.2 → 61.4 µs | 27.0 → 25.7 µs | 26.0 → 24.6 µs |
| OpenRows open (open-µs/op) | 7.65 → 4.96 ms (±31% after: a few slow runs) | 5.18 → 2.49 ms (±46% after) | 4.60 → 2.07 ms |
| OpenRows settle (settle-µs/op) | 61.1 → 52.5 ms | – | 44.8 → 36.2 ms |
| MountRows settle | 62.0 → 53.4 ms | – | 45.1 → 36.6 ms |

(Delete500's ns/op, 2.97 → 2.39 ms, also counts adding the todo back.)
Delete500 is JavaScript-bound: layout and patches are about 0.1 ms of
its 1.47 ms.

## Conclusion

- **Tern's compiled Go is faster than Hermes on every step**, by the
  most on the updates of a long list: Delete500 5.0×, Toggle500 3.5×,
  rendering the rest of the 1000 rows 2.3×. Opening the 1000-row tab,
  typing and mounting are 1.2–1.3× faster, and it loads the bundle 1.3×
  faster than Hermes loads bytecode.
- **Opening the 1000-row tab was the one step Hermes won** (3.22 against
  4.60 ms) before the changes below; half of Tern's time there was the
  renderer's `forget`. Now it is 2.07 ms against Hermes's 2.63 ms on
  the new bundle.
- **Hermes is no ceiling to chase for Delete500.** Running Svelte's own
  work, Hermes takes 6.2 ms where Tern takes 1.25 ms. If React Native
  deletes a todo faster on the phone, that is because React does less
  work for it (a new array and a keyed diff), not because Hermes runs
  JavaScript faster: deleting one todo here is a `todos.splice` on
  Svelte's `$state` proxy, which shifts 499 elements through the proxy's
  `set` trap, each a signal write that Svelte's scheduler then tracks.
  Tern's remaining headroom is in its own runtime, below, and in that
  work itself.
- QuickJS, the dev engine, is 7–13× slower than the compiled bundle on
  the updates; that is expected of pure-Go QuickJS and fine for dev mode.

## What changed since

On branch `runtime-calls`, measured after each change (`examples/native-todo`
benchmarks, count 6, JavaScript of the step):

| Change | Delete500 | OpenRows open | Toggle500 |
|---|---:|---:|---:|
| Before (`74befea`) | 1.77 ms | 5.18 ms | 186 µs |
| Calls without `defer`, an atomic load per call or clearing argument slots; interrupts on a fuel counter | 1.66 ms | – | 177 µs |
| Direct calls to top-level functions nothing assigns (`internal/native`) | 1.58 ms | 4.80 ms | 173 µs |
| Built-in methods (`includes`, `indexOf`, `push`, `splice`, `Map`/`Set` `get`/`set`/`has`/`add`/`delete`) called without dispatch, and `fn.call` and prototype methods without lookup | 1.48 ms | 4.67 ms | 162 µs |
| Caches for many shapes (a slot hint for own properties, up to four receiver shapes for a prototype property), and no dictionary shapes on `Object.prototype`, `Function.prototype`, `String.prototype` and the iterator prototypes | 1.38 ms | 3.66 ms | 163 µs |
| The renderer's `forget` marks only the removed node | 1.37 ms | 2.47 ms | 164 µs |

The dictionary shapes were the surprise: those prototypes had them since
setup (a method defined, deleted and defined again under a symbol, and
`Object.prototype` taken for a null-prototype map), so every
`fn.call(…)` — Svelte calls `includes` and `indexOf` that way — and
every read of an absent property was a lookup from scratch (1.9 million
cache misses on `call` in one benchmark run).

Tried and dropped: scanning a `Map` of up to 8 entries instead of
hashing (no measurable change).

## Where Delete500's time goes in Tern

The profile in this section is from before the changes above. After
them (`cmd/jsprof`, 9.4 s of samples), builtins called are 40.5% of
Delete500's JavaScript (`includes` over Svelte's dependency arrays alone
`searchWords` 5.4% flat, the proxy `sources` and batch maps), property
access 28.9%, the compiled code itself 16.7%, call dispatch 11.2% (it
was 21.3%) and method lookup 0.2% (it was 11.4%). By function: the proxy
`get` trap 15%, the runtime's `get` 11.8%, `update_record` 11.4%,
`batch.capture` 6.5%, `prune_edges` 5.5%.

Before the changes:

`PROFILE=1 ./run.sh` records Delete500 alone (3000 deletions), replays it
in the compiled bundle three times with `-cpuprofile` (samples labelled
by step), and runs `cmd/jsprof` on the samples of the delete step
(`go tool pprof -tagfocus step=delete500 -traces -lines … | go run
./cmd/jsprof`). jsprof charges each sample to the innermost JavaScript
function on its stack (named from the generated `bundle.go`'s `FnInfo`s
and `app.js`'s module comments) and to the `native/js` operation that
function was in. 12.7 s of samples:

| Kind of work | Share |
|---|---:|
| Builtins the code calls (`includes` 9.5%, `Map.get`/`set` 11.9%, iteration 2.2%, `push` 1.7%, `splice` 1.7%, `concat`, ...) | 32.0% |
| Call dispatch: `invoke` (arguments copied to the realm's stack, depth and interrupt checks, `defer leave`), `Arg`, closures | 21.3% |
| Property access: `GetIC`/`SetIC`, private fields, `in`, element reads | 19.7% |
| The compiled code itself and value ops (`Truthy`, `===`, bit tests of Svelte's flags) | 12.6% |
| Method lookup: the `GetIC` inside `CallIC` (`obj.m()`) | 11.4% |
| Runtime and GC without a JavaScript frame | 2.9% |

Of the call dispatch, 11.0% points are calls of a function by name
(`js.Call`: module functions such as Svelte's `get`, `set`, `mark`,
`internal_set`, `with_parent`) and 8.1% method calls (`CallIC`), plus
`Arg` 1.4%. By `go tool pprof -list`, `invoke`'s own time is mostly the
argument copy (with write barriers), the atomic interrupt load and the
deferred `leave`; `invoke` and `leave` alone are 18% of the step's flat
time. The proxy machinery of `native/js` itself is small (`proxyData`
about 1% flat): Svelte's traps cost what their JavaScript does.

By JavaScript function (self time): Svelte's proxy `get` trap 13.5%,
`update_record` 10.2% (its `includes` over dependency arrays: 4.9%),
`batch.capture` 9.9% (Map `set`/`get`), `prune_edges` 7.0% (`includes`
4.6%), the runtime's `get` 6.9%, `mark` 4.4%, `push_teardown_context`
4.1% (Map iteration), the proxy `set` trap 3.8% (it calls
`Object.getOwnPropertyDescriptor` for each element `splice` moves). The
app's own `remove` (the `splice`) is 1.7% self and 40% inclusive: the
proxy `set` trap is 27% inclusive. The `includes` calls are Svelte's
dependency bookkeeping, already a word-compare loop
(`searchWords`); Hermes does the same searches.

OpenRows' open step, profiled the same way (`-only openrows`): **53% of
its JavaScript is the renderer's `forget`** (`packages/tern/src/native/
renderer.ts`), which walks the removed todo screen's nodes:
`n.gone = true` adds an own property to each node (`gone` is declared
on the prototype, to keep nodes small), and nodes of the screen come in
more shapes than a site's two cache entries (own and own2) hold, so the
`SetIC` (21%) and the `n.first`/`c.next` reads (17%) take the slow path
often; `nodes.delete` is another 8%. That is the step where Hermes wins.

## Recommendation

(Written before the changes above, which followed it in this order.)

**Direct calls to known functions: the profile supports it, but it isn't
the biggest lever.** Calls of a function by name are ~11% of Delete500's
JavaScript, ~12–13% with `Arg`; compiled as direct Go calls with fixed
parameters (no argument stack, no `defer`, no interface call) that is
worth up to ~0.2 ms of 1.65 ms, more where the Go compiler can then
inline small Svelte helpers (`set_signal_status`, the flag tests).

What ranks higher, by the same profile:

1. **A cheaper call path for every call, `invoke` itself** (~19% flat
   in `invoke` + `leave` across all calls: by name, methods, traps,
   getters): no `defer` for `leave` (restore the stack on return, unwind
   on panic in `Try`), one depth counter that also carries the
   interrupt (no atomic load per call), and arguments passed without
   copying where the callee neither keeps nor reads `arguments`. Direct
   calls are the compile-time half of this; this half also helps method
   calls and traps.
2. **Method calls to builtins without lookup and dispatch**: `CallIC`
   on Svelte's hot receivers (arrays, `Map`, `Set`) spends 11.4% in the
   method lookup and most of 8.1% in dispatch before the builtin runs.
   A `CallIC` that caches "the intrinsic `Array.prototype.includes` /
   `Map.prototype.get` / `set` / `push`" and calls its Go
   implementation directly after the shape check would take most of
   ~15–20% of the step.
3. **Polymorphic inline caches (4 entries or more)** for `GetIC`/`SetIC`:
   property access is 20% of Delete500, and on OpenRows open a
   megamorphic site (`forget`) is half of the step — the one place
   Hermes is ahead. Independently, `forget` can stop adding a property
   per node (e.g. keep forgotten nodes in a `WeakSet` instead of
   setting `gone`), which goes after the one step where Hermes is ahead
   without touching the engine.
4. **`Map` operations** (12% of Delete500: Svelte's proxy `sources` and
   the batch's `current`/`previous` maps): object keys hashed by
   identity in a small open-addressing table would help `get`/`set`/
   `has`.

Beyond the engine, the largest single cost of Delete500 is Svelte's: a
`splice` at the front of a 500-element `$state` array is 499 trapped
signal writes. Any engine pays it (Hermes 3.6× more than Tern).

## Files

- `trace/`: the trace format.
- `cmd/record`: runs the scenarios through `mobile` and writes the trace.
- `cmd/replay`: replays a trace in the compiled bundle or in QuickJS.
- `hermes/host.cpp`, `hermes/Makefile`: the Hermes host (C++, JSI).
- `cmd/table`: the results table. `cmd/jsprof`: the profile by JavaScript
  function.
- `run.sh`: all of it.
