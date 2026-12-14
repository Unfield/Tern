// Builds dist/app/app.js, one ES module with the component, the renderer
// and Svelte's client runtime, resolved with the svelte-custom-renderer
// condition, and dist/ssr/ssr.js, the component's server output. Each
// gets an ir.json for Tern's JS→Go compiler (gen.sh).
import path from 'node:path';
import fs from 'node:fs';
import { build } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { parse } from 'acorn';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const builds = [
	// The client runtime with the custom renderer.
	{ name: 'app', entry: 'src/entry.js', plugin: { experimental: { customRenderer: path.join(here, 'src/tree.js') } }, conditions: ['svelte-custom-renderer'] },
	// Svelte's server output, as Tern renders pages today.
	{ name: 'ssr', entry: 'src/ssr.js', plugin: {}, ssr: true },
];
for (const b of builds) {
	await build({
		root: here,
		logLevel: 'warn',
		configFile: false,
		plugins: [svelte({ configFile: false, compilerOptions: b.plugin })],
		resolve: { conditions: b.conditions },
		ssr: { noExternal: true },
		build: {
			outDir: 'dist/' + b.name,
			emptyOutDir: true,
			minify: false,
			target: 'es2022',
			ssr: b.ssr ? b.entry : undefined,
			lib: { entry: b.entry, formats: ['es'], fileName: () => b.name + '.js' },
		},
	});
	const file = path.join(here, 'dist', b.name, b.name + '.js');
	const code = fs.readFileSync(file, 'utf8');
	const ast = parse(code, { ecmaVersion: 'latest', sourceType: 'module' });
	fs.writeFileSync(path.join(here, 'dist', b.name, 'ir.json'), JSON.stringify({ version: 1, svelte: '', entry: 'app.js', env: {}, fileUrls: {}, modules: [{ id: 'app.js', imports: {}, ast, code }] }, (_k, v) => (typeof v === 'bigint' ? null : v)));
	console.log(`dist/${b.name}/${b.name}.js ${(code.length / 1024).toFixed(1)} KiB`);
}
