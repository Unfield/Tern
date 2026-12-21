/**
 * Tern Native (experimental): runs an ordinary Svelte 5 component, or a
 * Tern app's pages, as native views. The components are compiled for the
 * custom renderer in this module and, with Svelte's client runtime,
 * compiled to Go; the native host calls the functions createNativeApp or
 * createNativeRouter installs. docs/native/api.md says what of this module
 * is stable: createNativeApp, createNativeRouter, their options, onOpenURL,
 * goto, invalidate and invalidateAll.
 *
 * An app's native entry, for one component:
 *
 * ```js
 * import { createNativeApp } from '@ternkit/tern/native';
 * import App from './App.svelte';
 * createNativeApp(App);
 * ```
 *
 * A Tern app with pages (src/routes) needs no entry: the native build
 * starts createNativeRouter on the app's route tree.
 *
 * Build it with buildNative from `@ternkit/tern/native/build`.
 */
// Globals first: timers, then fetch and the like, then the server's
// polyfills (URL, TextEncoder, Intl, …), which fill in what is missing.
import './timers.js';
import './web.js';
import '../server/polyfills.js';
import './webapis.js';
import './frames.js';
import { observed } from './observers.js';
import { opened, setLinkNavigator } from './links.js';
import { notify, setNotificationOpener } from './notifications.js';
import { flushSync, mount, unmount, type Component } from 'svelte';
import renderer, { dispatch, drain, record, screenRoot, scrolled } from './renderer.js';
import { fireTimer } from './timers.js';
import { settleFetch, type HttpEvent } from './web.js';
import { settlePage, type PageEvent } from './pages.js';
import { fileTexts, mediaChanged, setOnline, settleDevice, windowScrolled } from './webapis.js';
import { moduleEvent } from './modules.js';
import { back, goto, open, openLink, selectTab, startRouter, type NativeTab } from './router.svelte.js';
import type { ClientManifest } from '../runtime/types.js';
import type { NativeRoute } from './match.js';

/**
 * What the native host calls. Every function returns JSON. Internal: this
 * is the protocol between the bundle and Go (docs/native/api.md), which may
 * change in any release; apps call createNativeApp or createNativeRouter.
 */
export interface NativeApp {
	/**
	 * Mounts the app with the given props (JSON) and returns
	 * `{"root": id, "ops": [...]}`: the operations that built the tree,
	 * which open its first screen. state, after a reload in tern native
	 * dev, is the old app's navigation (`{"stack": [urls]}`).
	 */
	mount(props: string, state?: string): string;
	/** Dispatches an event (detail as JSON, or empty) and returns the operations it caused. */
	event(id: number, type: string, detail?: string): string;
	/**
	 * Delivers what happened outside JavaScript (JSON: timers that fired,
	 * responses that came, the host's answers to device requests, the
	 * network and media queries that changed) and returns the operations
	 * it caused.
	 */
	tick(events: string): string;
	/** The user went back to screen id (the back button or swipe). */
	back(id: number): string;
	/** The user chose tab i of the tab bar. */
	tab?(i: number): string;
	/**
	 * Returns the operations of promise callbacks, which the engine runs
	 * after each call: the host calls flush after every other call.
	 */
	flush(): string;
	/** Unmounts the app and returns the operations that took the tree down. */
	unmount(): string;
}

/** Options for createNativeApp. Experimental. */
export interface NativeAppOptions {
	/** The tag of the root element the component mounts into. Default: body. */
	root?: string;
	/**
	 * Where to install the app. Default: globalThis.__tern_app, which the
	 * host looks up; a name an app's own code is unlikely to use.
	 */
	global?: string;
}

type HostEvent =
	| { k: 'timer'; id: number }
	| HttpEvent
	| PageEvent
	| { k: 'device'; id: number; body: string }
	| { k: 'online'; body: string }
	| { k: 'media' }
	| { k: 'module.event'; body: string }
	| { k: 'notify'; body: string }
	| { k: 'open'; body: string }
	| { k: 'scroll'; id: number }
	| { k: 'resize' | 'intersect'; id: number; body: string };

// deliver runs the host's events, then lets promises settle.
function deliver(events: string): void {
	for (const e of JSON.parse(events) as HostEvent[]) {
		try {
			if (e.k === 'timer') fireTimer(e.id);
			else if (e.k === 'http') settleFetch(e);
			else if (e.k === 'page') settlePage(e);
			else if (e.k === 'device') settleDevice(e.id, e.body);
			else if (e.k === 'online') setOnline(e.body === 'true');
			else if (e.k === 'media') mediaChanged();
			else if (e.k === 'module.event') moduleEvent(e.body);
			else if (e.k === 'notify') notify(e.body);
			else if (e.k === 'open') opened(e.body);
			else if (e.k === 'resize' || e.k === 'intersect') observed(e.id, e.body);
			else if (e.k === 'scroll') {
				if (e.id) scrolled(e.id);
				else windowScrolled();
			}
		} catch (err) {
			report(err);
		}
	}
}

/**
 * Reports an exception the app didn't catch, as a browser does (its
 * reportError): the engine logs it, and the dev host shows it on its
 * error screen. The app goes on.
 */
function report(err: unknown): void {
	const r = (globalThis as { reportError?: (e: unknown) => void }).reportError;
	if (typeof r === 'function') r(err);
	else console.error(err);
}

/**
 * Runs a call of the host's as a browser runs an event's code: an
 * exception is reported, and what ran before it (a handler's changes,
 * the updates Svelte made) stays, and goes to the host with the
 * operations recorded.
 */
function run(fn: () => void): string {
	try {
		fn();
	} catch (err) {
		report(err);
	}
	return JSON.stringify(drain());
}

function flush(): string {
	return run(flushSync);
}

function install(app: NativeApp, options: NativeAppOptions): NativeApp {
	(globalThis as Record<string, unknown>)[options.global ?? '__tern_app'] = app;
	return app;
}

/**
 * Installs the functions the native host calls (globalThis.__tern_app by default)
 * for the component and returns them. The component is the app's one
 * screen. Experimental.
 */
export function createNativeApp(App: Component<any>, options: NativeAppOptions = {}): NativeApp {
	let inst: ReturnType<typeof mount> | undefined;
	const app: NativeApp = {
		mount(props) {
			const root = renderer.createElement(options.root ?? 'body');
			screenRoot(root, true);
			// The screen opens first, so that the app's effects can measure it.
			record([11, 1, root.id, '']);
			fileTexts();
			inst = mount(App, { target: root, renderer, props: props ? JSON.parse(props) : {} });
			flushSync();
			return JSON.stringify({ root: root.id, ops: drain() });
		},
		event(id, type, detail) {
			return run(() => {
				dispatch(id, type, detail ? JSON.parse(detail) : undefined);
				flushSync();
			});
		},
		tick(events) {
			return run(() => {
				deliver(events);
				flushSync();
			});
		},
		back() {
			return '[]';
		},
		flush,
		unmount() {
			return run(() => {
				if (inst) unmount(inst);
				inst = undefined;
				flushSync();
			});
		},
	};
	return install(app, options);
}

/** Options for createNativeRouter. Experimental. */
export interface NativeRouterOptions extends NativeAppOptions {
	/** The first page's path. Default: / (with tabs, the first tab's). */
	start?: string;
	/**
	 * A tab bar: each tab is a stack of screens that starts at its path,
	 * with a title and an SF Symbol. The native build passes tern.json's
	 * mobile.tabs.
	 */
	tabs?: NativeTab[];
	/**
	 * Whether a screen whose data came from the cache, because the server
	 * couldn't be reached, shows a banner that says so. Default: true; the
	 * native build passes tern.json's mobile.offlineBanner.
	 */
	offlineBanner?: boolean;
	/**
	 * Every route in matching order, as tern gen writes them to
	 * .tern/generated/native-routes.js (the native build's entry passes
	 * them). A page whose route and layouts need no server renders on the
	 * device, without a request. Without them, every page asks the server.
	 */
	routes?: NativeRoute[];
}

/**
 * Installs the functions the native host calls for a Tern app's pages:
 * manifest is the route tree tern gen writes (.tern/generated/manifest.js).
 * Each page the app navigates to is a screen of its own, which the host
 * pushes on a navigation stack; pages load their data from the app's
 * server and post their forms to its actions, as on the web. Experimental.
 */
export function createNativeRouter(manifest: ClientManifest, options: NativeRouterOptions = {}): NativeApp {
	startRouter(manifest, options.tabs, { offlineBanner: options.offlineBanner, routes: options.routes });
	// A tap on a notification opens its url (notificationclick's default).
	setNotificationOpener((url) => void goto(url).catch(report));
	// A deep link opens its route.
	setLinkNavigator((path) => void openLink(path).catch(report));
	const app: NativeApp = {
		mount(_props, state) {
			const s = (state ? JSON.parse(state) : {}) as { stack?: string[]; tabs?: string[][]; tab?: number };
			void open(options.start ?? '/', s.stack, s.tabs, s.tab).catch(report);
			flushSync();
			return JSON.stringify({ root: 0, ops: drain() });
		},
		event(id, type, detail) {
			return run(() => {
				dispatch(id, type, detail ? JSON.parse(detail) : undefined);
				flushSync();
			});
		},
		tick(events) {
			return run(() => {
				deliver(events);
				flushSync();
			});
		},
		back(id) {
			return run(() => {
				back(id);
				flushSync();
			});
		},
		tab(i) {
			return run(() => {
				void selectTab(i).catch(report);
				flushSync();
			});
		},
		flush,
		unmount() {
			return run(flushSync);
		},
	};
	return install(app, options);
}

export { goto, invalidate, invalidateAll } from './router.svelte.js';
export { onOpenURL, type OpenURLEvent, type OpenURLListener } from './links.js';
export type { NativeTab } from './router.svelte.js';
export type { NativeRoute } from './match.js';
