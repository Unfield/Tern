import { svelte, type Options as SvelteOptions } from '@sveltejs/vite-plugin-svelte';
import type { IncomingMessage } from 'node:http';
import fs from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';
import { nativePlugin } from './native.js';
import { searchForWorkspaceRoot, type Plugin, type UserConfig, type ViteDevServer } from 'vite';
import { backdropFilterPlugin } from './cssfix.js';
import { goScanPlugin, goScriptPlugin, goScriptPreprocessor } from './goscript.js';
import { imagePlugin } from './image.js';

export interface TernOptions {
	/** Options passed to @sveltejs/vite-plugin-svelte. */
	svelte?: Partial<SvelteOptions>;
	/**
	 * Packages to bundle in their "browser" build for server rendering, for
	 * libraries whose default build needs Node APIs such as Buffer while the
	 * browser build is portable. nanoid is included by default.
	 */
	ssrBrowserBuilds?: string[];
}

/** Packages whose browser build works in the server renderer and whose default build needs Node. */
const BROWSER_BUILDS = ['nanoid'];

/** Paths shared with the Go code generator; keep in sync with internal/codegen. */
const CLIENT_ENTRY = '.tern/generated/client.js';
const SERVER_ENTRY = '.tern/generated/server.js';
const CLIENT_OUT = '.tern/output/client';
const SW_MODULE = '$service-worker';
const SERVER_OUT = '.tern/output/server';

/** The dev endpoint the Go app calls to server-render a page. */
const RENDER_PATH = '/__tern/render';
/** The dev endpoint the Go app calls to render an email or PDF template. */
const TEMPLATE_PATH = '/__tern/template';
// The CSS a page's components import, for tern dev to inline in the
// server-rendered page, so its first paint is styled.
const STYLES_PATH = '/__tern/dev/styles';

/**
 * The Vite plugin for Tern apps. It includes the Svelte plugin, so it is
 * the only plugin a Tern app needs:
 *
 * ```js
 * // vite.config.js
 * import { tern } from '@ternkit/tern/vite';
 * import { defineConfig } from 'vite';
 *
 * export default defineConfig({ plugins: [tern()] });
 * ```
 *
 * `vite build` builds the client; `vite build --ssr` builds the server
 * renderer that `tern build` embeds in the Go binary.
 */
export function tern(options: TernOptions = {}): Plugin[] {
	let root = process.cwd();
	let ssrBuild = false;
	const browserBuilds = new Set([...BROWSER_BUILDS, ...(options.ssrBrowserBuilds ?? [])]);

	const plugin: Plugin = {
		name: 'tern',
		config(config, env): UserConfig {
			root = path.resolve(config.root ?? process.cwd());
			const basePath = readBasePath(root);
			const shared: UserConfig = {
				appType: 'custom',
				base: basePath + '/',
				resolve: {
					alias: {
						$lib: path.join(root, 'src/lib'),
						$routes: path.join(root, '.tern/generated/routes.js'),
						$api: path.join(root, '.tern/generated/api.js')
					}
				}
			};

			if (process.env.TERN_SW_BUILD === '1') {
				const source = ['src/service-worker.ts', 'src/service-worker.js'].map((f) => path.join(root, f)).find((f) => fs.existsSync(f));
				if (!source) throw new Error('tern: no src/service-worker.ts to build');
				return {
					...shared,
					publicDir: false,
					build: {
						outDir: CLIENT_OUT,
						emptyOutDir: false,
						manifest: false,
						minify: true,
						target: 'es2022',
						rolldownOptions: {
							input: source,
							output: { format: 'iife', entryFileNames: 'service-worker.js', banner: '"use strict";' }
						}
					}
				};
			}

			if (env.isSsrBuild) {
				ssrBuild = true;
				return {
					...shared,
					publicDir: false,
					build: {
						ssr: true,
						outDir: SERVER_OUT,
						emptyOutDir: true,
						minify: true,
						target: 'es2023',
						rolldownOptions: {
							input: path.join(root, SERVER_ENTRY),
							// Strict, like the modules it is built from: the minifier's output
							// assumes it, and in sloppy mode a renamed block-level function can
							// shadow a variable (Annex B), which made bindings loop forever.
							output: { format: 'iife', name: '__tern_server', entryFileNames: 'server.js', banner: '"use strict";' }
						}
					},
					// One self-contained file: the renderer runs in an embedded engine
					// without a module loader or Node built-ins. Without the "node"
					// condition, libraries resolve to their portable builds instead of
					// ones that use Buffer or node:crypto.
					ssr: { noExternal: true, resolve: { conditions: ['module', 'development|production'] } },
					// Libraries often read process.env.NODE_ENV; the engine has no
					// process object, so replace it at build time.
					define: { 'process.env.NODE_ENV': JSON.stringify('production') }
				};
			}

			const vitePort = Number(process.env.TERN_VITE_PORT) || undefined;
			const appPort = Number(process.env.TERN_APP_PORT) || undefined;
			return {
				...shared,
				publicDir: 'static',
				build: {
					outDir: CLIENT_OUT,
					emptyOutDir: true,
					manifest: true,
					assetsDir: '_app/immutable',
					rolldownOptions: { input: path.join(root, CLIENT_ENTRY) }
				},
				server: {
					// Bind to IPv4 explicitly: the Go app proxies to 127.0.0.1, and
					// Node may resolve "localhost" to ::1 only.
					host: vitePort ? '127.0.0.1' : undefined,
					port: vitePort,
					strictPort: vitePort !== undefined,
					// The browser talks to the Go app, which proxies HMR to Vite.
					ws: appPort ? { clientPort: appPort } : undefined,
					// The app, and the workspace it is in: in a pnpm or npm
					// workspace, dependencies (and their fonts and images) live in
					// the workspace's node_modules, outside the app.
					fs: { allow: [root, searchForWorkspaceRoot(root)] }
				},
				optimizeDeps: {
					entries: [CLIENT_ENTRY, 'src/**/*.svelte'],
					exclude: ['@ternkit/tern'],
					rolldownOptions: { plugins: [goScanPlugin()] }
				}
			};
		},
		resolveId(id, importer) {
			if (id === SW_MODULE) return '\0' + SW_MODULE;
			// ./$forms sits next to ./$types, in .tern/types, written by tern gen.
			if (id === './$forms' && importer) {
				const dir = path.relative(root, path.dirname(importer.split('?')[0]!));
				if (!dir.startsWith('..')) return path.join(root, '.tern/types', dir, '$forms.js');
			}
			return undefined;
		},
		load(id) {
			if (id !== '\0' + SW_MODULE) return undefined;
			return serviceWorkerModule(root, readBasePath(root));
		},
		configureServer(server) {
			server.middlewares.use(TEMPLATE_PATH, (req, res) => {
				void templateInDev(server, req).then(
					(body) => {
						res.setHeader('Content-Type', 'application/json');
						res.end(body);
					},
					(err: unknown) => {
						const e = err instanceof Error ? err : new Error(String(err));
						server.ssrFixStacktrace(e);
						res.statusCode = 500;
						res.end(e.stack ?? e.message);
					}
				);
			});
			server.middlewares.use(STYLES_PATH, (req, res) => {
				void stylesInDev(server, req.url ?? '').then(
					(css) => {
						res.setHeader('Content-Type', 'text/css; charset=utf-8');
						res.setHeader('Cache-Control', 'no-store');
						res.end(css);
					},
					(err: unknown) => {
						const e = err instanceof Error ? err : new Error(String(err));
						res.statusCode = 500;
						res.setHeader('Content-Type', 'text/plain; charset=utf-8');
						res.end(e.stack ?? e.message);
					}
				);
			});
			server.middlewares.use(RENDER_PATH, (req, res) => {
				void renderInDev(server, req).then(
					(body) => {
						res.setHeader('Content-Type', 'application/json');
						res.end(body);
					},
					(err: unknown) => {
						const e = err instanceof Error ? err : new Error(String(err));
						server.ssrFixStacktrace(e);
						res.statusCode = 500;
						res.setHeader('Content-Type', 'text/plain; charset=utf-8');
						res.end(e.stack ?? e.message);
					}
				);
			});
		}
	};

	async function renderInDev(server: ViteDevServer, req: IncomingMessage): Promise<string> {
		if (req.method !== 'POST') throw new Error('POST required');
		const chunks: Buffer[] = [];
		for await (const chunk of req) chunks.push(chunk as Buffer);
		const { payload, href } = JSON.parse(Buffer.concat(chunks).toString('utf8')) as { payload: string; href: string };
		const mod = (await server.ssrLoadModule(path.join(root, SERVER_ENTRY))) as {
			render: (payload: string, href: string) => string;
		};
		return mod.render(payload, href);
	}

	/**
	 * The CSS the given components import, directly or through other
	 * modules, as the browser will load it: stylesheets and Svelte
	 * components' styles, in import order. It walks the client's module
	 * graph, transforming modules the browser hasn't asked for yet, so it
	 * works on the first load too.
	 */
	async function stylesInDev(server: ViteDevServer, url: string): Promise<string> {
		const components = new URL(url, 'http://localhost').searchParams.getAll('c');
		const client = server.environments.client;
		const seen = new Set<string>();
		const out: string[] = [];
		const failed: string[] = [];
		const isCSS = (id: string) => /\.(css|scss|sass|less|styl|stylus|pcss|postcss|sss)(\?|$)/.test(id) || /[?&]type=style\b/.test(id);
		// Vite knows a stylesheet by its URL ending in .css, so the flag
		// goes first in the query: /x.svelte?direct&svelte&type=style&lang.css.
		const withQuery = (u: string, q: string) => {
			const i = u.indexOf('?');
			return i < 0 ? u + '?' + q : u.slice(0, i + 1) + q + '&' + u.slice(i + 1);
		};
		type Node = { url: string; transformResult: unknown; importedModules: Set<Node> };
		const visit = async (mod: Node) => {
			// The ?direct forms this function requests join the graph too:
			// skip them, or each would be read again.
			if (seen.has(mod.url) || seen.size > 5000 || /[?&](direct|inline)\b/.test(mod.url)) return;
			seen.add(mod.url);
			try {
				if (isCSS(mod.url)) {
					const res = await client.transformRequest(withQuery(mod.url, 'direct'));
					if (res?.code) out.push(res.code);
					return;
				}
				// Dependencies Vite bundled ahead have no stylesheets of the
				// app's. Svelte libraries, @ternkit/tern/ui among them, aren't
				// bundled ahead and import their components' styles, so the
				// rest of node_modules is walked.
				if (mod.url.includes('/node_modules/.vite/')) return;
				if (!mod.transformResult) await client.transformRequest(mod.url);
			} catch (err) {
				// The browser will report it; the page is styled when it loads.
				failed.push(mod.url + ': ' + (err instanceof Error ? err.message.split('\n')[0] : String(err)));
				return;
			}
			// A copy: transforming adds to the graph while it is walked.
			for (const dep of [...mod.importedModules]) await visit(dep);
		};
		for (const c of components) {
			const file = path.join(root, c);
			if (!file.startsWith(root + path.sep) || !fs.existsSync(file)) continue;
			await client.transformRequest('/' + c.split(path.sep).join('/'));
			for (const mod of client.moduleGraph.getModulesByFile(file) ?? []) await visit(mod as unknown as Node);
		}
		if (failed.length && process.env.TERN_DEBUG_STYLES) console.warn('tern: styles not collected:\n' + failed.join('\n'));
		return out.join('\n');
	}

	async function templateInDev(server: ViteDevServer, req: IncomingMessage): Promise<string> {
		if (req.method !== 'POST') throw new Error('POST required');
		const chunks: Buffer[] = [];
		for await (const chunk of req) chunks.push(chunk as Buffer);
		const { kind, name, props } = JSON.parse(Buffer.concat(chunks).toString('utf8')) as { kind: 'email' | 'pdf'; name: string; props: string };
		const mod = (await server.ssrLoadModule(path.join(root, SERVER_ENTRY))) as {
			renderEmail?: (name: string, props: string) => string;
			renderPDF?: (name: string, props: string) => string;
		};
		const fn = kind === 'pdf' ? mod.renderPDF : mod.renderEmail;
		const dir = kind === 'pdf' ? 'src/pdfs' : 'src/emails';
		if (!fn) return JSON.stringify(name === '' ? {} : { title: '', html: '', error: `the app has no ${dir}` });
		return fn(name, props);
	}

	// Runs before Vite's own resolver, which would pick the default build.
	const browserBuildsPlugin: Plugin = {
		name: 'tern:ssr-browser-builds',
		enforce: 'pre',
		resolveId(id, importer) {
			if (!ssrBuild || !browserBuilds.has(id)) return undefined;
			return browserBuild(id, importer ?? path.join(root, 'package.json'));
		}
	};

	// Email and PDF templates carry their styles in the HTML: mail clients
	// can't load the app's stylesheets, and PDFs are laid out from the HTML.
	const userDynamic = options.svelte?.dynamicCompileOptions;
	const userPreprocess = options.svelte?.preprocess;
	const svelteOptions: Partial<SvelteOptions> = {
		...options.svelte,
		// <script lang="go"> runs before the user's preprocessors.
		preprocess: [goScriptPreprocessor(() => root), ...(Array.isArray(userPreprocess) ? userPreprocess : userPreprocess ? [userPreprocess] : [])],
		dynamicCompileOptions: async (args) => {
			const user = (await userDynamic?.(args)) ?? undefined;
			const file = args.filename.split(path.sep).join('/');
			if (file.includes('/src/emails/') || file.includes('/src/pdfs/')) {
				return { ...user, css: 'injected' };
			}
			return user;
		}
	};

	return [browserBuildsPlugin, backdropFilterPlugin(), imagePlugin(), goScriptPlugin(() => root), ...svelte(svelteOptions), plugin, nativePlugin(() => root, SERVER_ENTRY)];
}

/** The $service-worker module: what this build produced, for caching. */
function serviceWorkerModule(root: string, base: string): string {
	const out = path.join(root, CLIENT_OUT);
	const build: string[] = [];
	try {
		const manifest = JSON.parse(fs.readFileSync(path.join(out, '.vite/manifest.json'), 'utf8')) as Record<string, { file: string; css?: string[]; assets?: string[] }>;
		const seen = new Set<string>();
		for (const chunk of Object.values(manifest)) {
			for (const f of [chunk.file, ...(chunk.css ?? []), ...(chunk.assets ?? [])]) {
				if (!seen.has(f)) {
					seen.add(f);
					build.push(`${base}/${f}`);
				}
			}
		}
	} catch {
		// Development: nothing is built yet.
	}
	const files = walk(path.join(root, 'static')).map((f) => `${base}/${f}`);
	const prerendered = walk(out)
		.filter((f) => f === 'index.html' || f.endsWith('/index.html'))
		.map((f) => `${base}/${f.replace(/\/?index\.html$/, '')}` || '/');
	const version = Date.now().toString(36);
	return [
		`export const base = ${JSON.stringify(base)};`,
		`export const build = ${JSON.stringify(build.sort())};`,
		`export const files = ${JSON.stringify(files.sort())};`,
		`export const prerendered = ${JSON.stringify(prerendered.sort())};`,
		`export const version = ${JSON.stringify(version)};`
	].join('\n');
}

/** The file a package's "browser" export points to, or undefined to resolve normally. */
function browserBuild(pkg: string, importer: string): string | undefined {
	try {
		const require = createRequire(importer);
		const manifestPath = require.resolve(`${pkg}/package.json`);
		const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8')) as { exports?: unknown; browser?: unknown };
		const dot = (manifest.exports as Record<string, unknown> | undefined)?.['.'];
		let target = typeof dot === 'object' && dot !== null ? (dot as Record<string, unknown>).browser : undefined;
		if (typeof target === 'object' && target !== null) target = (target as Record<string, unknown>).default ?? (target as Record<string, unknown>).import;
		if (typeof target !== 'string' && typeof manifest.browser === 'string') target = manifest.browser;
		return typeof target === 'string' ? path.join(path.dirname(manifestPath), target) : undefined;
	} catch {
		return undefined;
	}
}

/** Lists files below dir, relative to it, with forward slashes. */
function walk(dir: string, prefix = ''): string[] {
	let entries: fs.Dirent[];
	try {
		entries = fs.readdirSync(dir, { withFileTypes: true });
	} catch {
		return [];
	}
	return entries.flatMap((e) => {
		if (e.name.startsWith('.') || e.name.endsWith('.gz')) return [];
		const rel = prefix ? `${prefix}/${e.name}` : e.name;
		return e.isDirectory() ? walk(path.join(dir, e.name), rel) : [rel];
	});
}

/** Reads basePath from tern.json; the Go side validates it. */
function readBasePath(root: string): string {
	try {
		const config = JSON.parse(fs.readFileSync(path.join(root, 'tern.json'), 'utf8')) as { basePath?: string };
		return config.basePath ?? '';
	} catch {
		return '';
	}
}

export default tern;
