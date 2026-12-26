import { fold, matchesFolded } from './options.js';

/** What Command searches in an item. */
type Searchable = { label: string; hint?: string; group?: string; keywords?: string[]; searchOnly?: boolean };

/** An item with its texts folded once, so typing over thousands of items stays fast. */
export type Indexed<T> = { item: T; label: string; text: string };

export function indexCommands<T extends Searchable>(items: T[]): Indexed<T>[] {
	return items.map((item) => {
		const label = fold(item.label);
		return { item, label, text: `${label} ${fold([item.hint ?? '', ...(item.keywords ?? []), item.group ?? ''].join(' '))}` };
	});
}

/**
 * The items a query keeps, best first: labels that start with the query, then
 * labels with its words at the start of words, then labels with them anywhere,
 * then matches in the hint, keywords or group. Items that match equally well
 * keep their order. Without a query, every item that isn't searchOnly.
 * total counts the matches before limit cuts them.
 */
export function searchCommands<T extends Searchable>(index: Indexed<T>[], query: string, limit = Infinity): { items: T[]; total: number } {
	const q = fold(query).trim();
	const cut = Math.max(0, limit);
	if (!q) {
		const all = index.filter((e) => !e.item.searchOnly);
		return { items: all.slice(0, cut).map((e) => e.item), total: all.length };
	}
	const words = q.split(/\s+/);
	const ranks: T[][] = [[], [], [], []];
	let total = 0;
	for (const e of index) {
		if (!matchesFolded(e.text, words)) continue;
		total++;
		const rank = e.label.startsWith(q) ? 0 : matchesFolded(e.label, words, true) ? 1 : matchesFolded(e.label, words) ? 2 : 3;
		ranks[rank]!.push(e.item);
	}
	return { items: ranks.flat().slice(0, cut), total };
}
