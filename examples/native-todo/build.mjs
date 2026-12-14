// Builds the native bundle: src/native.js with App.svelte compiled for the
// custom renderer (src/renderer.js) and Svelte's client runtime, resolved
// with the svelte-custom-renderer condition. Writes
//   dist/native/app.js    the bundle (one ES module)
//   dist/native/ir.json   its AST, for Tern's JS→Go compiler (gen.sh)
//   core/app.css          the component's scoped CSS, which the Go host
//                         applies itself (custom renderers don't inject CSS)
import path from 'node:path';
import fs from 'node:fs';
import { build } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { parse } from 'acorn';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const out = path.join(here, 'dist/native');
await build({
	root: here,
	logLevel: 'warn',
	configFile: false,
	plugins: [svelte({ configFile: false, compilerOptions: { experimental: { customRenderer: path.join(here, 'src/renderer.js') } } })],
	resolve: { conditions: ['svelte-custom-renderer'] },
	build: {
		outDir: out,
		emptyOutDir: true,
		minify: false,
		target: 'es2022',
		cssCodeSplit: false,
		lib: { entry: 'src/native.js', formats: ['es'], fileName: () => 'app.js', cssFileName: 'app' },
	},
});
const code = fs.readFileSync(path.join(out, 'app.js'), 'utf8');
const ast = parse(code, { ecmaVersion: 'latest', sourceType: 'module' });
fs.writeFileSync(path.join(out, 'ir.json'), JSON.stringify({ version: 1, svelte: '', entry: 'app.js', env: {}, fileUrls: {}, modules: [{ id: 'app.js', imports: {}, ast, code }] }, (_k, v) => (typeof v === 'bigint' ? null : v)));
const css = fs.readdirSync(out).filter((f) => f.endsWith('.css'));
if (css.length !== 1) throw new Error(`expected one CSS file in dist/native, got ${css}`);
fs.copyFileSync(path.join(out, css[0]), path.join(here, 'core/app.css'));
console.log(`dist/native/app.js ${(code.length / 1024).toFixed(1)} KiB, core/app.css ${fs.statSync(path.join(here, 'core/app.css')).size} B`);
