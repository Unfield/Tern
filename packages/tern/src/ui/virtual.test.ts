import { describe, expect, it } from 'vitest';
import { anchorAt, Heights, restore, scrollFor, visibleRange } from './virtual.js';

// The plain sums, to check the tree against.
const naive = (hs: number[], i: number) => hs.slice(0, i).reduce((a, b) => a + b, 0);

describe('Heights', () => {
	it('sums offsets like the plain sums', () => {
		const hs = Array.from({ length: 37 }, (_, i) => 10 + ((i * 7) % 13));
		const h = new Heights(hs);
		for (let i = 0; i <= hs.length; i++) expect(h.offset(i)).toBe(naive(hs, i));
		expect(h.total).toBe(naive(hs, hs.length));
	});
	it('updates one height', () => {
		const hs = [10, 20, 30, 40, 50];
		const h = new Heights(hs);
		expect(h.set(2, 35)).toBe(5);
		expect(h.set(2, 35)).toBe(0);
		hs[2] = 35;
		for (let i = 0; i <= hs.length; i++) expect(h.offset(i)).toBe(naive(hs, i));
		expect(h.get(2)).toBe(35);
		expect(h.set(9, 1)).toBe(0);
	});
	it('finds the row at an offset', () => {
		const h = new Heights([10, 20, 30, 40]);
		expect(h.indexAt(-5)).toBe(0);
		expect(h.indexAt(0)).toBe(0);
		expect(h.indexAt(9.9)).toBe(0);
		expect(h.indexAt(10)).toBe(1);
		expect(h.indexAt(29)).toBe(1);
		expect(h.indexAt(30)).toBe(2);
		expect(h.indexAt(99)).toBe(3);
		expect(h.indexAt(1000)).toBe(3);
		expect(new Heights([]).indexAt(5)).toBe(0);
	});
	it('agrees with a linear search on random heights', () => {
		let seed = 7;
		const rnd = () => ((seed = (seed * 1103515245 + 12345) % 2 ** 31) / 2 ** 31) * 100;
		const hs = Array.from({ length: 300 }, () => Math.round(rnd()) + 1);
		const h = new Heights(hs);
		for (let k = 0; k < 200; k++) {
			const y = rnd() * 150;
			let i = 0;
			while (i + 1 < hs.length && naive(hs, i + 1) <= y) i++;
			expect(h.indexAt(y)).toBe(i);
		}
	});
});

describe('visibleRange', () => {
	it('covers the viewport and overscan', () => {
		const h = new Heights(Array(100).fill(20));
		expect(visibleRange(h, 0, 100, 0)).toEqual([0, 6]);
		expect(visibleRange(h, 205, 100, 2)).toEqual([8, 18]);
		expect(visibleRange(h, 1990, 100, 3)).toEqual([96, 100]);
		expect(visibleRange(new Heights(), 0, 100, 3)).toEqual([0, 0]);
	});
});

describe('anchoring', () => {
	it('keeps the row in view when older rows are prepended', () => {
		const keys = ['c', 'd', 'e', 'f'];
		const h = new Heights([40, 40, 40, 40]);
		// Scrolled 10px into d.
		const a = anchorAt(h, keys, 50)!;
		expect(a).toEqual({ key: 'd', delta: 10 });
		const after = ['a', 'b', ...keys];
		const h2 = new Heights([30, 70, 40, 40, 40, 40]);
		const index = new Map(after.map((k, i) => [k, i]));
		expect(restore(h2, index, a)).toBe(30 + 70 + 40 + 10);
	});
	it('follows a row measured above it', () => {
		const keys = [0, 1, 2, 3];
		const h = new Heights([50, 50, 50, 50]);
		const a = anchorAt(h, keys, 120)!;
		expect(a).toEqual({ key: 2, delta: 20 });
		h.set(0, 90);
		expect(restore(h, (k) => keys.indexOf(k as number), a)).toBe(160);
	});
	it('has nothing to restore when the row is gone', () => {
		const h = new Heights([50]);
		expect(restore(h, new Map(), { key: 'x', delta: 0 })).toBeNull();
		expect(anchorAt(new Heights(), [], 0)).toBeNull();
	});
});

describe('scrollFor', () => {
	const h = new Heights([100, 50, 200, 50, 300, 100]);
	it('aligns a row', () => {
		expect(scrollFor(h, 2, 'start', 0, 200)).toBe(150);
		expect(scrollFor(h, 2, 'end', 0, 200)).toBe(150);
		expect(scrollFor(h, 3, 'center', 0, 200)).toBe(350 + 25 - 100);
		expect(scrollFor(h, 0, 'end', 0, 200)).toBe(0);
	});
	it('scrolls only as far as needed with nearest', () => {
		expect(scrollFor(h, 1, 'nearest', 0, 200)).toBe(0);
		expect(scrollFor(h, 3, 'nearest', 0, 200)).toBe(400 - 200);
		expect(scrollFor(h, 0, 'nearest', 300, 200)).toBe(0);
		// Taller than the viewport: its start.
		expect(scrollFor(h, 4, 'nearest', 0, 200)).toBe(400);
	});
	it('stays within what can scroll', () => {
		expect(scrollFor(h, 5, 'start', 0, 200)).toBe(800 - 200);
	});
});
