// Pure logic for Stepper, Checklist and Banner.

export type StepStatus = 'done' | 'current' | 'upcoming' | 'error';

/** A step's status from its place: before the current one is done, after it upcoming; error wins over both. */
export function stepStatus(index: number, current: number, error?: boolean): StepStatus {
	if (error) return 'error';
	if (index < current) return 'done';
	if (index === current) return 'current';
	return 'upcoming';
}

/** Keeps a step index inside 0..count-1. */
export function clampStep(index: number, count: number): number {
	if (count <= 0) return 0;
	return Math.max(0, Math.min(count - 1, Math.trunc(index)));
}

/** How many items are done, and the index of the first open one (-1 when all are done). */
export function checklistProgress(items: readonly { done: boolean }[]): { done: number; total: number; next: number } {
	let done = 0;
	let next = -1;
	items.forEach((it, i) => {
		if (it.done) done++;
		else if (next < 0) next = i;
	});
	return { done, total: items.length, next };
}

/** The localStorage key a dismissed banner is remembered under. */
export function bannerKey(id: string): string {
	return `tern.banner.${id}`;
}

/**
 * The inline script that hides a dismissed banner before the page paints.
 * It runs in <head> and adds a style rule, so the server-rendered banner is
 * never shown. Values are JSON-encoded with < escaped, so nothing closes the
 * script element.
 */
export function bannerScript(id: string): string {
	const key = JSON.stringify(bannerKey(id)).replace(/</g, '\\u003c');
	const sel = JSON.stringify(`[data-tern-banner=${JSON.stringify(id)}]{display:none!important}`).replace(/</g, '\\u003c');
	return `<script>try{if(localStorage.getItem(${key})){var s=document.createElement("style");s.textContent=${sel};document.head.appendChild(s)}}catch(e){}</script>`;
}

/** Where an element sits relative to the one being removed. */
export type Place = 'before' | 'inside' | 'after';

/**
 * Picks where focus goes when an element is removed: the first candidate
 * after it in document order, or failing that the last one before it.
 * Candidates are in document order.
 */
export function focusTarget<T>(candidates: readonly T[], place: (c: T) => Place): T | undefined {
	let before: T | undefined;
	for (const c of candidates) {
		const p = place(c);
		if (p === 'after') return c;
		if (p === 'before') before = c;
	}
	return before;
}

const focusable =
	'a[href], button:not([disabled]), input:not([disabled]):not([type=hidden]), select:not([disabled]), textarea:not([disabled]), summary, [tabindex]:not([tabindex="-1"])';

/**
 * Finds where focus should go once el is removed, when focus is inside it:
 * the next focusable element, the closest preceding one, or <main> (made
 * focusable with tabindex=-1 for this). Call it before removing el and
 * focus the result after.
 */
export function focusAfterRemoving(el: Element | null | undefined): HTMLElement | undefined {
	if (!el || typeof document === 'undefined' || !el.contains(document.activeElement)) return undefined;
	const all = Array.from(document.querySelectorAll<HTMLElement>(focusable)).filter((c) => c.getClientRects().length > 0 && !c.closest('[inert]'));
	const target = focusTarget(all, (c) => {
		if (el.contains(c)) return 'inside';
		return el.compareDocumentPosition(c) & Node.DOCUMENT_POSITION_FOLLOWING ? 'after' : 'before';
	});
	return target ?? focusMain();
}

/** The page's <main>, made focusable with tabindex=-1 if it isn't. */
export function focusMain(): HTMLElement | undefined {
	if (typeof document === 'undefined') return undefined;
	const main = document.querySelector<HTMLElement>('main');
	if (main && !main.hasAttribute('tabindex')) main.tabIndex = -1;
	return main ?? undefined;
}
