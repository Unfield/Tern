import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import renderer, { NativeNode, nodes } from './renderer.js';
import { observed } from './observers.js';

function element(tag: string): NativeNode {
	const n = new NativeNode('element', tag);
	nodes.set(n.id, n);
	return n;
}

const g = globalThis as Record<string, unknown>;
const old = g.__tern_host;
afterEach(() => {
	g.__tern_host = old;
});

describe('observers', () => {
	it('asks Go to observe, and calls back with what it sends', () => {
		const calls: unknown[][] = [];
		g.__tern_host = (...args: unknown[]) => void calls.push(args);
		const e = element('div');
		const seen: unknown[] = [];
		const ro = new ResizeObserver((entries) => seen.push(...entries));
		ro.observe(e as never);
		ro.observe(e as never);
		expect(calls).toHaveLength(1);
		const [kind, key, id, what] = calls[0]!;
		expect([kind, id, what]).toEqual(['observe', e.id, 'resize']);
		observed(key as number, '{"w":120,"h":40,"cw":100,"ch":30}');
		expect(seen).toMatchObject([{ target: e, contentRect: { width: 100, height: 30 }, borderBoxSize: [{ inlineSize: 120, blockSize: 40 }] }]);
		ro.disconnect();
		expect(calls[1]).toEqual(['observe', key, e.id, '', '']);
		observed(key as number, '{"w":1,"h":1}');
		expect(seen).toHaveLength(1);
	});

	it('fills bind:clientWidth and bind:contentRect (tern-measure) after a layout', () => {
		const calls: unknown[][] = [];
		g.__tern_host = (...args: unknown[]) => {
			calls.push(args);
			if (args[0] === 'measure') return '{"w":320,"h":200,"cw":318,"ch":198}';
		};
		const e = element('div');
		const got: Record<string, unknown> = {};
		const set = (renderer as unknown as { setAttribute(e: NativeNode, k: string, v: unknown): void }).setAttribute;
		set(e, 'tern-measure', { clientWidth: (v: unknown) => (got.w = v), offsetHeight: (v: unknown) => (got.h = v), contentRect: (v: unknown) => (got.r = v) });
		expect(e.attrs['tern-measure']).toBeUndefined();
		const watch = calls.find((c) => c[0] === 'observe')!;
		observed(watch[1] as number, '{"w":320,"h":200,"cw":300,"ch":180}');
		expect(got).toMatchObject({ w: 318, h: 200, r: { width: 300, height: 180 } });
		set(e, 'tern-measure', null);
		expect(calls.at(-1)).toEqual(['observe', watch[1], e.id, '', '']);
	});

	it('passes an IntersectionObserver its root, margin and thresholds', () => {
		const calls: unknown[][] = [];
		g.__tern_host = (...args: unknown[]) => void calls.push(args);
		const root = element('div');
		const e = element('div');
		const seen: IntersectionObserverEntry[] = [];
		const io = new IntersectionObserver((entries) => seen.push(...entries), { root: root as never, rootMargin: '10px 0px', threshold: [1, 0.5] });
		io.observe(e as never);
		expect(calls[0]!.slice(2)).toEqual([e.id, 'intersect', JSON.stringify({ root: root.id, margin: [10, 0], thresholds: [0.5, 1] })]);
		observed(calls[0]![1] as number, '{"x":0,"y":350,"w":100,"h":100,"in":true,"ratio":0.5,"root":[0,0,400,400]}');
		expect(seen[0]).toMatchObject({ isIntersecting: true, intersectionRatio: 0.5, intersectionRect: { y: 350, height: 50 } });
	});
});
