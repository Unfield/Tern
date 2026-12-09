<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';
	import { untrack } from 'svelte';

	type Props = {
		items: T[];
		/** Every row's height in pixels. Rows must all be this tall. */
		rowHeight: number;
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
		/** Keeps the list at its end as items are added, until the user scrolls up. */
		follow?: boolean;
		class?: string;
		onscroll?: (e: Event) => void;
	};
	let { items, rowHeight, height = '24rem', label, overscan = 8, initial = 30, row, atEnd = $bindable(true), follow = false, class: klass = '', onscroll }: Props = $props();

	let scroller = $state<HTMLDivElement>();
	let top = $state(0);
	let viewport = $state(0);

	const first = $derived(viewport ? Math.max(0, Math.floor(top / rowHeight) - overscan) : 0);
	const last = $derived(viewport ? Math.min(items.length, Math.ceil((top + viewport) / rowHeight) + overscan) : Math.min(items.length, initial));
	const slice = $derived(items.slice(first, last));

	function measure() {
		if (!scroller) return;
		top = scroller.scrollTop;
		viewport = scroller.clientHeight;
		atEnd = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < rowHeight;
	}

	/** Scrolls to the last row. */
	export function scrollToEnd() {
		if (!scroller) return;
		scroller.scrollTop = scroller.scrollHeight;
		measure();
	}

	/** Scrolls the row at index into view. */
	export function scrollToIndex(index: number, align: 'start' | 'center' | 'nearest' = 'nearest') {
		if (!scroller) return;
		const y = index * rowHeight;
		const h = scroller.clientHeight;
		if (align === 'start') scroller.scrollTop = y;
		else if (align === 'center') scroller.scrollTop = y - h / 2 + rowHeight / 2;
		else if (y < scroller.scrollTop) scroller.scrollTop = y;
		else if (y + rowHeight > scroller.scrollTop + h) scroller.scrollTop = y + rowHeight - h;
		measure();
	}

	$effect(() => {
		if (!scroller) return;
		const ro = new ResizeObserver(measure);
		ro.observe(scroller);
		measure();
		return () => ro.disconnect();
	});

	// New items: stay at the end if the list was there.
	$effect.pre(() => {
		void items.length;
		untrack(() => {
			if (follow && atEnd) queueMicrotask(scrollToEnd);
		});
	});
</script>

<!-- A scrolling region must take focus, so keyboard users can scroll it. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div
	bind:this={scroller}
	class="tern-virtual {klass}"
	style:height
	tabindex="0"
	role="region"
	aria-label={label}
	onscroll={(e) => {
		measure();
		onscroll?.(e);
	}}
>
	<div class="space" style:height="{items.length * rowHeight}px">
		<div role="list" class="rows" style:translate="0 {first * rowHeight}px">
			{#each slice as item, i (first + i)}
				<div role="listitem" class="row" style:height="{rowHeight}px" aria-setsize={items.length} aria-posinset={first + i + 1}>{@render row(item, first + i)}</div>
			{/each}
		</div>
	</div>
</div>

<style>
	.tern-virtual {
		position: relative;
		overflow: auto;
		overscroll-behavior: contain;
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
		overflow: hidden;
	}
</style>
