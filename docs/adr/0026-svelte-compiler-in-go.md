# 0026. Svelte's compiler in Go

- Status: Proposed
- Date: 2026-11-12

## Context

`tern dev` and `tern build` need Node, for Vite and for Svelte's compiler, which is JavaScript. The app that's shipped doesn't: it runs, and since v1.13 mostly renders, without Node or a JavaScript engine. A build without Node would need Svelte's compiler without Node first, and Tern has a way to get it: native rendering compiles JavaScript to Go ([ADR 0011](0011-native-rendering.md)), and it could compile the compiler.

## The spike

We compiled `svelte/compiler` (Svelte 5.57) to Go with the native compiler and compiled every `.svelte` file in the repository with it, 445 components from Tern UI, the examples and tern.land, comparing the output with Node's byte for byte.

- **Correctness:** all 445 match, for server and for client output.
- **Speed:** 3.1 s for the 445, cold, against about 0.5 s of compiling in Node; about 3 ms a component warm, against about 1 ms. Making the realm takes 90 ms. Slower than V8's JIT, and fast enough for builds and for recompiling a file on save.
- **Size:** the compiled compiler is 6.8 MB of code, on a CLI of 26 MB.
- **The input:** the compiler and its dependencies were compiled as one bundled module. Recorded module by module, as the Vite plugin records an app, three of its dependencies are CommonJS (`aria-query`, `axobject-query` and a UMD build of `@jridgewell/resolve-uri`), which the native compiler doesn't support.

It found three bugs in native rendering, fixed with conformance cases, which apps could hit too:

- `var` declared in a loop or block at a module's top level crashed the compiler.
- `\p{ID_Start}` and `\p{ID_Continue}` in regular expressions failed to compile.
- A sticky or global regular expression after non-ASCII text started at the wrong place: `lastIndex` was given to the regexp engine as a rune index where it takes a byte offset.

## Proposal

A `tern build` that needs only Go, for apps without Vite plugins:

- **The compiler** is compiled to Go once per Svelte version, when Tern is released, and ships in the CLI.
- **Bundling** the client, TypeScript and CSS is esbuild's, which is Go.
- **npm packages** still come from `node_modules`, installed as today; resolving them is esbuild's.
- **Vite stays** the default, and the path for apps with Vite plugins, such as Tailwind's, and for `tern dev`'s hot reloading.

Before that: the build has to match Vite's output closely enough (chunks, the asset manifest, CSS order), which is the larger part of the work; and CommonJS modules need compiling, for the compiler's dependencies recorded as they are and for apps' own.

## Consequences

- If it's built, CI and Docker builds of most apps need Go only, and Tern controls its build's speed and versions.
- Two build paths to keep matching, with tests that build the examples both ways and compare.
- The fixes above help native rendering now, whether or not the build follows.

## Since

- **CommonJS** (unreleased): native rendering compiles CommonJS modules, the first prerequisite above. The Vite plugin records a module as CommonJS as Rolldown takes it (a `.cjs` file, or one without `import` or `export` that refers to a `module` or `exports` it doesn't declare), parsed as a script that may `return`, with the specifiers it `require()`s. A CommonJS module compiles to a function's body run once, when first imported or required, with `module`, `exports`, `require` and `this`. Interop is Rolldown's: an ES module sees module.exports through `__toESM`, whose default export depends on Node's mode (a `.mjs` importer or a `"type": "module"` package), and `require()` of an ES module gets `__toCommonJS`'s view. A conformance case checks it against Node, which Rolldown's bundle agrees with.
  - Recorded module by module through Vite, `svelte/compiler` 5.60 is 536 modules, 282 of them CommonJS (`aria-query`, `axobject-query`). It compiles with no problems, and compiling the repository's 491 components with it, for the server and the client, gives Node's output byte for byte. `@jridgewell/resolve-uri` resolves to its ES build through Vite; its UMD build's shape is in the conformance case.
  - What still falls back to the engine: `require()` with a computed name (the bundle leaves it to Node's `require`), `export * from` a CommonJS module, whose names are known only once it has run, and code relying on sloppy mode, such as a plain call's `this` being `globalThis`: CommonJS compiles with strict mode's semantics, as ES modules do. Verify mode shows any difference.
- **Next: the bundler.** The larger prerequisite is still open: esbuild bundling the client and server so that the output matches Vite's, the chunks (their names, hashes and what goes in each), the asset manifest that `tern build` embeds and preloads from, and the order of the CSS. The plan is to build every example both ways and compare the manifests, the chunk graph and each page's `<link>`s and CSS before anything ships, with the compiled Svelte compiler as esbuild's `.svelte` loader. Vite stays the default and the path for apps with Vite plugins.
