// Experimental: part of Tern Native.
//
// Timers for the native app's JavaScript, which runs as compiled Go or in
// QuickJS: neither has an event loop of its own. A timer is a call to the
// host (__tern_host), which fires it from its run loop: the host calls the
// app's tick with the timers that are due. This module installs
// setTimeout, setInterval, their clear functions and requestAnimationFrame
// when it is evaluated, before the server's polyfills (which only fill in
// what is missing) would install timers that never fire.

/** The host function: in Go, package mobile's runtime. */
type Host = (kind: string, ...args: unknown[]) => unknown;

/** Calls the host; throws when there is none (a test without a host). */
export function host(kind: string, ...args: unknown[]): unknown {
	const h = (globalThis as { __tern_host?: Host }).__tern_host;
	if (typeof h !== 'function') throw new Error('Tern Native: no host (__tern_host) to call');
	return h(kind, ...args);
}

interface Timer {
	fn: (...args: unknown[]) => void;
	args: unknown[];
	/** For setInterval, the period; undefined for setTimeout. */
	every?: number;
}

const timers = new Map<number, Timer>();
let next = 1;

function arm(id: number, ms: number): void {
	host('timer', id, Math.max(0, Number(ms) || 0));
}

function setTimeout_(fn: (...args: unknown[]) => void, ms?: number, ...args: unknown[]): number {
	const id = next++;
	if (typeof fn !== 'function') return id;
	timers.set(id, { fn, args });
	arm(id, ms ?? 0);
	return id;
}

function setInterval_(fn: (...args: unknown[]) => void, ms?: number, ...args: unknown[]): number {
	const id = next++;
	if (typeof fn !== 'function') return id;
	const every = Math.max(1, Number(ms) || 0);
	timers.set(id, { fn, args, every });
	arm(id, every);
	return id;
}

function clear(id: unknown): void {
	if (typeof id !== 'number' || !timers.delete(id)) return;
	try {
		host('clear', id);
	} catch {
		// no host: nothing was armed
	}
}

/**
 * Runs timer id, which the host says is due. An interval is armed again
 * first, so that it keeps its period even if its callback throws.
 * Experimental.
 */
export function fireTimer(id: number): void {
	const t = timers.get(id);
	if (!t) return; // cleared since
	if (t.every !== undefined) arm(id, t.every);
	else timers.delete(id);
	t.fn(...t.args);
}

/** How many timers are pending, for tests. */
export function pendingTimers(): number {
	return timers.size;
}

const g = globalThis as Record<string, unknown>;
g.setTimeout = setTimeout_;
g.setInterval = setInterval_;
g.clearTimeout = clear;
g.clearInterval = clear;
g.setImmediate = (fn: (...args: unknown[]) => void, ...args: unknown[]) => setTimeout_(fn, 0, ...args);
g.clearImmediate = clear;
// The host draws at the display's rate; a frame is about 16 ms at 60 Hz.
g.requestAnimationFrame = (fn: (t: number) => void) => setTimeout_(() => fn(Date.now()), 16);
g.cancelAnimationFrame = clear;
