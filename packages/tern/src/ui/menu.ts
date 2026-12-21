/** An entry in a Menu, ContextMenu or Menubar. */
export type MenuItem = {
	/** The text; also what typing a letter jumps to. */
	label?: string;
	onselect?: () => void;
	/** Makes the item a link. */
	href?: string;
	danger?: boolean;
	disabled?: boolean;
	/** A keyboard shortcut to show, such as "⌘K". It's only shown: bind the key yourself. */
	shortcut?: string;
	/** For type "checkbox" or "radio": whether it's checked. Flip it in onselect. */
	checked?: boolean;
	type?: 'checkbox' | 'radio';
	/** Items of a submenu, opened with ArrowRight, Enter or by hovering. */
	items?: MenuItem[];
	/** Draws a line instead of an item. */
	separator?: boolean;
	/** Starts a labelled group of the items after it. */
	heading?: string;
};

export type MenuClose = { all: boolean; returnFocus: boolean };

// A touch that a drag took over. ContextMenu opens on a long press, and a
// SortableList starts a drag when a long press then moves: the list says
// which pointer it took, and a ContextMenu waiting on that pointer stops
// waiting, or closes the menu that pointer opened.
const takers = new Set<(pointerId: number) => void>();

/** Tells the context menus that a drag took the pointer pointerId: one that pointer was opening doesn't open, or closes. */
export function takePress(pointerId: number) {
	for (const fn of takers) fn(pointerId);
}

/** Calls fn with each pointer a drag takes; returns the function that stops it. */
export function onPressTaken(fn: (pointerId: number) => void): () => void {
	takers.add(fn);
	return () => takers.delete(fn);
}

/** How long a touch is held, in milliseconds, before a ContextMenu opens. */
export const LONG_PRESS = 550;
