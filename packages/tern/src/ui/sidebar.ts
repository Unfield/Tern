// Which sidebar link marks where the user is.

const trim = (p: string) => (p.length > 1 ? p.replace(/\/+$/, '') : p);

/**
 * The href of the one link where the user is at `at`: the longest href that
 * is `at` or a folder of it, so /audit/42 marks /audit and a sub-link beats
 * its parent. "/" matches only itself. "" when none does.
 */
export function sidebarMatch(hrefs: string[], at: string): string {
	const loc = trim(at);
	let found = '';
	for (const href of hrefs) {
		const h = trim(href);
		const hit = loc === h || (h !== '/' && loc.startsWith(h + '/'));
		if (hit && h.length > found.length) found = h;
	}
	return found;
}

/** aria-current for a link: page on the page itself, true on the section it belongs to. */
export function sidebarCurrent(href: string, match: string, path: string): 'page' | 'true' | undefined {
	if (!match || trim(href) !== match) return undefined;
	return trim(href) === trim(path) ? 'page' : 'true';
}

export function sameHref(a: string, b: string): boolean {
	return trim(a) === trim(b);
}

type Group = { label?: string; id?: string; collapsible?: boolean; items: { href: string; items?: { href: string }[] }[] };

/** The name a group is kept under: its id, else its label. */
export function sidebarGroupId(g: Group): string {
	return g.id ?? g.label ?? '';
}

/** Whether a group can be folded: without a label there is nothing to click. */
export function sidebarFolds(g: Group): boolean {
	return !!g.collapsible && !!g.label;
}

/** The ids of the foldable groups with the link marked by sidebarMatch. */
export function sidebarHere(groups: Group[], match: string): string[] {
	if (!match) return [];
	return groups.filter((g) => sidebarFolds(g) && g.items.some((l) => sameHref(l.href, match) || !!l.items?.some((s) => sameHref(s.href, match)))).map(sidebarGroupId);
}
