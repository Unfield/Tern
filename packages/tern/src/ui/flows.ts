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
