// Experimental: part of Tern Native.
//
// Deep links: a link to the app (its URL scheme, a universal link or an
// App Link) comes from the host's tick as {k: "open", body: {url, path}}
// (package mobile's links.go). The app's onOpenURL listeners hear it
// first; unless one handles it, a router app navigates to path.

/** A link that opened the app. Experimental. */
export interface OpenURLEvent {
	/** The link as it came, such as shelf://books/3 or https://example.com/books/3. */
	url: string;
	/** The route path it opens, such as /books/3, with its query and fragment. */
	path: string;
}

/** Return true to handle the link yourself: the router then doesn't navigate. */
export type OpenURLListener = (link: OpenURLEvent) => boolean | void;

const listeners = new Set<OpenURLListener>();
let navigate: ((path: string) => void) | null = null;
// Links no one heard: an app without a router gets them when it listens.
let unheard: OpenURLEvent[] = [];

/**
 * Listens for links that open the app, and returns a function that stops.
 * A link that came before the first listener (the one that launched the
 * app) is delivered to it. Experimental.
 */
export function onOpenURL(fn: OpenURLListener): () => void {
	listeners.add(fn);
	if (unheard.length) {
		const links = unheard;
		unheard = [];
		// After the caller's setup, as an event would come.
		setTimeout(() => {
			for (const l of links) {
				try {
					fn(l);
				} catch (err) {
					console.error(err);
				}
			}
		}, 0);
	}
	return () => void listeners.delete(fn);
}

/** Sets what opens a link's path by default: the router's goto. */
export function setLinkNavigator(fn: (path: string) => void): void {
	navigate = fn;
}

/** Delivers a link (JSON, from the host's tick). */
export function opened(body: string): void {
	const link = JSON.parse(body) as OpenURLEvent;
	let handled = false;
	for (const fn of [...listeners]) {
		try {
			if (fn(link) === true) handled = true;
		} catch (err) {
			console.error(err);
		}
	}
	if (handled) return;
	if (navigate) navigate(link.path);
	else if (!listeners.size) unheard = [...unheard.slice(-4), link];
}
