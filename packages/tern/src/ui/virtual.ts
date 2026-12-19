// The arithmetic of VirtualList: where each row starts when rows have
// heights of their own, which row is at a scroll position, and where to
// scroll so that the row the reader was looking at stays put.

/**
 * The heights of n rows in a Fenwick tree: the offset of a row and the row
 * at an offset take O(log n), and so does changing one row's height.
 */
export class Heights {
	private tree: Float64Array;
	private h: Float64Array;
	private n = 0;

	constructor(heights: ArrayLike<number> = []) {
		this.tree = new Float64Array(1);
		this.h = new Float64Array(0);
		this.reset(heights);
	}

	/** Replaces every height, in O(n). */
	reset(heights: ArrayLike<number>) {
		const n = heights.length;
		this.n = n;
		this.h = Float64Array.from(heights);
		const t = new Float64Array(n + 1);
		for (let i = 1; i <= n; i++) {
			t[i] = t[i]! + this.h[i - 1]!;
			const j = i + (i & -i);
			if (j <= n) t[j] = t[j]! + t[i]!;
		}
		this.tree = t;
	}

	get length() {
		return this.n;
	}

	/** Row i's height. */
	get(i: number): number {
		return this.h[i] ?? 0;
	}

	/** Sets row i's height; returns by how much it changed. */
	set(i: number, height: number): number {
		if (i < 0 || i >= this.n) return 0;
		const d = height - this.h[i]!;
		if (d === 0) return 0;
		this.h[i] = height;
		for (let j = i + 1; j <= this.n; j += j & -j) this.tree[j] = this.tree[j]! + d;
		return d;
	}

	/** Where row i starts: the sum of the heights before it. offset(length) is the total. */
	offset(i: number): number {
		let s = 0;
		for (let j = Math.min(Math.max(0, i), this.n); j > 0; j -= j & -j) s += this.tree[j]!;
		return s;
	}

	get total(): number {
		return this.offset(this.n);
	}

	/** The row at y: the last row that starts at or before y, clamped to the rows. */
	indexAt(y: number): number {
		if (this.n === 0) return 0;
		if (y <= 0) return 0;
		// Binary lifting: the largest i with offset(i) <= y.
		let i = 0;
		let rest = y;
		let step = 1;
		while (step * 2 <= this.n) step *= 2;
		for (; step > 0; step >>= 1) {
			const j = i + step;
			if (j <= this.n && this.tree[j]! <= rest) {
				i = j;
				rest -= this.tree[j]!;
			}
		}
		return Math.min(i, this.n - 1);
	}
}

/** The rows to render for a scroll position: [first, last), with overscan rows each way. */
export function visibleRange(h: Heights, top: number, viewport: number, overscan: number): [number, number] {
	if (h.length === 0) return [0, 0];
	const a = h.indexAt(top);
	const b = h.indexAt(top + viewport) + 1;
	return [Math.max(0, a - overscan), Math.min(h.length, b + overscan)];
}

/** A place in the list: a row by its key, and how far the scroll position is past its top. */
export type Anchor = { key: unknown; delta: number };

/** The row at the top of the viewport, to come back to after the rows change. */
export function anchorAt(h: Heights, keys: readonly unknown[], top: number): Anchor | null {
	if (h.length === 0) return null;
	const i = h.indexAt(top);
	return { key: keys[i], delta: top - h.offset(i) };
}

/**
 * The scroll position that keeps the anchor's row where it was, once the
 * rows above it were added, removed or measured; null when the row is gone.
 */
export function restore(h: Heights, index: Map<unknown, number> | ((key: unknown) => number), anchor: Anchor): number | null {
	const i = typeof index === 'function' ? index(anchor.key) : (index.get(anchor.key) ?? -1);
	if (i < 0) return null;
	return h.offset(i) + anchor.delta;
}

export type Align = 'start' | 'center' | 'end' | 'nearest';

/** The scroll position that shows row i as align asks, clamped to what can scroll. */
export function scrollFor(h: Heights, i: number, align: Align, top: number, viewport: number): number {
	const y = h.offset(i);
	const rh = h.get(i);
	let t: number;
	switch (align) {
		case 'start':
			t = y;
			break;
		case 'end':
			t = y + rh - viewport;
			break;
		case 'center':
			t = y + rh / 2 - viewport / 2;
			break;
		default:
			if (y < top) t = y;
			else if (y + rh > top + viewport) t = rh > viewport ? y : y + rh - viewport;
			else t = top;
	}
	return Math.max(0, Math.min(t, h.total - viewport));
}
