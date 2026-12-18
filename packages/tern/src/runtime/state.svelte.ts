import type { Navigation, Payload } from './types.js';

export class PageState {
	/** The current URL. */
	url = $state(new URL('http://localhost/'));
	/** The current route's parameters. */
	params = $state<Record<string, string>>({});
	/** The current route. `id` is null when no route matched. */
	route = $state<{ id: string | null }>({ id: null });
	/** The HTTP status of the current page. */
	status = $state(200);
	/** The error being shown, or null. */
	error = $state<{ message: string } | null>(null);
	/** The merged data of every layout and the page. */
	data = $state<Record<string, unknown>>({});
	/** The result of the last form action, or null. */
	form = $state<unknown>(null);
	/** State stored with the current history entry (see goto's `state`). */
	state = $state<Record<string, unknown>>({});
	/**
	 * Tern Native: the page shows data from the app's cache because the
	 * server couldn't be reached. It loads again when the network is back.
	 * Always false on the web.
	 */
	stale = $state(false);
	/** Tern Native: when the stale data shown was fetched, or null when it's fresh. */
	cachedAt = $state<Date | null>(null);
}

/**
 * Reactive information about the current page. Read it in components or
 * in `$derived`/`$effect`; it updates on every navigation.
 *
 * ```svelte
 * <script>
 *   import { page } from '@ternkit/tern';
 * </script>
 *
 * <a href="/" aria-current={page.url.pathname === '/' ? 'page' : undefined}>Home</a>
 * ```
 */
/** The page state on the web, and wherever no screen's applies. */
const base = new PageState();

/**
 * Tern Native: which page state a read or write of page means. Each
 * screen of the native router has its own, so that a screen lower in
 * the stack keeps its URL, params and data while another is pushed
 * over it. Null (the web) means the one page state.
 */
let source: (() => PageState | null) | null = null;

/** Tern Native: sets how page finds the page state it stands for (see source). */
export function setPageSource(fn: (() => PageState | null) | null): void {
	source = fn;
}

function cur(): PageState {
	return source?.() ?? base;
}

export const page: PageState = {
	get url() {
		return cur().url;
	},
	set url(v) {
		cur().url = v;
	},
	get params() {
		return cur().params;
	},
	set params(v) {
		cur().params = v;
	},
	get route() {
		return cur().route;
	},
	set route(v) {
		cur().route = v;
	},
	get status() {
		return cur().status;
	},
	set status(v) {
		cur().status = v;
	},
	get error() {
		return cur().error;
	},
	set error(v) {
		cur().error = v;
	},
	get data() {
		return cur().data;
	},
	set data(v) {
		cur().data = v;
	},
	get form() {
		return cur().form;
	},
	set form(v) {
		cur().form = v;
	},
	get state() {
		return cur().state;
	},
	set state(v) {
		cur().state = v;
	},
	get stale() {
		return cur().stale;
	},
	set stale(v) {
		cur().stale = v;
	},
	get cachedAt() {
		return cur().cachedAt;
	},
	set cachedAt(v) {
		cur().cachedAt = v;
	}
};

class NavigatingState {
	current = $state<Navigation | null>(null);
}

const navigatingState = new NavigatingState();

/**
 * The navigation in progress, or `null`. Use it to show a loading
 * indicator:
 *
 * ```svelte
 * {#if navigating.current}<Spinner />{/if}
 * ```
 */
export const navigating = {
	get current(): Navigation | null {
		return navigatingState.current;
	}
};

export function setNavigating(n: Navigation | null) {
	navigatingState.current = n;
}

/**
 * The server's PUBLIC_ environment variables, read when it started:
 *
 * ```js
 * import { env } from '@ternkit/tern';
 * fetch(`${env.PUBLIC_API_URL}/status`);
 * ```
 *
 * Only variables whose names start with PUBLIC_ are sent to the browser.
 */
export const env: Record<string, string | undefined> = {};

/**
 * Updates page state for a rendered payload: page's on the web, or a
 * native screen's own (target).
 */
export function applyPayloadToPage(p: Payload, url: URL, state: Record<string, unknown>, data: Record<string, unknown>[], target: PageState = base) {
	if (p.env) {
		for (const k of Object.keys(env)) delete env[k];
		Object.assign(env, p.env);
	}
	const page = target;
	page.url = url;
	page.params = p.params ?? {};
	page.route = { id: p.route ?? null };
	page.status = p.status;
	page.error = p.type === 'error' ? (p.error ?? { message: 'Error' }) : null;
	page.data = data[data.length - 1] ?? {};
	page.state = state;
	page.form = p.hasForm ? (p.form ?? null) : null;
	page.stale = p.cached != null;
	page.cachedAt = p.cached != null ? new Date(p.cached) : null;
}
