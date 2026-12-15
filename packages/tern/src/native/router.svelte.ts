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
import { mount, unmount, tick, type Component } from 'svelte';
import DefaultError from '../runtime/DefaultError.svelte';
import Passthrough from '../runtime/Passthrough.svelte';
import Root from '../runtime/Root.svelte';
import { setBase } from '../runtime/base.js';
import { readStreamed } from '../runtime/deferred.js';
import { configureI18n, useLocale } from '../runtime/i18n.svelte.js';
import { runAfter, runBefore, runOn } from '../runtime/navigation.js';
import { plan } from '../runtime/select.js';
import { applyPayloadToPage, page, setNavigating } from '../runtime/state.svelte.js';
import type { ActionResult, ClientManifest, GotoOptions, Navigation, NavigationTarget, NavigationType, Payload } from '../runtime/types.js';
import renderer, { record, screenRoot, setDefaultActions, type NativeNode } from './renderer.js';
import { baseURL, resolve, setHere } from './web.js';
import { postForm } from './forms.js';

const MAX_REDIRECTS = 20;

/** One screen of the stack. */
interface Screen {
	id: number;
	root: NativeNode;
	props: { components: Component<any>[]; data: Record<string, unknown>[]; form: unknown };
	inst: ReturnType<typeof mount> | null;
	url: URL;
	payload: Payload;
	data: Record<string, unknown>[];
	state: Record<string, unknown>;
	/** An action ran since it was rendered: load it again when it's on top. */
	stale: boolean;
}

let manifest: ClientManifest | null = null;
const stack: Screen[] = [];
let nextScreen = 1;
let token = 0;

/** The screen on top, or undefined. */
function top(): Screen | undefined {
	return stack[stack.length - 1];
}

/** Options for createNativeRouter. Experimental. */
export interface NativeRouterOptions {
	/** The first page, a path. Default: /. */
	start?: string;
}

/**
 * Starts the router on the app's route tree, the manifest tern gen writes
 * (.tern/generated/manifest.js). The native build's default entry calls
 * it when the app has no src/native.js. Experimental.
 */
export function startRouter(m: ClientManifest): void {
	manifest = m;
	setBase(m.base ?? '');
	configureI18n(m.i18n ?? null);
	setDefaultActions({
		link(a) {
			const href = String(a.attrs.href ?? '');
			const target = String(a.attrs.target ?? '');
			if (!href || href.startsWith('#')) return;
			const url = new URL(href, here());
			if (!inApp(url) || (target && target !== '_self') || a.attrs.download != null || String(a.attrs.rel ?? '').split(/\s+/).includes('external')) {
				openExternal(url);
				return;
			}
			const replace = a.closest('[data-tern-replacestate]') !== null;
			void navigate(url, { replaceState: replace }, 'link', 0);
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
export async function open(start: string, stackURLs?: string[]): Promise<void> {
	const urls = stackURLs?.length ? stackURLs : [start];
	for (const [i, u] of urls.entries()) {
		await navigate(new URL(u, origin()), i === 0 ? { replaceState: true } : { push: true }, i === 0 ? 'enter' : 'goto', 0);
	}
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
	for (const s of stack.slice(0, -1)) s.stale = true;
	const t = top();
	if (!t) return Promise.resolve();
	return navigate(t.url, { replaceState: true, noScroll: true, keepFocus: true, state: t.state, reload: true }, 'goto', 0);
}

/** Loads a page's data; a later navigation doesn't use it yet on native. */
export function preloadData(href: string | URL): Promise<Payload | null> {
	return fetchPayload(new URL(href, here()));
}

/** Applies a form action's result to the page on top, as use:enhance does. */
export async function applyAction(result: ActionResult): Promise<void> {
	const t = top();
	switch (result.type) {
		case 'success':
		case 'failure':
			page.status = result.status;
			page.form = result.data ?? null;
			if (t) t.props.form = result.data ?? null;
			return;
		case 'redirect':
			await navigate(new URL(result.location, here()), { invalidateAll: true, fromAction: true }, 'goto', 0);
			return;
		case 'error':
			if (!t) return;
			await show(t, { type: 'error', route: page.route.id ?? undefined, params: page.params, status: result.status, error: result.error, nodes: t.payload.nodes, failed: 0 }, t.url, t.state);
	}
}

/** Unused on native: the app starts with startRouter and open. */
export async function start(): Promise<void> {
	throw new Error('Tern Native: start() is the web router; native apps start with startRouter');
}

/** Fetches a page's data from the server. */
async function fetchPayload(url: URL): Promise<Payload | null> {
	const path = url.pathname.replace(/\/$/, '');
	try {
		const res = await fetch(`${url.origin}${path}/__data.json${url.search}`, { headers: { accept: 'application/json' } });
		if (!res.headers.get('content-type')?.includes('application/json')) {
			return { type: 'error', status: res.status || 500, error: { message: res.statusText || `The server answered ${res.status}` } };
		}
		return await readStreamed<Payload>(res);
	} catch (err) {
		return { type: 'error', status: 503, error: { message: `Can't reach the server: ${err instanceof Error ? err.message : String(err)}` } };
	}
}

interface NavigateOptions extends GotoOptions {
	/** Push a screen even for the same path (a reload's stack). */
	push?: boolean;
	/** A form action's redirect: pop back to the page, or replace the top. */
	fromAction?: boolean;
	/** invalidateAll: no navigation events, no navigating state. */
	reload?: boolean;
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
		const payload = await fetchPayload(url);
		if (id !== token && !opts.push) return;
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

		const t = top();
		let screen: Screen | undefined;
		const lower = stack.findIndex((s) => s.url.pathname === url.pathname && s.url.search === url.search);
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
		if (!screen) {
			screen = newScreen(url);
			await show(screen, payload!, url, state);
			stack.push(screen);
			record([11, screen.id, screen.root.id, url.href]);
		} else {
			await show(screen, payload!, url, state);
		}
		setHere(top()!.url.href);
		setNavigating(null);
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
	const props: Screen['props'] = $state({ components: [], data: [], form: null });
	return {
		id: nextScreen++,
		root,
		props,
		inst: null,
		url,
		payload: { type: 'data', status: 200 },
		data: [],
		state: {},
		stale: false
	};
}

/** Pops the screens above s. */
function popTo(s: Screen): void {
	while (stack.length && top() !== s) {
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

/** Makes page (the global state) describe screen s, now on top. */
function reflect(s: Screen): void {
	applyPayloadToPage(s.payload, s.url, s.state, s.data);
	page.form = s.props.form;
	setHere(s.url.href);
}

async function loadLayout(i: number): Promise<Component<any>> {
	const entry = manifest!.layouts[i];
	if (!entry?.component) return Passthrough;
	return (await entry.component()).default;
}

/** Renders a payload on screen s. */
async function show(s: Screen, p: Payload, url: URL, state: Record<string, unknown>): Promise<void> {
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
	s.url = url;
	s.payload = p;
	s.data = data;
	s.state = state;
	s.stale = false;
	applyPayloadToPage(p, url, state, data);
	s.props.components = components;
	s.props.data = data;
	s.props.form = page.form;
	if (!s.inst) s.inst = mount(Root, { target: s.root as never, renderer, props: s.props } as never);
	if (stack.includes(s)) record([13, s.id, url.href]);
}

/**
 * The host's back button or swipe took the user back to screen id: the
 * screens above it are gone. Experimental.
 */
export function back(id: number): void {
	const s = stack.find((x) => x.id === id);
	if (!s || s === top()) return;
	const nav: Navigation = { from: current(), to: target(s.url, s.payload), type: 'popstate' };
	popTo(s);
	runAfter(nav);
	if (s.stale) void invalidateAll();
}

/** The screens' URLs, bottom first, for a reload. Experimental. */
export function stackURLs(): string[] {
	return stack.map((s) => s.url.href);
}

export { resolve };
