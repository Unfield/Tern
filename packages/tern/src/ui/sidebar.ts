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
