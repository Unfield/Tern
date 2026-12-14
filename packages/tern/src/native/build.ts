/**
 * Tern Native's build (experimental), for Node: bundles an app's native
 * entry with its components compiled for the native renderer, and writes
 * what Tern's JS→Go compiler and the native host read. The options and the
 * output may change between releases.
 *
 * ```js
 * import { buildNative } from '@ternkit/tern/native/build';
 * await buildNative({ root: import.meta.dirname, cssOut: 'core/app.css' });
 * ```
 */
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { parse } from 'acorn';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import type { PreprocessorGroup } from 'svelte/compiler';
import { build, type PluginOption } from 'vite';
import { nativeBind } from './bind.js';

export { nativeBind, rewriteBinds, NativeBindError } from './bind.js';

/**
 * The file of the native renderer module, for Svelte's
 * compilerOptions.experimental.customRenderer when configuring a build by
 * hand. Experimental.
 */
export function rendererPath(): string {
	const js = fileURLToPath(new URL('./renderer.js', import.meta.url));
	if (fs.existsSync(js)) return js;
	// Running from the sources (tests).
	return fileURLToPath(new URL('./renderer.ts', import.meta.url));
}

/** Options for buildNative. Relative paths are relative to root. Experimental. */
export interface BuildNativeOptions {
	/** The app's directory. */
	root: string;
	/** The native entry, which calls createNativeApp. Default: src/native.js. */
	entry?: string;
	/** Where to write app.js and ir.json; emptied first. Default: dist/native. */
	outDir?: string;
	/** Where to copy the components' scoped CSS, which the native host applies itself. Default: not copied. */
	cssOut?: string;
	/** The custom renderer module. Default: Tern's native renderer (rendererPath()). */
	renderer?: string;
	/** Preprocessors to run after the bind: rewrite. */
	preprocess?: PreprocessorGroup[];
	/** More Vite plugins. */
	plugins?: PluginOption[];
	/** Minify the bundle. Default: false, which keeps the Go output readable. */
	minify?: boolean;
	/** Log the sizes. Default: true. */
	log?: boolean;
}

/** What buildNative wrote. Experimental. */
export interface BuildNativeResult {
	/** The bundle, dist/native/app.js by default. */
	app: string;
	/** The bundle's AST for Tern's JS→Go compiler, dist/native/ir.json by default. */
	ir: string;
	/** The scoped CSS ('' when no component has a <style>). */
	css: string;
	/** Where the CSS was copied, when cssOut is set. */
	cssOut?: string;
}

/**
 * Builds the native bundle: the entry and its components, compiled for the
 * custom renderer with form bindings rewritten (nativeBind), and Svelte's
 * client runtime, resolved with the svelte-custom-renderer condition.
 * Writes
 *
 *   outDir/app.js    the bundle (one ES module)
 *   outDir/ir.json   its AST, for Tern's JS→Go compiler
 *   cssOut           the scoped CSS, when set (custom renderers don't inject CSS)
 *
 * Experimental.
 */
export async function buildNative(options: BuildNativeOptions): Promise<BuildNativeResult> {
	const root = path.resolve(options.root);
	const at = (p: string) => path.resolve(root, p);
	const out = at(options.outDir ?? 'dist/native');
	await build({
		root,
		logLevel: 'warn',
		configFile: false,
		plugins: [
			svelte({
				configFile: false,
				preprocess: [nativeBind(), ...(options.preprocess ?? [])],
				compilerOptions: { experimental: { customRenderer: options.renderer ?? rendererPath() } },
			}),
			...(options.plugins ?? []),
		],
		resolve: { conditions: ['svelte-custom-renderer'], dedupe: ['svelte'] },
		build: {
			outDir: out,
			emptyOutDir: true,
			minify: options.minify ?? false,
			target: 'es2022',
			cssCodeSplit: false,
			lib: { entry: at(options.entry ?? 'src/native.js'), formats: ['es'], fileName: () => 'app.js', cssFileName: 'app' },
		},
	});
	const app = path.join(out, 'app.js');
	const code = fs.readFileSync(app, 'utf8');
	const ast = parse(code, { ecmaVersion: 'latest', sourceType: 'module' });
	const ir = path.join(out, 'ir.json');
	const doc = { version: 1, svelte: '', entry: 'app.js', env: {}, fileUrls: {}, modules: [{ id: 'app.js', imports: {}, ast, code }] };
	fs.writeFileSync(ir, JSON.stringify(doc, (_k, v: unknown) => (typeof v === 'bigint' ? null : v)));

	const cssFiles = fs.readdirSync(out).filter((f) => f.endsWith('.css'));
	if (cssFiles.length > 1) throw new Error(`buildNative: expected one CSS file in ${out}, got ${cssFiles.join(', ')}`);
	const css = cssFiles.length === 1 ? fs.readFileSync(path.join(out, cssFiles[0]!), 'utf8') : '';
	const result: BuildNativeResult = { app, ir, css };
	if (options.cssOut) {
		result.cssOut = at(options.cssOut);
		fs.mkdirSync(path.dirname(result.cssOut), { recursive: true });
		fs.writeFileSync(result.cssOut, css);
	}
	if (options.log ?? true) {
		const cssNote = result.cssOut ? `, ${path.relative(root, result.cssOut)} ${Buffer.byteLength(css)} B` : '';
		console.log(`${path.relative(root, app)} ${(code.length / 1024).toFixed(1)} KiB${cssNote}`);
	}
	return result;
}
