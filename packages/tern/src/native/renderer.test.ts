import { beforeEach, describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which a
// test of the nodes doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import renderer, { dispatch, drain, NativeNode, nodes } from './renderer.js';
import { haptics, native } from './device.js';
import { haptics as webHaptics, native as webNative } from '../device/index.js';
import { pan, type PanEvent } from '../device/pan.js';
import './web.js';

// settle lets promise callbacks run (web.js replaced the timers with the host's).
async function settle() {
	for (let i = 0; i < 10; i++) await Promise.resolve();
}

function element(tag: string): NativeNode {
	const n = new NativeNode('element', tag);
	nodes.set(n.id, n);
	return n;
}

// Operations as [kind, ...args] lists, from the flat array drain returns.
const ARGS = [2, 2, 1, 1, 3, 1, 2, 3, 2, 2, 2, 3, 1, 2, 1, 2, 2, 2, 1, 2, 1, 3];
function ops(): (string | number)[][] {
	const flat = drain();
	const out: (string | number)[][] = [];
	for (let i = 0; i < flat.length; ) {
		const k = flat[i] as number;
		out.push(flat.slice(i, i + 1 + ARGS[k]!));
		i += 1 + ARGS[k]!;
	}
	return out;
}

describe('native renderer: attributes', () => {
	it("removes a boolean attribute Svelte sets to false, as a browser's property does", () => {
		drain();
		const r = renderer as unknown as { setAttribute(e: NativeNode, k: string, v: unknown): void };
		const b = element('button');
		r.setAttribute(b, 'disabled', true);
		r.setAttribute(b, 'disabled', false);
		r.setAttribute(b, 'hidden', false);
		r.setAttribute(b, 'aria-hidden', false);
		expect(ops()).toEqual([
			[7, b.id, 'disabled', ''],
			[8, b.id, 'disabled'],
			[7, b.id, 'aria-hidden', 'false'],
		]);
		expect(b.disabled).toBe(false);
		expect(b.hasAttribute('hidden')).toBe(false);
	});
});

describe('native renderer: gestures and feedback', () => {
	beforeEach(() => {
		drain();
	});

	it('ends a refresh when the promises of its handlers settle', async () => {
		const list = element('main');
		const item = element('div');
		item.parent = list;
		let resolve!: () => void;
		list.addEventListener('refresh', () => new Promise<void>((r) => (resolve = r)));
		expect(ops()).toEqual([[9, list.id, 'refresh']]);
		dispatch(item.id, 'refresh');
		await Promise.resolve();
		expect(ops()).toEqual([]);
		resolve();
		await settle();
		expect(ops()).toEqual([[20, item.id]]);
	});

	it('waits for event.waitUntil, and ends at once without a promise', async () => {
		const list = element('main');
		let resolve!: () => void;
		const fn = (e: { waitUntil(p: PromiseLike<unknown>): void }) => e.waitUntil(new Promise<void>((r) => (resolve = r)));
		list.addEventListener('refresh', fn as never);
		drain();
		dispatch(list.id, 'refresh');
		expect(ops()).toEqual([]);
		resolve();
		await settle();
		expect(ops()).toEqual([[20, list.id]]);

		list.removeEventListener('refresh', fn as never);
		expect(ops()).toEqual([[10, list.id, 'refresh']]);
		list.addEventListener('refresh', () => undefined);
		drain();
		dispatch(list.id, 'refresh');
		expect(ops()).toEqual([[20, list.id]]);
	});

	it('tells the host about listeners an action adds, once per type', () => {
		const card = element('div');
		const a = () => {};
		const b = () => {};
		card.addEventListener('pointermove', a);
		card.addEventListener('pointermove', b);
		card.removeEventListener('pointermove', a);
		expect(ops()).toEqual([[9, card.id, 'pointermove']]);
		card.removeEventListener('pointermove', b);
		expect(ops()).toEqual([[10, card.id, 'pointermove']]);
	});

	it('plays haptics and vibrations through the host', () => {
		expect(native).toBe(true);
		haptics.impact('light');
		haptics.impact();
		haptics.selection();
		haptics.notification('error');
		(navigator as unknown as { vibrate(p: number | number[]): boolean }).vibrate([200, 100.6, -5]);
		(navigator as unknown as { vibrate(p: number | number[]): boolean }).vibrate(0);
		expect(ops()).toEqual([
			[19, 0, 'light'],
			[19, 0, 'medium'],
			[19, 0, 'selection'],
			[19, 0, 'error'],
			[19, 0, 'vibrate:200,100,0'],
			[19, 0, 'vibrate:'],
		]);
	});

	it('does nothing for haptics on the web', () => {
		expect(webNative).toBe(false);
		webHaptics.impact('heavy');
		webHaptics.selection();
		webHaptics.notification();
		expect(ops()).toEqual([]);
	});

	it('pan reports translation and velocity from pointer events', () => {
		const card = element('div');
		const seen: PanEvent[] = [];
		const action = pan(card, (e) => seen.push(e));
		const ptr = (type: string, x: number, y: number, t: number) =>
			dispatch(card.id, type, { clientX: x, clientY: y, pointerId: 1, button: 0, timeStamp: t });
		ptr('pointerdown', 10, 10, 0);
		ptr('pointermove', 20, 10, 50);
		ptr('pointermove', 60, 30, 100);
		ptr('pointerup', 60, 30, 100);
		expect(seen.map((e) => e.phase)).toEqual(['start', 'move', 'move', 'end']);
		expect(seen[2]).toMatchObject({ x: 60, y: 30, dx: 50, dy: 20, vx: 500, vy: 200 });
		action.destroy();
		ptr('pointerdown', 0, 0, 200);
		expect(seen.length).toBe(4);
	});
});
