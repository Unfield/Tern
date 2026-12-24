// Keeps a floating surface that stays mounted (a listbox, a tooltip) shown
// for its exit after it closes, so .tern-float's exit can play.

import { untrack } from 'svelte';
import { exitMs, markClosing, unmarkClosing } from './floating.js';

/**
 * shown is true while open() is, and for --tern-duration-exit after,
 * while el() is marked closing (see markClosing). Render and place the
 * surface while shown; everything else (focus, ARIA state) follows open.
 */
export function presence(open: () => boolean, el: () => HTMLElement | undefined) {
	let shown = $state(untrack(open));
	$effect(() => {
		const node = el();
		if (open()) {
			if (node) unmarkClosing(node);
			shown = true;
			return;
		}
		if (!untrack(() => shown)) return;
		const ms = exitMs(node);
		if (!node || !ms) {
			shown = false;
			return;
		}
		markClosing(node);
		const t = setTimeout(() => {
			unmarkClosing(node);
			shown = false;
		}, ms);
		return () => clearTimeout(t);
	});
	return {
		get shown() {
			return shown;
		}
	};
}
