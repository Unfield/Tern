// Experimental: part of Tern Native.
//
// <iframe> as a native web view (docs/native/web-views.md): Go lays it out
// and the host shows the page in a WKWebView or an Android WebView. What
// the app's code sees is a browser's: iframe.contentWindow.postMessage
// delivers a message event to the page (renderer operation 27, checked
// against the page's origin by the host), and the page's
// window.parent.postMessage arrives as a message event on window, whose
// source is the iframe's contentWindow and origin the page's. Data
// crosses as JSON: what structured clone and JSON both keep (objects,
// arrays, strings, numbers, booleans, null).
import { record, setFrames, type NativeNode } from './renderer.js';

const g = globalThis as Record<string, unknown>;

/** The app's own origin: its server's, or the location's stand-in. */
function appOrigin(): string {
	try {
		return String((g.location as { origin?: string } | undefined)?.origin ?? 'null');
	} catch {
		return 'null';
	}
}

function domError(message: string, name: string): Error {
	const D = g.DOMException as (new (message: string, name: string) => Error) | undefined;
	if (D) return new D(message, name);
	const e = new Error(message);
	e.name = name;
	return e;
}

/**
 * The origin a message may go to: "*", or the origin of an absolute URL;
 * "/" is the sender's own. Anything else is a SyntaxError, as in a browser.
 */
export function targetOrigin(target: unknown, own: string): string {
	const t = target === undefined ? '/' : String(target);
	if (t === '*') return '*';
	if (t === '/') return own;
	try {
		const o = new URL(t).origin;
		if (o && o !== 'null') return o;
	} catch {
		// below
	}
	throw domError(`Failed to execute 'postMessage': Invalid target origin '${t}'.`, 'SyntaxError');
}

/** The JSON of data; functions and symbols are a DataCloneError, as structured clone has it. */
export function cloneJSON(data: unknown): string {
	const json = JSON.stringify({ d: data }, (_k, v: unknown) => {
		if (typeof v === 'function' || typeof v === 'symbol' || typeof v === 'bigint') {
			throw domError(`Failed to execute 'postMessage': ${typeof v} could not be cloned.`, 'DataCloneError');
		}
		return v;
	});
	return json;
}

/** An iframe's window as the app sees it: postMessage, and what code compares. Experimental. */
export class FrameWindow {
	/** @internal */
	readonly _frame: NativeNode;
	constructor(frame: NativeNode) {
		this._frame = frame;
	}
	/** Sends data to the iframe's page, if its origin is targetOrigin ("*": any; "/": the app's). */
	postMessage(message: unknown, targetOrOptions?: string | { targetOrigin?: string }, _transfer?: unknown[]): void {
		const t = typeof targetOrOptions === 'object' && targetOrOptions !== null ? targetOrOptions.targetOrigin : targetOrOptions;
		const own = appOrigin();
		const target = targetOrigin(t, own);
		const body = cloneJSON(message);
		// {"d": …} becomes {"data": …, "origin": …}: the host passes it on.
		record([27, this._frame.id, target, `{"data":${body.slice(5, -1) || 'null'},"origin":${JSON.stringify(own)}}`]);
	}
	get closed(): boolean {
		return !this._frame.isConnected;
	}
	get frameElement(): NativeNode {
		return this._frame;
	}
}

const windows = new WeakMap<NativeNode, FrameWindow>();

/** The iframe's window, the same object each time (event.source === iframe.contentWindow). */
export function frameWindow(frame: NativeNode): FrameWindow {
	let w = windows.get(frame);
	if (!w) {
		w = new FrameWindow(frame);
		windows.set(frame, w);
	}
	return w;
}

/**
 * A message the frame's page posted to window.parent: fired on window as
 * a message event if its target origin allows the app's. Experimental.
 */
export function frameMessage(frame: NativeNode, detail: Record<string, unknown>): void {
	const origin = typeof detail.origin === 'string' ? detail.origin : 'null';
	const target = typeof detail.target === 'string' ? detail.target : '*';
	const own = appOrigin();
	if (target !== '*') {
		let want: string;
		try {
			want = target === '/' ? origin : new URL(target).origin;
		} catch {
			return;
		}
		if (want !== own) return; // a browser drops it too
	}
	const dispatch = g.dispatchEvent as ((e: Record<string, unknown>) => boolean) | undefined;
	dispatch?.({ type: 'message', data: detail.data, origin, source: frameWindow(frame), ports: [], lastEventId: '' });
}

setFrames(frameWindow, frameMessage);
