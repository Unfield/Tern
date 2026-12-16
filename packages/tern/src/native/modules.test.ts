import { describe, expect, it, vi } from 'vitest';

vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import { call, moduleEvent, nativeModule } from './modules.js';
import { settleDevice } from './requests.js';
import { secureStorage } from './device.js';
import * as web from '../device/index.js';
import type { NativeModuleBase } from '../device/index.js';

// A fake Go: what package mobile's runtime does with module calls.
const calls: unknown[][] = [];
(globalThis as Record<string, unknown>).__tern_host = (kind: string, ...args: unknown[]) => {
	calls.push([kind, ...args]);
	return undefined;
};

// A module's type, as an app without the generated types names it.
type Battery = NativeModuleBase<{ change: number }> & { state(...args: unknown[]): Promise<unknown> };

async function settle() {
	for (let i = 0; i < 10; i++) await Promise.resolve();
}

function lastCall(): { id: number; name: string; fn: string; args: unknown[] } {
	const c = calls.filter((c) => c[0] === 'module').at(-1)!;
	return { id: c[1] as number, name: c[2] as string, fn: c[3] as string, args: JSON.parse(c[4] as string) };
}

describe('native modules', () => {
	it('calls Go with JSON arguments and settles with the answer', async () => {
		const battery = nativeModule<Battery>('battery');
		expect(battery.available).toBe(true);
		const p = battery.state(1, undefined, { a: 'x' });
		const c = lastCall();
		expect(c).toMatchObject({ name: 'battery', fn: 'state', args: [1, null, { a: 'x' }] });
		settleDevice(c.id, JSON.stringify({ value: { level: 0.5 } }));
		await expect(p).resolves.toEqual({ level: 0.5 });
		// The same function object each time.
		expect(battery.state).toBe(battery.state);
	});

	it('keeps null and undefined apart', async () => {
		const p1 = call('m', 'get');
		settleDevice(lastCall().id, '{"value":null}');
		await expect(p1).resolves.toBeNull();
		const p2 = call('m', 'set');
		settleDevice(lastCall().id, '{}');
		await expect(p2).resolves.toBeUndefined();
	});

	it('rejects with the error Go names', async () => {
		const p = secureStorage.get('');
		settleDevice(lastCall().id, JSON.stringify({ error: 'TypeError', message: "a key can't be empty" }));
		const e = await p.catch((e: Error) => e);
		expect(e).toBeInstanceOf(Error);
		expect((e as Error).name).toBe('TypeError');
		expect((e as Error).message).toBe("a key can't be empty");
	});

	it('listens: Go hears the first listener and the last', async () => {
		calls.length = 0;
		const battery = nativeModule<Battery>('battery');
		const got: unknown[] = [];
		const off1 = battery.on('change', (v) => got.push(['a', v]));
		const off2 = battery.on('change', (v) => got.push(['b', v]));
		expect(calls).toEqual([['module.listen', 'battery', 'change', true]]);
		moduleEvent(JSON.stringify({ module: 'battery', event: 'change', value: 42 }));
		moduleEvent(JSON.stringify({ module: 'battery', event: 'other', value: 1 }));
		expect(got).toEqual([
			['a', 42],
			['b', 42],
		]);
		off1();
		off1();
		expect(calls.length).toBe(1);
		off2();
		expect(calls.at(-1)).toEqual(['module.listen', 'battery', 'change', false]);
		moduleEvent(JSON.stringify({ module: 'battery', event: 'change', value: 43 }));
		expect(got.length).toBe(2);
		await settle();
	});

	it('is not a thenable, and is read-only', async () => {
		const m = nativeModule('x');
		expect((m as unknown as { then?: unknown }).then).toBeUndefined();
		await expect(Promise.resolve(m)).resolves.toBe(m);
		expect(() => {
			(m as Record<string, unknown>).y = 1;
		}).toThrow(TypeError);
	});
});

describe('native modules in a browser', () => {
	it('rejects calls with NotSupportedError, and never hears events', async () => {
		const m = web.nativeModule<Battery>('battery');
		expect(m.available).toBe(false);
		const e = await m.state().catch((e: Error) => e);
		expect((e as Error).name).toBe('NotSupportedError');
		expect(typeof m.on('change', () => {})).toBe('function');
		const s = await web.secureStorage.set('k', 'v').catch((e: Error) => e);
		expect((s as Error).name).toBe('NotSupportedError');
		expect(web.secureStorage.available).toBe(false);
	});
});
