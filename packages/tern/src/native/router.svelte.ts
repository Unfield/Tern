// Experimental: Tern Native's router.
//
// The native counterpart of the web client router (runtime/router.svelte.ts):
// same exports, so that `goto`, `invalidate`, `applyAction` and the like
// from @ternkit/tern work in a native app. The native build swaps this
// module in for the web router (see build.ts).
//
// A native app is a stack of screens, which the host shows in a
// UINavigationController. Each screen is one page of the app's route tree
// (src/routes), with its layouts, mounted on a root of its own. Pages get
// their data as they do on the web, from the server's __data.json, and
// post forms to its actions. Navigating to another path pushes a screen;
// to the same path with another query (a filter), or with replaceState,
// it renders in place; to a path that is lower in the stack, it pops back
// to it. The host's back button and swipe pop.
//
// With tabs (tern.json's mobile.tabs, which the native build passes to
// createNativeRouter), the app is a tab bar with a stack for each tab.
// A tab's first page opens when the tab is first shown. A link to
// another tab's page that isn't in the current stack shows that tab.
//
// A link with data-native-presentation="sheet" or "fullscreen" (or goto
// with { presentation }) presents its page over the one shown, in a stack
// of its own: navigation inside it pushes there. Going back from its first
// screen, swiping a sheet down, or navigating to a page of a stack below
// closes it and returns there.
//
// A page that needs no server (no load, actions or Access rule of its
// own or its layouts', as tern gen's native-routes.js says) renders on
// the device, with no request: offline, and in an app without a server.
//
// Page data comes through the host's page cache (pages.ts): when the
// server can't be reached, a page gets the data it had last, marked as
// stale (page.stale), and a banner says so. The router loads it again
// when the phone is back online, every half minute while it is shown,
// and when the screen is shown again.
import { mount, unmount, tick, type Component } from 'svelte';
// Svelte's client runtime as the native build has it (each.ts; a
// .svelte.ts module may not import svelte/internal itself): its
// active_effect, the effect running, tells which screen reads page.
import * as client from './each.js';
import DefaultError from '../runtime/DefaultError.svelte';
import Passthrough from '../runtime/Passthrough.svelte';
import NativeScreen from './Screen.svelte';
import { setBase } from '../runtime/base.js';
import { fileTexts, openFile } from './webapis.js';
import { configureI18n, deviceLocale, useLocale } from '../runtime/i18n.svelte.js';
import { runAfter, runBefore, runOn } from '../runtime/navigation.js';
import { plan } from '../runtime/select.js';
import { applyPayloadToPage, PageState, setNavigating, setPageSource } from '../runtime/state.svelte.js';
import type { ActionResult, ClientManifest, GotoOptions, Navigation, NavigationTarget, NavigationType, Payload } from '../runtime/types.js';
import renderer, { record, screenRoot, setDefaultActions, type NativeNode } from './renderer.js';
import { baseURL, resolve, setHere, setHistory } from './web.js';
import { postForm } from './forms.js';
import { isUnreachable, loadPage } from './pages.js';
import { linkTab } from './links.js';
import { matchRoute, type NativeRoute } from './match.js';

const MAX_REDIRECTS = 20;
/** How long a preloadData result waits for the navigation that uses it, as on the web. */
const PRELOAD_TTL = 10_000;
/** How often a screen with stale data tries the server again. */
const RETRY_STALE = 30_000;

/** One screen of the stack. */
interface Screen {
	id: number;
	root: NativeNode;
	props: { components: Component<any>[]; data: Record<string, unknown>[]; form: unknown; cached: number | null; banner: boolean; register: () => void };
	/** What page is for this screen's components: its own URL, params, data and status. */
	page: PageState;
	inst: ReturnType<typeof mount> | null;
	url: URL;
	payload: Payload;
	data: Record<string, unknown>[];
	state: Record<string, unknown>;
	/** history.state: state, or what history.pushState or replaceState gave. */
	hist: unknown;
	/**
	 * The entries history.pushState added on this screen before the one it
	 * shows, oldest first: history.back() goes back through them before it
	 * pops the screen.
	 */
	shallow: { url: URL; hist: unknown }[];
	/** An action ran since it was rendered: load it again when it's on top. */
	stale: boolean;
}

/** A tab of the tab bar: its first page, its title and its SF Symbol. Experimental. */
export interface NativeTab {
	path: string;
	title: string;
	icon?: string;
}

let manifest: ClientManifest | null = null;
/** Every route in matching order (native-routes.js), or null: then every page asks the server. */
let routeTable: NativeRoute[] | null = null;
let tabs: NativeTab[] = [];
/**
 * The stacks of screens, one for each tab (one without tabs), then the
 * presented ones; and the tab shown.
 */
let stacks: Screen[][] = [[]];
let active = 0;
/** A presented stack's style. */
type Presentation = 'sheet' | 'fullscreen';
/** The stacks presented over the tab shown, bottom first. */
let modals: { stack: Screen[]; style: Presentation }[] = [];
let nextScreen = 1;
let token = 0;
/** Whether a screen with cached data says so (tern.json's mobile.offlineBanner). */
let banner = true;
/** preloadData's results, by path and query, for the next navigation there. */
const preloads = new Map<string, { at: number; promise: Promise<Payload> }>();
let retry: ReturnType<typeof setTimeout> | null = null;

/** The stack shown: the top presented one, else the tab's. */
function cur(): Screen[] {
	return modals.length ? modals[modals.length - 1]!.stack : stacks[active]!;
}

/** A presentation style, or undefined for anything else. */
function presentation(v: unknown): Presentation | undefined {
	return v === 'sheet' || v === 'fullscreen' ? v : undefined;
}

/** Presents a new, empty stack over the one shown. */
function present(style: Presentation): void {
	const stack: Screen[] = [];
	stacks.push(stack);
	modals.push({ stack, style });
	record([25, stacks.length - 1, style]);
}

/** Closes the presented stacks above the first depth, top first, with their screens. */
function dismissTo(depth: number): void {
	if (modals.length <= depth) return;
	while (modals.length > depth) {
		const m = modals.pop()!;
		for (const s of [...m.stack].reverse()) close(s);
		m.stack.length = 0;
		const i = stacks.indexOf(m.stack);
		stacks.splice(i, 1);
		record([26, i]);
	}
	const t = top();
	if (t) reflect(t);
}

/** An effect of Svelte's, as far as the router looks at one. */
interface Effect {
	parent: Effect | null;
}

/** The effect running, or null (a live binding of Svelte's runtime). */
function running(): Effect | null {
	return (client as unknown as { active_effect: Effect | null }).active_effect;
}

/** The screens by the effect of their root component (see Screen.svelte's register). */
const owners = new WeakMap<object, Screen>();

/**
 * The screen whose components run the code that reads page now: the one
 * whose root's effect is an ancestor of the effect running, else (an
 * event handler, a timer) the screen on top.
 */
function pageFor(): PageState | null {
	for (let e = running(); e; e = e.parent) {
		const s = owners.get(e);
		if (s) return s.page;
	}
	return top()?.page ?? null;
}

/** The screen on top of the stack shown, or undefined. */
function top(): Screen | undefined {
	const stack = cur();
	return stack[stack.length - 1];
}

/** The stack s is in, or undefined. */
function stackOf(s: Screen): Screen[] | undefined {
	return stacks.find((st) => st.includes(s));
}

/** Options for createNativeRouter. Experimental. */
export interface NativeRouterOptions {
	/** The first page, a path. Default: /. */
	start?: string;
	/** A tab bar's tabs, each a stack of screens. */
	tabs?: NativeTab[];
	/** Whether a screen that shows cached data says so in a banner. Default: true. */
	offlineBanner?: boolean;
	/** Every route in matching order, from native-routes.js: pages without a server render on the device. */
	routes?: NativeRoute[];
}

/**
 * Starts the router on the app's route tree, the manifest tern gen writes
 * (.tern/generated/manifest.js). The native build's default entry calls
 * it when the app has no src/native.js. Experimental.
 */
export function startRouter(m: ClientManifest, tabList: NativeTab[] = [], opts: { offlineBanner?: boolean; routes?: NativeRoute[] } = {}): void {
	manifest = m;
	setPageSource(pageFor);
	routeTable = Array.isArray(opts.routes) ? opts.routes : null;
	banner = opts.offlineBanner !== false;
	// Back online: a screen with stale data loads again.
	(globalThis as { addEventListener?: (type: string, fn: () => void) => void }).addEventListener?.('online', () => {
		if (showsStale()) void invalidateAll();
	});
	tabs = tabList.filter((t) => t && typeof t.path === 'string');
	stacks = tabs.length ? tabs.map(() => []) : [[]];
	modals = [];
	active = 0;
	setBase(m.base ?? '');
	configureI18n(m.i18n ?? null);
	setDefaultActions({
		link(a) {
			const href = String(a.attrs.href ?? '');
			const target = String(a.attrs.target ?? '');
			if (!href || href.startsWith('#')) return;
			const url = new URL(href, here());
			if (a.attrs.download != null && (inApp(url) || url.protocol === 'file:' || url.protocol === 'data:')) {
				// A download: the app fetches it (with its cookies) and the
				// system previews it, as openFile does.
				const name = String(a.attrs.download ?? '');
				openFile(url.href, name ? { name } : {}).catch((e: unknown) => console.error(`<a download>: ${e instanceof Error ? e.message : String(e)}`));
				return;
			}
			if (!inApp(url) || (target && target !== '_self') || a.attrs.download != null || String(a.attrs.rel ?? '').split(/\s+/).includes('external')) {
				openExternal(url);
				return;
			}
			const replace = a.closest('[data-tern-replacestate]') !== null;
			const pres = presentation(a.attrs['data-native-presentation']);
			void navigate(url, { replaceState: replace, presentation: pres }, 'link', 0);
		},
		press(a) {
			// A finger is down on a link: its data loads while the tap
			// finishes, as on the web (data-tern-preload="off" stops it).
			const href = String(a.attrs.href ?? '');
			if (!href || href.startsWith('#') || a.closest('[data-tern-preload="off"]')) return;
			const url = new URL(href, here());
			const t = top();
			if (!inApp(url) || (t && t.url.pathname === url.pathname && t.url.search === url.search)) return;
			const target = String(a.attrs.target ?? '');
			if ((target && target !== '_self') || a.attrs.download != null || String(a.attrs.rel ?? '').split(/\s+/).includes('external')) return;
			void preloadData(url);
		},
		submit(form, submitter) {
			void postForm(form, submitter);
		}
	});
}

/**
 * Opens the first screen at path, or, after a reload in tern native dev,
 * the screens the app had (stack). Experimental.
 */
export function open(start: string, stackURLs?: string[], tabStacks?: (string[] | null)[], tab = 0): Promise<void> {
	opening = openFirst(start, stackURLs, tabStacks, tab);
	return opening;
}

async function openFirst(start: string, stackURLs?: string[], tabStacks?: (string[] | null)[], tab = 0): Promise<void> {
	if (!tabs.length) {
		await openStack(stackURLs?.length ? stackURLs : [start]);
		return;
	}
	record([16, 0, JSON.stringify(tabs)]);
	if (!tabStacks?.some((s) => s?.length)) {
		await openStack([tabs[0]!.path]);
		return;
	}
	// After a reload: every tab that was open, then the one shown.
	for (const [i, urls] of tabStacks.entries()) {
		if (i >= tabs.length || !urls?.length) continue;
		active = i;
		await openStack(urls);
	}
	active = Math.min(Math.max(tab, 0), tabs.length - 1);
	record([18, active]);
	if (top()) reflect(top()!);
	else await openStack([tabs[active]!.path]);
}

/** The opening of the first screens, which a deep link waits for. */
let opening: Promise<void> | null = null;

/**
 * Opens a deep link's path (links.ts's linkTab picks the tab): in its
 * tab, on that tab's first page, which shows; on the tab shown when no
 * tab's path is a prefix of it, pushed as goto does. Experimental.
 */
export async function openLink(path: string): Promise<void> {
	if (opening) await opening.catch(() => {});
	const url = new URL(path, origin());
	// A link opens in the app's stacks: what was presented closes.
	if (inApp(url)) dismissTo(0);
	const i = tabs.length ? linkTab(tabs.map((t) => t.path), url) : -1;
	if (i < 0 || !inApp(url)) return goto(url);
	if (i !== active) {
		active = i;
		record([18, active]);
	}
	if (!top()) {
		await openStack(isTab(tabs[i]!, url) ? [url.href] : [tabs[i]!.path, url.href]);
		return;
	}
	popTo(cur()[0]!);
	if (isTab(tabs[i]!, url)) {
		if (top()!.url.href !== url.href) await navigate(url, { replaceState: true }, 'goto', 0);
		return;
	}
	await navigate(url, { push: true }, 'goto', 0);
}

/** Opens the screens at urls on the stack shown, bottom first. */
async function openStack(urls: string[]): Promise<void> {
	for (const [i, u] of urls.entries()) {
		await navigate(new URL(u, origin()), i === 0 ? { replaceState: true } : { push: true }, i === 0 ? 'enter' : 'goto', 0);
	}
}

/** Whether url is tab t's page: its path, and its query if it has one. */
function isTab(t: NativeTab, url: URL): boolean {
	const u = new URL(t.path, origin());
	return u.pathname === url.pathname && (!u.search || u.search === url.search);
}

/**
 * The user chose tab i (the host's tab bar). Its first page opens the
 * first time; a stack that an action made stale loads again. Experimental.
 */
export async function selectTab(i: number): Promise<void> {
	if (i < 0 || i >= tabs.length) return;
	dismissTo(0);
	active = i;
	const t = top();
	if (!t) {
		await openStack([tabs[i]!.path]);
		return;
	}
	reflect(t);
	if (!t.stale) return;
	// A first page that was redirected (to sign in) goes to the tab's page again.
	if (cur().length === 1 && !isTab(tabs[i]!, t.url)) {
		await navigate(new URL(tabs[i]!.path, origin()), { replaceState: true }, 'goto', 0);
		return;
	}
	await invalidateAll();
}

/** The server's origin and base, where pages live. */
function origin(): string {
	return baseURL() || 'http://localhost/';
}

/** The URL of the page on top. */
function here(): string {
	return top()?.url.href ?? origin();
}

function inApp(url: URL): boolean {
	const o = new URL(origin());
	if (url.origin !== o.origin) return false;
	const base = manifest?.base ?? '';
	return !base || url.pathname === base || url.pathname.startsWith(base + '/');
}

/** Opens a URL that isn't the app's in the system's browser. */
function openExternal(url: URL): void {
	record([15, 0, url.href]);
}

/** Navigates to href, which may be relative to the page on top. */
export async function goto(href: string | URL, opts: GotoOptions = {}): Promise<void> {
	const url = new URL(href, here());
	if (!inApp(url)) {
		openExternal(url);
		return;
	}
	await navigate(url, opts, 'goto', 0);
}

/** Reruns the loads of the page on top that depend on key; on native, all of its loads. */
export function invalidate(_key: string): Promise<void> {
	return invalidateAll();
}

/** Reruns every load of the page on top. The screens below load again when they're back on top. */
export function invalidateAll(): Promise<void> {
	const t = top();
	markStale(t);
	if (!t) return Promise.resolve();
	return navigate(t.url, { replaceState: true, noScroll: true, keepFocus: true, state: t.state, reload: true }, 'goto', 0);
}

/** Loads a page's data; a navigation there in the next 10 seconds uses it. */
export function preloadData(href: string | URL): Promise<Payload | null> {
	const url = new URL(href, here());
	const key = url.pathname + url.search;
	const hit = preloads.get(key);
	if (hit && Date.now() - hit.at < PRELOAD_TTL) return hit.promise;
	const promise = fetchPayload(url);
	preloads.set(key, { at: Date.now(), promise });
	return promise;
}

/** The preloaded data for url, if it is recent and not an error; used once. */
function takePreload(url: URL): Promise<Payload> | null {
	const key = url.pathname + url.search;
	const hit = preloads.get(key);
	preloads.delete(key);
	if (!hit || Date.now() - hit.at >= PRELOAD_TTL) return null;
	return hit.promise.then((p) => (p.type === 'error' ? fetchPayload(url) : p));
}

/** Whether the screen on top shows stale data, or couldn't reach the server. */
function showsStale(): boolean {
	const t = top();
	return !!t && (t.payload.cached != null || isUnreachable(t.payload));
}

/** Tries the server again later while the screen on top shows stale data. */
function retryStale(): void {
	if (retry != null || !showsStale()) return;
	retry = setTimeout(() => {
		retry = null;
		if (showsStale()) void invalidateAll();
	}, RETRY_STALE);
}

/** Applies a form action's result to the page on top, as use:enhance does. */
export async function applyAction(result: ActionResult): Promise<void> {
	const t = top();
	switch (result.type) {
		case 'success':
		case 'failure':
			if (!t) return;
			t.page.status = result.status;
			t.page.form = result.data ?? null;
			t.props.form = result.data ?? null;
			return;
		case 'redirect':
			await navigate(new URL(result.location, here()), { invalidateAll: true, fromAction: true }, 'goto', 0);
			return;
		case 'error':
			if (!t) return;
			await show(t, { type: 'error', route: t.page.route.id ?? undefined, params: t.page.params, status: result.status, error: result.error, nodes: t.payload.nodes, failed: 0 }, t.url, t.state);
	}
}

/** Unused on native: the app starts with startRouter and open. */
export async function start(): Promise<void> {
	throw new Error('Tern Native: start() is the web router; native apps start with startRouter');
}

/** Whether the app has a server (mobile.server, or the host's -TernServer). */
function hasServer(): boolean {
	return baseURL() !== '';
}

/**
 * The payload of a page that renders on the device, without its server:
 * its route matched and needs no server. Null when the server has to
 * answer. Without a server, a path no route matches is a 404, and a page
 * that needs the server an error.
 */
function localPayload(url: URL): Payload | null {
	if (!routeTable || !manifest) return null;
	const base = manifest.base ?? '';
	const path = url.pathname.slice(base.length) || '/';
	const m = matchRoute(routeTable, path);
	const server = hasServer();
	if (!m) return server ? null : { type: 'error', status: 404, error: { message: 'Not Found' } };
	if (server && (m.server || m.unsure)) return null;
	if (m.server) return { type: 'error', status: 503, error: { message: "This page needs the app's server, and the app has none (mobile.server)" } };
	const route = manifest.routes[m.id];
	if (!route) return { type: 'error', status: 404, error: { message: 'Not a page' } };
	const langs = (globalThis as { navigator?: { languages?: readonly string[] } }).navigator?.languages ?? [];
	return { type: 'data', status: 200, route: m.id, params: m.params, nodes: [...route.layouts.map(() => null), null], locale: deviceLocale(langs) };
}

/**
 * Fetches a page's data from the server, or from the page cache when it
 * can't be reached; a page without a server renders without either.
 */
function fetchPayload(url: URL): Promise<Payload> {
	const local = localPayload(url);
	if (local) return Promise.resolve(local);
	const path = url.pathname.replace(/\/$/, '');
	return loadPage(`${url.origin}${path}/__data.json${url.search}`);
}

interface NavigateOptions extends GotoOptions {
	/** Push a screen even for the same path (a reload's stack). */
	push?: boolean;
	/** A form action's redirect: pop back to the page, or replace the top. */
	fromAction?: boolean;
	/** invalidateAll: no navigation events, no navigating state. */
	reload?: boolean;
}

/** Marks every screen but keep stale: it loads again when it's shown. */
function markStale(keep: Screen | undefined): void {
	for (const st of stacks) for (const s of st) if (s !== keep) s.stale = true;
	preloads.clear();
}

function target(url: URL, p?: Payload): NavigationTarget {
	return { url, params: p?.params ?? null, route: { id: p?.route ?? null } };
}

function current(): NavigationTarget | null {
	const t = top();
	return t ? target(t.url, t.payload) : null;
}

async function navigate(url: URL, opts: NavigateOptions, type: NavigationType, redirects: number): Promise<void> {
	const id = ++token;
	const nav: Navigation = { from: current(), to: target(url), type };
	if (!opts.reload && type !== 'enter' && !runBefore(nav, false)) return;
	if (!opts.reload) setNavigating(nav);
	try {
		const payload = await ((!opts.reload && takePreload(url)) || fetchPayload(url));
		if (id !== token && !opts.push) return;
		// Trying again found the same cached data: nothing to render.
		const shown = top();
		if (opts.reload && payload.cached != null && shown && shown.url.href === url.href && shown.payload.cached === payload.cached) {
			shown.stale = true;
			retryStale();
			return;
		}
		if (payload?.type === 'redirect' && payload.location) {
			const next = new URL(payload.location, url);
			if (redirects >= MAX_REDIRECTS || !inApp(next)) {
				openExternal(next);
				return;
			}
			// A redirect takes the place of the page it came from.
			return navigate(next, { ...opts, replaceState: opts.push ? false : true, reload: false }, type, redirects + 1);
		}
		nav.to = target(url, payload ?? undefined);
		let finish!: () => void;
		const complete = new Promise<void>((r) => (finish = r));
		const cleanups = opts.reload ? [] : await runOn(nav, complete);

		let t = top();
		let screen: Screen | undefined;
		const same = (s: Screen) => s.url.pathname === url.pathname && s.url.search === url.search;
		const pres = presentation(opts.presentation);
		if (pres && t && !opts.reload && type !== 'enter') {
			// A sheet or full-screen modal: a stack of its own, over the
			// one shown, whose first screen is the page.
			present(pres);
			t = undefined;
		} else if (modals.length && t && !opts.push && !opts.reload && !cur().some(same)) {
			// A page of a stack below: what was presented over it closes,
			// and the navigation goes on there.
			for (let level = modals.length - 1; level >= 0; level--) {
				const below = level === 0 ? stacks[active]! : modals[level - 1]!.stack;
				if (below.some(same)) {
					dismissTo(level);
					t = top();
					break;
				}
			}
		}
		// A link to another tab's page shows that tab, popped to its
		// first screen; so does an action's redirect to a tab's page (after
		// signing in), to its own tab too.
		const other = pres ? -1 : tabs.findIndex((tab, i) => (i !== active || opts.fromAction) && isTab(tab, url));
		if (other >= 0 && t && !opts.push && !opts.reload && type !== 'enter' && (opts.fromAction || !cur().some(same))) {
			if (modals.length) dismissTo(0);
			if (other !== active) {
				active = other;
				record([18, active]);
			}
			const first = cur()[0];
			if (first) popTo(first);
			t = top();
			if (t) opts = { ...opts, replaceState: true };
		}
		const stack = cur();
		const lower = stack.findIndex(same);
		if (!t || (!opts.push && type === 'enter')) {
			screen = t;
		} else if (opts.push) {
			screen = undefined;
		} else if (opts.replaceState || t.url.pathname === url.pathname) {
			screen = t;
		} else if (lower >= 0) {
			popTo(stack[lower]!);
			screen = stack[lower];
		} else if (opts.fromAction) {
			screen = t;
		}
		const state = opts.state ?? {};
		if (opts.fromAction) markStale(screen);
		if (!screen) {
			const s = (screen = newScreen(url));
			// The screen opens as its page mounts, so that the page's
			// effects can measure and scroll it.
			await show(s, payload!, url, state, () => {
				stack.push(s);
				if (tabs.length || stacks.indexOf(stack) > 0) record([17, s.id, stacks.indexOf(stack)]);
				record([11, s.id, s.root.id, url.href]);
			});
		} else {
			if (!opts.reload) screen.shallow = [];
			await show(screen, payload!, url, state);
		}
		setHere(top()!.url.href);
		setNavigating(null);
		retryStale();
		await tick();
		finish();
		if (!opts.reload) runAfter(nav);
		for (const fn of cleanups) fn();
	} finally {
		if (id === token) setNavigating(null);
	}
}

function newScreen(url: URL): Screen {
	const root = renderer.createElement('body');
	screenRoot(root, true);
	const props: Screen['props'] = $state({ components: [], data: [], form: null, cached: null, banner, register: () => {} });
	const s: Screen = {
		id: nextScreen++,
		root,
		props,
		page: new PageState(),
		inst: null,
		url,
		payload: { type: 'data', status: 200 },
		data: [],
		state: {},
		hist: null,
		shallow: [],
		stale: false
	};
	// Screen.svelte calls it as it starts: the effect running is its root's.
	props.register = () => {
		const e = running();
		if (e) owners.set(e, s);
	};
	return s;
}

/** Pops the screens above s, in its stack. */
function popTo(s: Screen): void {
	const stack = stackOf(s) ?? cur();
	while (stack.length && stack[stack.length - 1] !== s) {
		const gone = stack.pop()!;
		close(gone);
	}
	reflect(s);
}

function close(s: Screen): void {
	if (s.inst) unmount(s.inst);
	s.inst = null;
	screenRoot(s.root, false);
	record([12, s.id]);
}

/** Screen s is on top again: relative URLs resolve against its page's. */
function reflect(s: Screen): void {
	setHere(s.url.href);
}

async function loadLayout(i: number): Promise<Component<any>> {
	const entry = manifest!.layouts[i];
	if (!entry?.component) return Passthrough;
	return (await entry.component()).default;
}

/** Renders a payload on screen s. */
async function show(s: Screen, p: Payload, url: URL, state: Record<string, unknown>, opening?: () => void): Promise<void> {
	const m = manifest!;
	const what = plan(m, p);
	const ready = useLocale(p.locale);
	let components: Component<any>[];
	let data = what.kind === 'not-a-page' ? [] : what.data;
	switch (what.kind) {
		case 'page': {
			const route = m.routes[what.route]!;
			components = await Promise.all([...route.layouts.map(loadLayout), route.page().then((mod) => mod.default)]);
			break;
		}
		case 'error': {
			const errors = what.route ? m.routes[what.route]!.errors : m.fallback.errors;
			components = [...(await Promise.all(what.layouts.map(loadLayout))), (await errors[what.errorIndex]!.component()).default];
			break;
		}
		case 'default-error':
			components = [DefaultError];
			break;
		case 'not-a-page':
			// An endpoint, not a page: say so rather than show nothing.
			p = { type: 'error', status: 404, error: { message: 'Not a page' } };
			components = [DefaultError];
			data = [{}];
	}
	await ready;
	fileTexts(); // in the locale just loaded
	s.url = url;
	s.payload = p;
	s.data = data;
	s.state = state;
	s.hist = state;
	applyPayloadToPage(p, url, state, data, s.page);
	// Data from the cache, or no data at all: shown again, it loads again.
	s.stale = p.cached != null || isUnreachable(p);
	s.props.components = components;
	s.props.data = data;
	s.props.form = s.page.form;
	s.props.cached = p.cached ?? null;
	if (!s.inst) {
		opening?.();
		s.inst = mount(NativeScreen, { target: s.root as never, renderer, props: s.props } as never);
		if (opening) return;
	}
	if (stackOf(s)) record([13, s.id, url.href]);
}

/**
 * The host's back button or swipe took the user back to screen id: the
 * screens above it are gone. Experimental.
 */
export function back(id: number): void {
	const s = stacks.flat().find((x) => x.id === id);
	const stack = s && stackOf(s);
	if (!s || !stack) return;
	// Back to a stack below a presented one (its first screen's back, a
	// sheet swiped down): the presented stacks above it close.
	const keep = modals.findIndex((m) => m.stack === stack) + 1;
	if (s === stack[stack.length - 1] && modals.length <= keep) return;
	const nav: Navigation = { from: current(), to: target(s.url, s.payload), type: 'popstate' };
	dismissTo(keep);
	popTo(s);
	runAfter(nav);
	popstate(s);
	if (s.stale) void invalidateAll();
}

// The history global (web.ts). There is one history: the screens of the
// tab shown, then those of the stacks presented over it, each screen with
// the entries history.pushState added on it before the one it shows.

/** The screens history goes back through, bottom first. */
function historyScreens(): Screen[] {
	return [...stacks[active]!, ...modals.flatMap((m) => m.stack)];
}

/** history.length: the entries of every screen there is to go back to. */
function historyLength(): number {
	return Math.max(1, historyScreens().reduce((n, s) => n + s.shallow.length + 1, 0));
}

/** Fires popstate on window, as a browser does on going back. */
function popstate(s: Screen): void {
	(globalThis as unknown as { dispatchEvent?: (e: Record<string, unknown>) => void }).dispatchEvent?.({ type: 'popstate', state: s.hist });
}

/** Shows entry hist and url of screen s's page, without loading it: history's own entries. */
function setEntry(s: Screen, url: URL, hist: unknown): void {
	s.url = url;
	s.hist = hist;
	s.state = hist != null && typeof hist === 'object' ? (hist as Record<string, unknown>) : {};
	s.page.url = url;
	s.page.state = s.state;
	if (s === top()) setHere(url.href);
	if (stackOf(s)) record([13, s.id, url.href]);
}

/**
 * history.go(n): back n entries (n < 0), through the entries pushState
 * added and then the screens, which pop, and a presented stack's first
 * screen, which closes it; as far as there is history, else nothing, as
 * in a browser. go(0) loads the page again. There is no forward.
 */
function historyGo(n: number): void {
	n = Math.trunc(n);
	if (n === 0) {
		void invalidateAll();
		return;
	}
	if (n > 0) return;
	// Every entry, bottom first: a screen's pushed entries, then its own.
	const entries: { s: Screen; i: number }[] = [];
	for (const s of historyScreens()) for (let i = 0; i <= s.shallow.length; i++) entries.push({ s, i });
	const to = entries[entries.length - 1 + n];
	if (!to) return;
	const t = top()!;
	if (to.s === t) {
		// Back through this screen's own entries: no navigation.
		const e = t.shallow[to.i]!;
		t.shallow.length = to.i;
		setEntry(t, e.url, e.hist);
		popstate(t);
		return;
	}
	const s = to.s;
	const nav: Navigation = { from: current(), to: target(s.url, s.payload), type: 'popstate' };
	if (!runBefore(nav, false)) return;
	++token; // a navigation still loading doesn't land
	const stack = stackOf(s)!;
	dismissTo(modals.findIndex((m) => m.stack === stack) + 1);
	popTo(s);
	if (to.i < s.shallow.length) {
		const e = s.shallow[to.i]!;
		s.shallow.length = to.i;
		setEntry(s, e.url, e.hist);
	}
	runAfter(nav);
	popstate(s);
	if (s.stale) void invalidateAll();
}

/**
 * history.pushState and replaceState: a new entry on the screen on top, or
 * the entry it shows, with hist and url (relative to its page; another
 * origin is ignored). The page doesn't load: page.url and page.state
 * change, as with SvelteKit's shallow routing.
 */
function historyEntry(push: boolean, hist: unknown, href?: string | URL | null): void {
	const t = top();
	if (!t) return;
	const url = href == null || href === '' ? t.url : new URL(String(href), t.url);
	if (url.origin !== t.url.origin) return;
	if (push) t.shallow.push({ url: t.url, hist: t.hist });
	setEntry(t, url, hist);
}

setHistory({
	length: historyLength,
	state: () => top()?.hist ?? null,
	go: historyGo,
	entry: historyEntry
});

export { resolve };
