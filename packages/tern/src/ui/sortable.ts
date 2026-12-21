// Reordering a list, for SortableList, and the order numbers Matrix keeps
// for a room under a tag (m.tag's order, a number from 0 to 1).

/** A row's identity in a SortableList: a key's value. */
export type SortableKey = string | number;

/** A move in a SortableList: the row's key, its index before and its index in the reordered list. */
export type SortableMove = { key: SortableKey; from: number; to: number };

/**
 * Returns items with the one at from moved so that it ends up at index to
 * (both clamped to the list). The list itself isn't changed.
 */
export function reorder<T>(items: readonly T[], from: number, to: number): T[] {
	const next = items.slice();
	if (from < 0 || from >= next.length) return next;
	const [item] = next.splice(from, 1);
	next.splice(Math.max(0, Math.min(to, next.length)), 0, item!);
	return next;
}

/**
 * A number strictly between prev and next, for an order in (0, 1) such as
 * Matrix's m.tag order: a missing prev is 0 and a missing next is 1, so
 * orderBetween() is 0.5, orderBetween(undefined, 0.5) is 0.25 and
 * orderBetween(0.5) is 0.75. Values outside [0, 1] are taken as 0 and 1,
 * and a value that isn't a finite number as missing.
 *
 * It throws a RangeError when no number lies strictly between: when prev
 * isn't less than next (two rows with the same order), or when the two are
 * so close that a double has nothing between them, which can take as few as about 50
 * moves into the same gap. Then give the list fresh orders with
 * evenOrders and write them all.
 */
export function orderBetween(prev?: number, next?: number): number {
	const lo = clampOrder(prev, 0);
	const hi = clampOrder(next, 1);
	const mid = lo + (hi - lo) / 2;
	if (!(mid > lo && mid < hi)) throw new RangeError(`no order between ${lo} and ${hi}`);
	return mid;
}

function clampOrder(v: number | undefined, missing: number): number {
	if (v === undefined || !Number.isFinite(v)) return missing;
	return Math.min(1, Math.max(0, v));
}

/** Orders for a whole list of count rows, evenly spaced in (0, 1): [0.25, 0.5, 0.75] for three. */
export function evenOrders(count: number): number[] {
	return Array.from({ length: count }, (_, i) => (i + 1) / (count + 1));
}

/**
 * The order for a row moved from index from to index to in a list whose
 * rows have orders (in the list's order, undefined for a row without one):
 * a number between the orders of its new neighbours. It throws like
 * orderBetween when there is none; then renumber with evenOrders.
 */
export function moveOrder(orders: readonly (number | undefined)[], from: number, to: number): number {
	const moved = reorder(orders, from, to);
	const at = Math.max(0, Math.min(to, moved.length - 1));
	return orderBetween(at > 0 ? moved[at - 1] : undefined, moved[at + 1]);
}

/**
 * Where a row dragged from index from lands, given center, the dragged
 * row's middle: below each row whose middle its bottom edge passed going
 * down, and above each whose middle its top edge passed going up. So a row
 * dragged to the end of the list, its bottom on the last row's bottom, is
 * last, as one dragged to the top is first, whatever the rows' heights.
 * tops and heights are the rows' positions before the drag.
 */
export function dropTarget(tops: readonly number[], heights: readonly number[], from: number, center: number): number {
	const half = (heights[from] ?? 0) / 2;
	const top = center - half;
	const bottom = center + half;
	let to = 0;
	for (let i = 0; i < tops.length; i++) {
		if (i === from) continue;
		const middle = tops[i]! + heights[i]! / 2;
		if (i < from ? top > middle : bottom > middle) to++;
	}
	return to;
}

/**
 * How far row i moves aside while the row at from is shown at to: up by
 * stride (the dragged row's height and the gap) for rows it passed going
 * down, down by stride for rows it passed going up, else 0.
 */
export function shiftFor(i: number, from: number, to: number, stride: number): number {
	if (i === from) return 0;
	if (from < to && i > from && i <= to) return -stride;
	if (to < from && i >= to && i < from) return stride;
	return 0;
}

/**
 * How far the row at from moves to take the place at to, from the rows'
 * positions before the move: down to end where the row at to ends, or up
 * to start where it starts.
 */
export function slotOffset(tops: readonly number[], heights: readonly number[], from: number, to: number): number {
	if (to > from) return tops[to]! + heights[to]! - (tops[from]! + heights[from]!);
	if (to < from) return tops[to]! - tops[from]!;
	return 0;
}

/** Where a key moves a picked-up row at index at in a list of count: up, down, to the start or the end. null for other keys. */
export function keyStep(at: number, key: string, count: number): number | null {
	switch (key) {
		case 'ArrowUp':
			return Math.max(0, at - 1);
		case 'ArrowDown':
			return Math.min(count - 1, at + 1);
		case 'Home':
			return 0;
		case 'End':
			return count - 1;
	}
	return null;
}

/**
 * How many pixels a frame to scroll while dragging at y, near the edge of
 * an area from top to bottom: up to max (negative going up) within edge
 * pixels of an edge, faster the closer it is, and 0 away from the edges.
 */
export function edgeSpeed(y: number, top: number, bottom: number, edge: number, max: number): number {
	if (bottom - top < edge * 2) edge = (bottom - top) / 2;
	if (edge <= 0) return 0;
	if (y < top + edge) return -Math.ceil(max * Math.min(1, (top + edge - y) / edge));
	if (y > bottom - edge) return Math.ceil(max * Math.min(1, (y - (bottom - edge)) / edge));
	return 0;
}
