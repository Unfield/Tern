// Builds the native bundle with Tern's native build (experimental): src/native.js
// with App.svelte compiled for the native renderer and Svelte's client
// runtime. Writes
//   dist/native/app.js    the bundle (one ES module)
//   dist/native/ir.json   its AST, for Tern's JS→Go compiler (gen.sh)
//   core/app.css          the component's scoped CSS, which the Go host
//                         applies itself (custom renderers don't inject CSS)
import { buildNative } from '@ternkit/tern/native/build';

await buildNative({ root: import.meta.dirname, entry: 'src/native.js', outDir: 'dist/native', cssOut: 'core/app.css' });
