<script lang="ts">
	import { untrack, type Snippet } from 'svelte';

	type Tab = { id: string; label: string; disabled?: boolean };
	type Props = {
		tabs: Tab[];
		/** The selected tab's id; bind it. Defaults to the first tab. */
		value?: string;
		/** Names the tab list for screen readers. */
		label?: string;
		/** Wrap the tabs onto more lines instead of scrolling them sideways, for many tabs that should all stay in view. */
		wrap?: boolean;
		class?: string;
		/** Renders the selected tab's panel. */
		panel: Snippet<[string]>;
	};
	let { tabs, value = $bindable(), label, wrap = false, class: klass = '', panel }: Props = $props();
	const uid = $props.id();
	const selected = $derived(value ?? tabs.find((t) => !t.disabled)?.id);
	const buttons: HTMLButtonElement[] = $state([]);
	let list = $state<HTMLDivElement>();
	// Which ends of a scrolling row have tabs out of view, to fade them.
	let more = $state({ start: false, end: false });

	// Whether the selected tab should stay in view when sizes change: not once
	// the user has scrolled it away.
	let follow = true;
	// Where a scroll of ours is heading, until it gets there.
	let goal: number | undefined;
	// The position of the last scroll event.
	let seen = 0;

	function measure() {
		if (!list || wrap) return;
		const x = Math.abs(list.scrollLeft);
		const next = { start: x > 1, end: x + list.clientWidth < list.scrollWidth - 1 };
		if (next.start !== more.start || next.end !== more.end) more = next;
	}

	// The scroll position that shows the selected tab clear of the fades.
	function aim(): number | undefined {
		const el = buttons[tabs.findIndex((t) => t.id === selected)];
		if (!list || !el || wrap) return;
		// As wide as the fade in the styles below: 2.5rem.
		const edge = 2.5 * (parseFloat(getComputedStyle(document.documentElement).fontSize) || 16);
		// Offsets from the row's start edge, whichever way the text runs.
		const from = rtl() ? list.scrollWidth - (el.offsetLeft + el.offsetWidth) : el.offsetLeft;
		const at = Math.abs(list.scrollLeft);
		let to = at;
		if (from - edge < at) to = from - edge;
		else if (from + el.offsetWidth + edge > at + list.clientWidth) to = from + el.offsetWidth + edge - list.clientWidth;
		return Math.max(0, Math.min(to, list.scrollWidth - list.clientWidth));
	}
	const rtl = () => getComputedStyle(list!).direction === 'rtl';

	function reveal(smooth: boolean) {
		const to = aim();
		if (!list || to === undefined) return;
		follow = true;
		seen = Math.abs(list.scrollLeft);
		if (Math.abs(to - seen) >= 1) {
			goal = to;
			list.scrollTo({ left: rtl() ? -to : to, behavior: smooth ? 'smooth' : 'auto' });
		}
		measure();
	}

	function onscroll() {
		measure();
		if (!list) return;
		const at = Math.abs(list.scrollLeft);
		if (goal !== undefined) {
			if (Math.abs(goal - at) < 1) goal = undefined;
			seen = at;
			return;
		}
		// A late event of a scroll already seen says nothing about the user,
		// and the sizes may have changed since.
		if (Math.abs(at - seen) < 1) return;
		seen = at;
		const to = aim();
		follow = to !== undefined && Math.abs(to - at) < 1;
	}

	// Keep the selected tab in view, with a little of its neighbours, when it
	// changes or the row first shows: a tab picked by the arrow keys or set by
	// the page shouldn't sit under the fade or past the edge.
	let shown = false;
	$effect(() => {
		const el = buttons[tabs.findIndex((t) => t.id === selected)];
		if (!list || !el || wrap) return;
		untrack(() => reveal(shown && !matchMedia('(prefers-reduced-motion: reduce)').matches));
		shown = true;
	});

	// The same when the row gets narrower, or the tabs wider as a font loads.
	$effect(() => {
		if (!list || wrap || typeof ResizeObserver === 'undefined') return;
		const ro = new ResizeObserver(() => (follow ? reveal(false) : measure()));
		ro.observe(list);
		for (const b of buttons) if (b) ro.observe(b);
		// The user takes over from a scroll of ours.
		const row = list;
		const release = () => (goal = undefined);
		row.addEventListener('wheel', release, { passive: true });
		row.addEventListener('pointerdown', release);
		return () => {
			ro.disconnect();
			row.removeEventListener('wheel', release);
			row.removeEventListener('pointerdown', release);
		};
	});

	// The ARIA tabs pattern: arrow keys move and select, Home and End jump.
	function onkeydown(e: KeyboardEvent, i: number) {
		const enabled = tabs.map((t, j) => (t.disabled ? -1 : j)).filter((j) => j >= 0);
		const at = enabled.indexOf(i);
		let next: number | undefined;
		if (e.key === 'ArrowRight') next = enabled[(at + 1) % enabled.length];
		else if (e.key === 'ArrowLeft') next = enabled[(at - 1 + enabled.length) % enabled.length];
		else if (e.key === 'Home') next = enabled[0];
		else if (e.key === 'End') next = enabled[enabled.length - 1];
		if (next === undefined) return;
		e.preventDefault();
		value = tabs[next]!.id;
		buttons[next]?.focus();
	}
</script>

<div class={['tern-tabs', klass, { wrap }]}>
	<div class="bar">
		<div class={['list', { 'fade-start': more.start, 'fade-end': more.end }]} role="tablist" aria-label={label} bind:this={list} {onscroll}>
			{#each tabs as t, i (t.id)}
				<button
					bind:this={buttons[i]}
					type="button"
					role="tab"
					id="tern-tab-{uid}-{t.id}"
					aria-selected={selected === t.id}
					aria-controls="tern-tabpanel-{uid}-{t.id}"
					tabindex={selected === t.id ? 0 : -1}
					disabled={t.disabled}
					onclick={() => (value = t.id)}
					onkeydown={(e) => onkeydown(e, i)}>{t.label}</button
				>
			{/each}
		</div>
	</div>
	{#if selected}
		<div class="panel" role="tabpanel" id="tern-tabpanel-{uid}-{selected}" aria-labelledby="tern-tab-{uid}-{selected}" tabindex="0">
			{@render panel(selected)}
		</div>
	{/if}
</div>

<style>
	/* The line under the tabs, drawn inside the box so a scrolling row
	   doesn't clip the selected tab's mark that sits on it, and outside the
	   row so its fade leaves the line whole. */
	.bar {
		box-shadow: inset 0 -1px var(--tern-border);
	}
	/* More tabs than fit, as on a phone: the row scrolls sideways instead
	   of pushing the page wider. */
	.list {
		display: flex;
		gap: 0.25rem;
		overflow-x: auto;
		overscroll-behavior-x: contain;
		scrollbar-width: none;
		position: relative;
	}
	.list::-webkit-scrollbar {
		display: none;
	}
	/* Tabs past an edge fade out there, a hint that the row scrolls. A mask
	   rather than a gradient over it, so it works on any background. */
	.list.fade-start {
		mask-image: linear-gradient(to right, transparent, #000 2.5rem);
	}
	.list.fade-end {
		mask-image: linear-gradient(to left, transparent, #000 2.5rem);
	}
	.list.fade-start.fade-end {
		mask-image: linear-gradient(to right, transparent, #000 2.5rem, #000 calc(100% - 2.5rem), transparent);
	}
	.list.fade-start:dir(rtl) {
		mask-image: linear-gradient(to left, transparent, #000 2.5rem);
	}
	.list.fade-end:dir(rtl) {
		mask-image: linear-gradient(to right, transparent, #000 2.5rem);
	}
	.list.fade-start.fade-end:dir(rtl) {
		mask-image: linear-gradient(to right, transparent, #000 2.5rem, #000 calc(100% - 2.5rem), transparent);
	}
	/* wrap: every tab stays in view, on as many lines as it takes. */
	.wrap .list {
		flex-wrap: wrap;
		overflow-x: visible;
		padding-bottom: 0.5rem;
	}
	/* A mark on a line under one row of several would float between rows:
	   wrapped tabs are pills, the selected one filled. */
	.wrap [role='tab'] {
		padding: 0.35rem 0.75rem;
		border-radius: 999px;
	}
	.wrap [role='tab'][aria-selected='true'] {
		color: var(--tern-accent);
		background: var(--tern-accent-soft);
	}
	.wrap [role='tab'][aria-selected='true']::after {
		display: none;
	}
	[role='tab'] {
		position: relative;
		flex: none;
		white-space: nowrap;
		padding: 0.55rem 0.8rem;
		border: 0;
		background: transparent;
		font: inherit;
		font-size: 0.875rem;
		font-weight: 550;
		color: var(--tern-muted);
		cursor: pointer;
		border-radius: var(--tern-radius-sm) var(--tern-radius-sm) 0 0;
		transition: color var(--tern-duration);
	}
	[role='tab']:hover:not(:disabled) {
		color: var(--tern-fg);
	}
	[role='tab'][aria-selected='true'] {
		color: var(--tern-fg);
	}
	[role='tab'][aria-selected='true']::after {
		content: '';
		position: absolute;
		left: 0.5rem;
		right: 0.5rem;
		bottom: 0;
		height: 2px;
		border-radius: 2px;
		background: var(--tern-accent);
	}
	[role='tab']:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	[role='tab']:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.tern-tabs {
		min-width: 0;
	}
	.panel {
		padding-top: 1rem;
	}
	.panel:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 4px;
		border-radius: 2px;
	}
</style>
