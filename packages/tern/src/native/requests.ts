// Experimental: part of Tern Native.
//
// Requests the host or Go answers later: the web APIs' device requests
// (renderer operation 21, webapis.ts) and native modules' calls
// (modules.ts) share the ids and the answers, which come with the host's
// tick ({k: "device", id, body}). No side effects, so that importing it
// early (@ternkit/tern/device) changes nothing.
import { record } from './renderer.js';

/** The host's answer to a device request. Experimental. */
export interface DeviceAnswer {
	value?: unknown;
	/** An error's name: NotAllowedError, AbortError, GeolocationPositionError, … */
	error?: string;
	message?: string;
	code?: number;
}

const requests = new Map<number, { answer(a: DeviceAnswer): void; keep: boolean }>();
let nextRequest = 1;

/** The id the next request gets (ask's, watch's, request's). Experimental. */
export function nextRequestId(): number {
	return nextRequest;
}

/** Asks the host for something (a device patch) and returns its answer. Experimental. */
export function ask(api: string, args: Record<string, unknown> = {}): Promise<DeviceAnswer> {
	return new Promise((answer) => {
		const id = nextRequest++;
		requests.set(id, { answer, keep: false });
		record([21, id, api, JSON.stringify(args)]);
	});
}

/**
 * Asks Go for something answered like a device request (a native module's
 * call): send makes the call with the request's id. Experimental.
 */
export function request(send: (id: number) => void): Promise<DeviceAnswer> {
	return new Promise((answer) => {
		const id = nextRequest++;
		requests.set(id, { answer, keep: false });
		try {
			send(id);
		} catch (e) {
			requests.delete(id);
			answer({ error: 'Error', message: e instanceof Error ? e.message : String(e) });
		}
	});
}

/** The error a device answer describes, as a DOMException. Experimental. */
export function answerError(a: DeviceAnswer): Error {
	const name = a.error ?? 'UnknownError';
	const message = a.message ?? a.error ?? 'failed';
	const D = (globalThis as { DOMException?: new (message: string, name: string) => Error }).DOMException;
	if (D) return new D(message, name);
	const e = new Error(message);
	e.name = name;
	return e;
}

/** Asks the host for answers until stopped (a watch); returns its id. Experimental. */
export function watch(api: string, args: Record<string, unknown>, answer: (a: DeviceAnswer) => void): number {
	const id = nextRequest++;
	requests.set(id, { answer, keep: true });
	record([21, id, api, JSON.stringify(args)]);
	return id;
}

/** Stops a watch, or forgets a request (stop is the host's API that ends it). Experimental. */
export function stop(id: number, api?: string): void {
	if (!requests.delete(id) || !api) return;
	record([21, id, api, '']);
}

/** Delivers the host's answer to request id (JSON). Experimental. */
export function settleDevice(id: number, body: string): void {
	const r = requests.get(id);
	if (!r) return; // stopped, or timed out
	if (!r.keep) requests.delete(id);
	let a: DeviceAnswer;
	try {
		a = JSON.parse(body) as DeviceAnswer;
	} catch {
		a = { error: 'UnknownError', message: `bad answer: ${body}` };
	}
	r.answer(a);
}

