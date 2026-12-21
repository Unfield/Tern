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
import { build, type InlineConfig, type PluginOption, type Rolldown } from 'vite';
import { nativeBind } from './bind.js';
import { nativeCompat } from './compat.js';

export { nativeBind, rewriteBinds, NativeBindError } from './bind.js';
export { nativeCompat, rewriteCompat } from './compat.js';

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
	/**
	 * The native entry, which calls createNativeApp. Default: src/native.js
	 * if it exists; otherwise, for a Tern app with pages, the app's route
	 * tree, started with createNativeRouter (tern gen must have run).
	 */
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
	/**
	 * Write ir.json, the AST for Tern's JS→Go compiler. Default: true. tern
	 * native dev, which runs the bundle in a JavaScript engine, doesn't need it.
	 */
	ir?: boolean;
	/** Write app.js.map. Default: false. */
	sourcemap?: boolean;
}

/** What buildNative wrote. Experimental. */
export interface BuildNativeResult {
	/** The bundle, dist/native/app.js by default. */
	app: string;
	/** The bundle's AST for Tern's JS→Go compiler, dist/native/ir.json by default; '' when not written. */
	ir: string;
	/** The scoped CSS ('' when no component has a <style>). */
	css: string;
	/** Where the CSS was copied, when cssOut is set. */
	cssOut?: string;
}

/** A failed build, as watchNative reports it. Experimental. */
export interface NativeBuildError {
	message: string;
	/** The file, relative to root, and the line and column (from 1), when known. */
	file?: string;
	line?: number;
	column?: number;
	/** The lines around the error, when known. */
	frame?: string;
}

/** Options for watchNative. Experimental. */
export interface WatchNativeOptions extends BuildNativeOptions {
	/** Called when a build starts, after a change. */
	onStart?: () => void;
	/** Called after each build that worked, with what it wrote and how long it took. */
	onBuild?: (result: BuildNativeResult, ms: number) => void;
	/** Called when a build fails. */
	onError?: (error: NativeBuildError) => void;
}

/** A running watchNative. Experimental. */
export interface NativeWatcher {
	close(): Promise<void>;
}

/** Where the generated entry of an app with pages goes, under the app. */
const ROUTER_ENTRY = '.tern/native/entry.js';

/**
 * entryFile returns the native entry: options.entry, src/native.js, or for
 * a Tern app with pages a generated one that starts the router.
 */
function entryFile(options: BuildNativeOptions): string {
	const root = path.resolve(options.root);
	const named = path.resolve(root, options.entry || 'src/native.js');
	if (fs.existsSync(named) || options.entry) return named;
	const manifest = path.join(root, '.tern/generated/manifest.js');
	if (!fs.existsSync(manifest)) return named; // Vite reports it missing
	const file = path.join(root, ROUTER_ENTRY);
	fs.mkdirSync(path.dirname(file), { recursive: true });
	const tabs = mobileTabs(root);
	const opts: { tabs?: TabConfig[]; offlineBanner?: boolean } = {};
	if (tabs.length) opts.tabs = tabs;
	if (mobileSetting(root, 'offlineBanner') === false) opts.offlineBanner = false;
	// The route table (tern gen writes it): pages without a server
	// render on the device.
	const routes = fs.existsSync(path.join(root, '.tern/generated/native-routes.js'));
	const arg = JSON.stringify(opts).slice(1, -1);
	const code =
		'// Generated by tern native: the app\'s pages as native screens.\n' +
		"import { createNativeRouter } from '@ternkit/tern/native';\n" +
		"import * as manifest from '../generated/manifest.js';\n" +
		(routes ? "import { routes } from '../generated/native-routes.js';\n" : '') +
		(routes ? `createNativeRouter(manifest, { ${arg ? arg + ', ' : ''}routes });\n` : Object.keys(opts).length ? `createNativeRouter(manifest, ${JSON.stringify(opts)});\n` : 'createNativeRouter(manifest);\n');
	if (!fs.existsSync(file) || fs.readFileSync(file, 'utf8') !== code) fs.writeFileSync(file, code);
	return file;
}

/** A setting of tern.json's mobile section, or undefined. */
function mobileSetting(root: string, name: string): unknown {
	try {
		const file = JSON.parse(fs.readFileSync(path.join(root, 'tern.json'), 'utf8')) as { mobile?: Record<string, unknown> };
		return file.mobile?.[name];
	} catch {
		return undefined;
	}
}

/** A tab of tern.json's mobile.tabs. */
interface TabConfig {
	path: string;
	title: string;
	icon?: string;
}

/**
 * mobileTabs reads tern.json's mobile.tabs: the tab bar of an app with
 * pages, each tab a path, a title and an SF Symbol. Experimental.
 */
export function mobileTabs(root: string): TabConfig[] {
	let file: { mobile?: { tabs?: unknown } };
	try {
		file = JSON.parse(fs.readFileSync(path.join(root, 'tern.json'), 'utf8'));
	} catch {
		return [];
	}
	const tabs = file.mobile?.tabs;
	if (tabs == null) return [];
	if (!Array.isArray(tabs)) throw new Error('tern.json: mobile.tabs must be a list of { "path", "title", "icon" }');
	return tabs.map((t: Record<string, unknown>, i: number) => {
		if (typeof t?.path !== 'string' || !t.path.startsWith('/') || typeof t.title !== 'string') {
			throw new Error(`tern.json: mobile.tabs[${i}] needs a "path" that starts with / and a "title"`);
		}
		const tab: TabConfig = { path: t.path, title: t.title };
		if (typeof t.icon === 'string' && t.icon) tab.icon = t.icon;
		return tab;
	});
}

/** The directory of this module, where the native modules are. */
const here = path.dirname(fileURLToPath(import.meta.url));

/** The file of one of the native modules, .js when built, .ts in the sources. */
function own(name: string): string | null {
	for (const ext of ['.js', '.ts']) {
		const f = path.join(here, name + ext);
		if (fs.existsSync(f)) return f;
	}
	return null;
}

/**
 * nativeEach makes a native build's components use Svelte's client
 * runtime with Tern's {#each}, which renders a long list progressively
 * (see each.ts): it resolves svelte/internal/client, which compiled
 * components import, to the module that wraps it. Experimental.
 */
export function nativeEach(): PluginOption {
	const shim = own('each');
	return {
		name: 'tern-native-each',
		enforce: 'pre',
		resolveId(source, importer) {
			if (source !== 'svelte/internal/client' || !shim || !importer) return null;
			if (path.resolve(importer.split('?')[0]!) === shim) return null;
			return shim;
		},
	};
}

/**
 * NATIVE_CONDITION is the export condition a native build resolves, in
 * package.json "exports" and "imports": "tern-native". Stable.
 */
export const NATIVE_CONDITION = 'tern-native';

const scriptExt = /(\.svelte)?\.(ts|js|mts|mjs)$/;

/**
 * nativeVariant returns the native variant of a resolved module, if there
 * is one next to it: Card.native.svelte for Card.svelte (anywhere), and
 * for the app's own scripts (outside node_modules) crypto.native.ts or
 * crypto.native.js for crypto.ts or crypto.js, store.native.svelte.ts for
 * store.svelte.ts.
 */
export function nativeVariant(id: string): string | null {
	if (id.endsWith('.svelte')) {
		if (id.endsWith('.native.svelte')) return null;
		const variant = id.slice(0, -'.svelte'.length) + '.native.svelte';
		return fs.existsSync(variant) ? variant : null;
	}
	const m = scriptExt.exec(id);
	// Packages may ship React Native's .native.js files: only the app's
	// own modules have variants.
	if (!m || /[\\/]node_modules[\\/]/.test(id)) return null;
	const base = id.slice(0, -m[0].length);
	if (base.endsWith('.native')) return null;
	const svelte = m[1] ?? '';
	const exts = m[2] === 'ts' || m[2] === 'js' ? ['ts', 'js'] : m[2] === 'mts' ? ['mts', 'mjs'] : ['mjs', 'mts'];
	if (m[2] === 'js') exts.reverse();
	for (const ext of exts) {
		const variant = `${base}.native${svelte}.${ext}`;
		if (fs.existsSync(variant)) return variant;
	}
	return null;
}

/**
 * nativeModules makes a native build use Tern's native router, forms and
 * device APIs wherever the web's would be imported (by @ternkit/tern, its
 * UI components and the app), and a module's native variant where there
 * is one: Card.native.svelte instead of Card.svelte, crypto.native.ts
 * instead of crypto.ts (nativeVariant). Experimental.
 */
export function nativeModules(root: string): PluginOption {
	const swaps: [RegExp, string][] = [
		[/[\\/]runtime[\\/]router\.svelte\.(js|ts)$/, 'router.svelte'],
		[/[\\/]runtime[\\/]forms\.(js|ts)$/, 'forms'],
		// @ternkit/tern/device: its native version (native/device.ts).
		[/[\\/](?:src|dist)[\\/]device[\\/]index\.(js|ts)$/, 'device'],
	];
	return {
		name: 'tern-native-modules',
		enforce: 'pre',
		async resolveId(source, importer, opts) {
			if (source.startsWith('\0')) return null;
			// ./$forms sits next to ./$types, in .tern/types, written by tern gen.
			if (source === './$forms' && importer) {
				const dir = path.relative(root, path.dirname(importer.split('?')[0]!));
				if (!dir.startsWith('..')) return path.join(root, '.tern/types', dir, '$forms.js');
			}
			const r = await this.resolve(source, importer, { ...opts, skipSelf: true });
			if (!r || r.external) return r;
			const id = r.id.split('?')[0]!;
			for (const [re, name] of swaps) {
				if (re.test(id) && !(importer && importer.startsWith(here))) {
					const f = own(name);
					if (f) return f;
				}
			}
			const variant = nativeVariant(id);
			// A variant may import the module it replaces, to wrap it.
			if (variant && !(importer && path.resolve(importer.split('?')[0]!) === variant)) return { ...r, id: variant };
			return r;
		},
	};
}

function viteConfig(options: BuildNativeOptions, out: string, watch: boolean): InlineConfig {
	const root = path.resolve(options.root);
	return {
		root,
		logLevel: watch ? 'silent' : 'warn',
		configFile: false,
		plugins: [
			nativeEach(),
			nativeModules(root),
			svelte({
				configFile: false,
				preprocess: [nativeBind(), nativeCompat(), ...(options.preprocess ?? [])],
				compilerOptions: { experimental: { customRenderer: options.renderer ?? rendererPath() } },
			}),
			...(options.plugins ?? []),
		],
		resolve: {
			// production: esm-env's DEV is false at build time, so Svelte's
			// development code is left out, not compiled and skipped.
			// tern-native (NATIVE_CONDITION): a package's or the app's
			// own native entry points ("exports" and "imports").
			conditions: [NATIVE_CONDITION, 'svelte-custom-renderer', 'production'],
			dedupe: ['svelte'],
			// What the tern Vite plugin gives a Tern app's components.
			alias: {
				$lib: path.join(root, 'src/lib'),
				$routes: path.join(root, '.tern/generated/routes.js'),
				$api: path.join(root, '.tern/generated/api.js'),
			},
		},
		define: { 'process.env.NODE_ENV': JSON.stringify('production') },
		build: {
			outDir: out,
			emptyOutDir: true,
			minify: options.minify ?? false,
			target: 'es2022',
			cssCodeSplit: false,
			sourcemap: options.sourcemap ?? false,
			watch: watch ? {} : null,
			// One file: the pages' lazy imports are part of the bundle.
			rolldownOptions: { output: { codeSplitting: false } },
			lib: { entry: entryFile(options), formats: ['es'], fileName: () => 'app.js', cssFileName: 'app' },
		},
	};
}

// finish reads what Vite wrote: the bundle, its AST and the CSS.
function finish(options: BuildNativeOptions, out: string): BuildNativeResult {
	const root = path.resolve(options.root);
	const app = path.join(out, 'app.js');
	const code = fs.readFileSync(app, 'utf8');
	let ir = '';
	if (options.ir ?? true) {
		const ast = parse(code, { ecmaVersion: 'latest', sourceType: 'module' });
		ir = path.join(out, 'ir.json');
		const doc = { version: 1, svelte: '', entry: 'app.js', env: {}, fileUrls: {}, modules: [{ id: 'app.js', imports: {}, ast, code }] };
		fs.writeFileSync(ir, JSON.stringify(doc, (_k, v: unknown) => (typeof v === 'bigint' ? null : v)));
	}

	const cssFiles = fs.readdirSync(out).filter((f) => f.endsWith('.css'));
	if (cssFiles.length > 1) throw new Error(`buildNative: expected one CSS file in ${out}, got ${cssFiles.join(', ')}`);
	const css = cssFiles.length === 1 ? fs.readFileSync(path.join(out, cssFiles[0]!), 'utf8') : '';
	const result: BuildNativeResult = { app, ir, css };
	if (options.cssOut) {
		result.cssOut = path.resolve(root, options.cssOut);
		fs.mkdirSync(path.dirname(result.cssOut), { recursive: true });
		fs.writeFileSync(result.cssOut, css);
	}
	if (options.log ?? true) {
		const cssNote = result.cssOut ? `, ${path.relative(root, result.cssOut)} ${Buffer.byteLength(css)} B` : '';
		console.log(`${path.relative(root, app)} ${(code.length / 1024).toFixed(1)} KiB${cssNote}`);
	}
	return result;
}

/**
 * Builds the native bundle: the entry and its components, compiled for the
 * custom renderer with form bindings rewritten (nativeBind), and Svelte's
 * client runtime, resolved with the svelte-custom-renderer condition.
 * Writes
 *
 *   outDir/app.js    the bundle (one ES module, which exports nothing, so
 *                    it also runs as a script)
 *   outDir/ir.json   its AST, for Tern's JS→Go compiler
 *   cssOut           the scoped CSS, when set (custom renderers don't inject CSS)
 *
 * Experimental.
 */
export async function buildNative(options: BuildNativeOptions): Promise<BuildNativeResult> {
	const out = path.resolve(options.root, options.outDir ?? 'dist/native');
	await build(viteConfig(options, out, false));
	return finish(options, out);
}

/**
 * Builds the native bundle as buildNative does, then again whenever one of
 * its files changes, until close. tern native dev runs it: the dev host app
 * runs the bundle in a JavaScript engine and reloads it after each build.
 * Experimental.
 */
export async function watchNative(options: WatchNativeOptions): Promise<NativeWatcher> {
	const root = path.resolve(options.root);
	const out = path.resolve(root, options.outDir ?? 'dist/native');
	const watcher = (await build(viteConfig({ ir: false, ...options }, out, true))) as Rolldown.RolldownWatcher;
	let started = Date.now();
	watcher.on('event', (e) => {
		switch (e.code) {
			case 'BUNDLE_START':
				started = Date.now();
				options.onStart?.();
				break;
			case 'BUNDLE_END':
				void e.result.close();
				try {
					options.onBuild?.(finish({ ir: false, log: false, ...options }, out), Date.now() - started);
				} catch (err) {
					options.onError?.({ message: err instanceof Error ? err.message : String(err) });
				}
				break;
			case 'ERROR': {
				void e.result?.close();
				options.onError?.(buildError(root, e.error));
				break;
			}
		}
	});
	return { close: () => watcher.close() };
}

// buildError describes a Rollup or Svelte error.
function buildError(root: string, err: Rolldown.RollupError): NativeBuildError {
	const out: NativeBuildError = { message: err.message.replace(/\x1b\[[0-9;]*m/g, '') };
	const file = err.loc?.file ?? err.id;
	if (file) out.file = path.relative(root, file.split('?')[0]!);
	if (err.loc) {
		out.line = err.loc.line;
		out.column = err.loc.column + 1;
	}
	if (err.frame) out.frame = err.frame.replace(/\x1b\[[0-9;]*m/g, '');
	return out;
}
