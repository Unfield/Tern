// Experimental: part of Tern Native.
//
// Native modules, natively: a call goes to Go through the host function
// ("module", id, name, fn, args as JSON), which runs the module's Go
// function on a goroutine and answers like a device request; events come
// with the host's tick ({k: "module.event"}). See package mobile's
// modules.go and package mobile/module.
import { moduleProxy, type NativeModules, type Unlisten, type UntypedModule } from '../device/modules.js';
import { host } from './timers.js';
import { answerError, request } from './requests.js';

/** Calls function fn of native module name with args (see @ternkit/tern/device). */
export async function call(name: string, fn: string, ...args: unknown[]): Promise<any> {
	// undefined isn't JSON: as an argument it is null, as in an array.
	const json = JSON.stringify(args.map((a) => (a === undefined ? null : a)));
	const a = await request((id) => host('module', id, name, fn, json));
	if (a.error) throw answerError(a);
	// null is a result (a Go nil); a function without one is undefined.
	return 'value' in a ? a.value : undefined;
}

type Listener = (value: unknown) => void;
const listeners = new Map<string, Set<Listener>>();

function listen(name: string, event: string, fn: Listener): Unlisten {
	const key = `${name}\u0000${event}`;
	let set = listeners.get(key);
	if (!set) {
		set = new Set();
		listeners.set(key, set);
	}
	// A function listens once, as with addEventListener.
	const wrapped: Listener = (v) => fn(v);
	set.add(wrapped);
	if (set.size === 1) host('module.listen', name, event, true);
	let done = false;
	return () => {
		if (done) return;
		done = true;
		const s = listeners.get(key);
		if (!s?.delete(wrapped)) return;
		if (s.size === 0) {
			listeners.delete(key);
			host('module.listen', name, event, false);
		}
	};
}

/** Delivers a module's event (JSON: {module, event, value}) from the host's tick. Experimental. */
export function moduleEvent(body: string): void {
	const e = JSON.parse(body) as { module: string; event: string; value: unknown };
	const set = listeners.get(`${e.module}\u0000${e.event}`);
	if (!set) return;
	for (const f of [...set]) {
		try {
			f(e.value);
		} catch (err) {
			console.error(err);
		}
	}
}

/** Returns native module name (see @ternkit/tern/device). */
export function nativeModule<K extends keyof NativeModules>(name: K): NativeModules[K];
export function nativeModule<T = UntypedModule>(name: string): T;
export function nativeModule(name: string): unknown {
	return moduleProxy(
		name,
		true,
		(fn, args) => call(name, fn, ...args),
		(event, fn) => listen(name, event, fn),
	);
}
