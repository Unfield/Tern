<script lang="ts" generics="T">
	import { tick, untrack, type Snippet } from 'svelte';
	import { native } from '../device/index.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import { takePress } from './menu.js';
	import { dropTarget, edgeSpeed, keyStep, shiftFor, slotOffset, type SortableKey, type SortableMove } from './sortable.js';

	type Props = {
		/** The rows, in their order. The list never reorders them: it calls onreorder, and you move the row. */
		items: T[];
		/** A row's identity: the name of a field, such as 'id', or a function of the row and its index. */
		key: keyof T | ((item: T, index: number) => SortableKey);
		/** A row's content. Links and buttons in it work as usual. */
		row: Snippet<[T, number]>;
		/** Names the list for screen readers, such as "Favourites". */
		label: string;
		/** A row's name in the handle's label and the announcements ("Move Design, position 2 of 5"). Its key by default. */
		itemLabel?: (item: T) => string;
		/** Called when a row is dropped somewhere else: its key, its index and its index in the reordered list (see reorder). */
		onreorder?: (move: SortableMove) => void;
		/** Turns reordering off, such as while a move is saved. */
		disabled?: boolean;
		/**
		 * Shows each row's drag handle (true by default). With false, the whole row drags with the mouse and after a long
		 * press on touch, and the handle shows only when the keyboard focuses it, to move the row by keys.
		 */
		handle?: boolean;
		/**
		 * Edit mode, for the page to turn on and off from its own controls, such as a "Reorder" menu item and a "Done"
		 * button (bindable; false by default). In Tern Native it is the platform's reorder mode: each row gets a grip at
		 * its end that drags it, the screen reader's Move up, Move down, Move to top and Move to bottom actions, and taps,
		 * swipe actions and long-press menus in the rows are off. In a browser rows drag as always, and editing shows the
		 * handles of a list with handle={false}.
		 */
		editing?: boolean;
		/** The space between rows, a CSS length; 0.25rem by default. */
		gap?: string;
		class?: string;
	};
	let { items, key, row, label, itemLabel, onreorder, disabled = false, handle: showHandle = true, editing = $bindable(false), gap, class: klass = '' }: Props = $props();

	const uid = $props.id();
	const id = `tern-sortable-${uid}`;
	// How far a mouse moves before a press becomes a drag, and a touch before
	// it's a scroll; how long a touch is held before it can drag (shorter
	// than ContextMenu's long press, so the row lifts first); and the edge
	// where a drag scrolls, with its fastest speed in pixels a frame.
	const THRESHOLD = 5;
	const SLOP = 8;
	const HOLD = 400;
	const EDGE = 48;
	const SPEED = 18;

	const keyOf = (item: T, i: number): SortableKey => (typeof key === 'function' ? key(item, i) : (item[key] as SortableKey));
	const name = (i: number) => {
		const item = items[i];
		if (item === undefined) return '';
		return itemLabel ? itemLabel(item) : String(keyOf(item, i));
	};

	type Drag = { key: SortableKey; from: number; to: number; dy: number; mode: 'pointer' | 'keyboard' };
	let drag = $state<Drag | null>(null);
	// The rows' positions when the drag started, relative to the list.
	let geo = $state.raw<{ tops: number[]; heights: number[]; gap: number } | null>(null);
	// A touch held long enough to drag, before it moves.
	let lifted = $state<SortableKey | null>(null);
	// Set for the frame of a drop, so rows don't glide from where they were shown.
	let settling = $state(false);
	let message = $state('');
	let list = $state<HTMLUListElement>();

	type Press = { id: number; key: SortableKey; index: number; x: number; y: number; top: number; touch: boolean; armed: boolean; timer?: ReturnType<typeof setTimeout>; scroller: HTMLElement | null };
	let press: Press | null = null;
	let lastY = 0;
	let frame = 0;
	let refocusing = false;

	function offset(i: number): number {
		if (!drag || !geo) return 0;
		if (i === drag.from) return drag.mode === 'pointer' ? drag.dy : slotOffset(geo.tops, geo.heights, drag.from, drag.to);
		return shiftFor(i, drag.from, drag.to, geo.heights[drag.from]! + geo.gap);
	}

	function measure() {
		if (!list) return null;
		const lr = list.getBoundingClientRect();
		const rects = [...list.children].filter((el) => (el as HTMLElement).dataset.sortableRow !== undefined).map((el) => el.getBoundingClientRect());
		// Tern Native has no measurements: nothing to drag by.
		if (rects.length !== items.length || !rects.length || rects.some((r) => r.height === 0)) return null;
		const tops = rects.map((r) => r.top - lr.top);
		const heights = rects.map((r) => r.height);
		const gap = rects.length > 1 ? Math.max(0, tops[1]! - tops[0]! - heights[0]!) : 0;
		return { tops, heights, gap };
	}

	function scrollerOf(el: HTMLElement): HTMLElement | null {
		for (let p = el.parentElement; p && p !== document.body && p !== document.documentElement; p = p.parentElement) {
			const o = getComputedStyle(p).overflowY;
			if ((o === 'auto' || o === 'scroll' || o === 'overlay') && p.scrollHeight > p.clientHeight) return p;
		}
		return null;
	}

	function settle() {
		settling = true;
		requestAnimationFrame(() => requestAnimationFrame(() => (settling = false)));
	}

	function commit(d: Drag) {
		settle();
		drag = null;
		geo = null;
		if (d.to !== d.from) onreorder?.({ key: d.key, from: d.from, to: d.to });
	}

	// A drag ends on a pointerup, which clicks whatever is under the row.
	function swallowClick() {
		const stop = (e: Event) => {
			e.preventDefault();
			e.stopPropagation();
		};
		window.addEventListener('click', stop, { capture: true, once: true });
		setTimeout(() => window.removeEventListener('click', stop, true), 0);
	}

	// Pointer: mouse and pen drag once they move; touch drags from the handle
	// at once and elsewhere after a hold, so a swipe still scrolls and a
	// long press still opens a ContextMenu.

	function down(e: PointerEvent, index: number) {
		if (disabled || drag || press || !e.isPrimary || !list) return;
		const touch = e.pointerType === 'touch';
		if (!touch && e.button !== 0) return;
		const t = e.target as Element;
		if (t.closest('input, textarea, select, [contenteditable]:not([contenteditable="false"])')) return;
		const handle = !!t.closest('.handle');
		press = {
			id: e.pointerId,
			key: keyOf(items[index]!, index),
			index,
			x: e.clientX,
			y: e.clientY,
			top: list.getBoundingClientRect().top,
			touch,
			armed: !touch || handle,
			scroller: null
		};
		lastY = e.clientY;
		if (!press.armed) {
			press.timer = setTimeout(() => {
				if (!press) return;
				press.armed = true;
				lifted = press.key;
			}, HOLD);
		}
		window.addEventListener('pointermove', move, true);
		window.addEventListener('pointerup', up, true);
		window.addEventListener('pointercancel', cancel, true);
	}

	function move(e: PointerEvent) {
		if (!press || e.pointerId !== press.id) return;
		lastY = e.clientY;
		if (!drag) {
			const dist = Math.hypot(e.clientX - press.x, e.clientY - press.y);
			if (!press.armed) {
				if (dist > SLOP) release(); // a scroll
				return;
			}
			if (dist < THRESHOLD) return;
			const g = measure();
			if (!g) return release();
			geo = g;
			drag = { key: press.key, from: press.index, to: press.index, dy: 0, mode: 'pointer' };
			lifted = null;
			press.scroller = list ? scrollerOf(list) : null;
			takePress(press.id);
			window.getSelection()?.removeAllRanges();
			window.addEventListener('keydown', escape, true);
			frame = requestAnimationFrame(autoscroll);
		}
		follow();
	}

	function follow() {
		if (!press || !drag || drag.mode !== 'pointer' || !geo || !list) return;
		const { tops, heights } = geo;
		const f = drag.from;
		const n = tops.length;
		const dy = lastY - list.getBoundingClientRect().top - (press.y - press.top);
		drag.dy = Math.max(tops[0]! - tops[f]!, Math.min(tops[n - 1]! + heights[n - 1]! - tops[f]! - heights[f]!, dy));
		drag.to = dropTarget(tops, heights, f, tops[f]! + heights[f]! / 2 + drag.dy);
	}

	function autoscroll() {
		frame = requestAnimationFrame(autoscroll);
		if (!press || !drag) return;
		const s = press.scroller;
		if (s) {
			const r = s.getBoundingClientRect();
			const v = edgeSpeed(lastY, Math.max(0, r.top), Math.min(innerHeight, r.bottom), EDGE, SPEED);
			const before = s.scrollTop;
			if (v) s.scrollTop += v;
			if (s.scrollTop !== before) return follow();
		}
		const v = edgeSpeed(lastY, 0, innerHeight, EDGE, SPEED);
		const before = scrollY;
		if (v) scrollBy(0, v);
		if (scrollY !== before) follow();
	}

	function up(e: PointerEvent) {
		if (!press || e.pointerId !== press.id) return;
		const d = drag;
		// A held touch that didn't move doesn't click: it lifted the row, or opened a menu.
		if (d || (press.touch && lifted !== null)) swallowClick();
		release();
		if (d?.mode === 'pointer') {
			message = tb('tern.ui.sortable.dropped', { item: name(d.from), n: d.to + 1, count: items.length });
			commit(d);
		}
	}

	function cancel(e: PointerEvent) {
		if (!press || e.pointerId !== press.id) return;
		const d = drag;
		release();
		if (d?.mode === 'pointer') drag = null;
	}

	function escape(e: KeyboardEvent) {
		if (e.key !== 'Escape' || drag?.mode !== 'pointer') return;
		e.preventDefault();
		e.stopPropagation();
		const from = drag.from;
		release();
		drag = null;
		message = tb('tern.ui.sortable.cancelled', { item: name(from), n: from + 1, count: items.length });
	}

	function release() {
		if (press?.timer) clearTimeout(press.timer);
		press = null;
		lifted = null;
		cancelAnimationFrame(frame);
		window.removeEventListener('pointermove', move, true);
		window.removeEventListener('pointerup', up, true);
		window.removeEventListener('pointercancel', cancel, true);
		window.removeEventListener('keydown', escape, true);
	}

	// Keyboard: the handle picks the row up and puts it down.

	async function refocus(k: SortableKey) {
		refocusing = true;
		await tick();
		const sel = `[data-key="${typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(String(k)) : String(k)}"] .handle`;
		const el = list?.querySelector<HTMLElement>(sel);
		el?.focus();
		el?.scrollIntoView?.({ block: 'nearest' });
		refocusing = false;
	}

	function keydown(e: KeyboardEvent, index: number) {
		if (disabled) return;
		const k = keyOf(items[index]!, index);
		const count = items.length;
		if (e.key === ' ' || e.key === 'Enter') {
			e.preventDefault();
			if (drag?.mode === 'keyboard') {
				const d = drag;
				// Named before onreorder moves the rows.
				message = tb('tern.ui.sortable.dropped', { item: name(d.from), n: d.to + 1, count });
				commit(d);
				refocus(d.key);
				return;
			}
			if (drag || press) return;
			geo = measure();
			drag = { key: k, from: index, to: index, dy: 0, mode: 'keyboard' };
			message = tb('tern.ui.sortable.picked', { item: name(index), n: index + 1, count });
			return;
		}
		if (drag?.mode !== 'keyboard' || drag.key !== k) return;
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			const from = drag.from;
			drag = null;
			message = tb('tern.ui.sortable.cancelled', { item: name(from), n: from + 1, count });
			return;
		}
		if (e.key === 'Tab') return;
		const to = keyStep(drag.to, e.key, count);
		if (to === null) return;
		e.preventDefault();
		if (to === drag.to) return;
		drag.to = to;
		message = tb('tern.ui.sortable.moved', { item: name(drag.from), n: to + 1, count });
		const handle = e.currentTarget as HTMLElement;
		tick().then(() => handle.scrollIntoView?.({ block: 'nearest' }));
	}

	function blurred(index: number) {
		if (refocusing || drag?.mode !== 'keyboard' || drag.from !== index) return;
		const from = drag.from;
		drag = null;
		message = tb('tern.ui.sortable.cancelled', { item: name(from), n: from + 1, count: items.length });
	}

	// Tern Native's reorder mode (data-native-reorder below): the host
	// moved a row, with its grip or a screen reader's action.
	const reordering = $derived(editing && !disabled);
	const moveLabels = $derived(
		[tb('tern.ui.sortable.moveUp'), tb('tern.ui.sortable.moveDown'), tb('tern.ui.sortable.moveTop'), tb('tern.ui.sortable.moveBottom')].join('|')
	);

	function nativeReorder(e: Event) {
		const d = (e as CustomEvent<{ from?: unknown; to?: unknown } | null>).detail;
		if (!reordering || !d) return;
		const { from, to } = d;
		if (typeof from !== 'number' || typeof to !== 'number' || from === to || to < 0 || to >= items.length) return;
		const item = items[from];
		if (item === undefined) return;
		message = tb('tern.ui.sortable.dropped', { item: name(from), n: to + 1, count: items.length });
		onreorder?.({ key: keyOf(item, from), from, to });
	}

	// The rows changed under a drag, such as a room that arrived: the
	// positions it measured are gone, so the drag ends where it started.
	$effect(() => {
		const now = items;
		untrack(() => {
			if (!drag) return;
			const item = now[drag.from];
			if (now.length !== (geo?.tops.length ?? now.length) || item === undefined || keyOf(item, drag.from) !== drag.key) {
				release();
				drag = null;
			}
		});
	});

	// Once a held touch can drag, its moves drag instead of scrolling the page.
	$effect(() => {
		const el = list;
		if (!el) return;
		const touchmove = (e: TouchEvent) => {
			if (e.cancelable && (drag?.mode === 'pointer' || (press?.touch && press.armed))) e.preventDefault();
		};
		// A long press on a row starts a drag, not the browser's own menu.
		const contextmenu = (e: Event) => {
			if (press?.touch) e.preventDefault();
		};
		const dragstart = (e: Event) => {
			if (!disabled) e.preventDefault();
		};
		el.addEventListener('touchmove', touchmove, { passive: false });
		el.addEventListener('contextmenu', contextmenu);
		el.addEventListener('dragstart', dragstart);
		return () => {
			el.removeEventListener('touchmove', touchmove);
			el.removeEventListener('contextmenu', contextmenu);
			el.removeEventListener('dragstart', dragstart);
			release();
		};
	});
</script>

<div class="tern-sortable {klass}" class:active={drag !== null} class:settling class:bare={!showHandle && !reordering} class:editing={reordering} style:--tern-sortable-gap={gap}>
	<ul
		class="rows"
		aria-label={label}
		bind:this={list}
		data-native-reorder={reordering ? '' : undefined}
		data-native-reorder-labels={reordering ? moveLabels : undefined}
		onreorder={nativeReorder}
	>
		{#each items as item, i (keyOf(item, i))}
			{@const k = keyOf(item, i)}
			{@const y = offset(i)}
			<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
			<li
				class="row"
				class:dragging={drag?.key === k && drag.mode === 'pointer'}
				class:picked={drag?.key === k && drag.mode === 'keyboard'}
				class:lifted={lifted === k}
				data-sortable-row
				data-key={k}
				style:translate={y ? `0 ${y}px` : undefined}
				onpointerdown={(e) => down(e, i)}
			>
				<!-- Tern Native moves rows in its reorder mode (editing), with a grip of its own. -->
				{#if !native}
					<button
						type="button"
						class="handle"
						aria-label={tb('tern.ui.sortable.handle', { item: name(i), n: i + 1, count: items.length })}
						aria-describedby="{id}-help"
						aria-pressed={drag?.key === k && drag.mode === 'keyboard'}
						{disabled}
						onkeydown={(e) => keydown(e, i)}
						onblur={() => blurred(i)}
					>
						<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><circle cx="6" cy="4" r="1.2" /><circle cx="10" cy="4" r="1.2" /><circle cx="6" cy="8" r="1.2" /><circle cx="10" cy="8" r="1.2" /><circle cx="6" cy="12" r="1.2" /><circle cx="10" cy="12" r="1.2" /></svg>
					</button>
				{/if}
				<div class="body">{@render row(item, i)}</div>
			</li>
		{/each}
	</ul>
	{#if !native}
		<span class="tern-sr-only" id="{id}-help">{tb('tern.ui.sortable.help')}</span>
	{/if}
	<span class="tern-sr-only" aria-live="assertive">{message}</span>
</div>

<style>
	/* Positioned, so the screen reader texts inside scroll with it rather than widen the page. */
	.tern-sortable {
		position: relative;
		color: var(--tern-fg);
	}
	.rows {
		display: flex;
		flex-direction: column;
		gap: var(--tern-sortable-gap, 0.25rem);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.row {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.25rem;
		min-width: 0;
		background: var(--tern-surface);
		border-radius: var(--tern-radius-sm);
		/* A long press on a row lifts it: no callout or text selection on touch screens. */
		-webkit-touch-callout: none;
	}
	@media (pointer: coarse) {
		.row {
			-webkit-user-select: none;
			user-select: none;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.row {
			transition:
				translate var(--tern-duration) ease,
				box-shadow var(--tern-duration) ease;
		}
	}
	.active .row,
	.active .handle {
		cursor: grabbing;
	}
	.active {
		-webkit-user-select: none;
		user-select: none;
	}
	.row.dragging,
	.settling .row {
		transition: none;
	}
	.row.dragging,
	.row.lifted {
		z-index: 2;
		border-radius: var(--tern-radius-sm);
		box-shadow:
			0 0 0 1px var(--tern-border-strong),
			var(--tern-shadow-lg);
	}
	.row.picked {
		z-index: 1;
		border-radius: var(--tern-radius-sm);
		box-shadow:
			0 0 0 2px var(--tern-accent),
			var(--tern-shadow-lg);
	}
	.handle {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 2rem;
		padding: 0;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: grab;
		/* The handle drags at once on a touch screen. */
		touch-action: none;
	}
	.handle:hover:not(:disabled) {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.handle:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.handle:disabled {
		cursor: default;
		opacity: 0.4;
	}
	.body {
		flex: 1;
		min-width: 0;
	}
	/* Tern Native's grip covers the end of each row in reorder mode. */
	@media (display-mode: native) {
		.editing .row {
			padding-inline-end: 2.75rem;
		}
	}
	/* Without handles the row is what you grab, and the handle shows only
	   while the keyboard has it, at the row's start as usual. */
	.bare .row {
		cursor: grab;
	}
	.bare .handle:not(:focus-visible):not([aria-pressed='true']) {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
</style>
