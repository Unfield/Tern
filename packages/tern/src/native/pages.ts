// Experimental: part of Tern Native.
//
// A page's data for the native router: GET <path>/__data.json through the
// host's "page" call (package mobile's pagedata.go), not fetch. Go
// delivers the response line by line as it arrives, so the page's
// streamed (deferred) values resolve one by one, as on the web; and when
// the server can't be reached, Go answers from its page cache, the last
// data the page got, with the time it was fetched (Payload.cached).
import { host } from './timers.js';
import { DeferredScope, revive, type Chunk } from '../runtime/deferred.js';
import type { Payload } from '../runtime/types.js';

/** A page data event from the host. Experimental. */
export interface PageEvent {
	k: 'page';
	id: number;
	status?: number;
	url?: string;
	headers?: [string, string][];
	/** One or more lines of the response, each ending in a newline but the last. */
	body?: string;
	/** The response came from the page cache, fetched at this time (ms). */
	cached?: number;
	error?: string;
	/** The response ended. */
	done?: boolean;
}

interface Loading {
	resolve(p: Payload): void;
	/** null until the payload's line is in. */
	scope: DeferredScope | null;
	/** Text of a line not complete yet. */
	rest: string;
	status: number;
	json: boolean;
	cached?: number;
}

const loading = new Map<number, Loading>();
let nextPage = 1;

/** The payload a failed connection gives: the error page's. */
function unreachable(message: string): Payload {
	return { type: 'error', status: 503, error: { message: `Can't reach the server: ${message}` } };
}

/** Whether payload p is the one a failed connection gives. Experimental. */
export function isUnreachable(p: Payload | null | undefined): boolean {
	return !!p && p.type === 'error' && p.status === 503 && !!p.error?.message.startsWith("Can't reach the server");
}

/** Loads the data of the page at url (its __data.json URL). Experimental. */
export function loadPage(url: string): Promise<Payload> {
	return new Promise((resolve) => {
		const id = nextPage++;
		loading.set(id, { resolve, scope: null, rest: '', status: 0, json: false });
		try {
			host('page', JSON.stringify({ id, url }));
		} catch (err) {
			loading.delete(id);
			resolve(unreachable(err instanceof Error ? err.message : String(err)));
		}
	});
}

/** Handles line, a complete line of the response of l. */
function line(l: Loading, text: string): void {
	if (!text.trim()) return;
	if (!l.scope) {
		const scope = new DeferredScope();
		let p: Payload;
		try {
			p = JSON.parse(text) as Payload;
		} catch {
			p = { type: 'error', status: l.status || 500, error: { message: 'The server answered with data that is not JSON' } };
		}
		if (p.deferred) p.nodes = revive(p.nodes, (id) => scope.promise(id));
		if (l.cached) p.cached = l.cached;
		l.scope = scope;
		l.resolve(p);
		return;
	}
	try {
		l.scope.settle(JSON.parse(text) as Chunk);
	} catch {
		// a broken line: its value stays pending, and is rejected at the end
	}
}

/** Delivers the host's page data event. Experimental. */
export function settlePage(e: PageEvent): void {
	const l = loading.get(e.id);
	if (!l) return;
	if (!l.status && e.status) {
		l.status = e.status;
		l.cached = e.cached;
		const type = e.headers?.find(([k]) => k === 'content-type')?.[1] ?? '';
		l.json = type.includes('application/json');
	}
	if (e.error && !l.scope) {
		loading.delete(e.id);
		l.resolve(unreachable(e.error));
		return;
	}
	if (!l.json && !e.error) {
		// A proxy's error page, or anything else that isn't page data.
		if (!e.done) return;
		loading.delete(e.id);
		l.resolve({ type: 'error', status: l.status || 500, error: { message: `The server answered ${l.status}` } });
		return;
	}
	if (e.body) {
		const parts = (l.rest + e.body).split('\n');
		l.rest = parts.pop() ?? '';
		for (const p of parts) line(l, p);
	}
	if (!e.done) return;
	loading.delete(e.id);
	if (l.rest) line(l, l.rest);
	if (!l.scope) {
		l.resolve({ type: 'error', status: l.status || 500, error: { message: 'The server sent no data' } });
		return;
	}
	l.scope.close(e.error ? 'The connection closed before this value arrived' : 'The server did not send this value');
}
