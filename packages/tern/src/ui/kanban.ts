// Moving cards between a board's columns, for Kanban: by drag and drop and
// by the keyboard.

export type KanbanID = string | number;

export type KanbanCard = {
	id: KanbanID;
	title: string;
	description?: string;
	[key: string]: unknown;
};

export type KanbanColumn<C extends KanbanCard = KanbanCard> = {
	id: KanbanID;
	title: string;
	cards: C[];
	/** A work-in-progress limit: more cards than this shows the column over its limit. */
	limit?: number;
};

/** A card that moved: its id, the columns it left and joined, and its index in the new column. */
export type KanbanMove = { id: KanbanID; from: KanbanID; to: KanbanID; index: number };

/** Where a card is: its column's index and its index in the column. */
export type Place = { col: number; index: number };

export function locate(columns: KanbanColumn[], id: KanbanID): Place | null {
	for (let col = 0; col < columns.length; col++) {
		const index = columns[col]!.cards.findIndex((c) => c.id === id);
		if (index >= 0) return { col, index };
	}
	return null;
}

/**
 * Moves a card to a column, at index among the column's other cards
 * (clamped). Returns new columns, sharing the cards; the same columns if
 * the card isn't on the board.
 */
export function moveCard<C extends KanbanCard>(columns: KanbanColumn<C>[], id: KanbanID, to: number, index: number): KanbanColumn<C>[] {
	const at = locate(columns, id);
	if (!at || to < 0 || to >= columns.length) return columns;
	const card = columns[at.col]!.cards[at.index]!;
	const next = columns.map((c) => ({ ...c, cards: c.cards.filter((x) => x.id !== id) }));
	const cards = next[to]!.cards;
	cards.splice(Math.max(0, Math.min(index, cards.length)), 0, card);
	return next;
}

/**
 * Where an arrow key takes a picked-up card: up and down within its
 * column, left and right to the next column at about the same height,
 * Home and End to the column's top and bottom. null for other keys.
 */
export function keyTarget(columns: KanbanColumn[], from: Place, key: string): Place | null {
	const len = (col: number) => columns[col]!.cards.length;
	switch (key) {
		case 'ArrowUp':
			return { col: from.col, index: Math.max(0, from.index - 1) };
		case 'ArrowDown':
			return { col: from.col, index: Math.min(len(from.col) - 1, from.index + 1) };
		case 'Home':
			return { col: from.col, index: 0 };
		case 'End':
			return { col: from.col, index: len(from.col) - 1 };
		case 'ArrowLeft':
		case 'ArrowRight': {
			const col = from.col + (key === 'ArrowRight' ? 1 : -1);
			if (col < 0 || col >= columns.length) return from;
			// The other column doesn't hold the card yet: it can go after its last card.
			return { col, index: Math.min(from.index, len(col)) };
		}
	}
	return null;
}

/** The index to drop at in a list whose items' vertical middles are mids, for a pointer at y. */
export function dropIndex(mids: number[], y: number): number {
	let i = 0;
	while (i < mids.length && y > mids[i]!) i++;
	return i;
}

/**
 * Where a drag ends when nothing can be measured (Tern Native, where
 * getBoundingClientRect returns zeros): the column by how far it moved
 * sideways in column widths, the index by how far it moved down in
 * typical card heights.
 */
export function estimateDrop(columns: KanbanColumn[], from: Place, dx: number, dy: number, columnStride: number, cardStride: number): Place {
	const col = Math.max(0, Math.min(columns.length - 1, from.col + Math.round(dx / columnStride)));
	const others = columns[col]!.cards.length - (col === from.col ? 1 : 0);
	return { col, index: Math.max(0, Math.min(others, from.index + Math.round(dy / cardStride))) };
}
