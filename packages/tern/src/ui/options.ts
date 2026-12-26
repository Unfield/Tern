/** An option in a Combobox or SelectMenu. */
export type Option = {
	value: string;
	label: string;
	/** A second line, such as an email under a name. */
	description?: string;
	disabled?: boolean;
	/** Groups options under this heading. */
	group?: string;
	/** MultiCombobox shows an Avatar before the label: this image, or the label's initials when it is empty. */
	avatar?: string | null;
};

/** Text for comparing: lower case, without accents. */
export function fold(s: string): string {
	return s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase();
}

/** matches, for a text and query words that fold was applied to. With starts, every word must start a word of the text. */
export function matchesFolded(text: string, words: string[], starts = false): boolean {
	let split: string[] | undefined;
	return words.every((q) => (!starts && q.length >= 3 ? text.includes(q) : (split ??= text.split(/[\s\-_/.@]+/)).some((w) => w.startsWith(q))));
}

/** Matches when every word of the query starts a word of the text, or, from three letters, appears anywhere in it. Ignores case and accents. */
export function matches(text: string, query: string): boolean {
	return matchesFolded(fold(text), fold(query).split(/\s+/).filter(Boolean));
}

/** Splits options into groups, keeping their order. */
export function grouped(options: Option[]): { group?: string; options: Option[] }[] {
	const out: { group?: string; options: Option[] }[] = [];
	for (const o of options) {
		const last = out[out.length - 1];
		if (last && last.group === o.group) last.options.push(o);
		else out.push({ group: o.group, options: [o] });
	}
	return out;
}

/** The options a typed query keeps, as Combobox and MultiCombobox filter without onsearch. */
export function filterOptions(options: Option[], query: string): Option[] {
	return query ? options.filter((o) => matches(`${o.label} ${o.description ?? ''}`, query)) : options;
}

/**
 * The index of the option to make active after a key: by a number of rows
 * (clamped to the list), or to the first or last. With no active option,
 * down starts at the first and up at the last. -1 for an empty list.
 */
export function step(count: number, index: number, by: number | 'first' | 'last'): number {
	if (count === 0) return -1;
	if (by === 'first') return 0;
	if (by === 'last') return count - 1;
	if (index < 0) return by > 0 ? 0 : count - 1;
	return Math.max(0, Math.min(count - 1, index + by));
}

/**
 * Runs onsearch a while after the last call, for a combobox's typing.
 * busy(true) comes at once, so the list says "Searching…" rather than
 * "No results" until the results arrive, and busy(false) after the search.
 */
export function debounced(run: (query: string) => void | Promise<unknown>, wait: () => number, busy: (searching: boolean) => void) {
	let timer: ReturnType<typeof setTimeout> | undefined;
	return {
		search(query: string) {
			busy(true);
			clearTimeout(timer);
			timer = setTimeout(async () => {
				busy(true);
				try {
					await run(query);
				} finally {
					busy(false);
				}
			}, wait());
		},
		cancel() {
			clearTimeout(timer);
		}
	};
}
