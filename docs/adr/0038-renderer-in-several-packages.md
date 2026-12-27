# 0038. The compiled renderer in several Go packages

- Status: Accepted
- Date: 2026-12-27

## Context

Native rendering ([ADR 0011](0011-native-rendering.md)) compiled an app's modules to one file in its main package. An app with 1,150 modules gets 14 to 20 MB of Go that way. The Go compiler holds a whole package in memory:

- **`tern build`** needed 2.7 GB for the dashboard example, and up to 4.9 GB for a larger app. On an 8 GB machine it swaps for minutes.
- **`go test`, `tern dev` and editors** compiled the file too, without the flag that turns inlining off, for 4.5 GB.
- **Every change** compiled all of it again: the package is Go's unit of caching.

The code hangs together through one type, the realm, whose fields are the modules' variables and whose methods are their functions. Go can't spread a type's methods over packages, and packages can't import each other in a circle.

## Decision

- **Packages follow the import graph.** Modules that import each other in a circle stay together. The rest is ordered by dependency and cut into packages of about 300 kB of JavaScript, a megabyte of Go. A package only imports earlier ones, so there are no circles.
- **Each package has a realm of its own** with its modules' variables and caches. It embeds the shared `js.Realm` and points at the realms of the packages it imports. Another package's variable costs one more pointer to follow.
- **The code is stable.** Names count from zero in each module, libraries come before the app's own modules, and a package may also end after modules picked by their name's hash. A change to a page leaves the libraries' packages as they were.
- **The packages live in `.tern/native/go`.** Go imports from directories that start with a dot, but leaves them out of `./...`, so `go vet` and `go test` don't work through generated code. Projects already ignore `.tern`.
- **A build tag adds the renderer:** `tern_native`, which `tern build` sets. Tests and development render with the JavaScript engine, as they did before the first `tern build`.
- **Data stays data.** A literal of 40 or more plain values at a module's top level compiles to a JSON string, parsed when the module runs. A locale's messages were a single 400 kB function.
- **A native app's bundle stays one file.** Vite bundles it to a single module, which can't be cut. It is also much smaller.

## Consequences

On the dashboard example (1,149 modules, an M-series Mac with ten cores):

| | One file | Packages |
|---|---|---|
| Largest compile, `tern build` | 2,746 MB | 354 MB |
| All compilers at once | 2,746 MB | 832 MB (329 MB with `-p 2`) |
| `go test` | 4,546 MB | not compiled |
| `tern build` | 28.7 s | 18.8 s |

- **Speed and output:** render times and allocations are unchanged in `benchmarks/compare.sh`. The UI gallery's and the website's HTML match the JavaScript engine's in verify mode.
- **Binary:** 2 % larger.
- **A plain `go build`** after `tern build` no longer has the compiled renderer. It renders the same pages, slower. Deployments use `tern build`; those that don't need `-tags tern_native`.
- **A new library module** can move the cuts after it, and then about half the packages compile again.
- **`tern build` itself** then used the most memory, 2 GB, nearly all of it for syntax trees whose nodes each kept a copy of their JSON. Nodes now point into the one text, and a module's tree goes once the module is compiled: 530 MB, less than Vite needs.
- **The conformance test** compiles every case twice: with each module in a package of its own, so that each reference between modules crosses one, and as one file.
