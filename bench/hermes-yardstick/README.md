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

Apple M4 (MacBook), macOS, nothing else running, 2026-12-16. JavaScript
only, as above. Bold: median; in brackets: 10th–90th percentile, n.

| Step | Tern, compiled Go | Hermes, bytecode | Hermes, source | QuickJS (dev) | Hermes bc ÷ Tern | Hermes src ÷ Tern | QuickJS ÷ Tern | Hermes debug flavor, bytecode |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Delete500: delete a todo of 500 | **1.65 ms** (1.59–1.75 ms, n=900) | **6.00 ms** (5.94–6.25 ms, n=900) | **7.92 ms** (7.70–8.03 ms, n=900) | **21.5 ms** (21.3–21.8 ms, n=300) | 3.64× | 4.81× | 13.1× | 5.40 ms |
| Toggle500: tick a todo of 500 | **174 µs** (168–185 µs, n=900) | **554 µs** (545–559 µs, n=900) | **852 µs** (842–869 µs, n=900) | **1.66 ms** (1.65–1.68 ms, n=300) | 3.19× | 4.91× | 9.6× | 551 µs |
| Type1000: type above 1000 rows | **26.0 µs** (23.2–29.5 µs, n=900) | **30.6 µs** (27.2–33.7 µs, n=900) | **69.2 µs** (67.5–71.4 µs, n=900) | **174 µs** (172–179 µs, n=300) | 1.17× | 2.66× | 6.7× | 31.8 µs |
| OpenRows: open the 1000-row tab (first rows) | **4.60 ms** (4.49–5.87 ms, n=90) | **3.22 ms** (3.16–3.63 ms, n=90) | **5.02 ms** (4.78–6.29 ms, n=90) | **13.3 ms** (13.1–13.6 ms, n=30) | **0.70×** | 1.09× | 2.9× | 3.10 ms |
| OpenRows: the other 980 rows (timer ticks) | **44.8 ms** (43.6–46.0 ms, n=90) | **79.8 ms** (78.6–81.8 ms, n=90) | **115.8 ms** (114.6–117.1 ms, n=90) | **310 ms** (308–340 ms, n=30) | 1.78× | 2.58× | 6.9× | 74.2 ms |
| MountRows: mount on the 1000-row tab | **3.18 ms** (2.90–3.65 ms, n=90) | **3.59 ms** (3.50–3.76 ms, n=90) | **15.7 ms** (15.3–16.5 ms, n=90) | **21.8 ms** (21.6–22.0 ms, n=30) | 1.13× | 4.93× | 6.9× | 3.49 ms |
| MountRows: the other 980 rows (timer ticks) | **45.1 ms** (44.0–46.3 ms, n=90) | **81.3 ms** (80.1–83.5 ms, n=90) | **120.2 ms** (119.1–121.3 ms, n=90) | **325 ms** (323–326 ms, n=30) | 1.80× | 2.67× | 7.2× | 75.7 ms |
| Load: new engine + evaluate the bundle | **579 µs** (548–765 µs, n=102) | **754 µs** (714–805 µs, n=102) | **19.2 ms** (18.8–19.7 ms, n=102) | **30.4 ms** (30.0–30.6 ms, n=34) | 1.30× | 33× | 53× | 740 µs |

Hermes bytecode is the better Hermes everywhere (source is 1.3–4.4×
slower, and 25× slower to load: it compiles the bundle on the device).

### The same steps with layout and patches

The Go benchmarks in `examples/native-todo/core` now also report the
JavaScript part of what they time (`js-µs/op`, from `mobile.Timing.JS`:
the calls into the bundle and their promise jobs, plus parsing the
operations they return, in Go). Same machine, `go test -bench
'OpenRows|MountRows|Delete500|Type1000|Toggle500' -count 3 ./core`:

| Benchmark | Whole step (JS + apply + layout + patches) | JavaScript in it | Replay above (JS only) |
|---|---:|---:|---:|
| Delete500 (del-µs/op) | 1.85 ms | 1.76 ms | 1.65 ms |
| Toggle500 | 273 µs | 187 µs | 174 µs |
| Type1000 | 61.6 µs | 26.8 µs | 26.0 µs |
| OpenRows open (open-µs/op) | 7.49 ms | 5.10 ms | 4.60 ms |
| OpenRows settle (settle-µs/op) | 60.7 ms | – | 44.8 ms |
| MountRows (ns/op − settle) | 5.2 ms | – | 0.58 + 3.18 ms |
| MountRows settle | 62.2 ms | – | 45.1 ms |

(Delete500's ns/op, 2.97 ms, also counts adding the todo back.) Delete500
is JavaScript-bound: layout and patches are about 0.1 ms of its 1.85 ms.

## Conclusion

- **Tern's compiled Go is faster than Hermes on almost everything**, by
  the most on the updates of a long list: Delete500 3.6×, Toggle500 3.2×,
  rendering the rest of the 1000 rows 1.8×. On small updates (Type1000)
  and the mount it is 1.1–1.2× faster, and it loads the bundle 1.3×
  faster than Hermes loads bytecode.
- **Hermes is faster at one step: opening the 1000-row tab, 3.22 ms
  against 4.60 ms (Tern 1.43× slower).** That step tears down the 500-todo
  screen, and half of Tern's time there goes to one renderer function,
  `forget` (below).
- **Hermes is no ceiling to chase for Delete500.** Running Svelte's own
  work, Hermes takes 6.0 ms where Tern takes 1.65 ms. If React Native
  deletes a todo faster on the phone, that is because React does less
  work for it (a new array and a keyed diff), not because Hermes runs
  JavaScript faster: deleting one todo here is a `todos.splice` on
  Svelte's `$state` proxy, which shifts 499 elements through the proxy's
  `set` trap, each a signal write that Svelte's scheduler then tracks.
  Tern's remaining headroom is in its own runtime, below, and in that
  work itself.
- QuickJS, the dev engine, is 7–13× slower than the compiled bundle on
  the updates; that is expected of pure-Go QuickJS and fine for dev mode.

## Where Delete500's time goes in Tern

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
