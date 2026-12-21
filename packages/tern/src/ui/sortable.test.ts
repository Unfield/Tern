import { describe, expect, it } from 'vitest';
import { dropTarget, edgeSpeed, evenOrders, keyStep, moveOrder, orderBetween, reorder, shiftFor, slotOffset } from './sortable.js';

describe('orderBetween', () => {
	it('splits the gap, with 0 and 1 for missing neighbours', () => {
		expect(orderBetween()).toBe(0.5);
		expect(orderBetween(undefined, 0.5)).toBe(0.25);
		expect(orderBetween(0.5)).toBe(0.75);
		expect(orderBetween(0.25, 0.5)).toBe(0.375);
	});
	it('is strictly between, in the open interval (0, 1)', () => {
		for (const [a, b] of [
			[0, 1e-300],
			[0.999999, 1],
			[0.1, 0.1000001],
			[undefined, 5e-324 * 4]
		] as const) {
			const v = orderBetween(a, b);
			expect(v).toBeGreaterThan(a ?? 0);
			expect(v).toBeLessThan(b);
			expect(v).toBeGreaterThan(0);
			expect(v).toBeLessThan(1);
		}
	});
	it('takes values outside [0, 1] as the ends, and non-numbers as missing', () => {
		expect(orderBetween(-3, 2)).toBe(0.5);
		expect(orderBetween(NaN, Infinity)).toBe(0.5);
	});
	it('throws a RangeError when nothing lies between', () => {
		expect(() => orderBetween(0.5, 0.5)).toThrow(RangeError);
		expect(() => orderBetween(0.7, 0.3)).toThrow(RangeError);
		expect(() => orderBetween(1)).toThrow(RangeError);
		expect(() => orderBetween(undefined, 0)).toThrow(RangeError);
		// Adjacent doubles.
		const a = 0.5;
		const b = a + Number.EPSILON / 2;
		expect(b).toBeGreaterThan(a);
		expect(() => orderBetween(a, b)).toThrow(RangeError);
	});
	it('runs out after repeated inserts into one gap, and only then', () => {
		let lo = 0.5;
		const hi = 0.75;
		let n = 0;
		for (;;) {
			try {
				const v = orderBetween(lo, hi);
				expect(v > lo && v < hi).toBe(true);
				lo = v;
				n++;
			} catch (e) {
				expect(e).toBeInstanceOf(RangeError);
				break;
			}
		}
		expect(n).toBeGreaterThan(40);
		expect(n).toBeLessThan(60);
	});
});

describe('orders', () => {
	it('spaces a whole list evenly', () => {
		expect(evenOrders(3)).toEqual([0.25, 0.5, 0.75]);
		expect(evenOrders(0)).toEqual([]);
		const o = evenOrders(1000);
		expect(o.every((v, i) => v > 0 && v < 1 && (i === 0 || v > o[i - 1]!))).toBe(true);
	});
	it('gives a moved row an order between its new neighbours', () => {
		const orders = [0.2, 0.4, 0.6, 0.8];
		expect(moveOrder(orders, 0, 2)).toBeCloseTo(0.7); // between 0.6 and 0.8
		expect(moveOrder(orders, 3, 0)).toBeCloseTo(0.1); // before 0.2
		expect(moveOrder(orders, 0, 3)).toBeCloseTo(0.9); // after 0.8
		expect(moveOrder(orders, 2, 1)).toBeCloseTo(0.3);
		expect(moveOrder([0.2, undefined, 0.6], 2, 1)).toBeCloseTo(0.6); // next has no order: up to 1
		expect(() => moveOrder([0.5, 0.5, 0.1], 2, 1)).toThrow(RangeError);
	});
});

describe('reorder', () => {
	it('moves an item to its final index, without changing the input', () => {
		const a = ['a', 'b', 'c', 'd'];
		expect(reorder(a, 0, 2)).toEqual(['b', 'c', 'a', 'd']);
		expect(reorder(a, 3, 0)).toEqual(['d', 'a', 'b', 'c']);
		expect(reorder(a, 1, 1)).toEqual(a);
		expect(reorder(a, 1, 99)).toEqual(['a', 'c', 'd', 'b']);
		expect(reorder(a, 9, 0)).toEqual(a);
		expect(a).toEqual(['a', 'b', 'c', 'd']);
	});
	it('agrees with the preview: the shifted rows and the dragged row land where reorder puts them', () => {
		// Rows of different heights with a gap of 4.
		const heights = [40, 60, 40, 80, 40];
		const tops: number[] = [];
		let y = 0;
		for (const h of heights) {
			tops.push(y);
			y += h + 4;
		}
		for (let from = 0; from < heights.length; from++) {
			for (let to = 0; to < heights.length; to++) {
				const stride = heights[from]! + 4;
				const shown = heights.map((_, i) => (i === from ? tops[i]! + slotOffset(tops, heights, from, to) : tops[i]! + shiftFor(i, from, to, stride)));
				const order = heights.map((_, i) => i).sort((a, b) => shown[a]! - shown[b]!);
				expect(order).toEqual(reorder([0, 1, 2, 3, 4], from, to));
				// Packed with no overlaps: each row starts where the one above ends, plus the gap.
				for (let k = 1; k < order.length; k++) expect(shown[order[k]!]).toBe(shown[order[k - 1]!]! + heights[order[k - 1]!]! + 4);
			}
		}
	});
});

describe('dragging', () => {
	const tops = [0, 50, 100, 150];
	const heights = [40, 40, 40, 40];
	it('drops past the middles the dragged row crossed', () => {
		expect(dropTarget(tops, heights, 0, 20)).toBe(0);
		expect(dropTarget(tops, heights, 0, 71)).toBe(1);
		expect(dropTarget(tops, heights, 0, 500)).toBe(3);
		expect(dropTarget(tops, heights, 3, 169)).toBe(3);
		expect(dropTarget(tops, heights, 3, 119)).toBe(2);
		expect(dropTarget(tops, heights, 3, -10)).toBe(0);
	});
	it('drops at the very end and the very start, for rows of the same height or not', () => {
		// The dragged row's bottom on the last row's bottom, as the list clamps it.
		for (const hs of [
			[40, 40, 40, 40],
			[40, 60, 30, 40],
			[60, 40, 40, 30]
		]) {
			const ts: number[] = [];
			hs.forEach((h, i) => ts.push(i ? ts[i - 1]! + hs[i - 1]! + 4 : 0));
			const end = ts[3]! + hs[3]!;
			for (const from of [0, 1, 2]) expect(dropTarget(ts, hs, from, end - hs[from]! / 2)).toBe(3);
			for (const from of [1, 2, 3]) expect(dropTarget(ts, hs, from, hs[from]! / 2)).toBe(0);
		}
	});
	it('gives the row dragged last an order after the last one', () => {
		const orders = evenOrders(4);
		const order = moveOrder(orders, 0, 3);
		expect(order).toBeGreaterThan(orders[3]!);
		expect(order).toBeLessThan(1);
		expect(moveOrder(orders, 1, 3)).toBeGreaterThan(orders[3]!);
	});
	it('steps with the keys', () => {
		expect(keyStep(0, 'ArrowUp', 4)).toBe(0);
		expect(keyStep(1, 'ArrowUp', 4)).toBe(0);
		expect(keyStep(3, 'ArrowDown', 4)).toBe(3);
		expect(keyStep(1, 'ArrowDown', 4)).toBe(2);
		expect(keyStep(2, 'Home', 4)).toBe(0);
		expect(keyStep(0, 'End', 4)).toBe(3);
		expect(keyStep(0, 'x', 4)).toBeNull();
	});
});

describe('edgeSpeed', () => {
	it('scrolls near the edges, faster closer to them', () => {
		expect(edgeSpeed(300, 0, 600, 48, 16)).toBe(0);
		expect(edgeSpeed(0, 0, 600, 48, 16)).toBe(-16);
		expect(edgeSpeed(-50, 0, 600, 48, 16)).toBe(-16);
		expect(edgeSpeed(24, 0, 600, 48, 16)).toBe(-8);
		expect(edgeSpeed(600, 0, 600, 48, 16)).toBe(16);
		expect(edgeSpeed(590, 0, 600, 48, 16)).toBeGreaterThan(0);
		expect(edgeSpeed(552, 0, 600, 48, 16)).toBe(0);
		// A short area splits its height between the two edges.
		expect(edgeSpeed(30, 0, 60, 48, 16)).toBe(0);
		expect(edgeSpeed(5, 0, 60, 48, 16)).toBeLessThan(0);
	});
});
