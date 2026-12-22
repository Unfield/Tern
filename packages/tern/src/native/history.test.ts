import { describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which
// this test doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import { setHistory } from './web.js';

// The history global natively: web.ts hands every call to the router,
// which keeps the stacks of screens (router.svelte.ts).
describe('history', () => {
	const h = (globalThis as unknown as { history: History }).history;

	it('is there before the router starts', () => {
		expect(h.length).toBeGreaterThanOrEqual(1);
		expect(() => h.back()).not.toThrow();
	});

	it('hands back, forward, go and the entries to the router', () => {
		const calls: unknown[][] = [];
		setHistory({
			length: () => 3,
			state: () => ({ entry: 2 }),
			go: (n) => calls.push(['go', n]),
			entry: (push, state, url) => calls.push([push ? 'push' : 'replace', state, url])
		});
		expect(h.length).toBe(3);
		expect(h.state).toEqual({ entry: 2 });
		h.back();
		h.forward();
		h.go(-2);
		h.go();
		h.pushState({ a: 1 }, '', '?a=1');
		h.replaceState(null, '');
		expect(calls).toEqual([
			['go', -1],
			['go', 1],
			['go', -2],
			['go', 0],
			['push', { a: 1 }, '?a=1'],
			['replace', null, undefined]
		]);
		h.scrollRestoration = 'manual';
		expect(h.scrollRestoration).toBe('manual');
	});
});
