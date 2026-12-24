// Positions a floating element (a popover, menu or tooltip) next to an
// anchor element or a point, flipping to the other side and shifting along
// it to stay in the viewport. The floating element is position: fixed,
// usually in the top layer through the Popover API.

import { native } from '../device/index.js';

export type Side = 'top' | 'bottom' | 'left' | 'right';
export type Align = 'start' | 'center' | 'end';

export type FloatingOptions = {
	side?: Side;
	align?: Align;
	/** The gap between the anchor and the floating element, in pixels. */
	offset?: number;
	/** The space kept free at the viewport's edges, in pixels. */
	padding?: number;
	/** Make the floating element at least as wide as the anchor. */
	matchWidth?: boolean;
};

type Rect = { x: number; y: number; width: number; height: number };

const opposite: Record<Side, Side> = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' };

/** Computes where the floating element goes. Exported for tests. */
export function compute(anchor: Rect, size: { width: number; height: number }, viewport: { width: number; height: number }, o: FloatingOptions = {}) {
	const { side = 'bottom', align = 'start', offset = 6, padding = 8 } = o;
	const place = (s: Side) => {
		const vertical = s === 'top' || s === 'bottom';
		let x: number;
		let y: number;
		if (vertical) {
			y = s === 'bottom' ? anchor.y + anchor.height + offset : anchor.y - size.height - offset;
			x = align === 'start' ? anchor.x : align === 'end' ? anchor.x + anchor.width - size.width : anchor.x + (anchor.width - size.width) / 2;
		} else {
			x = s === 'right' ? anchor.x + anchor.width + offset : anchor.x - size.width - offset;
			y = align === 'start' ? anchor.y : align === 'end' ? anchor.y + anchor.height - size.height : anchor.y + (anchor.height - size.height) / 2;
		}
		return { x, y };
	};
	const fits = (s: Side, p: { x: number; y: number }) =>
		s === 'bottom' ? p.y + size.height <= viewport.height - padding : s === 'top' ? p.y >= padding : s === 'right' ? p.x + size.width <= viewport.width - padding : p.x >= padding;

	let chosen = side;
	let p = place(side);
	if (!fits(side, p)) {
		const q = place(opposite[side]);
		if (fits(opposite[side], q)) {
			chosen = opposite[side];
			p = q;
		}
	}
	// Shift along the side to stay on screen.
	const clamp = (v: number, min: number, max: number) => Math.max(min, Math.min(v, Math.max(min, max)));
	p.x = clamp(p.x, padding, viewport.width - size.width - padding);
	p.y = clamp(p.y, padding, viewport.height - size.height - padding);
	return { x: Math.round(p.x), y: Math.round(p.y), side: chosen };
}

/**
 * Keeps el next to anchor while it is shown: on scroll, resize and size
 * changes. Returns a function that stops. el gets data-side with the side
 * it ended up on, for styles.
 */
export function float(el: HTMLElement, anchor: Element | { x: number; y: number }, o: FloatingOptions = {}): () => void {
	// Tern Native places it in its top layer, next to the anchor.
	const native = el as HTMLElement & { anchorTo?: (a: unknown, o?: FloatingOptions) => void };
	if (typeof native.anchorTo === 'function') {
		native.anchorTo(anchor, o);
		return () => native.anchorTo!(null);
	}
	el.style.position = 'fixed';
	el.style.margin = '0';
	el.style.inset = 'auto';
	// The side it asks for until it is placed, so it opens out of the
	// anchor (.tern-float) from its first frame.
	el.dataset.side = o.side ?? 'bottom';
	el.dataset.align = o.align ?? 'start';
	const update = () => {
		const r: Rect = anchor instanceof Element ? anchor.getBoundingClientRect() : { x: anchor.x, y: anchor.y, width: 0, height: 0 };
		if (o.matchWidth) {
			// As wide as the anchor's border box, with the list's own padding and border inside.
			el.style.boxSizing = 'border-box';
			el.style.minWidth = `${r.width}px`;
		}
		const pos = compute(r, { width: el.offsetWidth, height: el.offsetHeight }, { width: document.documentElement.clientWidth, height: window.innerHeight }, o);
		el.style.left = `${pos.x}px`;
		el.style.top = `${pos.y}px`;
		const flipped = first && el.dataset.side !== pos.side;
		el.dataset.side = pos.side;
		if (flipped) reenter(el);
		first = false;
	};
	let first = true;
	update();
	let frame = 0;
	const schedule = () => {
		cancelAnimationFrame(frame);
		frame = requestAnimationFrame(update);
	};
	window.addEventListener('scroll', schedule, { capture: true, passive: true });
	window.addEventListener('resize', schedule);
	const ro = new ResizeObserver(schedule);
	ro.observe(el);
	if (anchor instanceof Element) ro.observe(anchor);
	return () => {
		cancelAnimationFrame(frame);
		window.removeEventListener('scroll', schedule, { capture: true });
		window.removeEventListener('resize', schedule);
		ro.disconnect();
	};
}

/**
 * Shows a combobox's listbox as a popover under its field, as wide as the
 * field at least, and calls away on a press outside both. Returns a
 * function that stops.
 */
export function dropdown(list: HTMLElement, field: Element, away: () => void): () => void {
	list.showPopover?.();
	const stop = float(list, field, { side: 'bottom', align: 'start', offset: 4, matchWidth: true });
	const down = (e: PointerEvent) => {
		const t = e.target as Node;
		if (!list.contains(t) && !field.contains(t)) away();
	};
	document.addEventListener('pointerdown', down, true);
	return () => {
		stop();
		document.removeEventListener('pointerdown', down, true);
	};
}

/** The elements inside root that can take focus, in order. */
export function focusables(root: Element): HTMLElement[] {
	return Array.from(
		root.querySelectorAll<HTMLElement>(
			'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
		)
	).filter((el) => el.offsetParent !== null || el === document.activeElement);
}

/** Keeps Tab inside root, as modal dialogs need. Call it from keydown. */
export function trapTab(root: Element, e: KeyboardEvent) {
	if (e.key !== 'Tab') return;
	const list = focusables(root);
	if (list.length === 0) return;
	const first = list[0]!;
	const last = list[list.length - 1]!;
	if (e.shiftKey && document.activeElement === first) {
		e.preventDefault();
		last.focus();
	} else if (!e.shiftKey && document.activeElement === last) {
		e.preventDefault();
		first.focus();
	}
}

// A surface that flipped to the other side as it was placed starts its
// entry again from that side, so it still opens out of its anchor.
function reenter(el: HTMLElement) {
	if (!el.classList.contains('tern-float') || el.dataset.closing !== undefined) return;
	el.style.transition = 'none';
	el.style.opacity = '0';
	el.style.transform = 'var(--tern-float-shift) scale(0.96)';
	void el.offsetWidth;
	el.style.transition = el.style.opacity = el.style.transform = '';
}

/**
 * How long a floating surface (.tern-float) takes to close: the
 * --tern-duration-exit token, 0 under prefers-reduced-motion and in Tern
 * Native, whose menus and popovers use the platform's own motion.
 */
export function exitMs(el: Element | null | undefined): number {
	if (native || !el || typeof getComputedStyle !== 'function') return 0;
	const v = getComputedStyle(el).getPropertyValue('--tern-duration-exit').trim();
	const n = parseFloat(v);
	if (!n) return 0;
	return v.endsWith('ms') ? n : v.endsWith('s') ? n * 1000 : n;
}

/**
 * Marks a floating surface as closing: it plays .tern-float's exit (a fade
 * and scale back into its anchor), takes no clicks, and is hidden from
 * assistive technology and focus at once, so nothing waits for the motion.
 * Its floating surfaces inside (an open submenu) close with it.
 */
export function markClosing(el: HTMLElement) {
	for (const e of [el, ...el.querySelectorAll<HTMLElement>('.tern-float')]) {
		e.dataset.closing = '';
		e.setAttribute('aria-hidden', 'true');
		e.inert = true;
	}
}

/** Undoes markClosing, for a surface that opens again before it closed. */
export function unmarkClosing(el: HTMLElement) {
	for (const e of [el, ...el.querySelectorAll<HTMLElement>('.tern-float')]) {
		if (e.dataset.closing === undefined) continue;
		delete e.dataset.closing;
		e.removeAttribute('aria-hidden');
		e.inert = false;
	}
}

/** The event a surface gets when it opens again during its exit (floatOut). */
export const REOPEN = 'tern-float-reopen';

/**
 * A Svelte out transition for a floating surface that an {#if} removes:
 * out:floatOut keeps it for --tern-duration-exit while .tern-float's exit
 * plays. Nothing else waits: focus has moved and Escape has done its work.
 * Opened again before it is gone, Svelte keeps the same element, and it is
 * open again.
 */
export function floatOut(node: HTMLElement): () => { duration: number } {
	// A function, so Svelte asks again at every exit.
	return () => {
		const duration = exitMs(node);
		if (duration) {
			markClosing(node);
			// Svelte gives the element its inert back when the exit is
			// called off.
			const mo = new MutationObserver(() => {
				if (node.inert) return;
				mo.disconnect();
				unmarkClosing(node);
				node.dispatchEvent(new Event(REOPEN));
			});
			mo.observe(node, { attributes: true, attributeFilter: ['inert'] });
		}
		return { duration };
	};
}
