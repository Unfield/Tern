<script lang="ts" generics="T">
	import { fromAction } from 'svelte/attachments';
	import type { Snippet } from 'svelte';
	import { tick, untrack } from 'svelte';
	import { anchorAt, Heights, restore, scrollFor, visibleRange, type Align, type Anchor } from './virtual.js';

	type Props = {
		items: T[];
		/** Every row's height in pixels, when rows all have one height: the fastest list. Leave it out for rows of their own heights, which the list measures. */
		rowHeight?: number;
		/** The height assumed for a row until it has been measured (without rowHeight). */
		estimatedRowHeight?: number;
		/** A row's identity, such as its id: measured heights and the scroll position follow it when rows are added above. Its index by default. */
		key?: (item: T, index: number) => unknown;
		/** The list's height, such as '24rem'. */
		height?: string;
		/** Labels the scrolling region. */
		label: string;
		/** Rows rendered beyond the visible ones, each way. */
		overscan?: number;
		/** Rows rendered on the server, before the list knows its height. */
		initial?: number;
		row: Snippet<[T, number]>;
		/** True while the list is scrolled to its end; bind it. */
		atEnd?: boolean;
		/** True while the list is scrolled to its start; bind it. */
		atStart?: boolean;
		/** Keeps the list at its end as items are added and as its last rows grow, until the user scrolls up. */
		follow?: boolean;
		/** Called when the reader comes within threshold pixels of the start, to load earlier items. A returned Promise holds the next call until it settles; after that, the next call waits for the first row to change or for the reader to leave the start and come back. */
		onreachstart?: () => unknown;
		/** Called when the reader comes within threshold pixels of the end, to load more. Like onreachstart, the next call waits for the returned Promise and then for the last row to change or the reader to come back. */
		onreachend?: () => unknown;
		/** How close to an end, in pixels, calls onreachstart and onreachend. */
		threshold?: number;
		class?: string;
		onscroll?: (e: Event) => void;
	};
	let {
		items,
		rowHeight,
		estimatedRowHeight,
		key,
		height = '24rem',
		label,
		overscan = 8,
		initial = 30,
		row,
		atEnd = $bindable(true),
		atStart = $bindable(true),
		follow = false,
		onreachstart,
		onreachend,
		threshold = 300,
		class: klass = '',
		onscroll
	}: Props = $props();

	const fixed = $derived(rowHeight !== undefined);
	const estimate = $derived(rowHeight ?? estimatedRowHeight ?? 48);
	const keyOf = (item: T, i: number): unknown => (key ? key(item, i) : i);

	let scroller = $state<HTMLDivElement>();
	let top = $state(0);
	let viewport = $state(0);
	// The offsets live outside Svelte's state; version says they changed.
	let version = $state(0);
	const heights = new Heights();
	let keys: unknown[] = [];
	let index = new Map<unknown, number>();
	// Measured heights by key, so a row keeps its height when rows are added above it.
	const measured = new Map<unknown, number>();

	function rebuild(next: unknown[]) {
		keys = next;
		index = new Map(next.map((k, i) => [k, i]));
		const est = estimate;
		heights.reset(fixed ? next.map(() => rowHeight!) : next.map((k) => measured.get(k) ?? est));
		version++;
	}

	const range = $derived.by(() => {
		void version;
		if (!viewport) return [0, Math.min(items.length, initial)] as const;
		return visibleRange(heights, top, viewport, overscan);
	});
	const first = $derived(range[0]);
	const slice = $derived(items.slice(range[0], range[1]));
	const total = $derived.by(() => {
		void version;
		return heights.total;
	});
	const shift = $derived.by(() => {
		void version;
		return heights.offset(first);
	});

	// Where a scrollToIndex or scrollToEnd wants to be, while rows on the
	// way are still being measured and move the target.
	let target: { kind: 'end' } | { kind: 'index'; i: number; align: Align } | null = null;
	let settle: ReturnType<typeof setTimeout> | undefined;
	const endSlack = $derived(rowHeight ?? 24);

	// Clamped here: a scroll position past the end reads back as set in
	// Tern Native until the view has scrolled.
	const clamp = (y: number) => (scroller ? Math.max(0, Math.min(y, scroller.scrollHeight - scroller.clientHeight)) : y);
	function place(y: number) {
		if (!scroller) return;
		scroller.scrollTop = clamp(y);
		measure();
	}

	function aim() {
		if (!scroller || !target) return;
		const t = target;
		// A jump up the list leaves the end, as the reader's own scrolling does: rows that load or grow after it
		// keep the row in its place rather than following the end.
		if (t.kind !== 'end') stuck = false;
		place(t.kind === 'end' ? scroller.scrollHeight : scrollFor(heights, t.i, t.align, scroller.scrollTop, scroller.clientHeight));
		// Corrections stop once the rows on the way have stopped changing.
		clearTimeout(settle);
		settle = setTimeout(() => (target = null), 600);
	}

	// Reach start and end: a call each time the reader comes near; the next
	// waits for the returned Promise, or for the rows at that end to change.
	let ready = false;
	let armStart = true;
	let armEnd = true;
	let busyStart = false;
	let busyEnd = false;
	// The rows at an end: two, as the first row can stay while the rows after it change, such as a chat's day
	// separator when earlier messages of that day load, or another conversation of the same day opens.
	const edgeOf = (k: unknown[], which: 'start' | 'end') => (which === 'start' ? k.slice(0, 2) : k.slice(-2));
	const moved = (a: unknown[], b: unknown[]) => a.length !== b.length || a.some((x, i) => x !== b[i]);
	function reach(which: 'start' | 'end', fn: () => unknown) {
		if (which === 'start') armStart = false;
		else armEnd = false;
		// The row at that end now: the next call waits for it to change, or for
		// the reader to leave and come back. A loader that resolves at once
		// with nothing new would otherwise be called again in a loop of
		// microtasks that leaves the page no time for anything else.
		const edge = edgeOf(keys, which);
		const r = fn();
		if (r && typeof (r as Promise<unknown>).then === 'function') {
			if (which === 'start') busyStart = true;
			else busyEnd = true;
			const done = () => {
				if (which === 'start') {
					busyStart = false;
					if (moved(edgeOf(keys, 'start'), edge)) armStart = true;
				} else {
					busyEnd = false;
					if (moved(edgeOf(keys, 'end'), edge)) armEnd = true;
				}
				tick().then(() => measure());
			};
			(r as Promise<unknown>).then(done, done);
		}
	}

	// Whether the reader is at the end: only their scrolling up unsticks it,
	// not rows that grew under them before the list caught up.
	let stuck = true;
	let lastTop = 0;
	function measure(scrolled = false) {
		if (!scroller) return;
		top = scroller.scrollTop;
		viewport = scroller.clientHeight;
		const below = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight;
		if (below < endSlack) stuck = true;
		else if (scrolled && top < lastTop - 1) stuck = false;
		else if (!follow) stuck = false;
		lastTop = top;
		atEnd = stuck;
		atStart = scroller.scrollTop < endSlack;
		// Not while rows just changed and the place is about to be corrected.
		if (!ready || correcting) return;
		const nearStart = scroller.scrollTop < threshold;
		const nearEnd = below < threshold;
		if (onreachstart && nearStart && armStart && !busyStart && items.length) reach('start', onreachstart);
		else if (!nearStart && !busyStart) armStart = true;
		if (onreachend && nearEnd && armEnd && !busyEnd && items.length) reach('end', onreachend);
		else if (!nearEnd && !busyEnd) armEnd = true;
	}

	/** Scrolls to the last row. */
	export function scrollToEnd() {
		if (!scroller) return;
		target = { kind: 'end' };
		aim();
	}

	/** Scrolls to the first row. */
	export function scrollToStart() {
		target = null;
		stuck = false;
		place(0);
	}

	/** Scrolls the row at index into view: to the start, center or end of the list, or as little as needed. Rows not measured yet are estimated, then corrected. */
	export function scrollToIndex(i: number, align: Align = 'nearest') {
		if (!scroller || i < 0 || i >= items.length) return;
		target = { kind: 'index', i, align };
		aim();
	}

	/** Scrolls the row with this key (see key) into view; false when no row has it. */
	export function scrollToKey(k: unknown, align: Align = 'nearest'): boolean {
		const i = index.get(k);
		if (i === undefined) return false;
		scrollToIndex(i, align);
		return true;
	}

	/** The index of the row with this key, or -1. */
	export function indexOf(k: unknown): number {
		return index.get(k) ?? -1;
	}

	// The rows' heights, measured as they render.
	let rowObserver: ResizeObserver | undefined;
	function resized(entries: ResizeObserverEntry[]) {
		if (!scroller || fixed) return;
		const before: Anchor | null = anchorAt(heights, keys, scroller.scrollTop);
		const wasEnd = stuck;
		let changed = false;
		for (const e of entries) {
			const el = e.target as HTMLElement;
			const i = Number(el.getAttribute('data-index'));
			if (!(i >= 0 && i < keys.length)) continue;
			const h = el.getBoundingClientRect().height;
			if (!h) continue; // hidden, such as in a closed tab: keep what was known
			measured.set(keys[i], h);
			if (heights.set(i, h)) changed = true;
		}
		if (!changed) return;
		// Inside the observer's loop, changing Svelte's state would render rows
		// the loop can't measure any more. Write what the new heights move now,
		// so the reader sees no jump, and let Svelte catch up after.
		if (space) space.style.height = `${heights.total}px`;
		if (rowsEl) rowsEl.style.translate = `0 ${heights.offset(first)}px`;
		let y: number | null = null;
		if (target) y = target.kind === 'end' ? scroller.scrollHeight : scrollFor(heights, target.i, target.align, scroller.scrollTop, scroller.clientHeight);
		else if (follow && wasEnd) y = scroller.scrollHeight;
		else if (before) y = restore(heights, index, before);
		if (y !== null && Math.abs(clamp(y) - scroller.scrollTop) >= 0.5) scroller.scrollTop = clamp(y);
		lastTop = scroller.scrollTop;
		if (target) {
			clearTimeout(settle);
			settle = setTimeout(() => (target = null), 600);
		}
		if (!later) later = setTimeout(() => {
			later = undefined;
			version++;
			measure();
		});
	}
	let later: ReturnType<typeof setTimeout> | undefined;
	let space = $state<HTMLDivElement>();
	let rowsEl = $state<HTMLDivElement>();

	// After rows changed size or were added: back to where the reader was.
	let correcting = 0;
	function correct(before: Anchor | null, wasEnd: boolean) {
		correcting++;
		tick().then(() => {
			correcting--;
			if (!scroller) return;
			if (target) return aim();
			if (follow && wasEnd) return place(scroller.scrollHeight);
			if (!before) return;
			const y = restore(heights, index, before);
			if (y !== null && Math.abs(y - scroller.scrollTop) >= 0.5) place(y);
			else measure();
		});
	}

	function observe(el: HTMLElement) {
		if (typeof ResizeObserver === 'undefined') return;
		rowObserver ??= new ResizeObserver(resized);
		const ro = rowObserver;
		ro.observe(el);
		return { destroy: () => ro.unobserve(el) };
	}

	$effect(() => {
		if (!scroller) return;
		const el = scroller;
		const ro = new ResizeObserver(() => {
			const wasEnd = stuck;
			measure();
			if (follow && wasEnd) place(el.scrollHeight);
		});
		ro.observe(el);
		untrack(() => {
			// Open at the end, before the reader could seem to be near the start.
			if (follow && stuck) place(el.scrollHeight);
			else measure();
		});
		queueMicrotask(() => {
			ready = true;
			measure();
		});
		return () => ro.disconnect();
	});
	$effect(() => () => {
		clearTimeout(later);
		rowObserver?.disconnect();
		rowObserver = undefined;
		clearTimeout(settle);
	});

	// New or changed items: the reader stays on the row they were looking
	// at, or at the end with follow.
	$effect.pre(() => {
		const next = items.map(keyOf);
		void rowHeight;
		void estimate;
		untrack(() => {
			const firstChanged = moved(edgeOf(keys, 'start'), edgeOf(next, 'start'));
			const lastChanged = moved(edgeOf(keys, 'end'), edgeOf(next, 'end'));
			let before = scroller && keys.length ? anchorAt(heights, keys, scroller.scrollTop) : null;
			// The reader is on the first row, which stays first while rows come in right after it, such as a
			// chat's day separator when earlier messages of that day load: keep the row that followed it in its
			// place instead, or the reader would be taken to the new rows.
			if (scroller && before && keys.length > 1 && before.key === keys[0] && next[0] === keys[0] && next.indexOf(keys[1]) > 1) {
				before = { key: keys[1], delta: scroller.scrollTop - heights.offset(1) };
			}
			const wasEnd = stuck;
			rebuild(next);
			if (firstChanged && !busyStart) armStart = true;
			if (lastChanged && !busyEnd) armEnd = true;
			if (!scroller) return;
			if (before && !(follow && wasEnd) && !target) {
				// Render the rows of the place the reader will be at, not the old offset's.
				const y = restore(heights, index, before);
				if (y !== null) top = y;
			}
			correct(before, wasEnd);
		});
	});
</script>

<!-- A scrolling region must take focus, so keyboard users can scroll it. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (scrolling by wheel, touch or keys stops a scroll to a row) -->
<div
	bind:this={scroller}
	class="tern-virtual {klass}"
	style:height
	tabindex="0"
	role="region"
	aria-label={label}
	onscroll={(e) => {
		measure(true);
		onscroll?.(e);
	}}
	onwheel={() => (target = null)}
	ontouchstart={() => (target = null)}
	onkeydown={() => (target = null)}
>
	<div class="space" bind:this={space} style:height="{total}px">
		<div role="list" class="rows" bind:this={rowsEl} style:translate="0 {shift}px">
			{#if fixed}
				{#each slice as item, i (first + i)}
					<div role="listitem" class="row fixed" style:height="{rowHeight}px" aria-setsize={items.length} aria-posinset={first + i + 1}>{@render row(item, first + i)}</div>
				{/each}
			{:else}
				{#each slice as item, i (key ? keyOf(item, first + i) : first + i)}
					<div role="listitem" class="row" data-index={first + i} aria-setsize={items.length} aria-posinset={first + i + 1} {@attach fromAction(observe)}>{@render row(item, first + i)}</div>
				{/each}
			{/if}
		</div>
	</div>
</div>

<style>
	.tern-virtual {
		position: relative;
		overflow: auto;
		overscroll-behavior: contain;
		/* The list keeps the reader's place itself. */
		overflow-anchor: none;
	}
	.tern-virtual:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.space {
		position: relative;
		min-width: fit-content;
	}
	.rows {
		position: absolute;
		inset: 0 0 auto 0;
		min-width: fit-content;
	}
	.row {
		box-sizing: border-box;
		/* Margins of the content count in the measured height. */
		display: flow-root;
	}
	.row.fixed {
		overflow: hidden;
	}
</style>
