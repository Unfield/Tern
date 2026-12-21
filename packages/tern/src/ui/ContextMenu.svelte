<script lang="ts">
	import type { Snippet } from 'svelte';
	import MenuList from './MenuList.svelte';
	import { LONG_PRESS, onPressTaken, type MenuItem } from './menu.js';

	type Props = {
		items: MenuItem[];
		/** Names the menu for screen readers, such as "File actions". */
		label: string;
		/** The area that has the menu. Right-click, a long press, Shift+F10 or the menu key opens it. */
		children: Snippet;
		class?: string;
	};
	let { items, label, children, class: klass = '' }: Props = $props();

	const uid = $props.id();
	let at = $state<{ x: number; y: number } | null>(null);
	let returnTo: HTMLElement | null = null;
	let press: { timer: ReturnType<typeof setTimeout>; x: number; y: number; id: number } | null = null;
	// The touch that opened the menu by a long press, while it's down.
	let openedBy: number | null = null;

	function openAt(x: number, y: number, by: number | null = null) {
		returnTo = document.activeElement as HTMLElement | null;
		at = { x, y };
		openedBy = by;
	}

	function cancelPress() {
		if (press) clearTimeout(press.timer);
		press = null;
	}

	// A drag (a SortableList's row) took the touch: the long press was the
	// start of a drag, not a request for the menu.
	$effect(() =>
		onPressTaken((id) => {
			if (press?.id === id) cancelPress();
			if (openedBy === id) {
				openedBy = null;
				at = null;
			}
		})
	);

	function release(e: PointerEvent) {
		cancelPress();
		if (openedBy === e.pointerId) openedBy = null;
	}
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
	class="tern-context {klass}"
	oncontextmenu={(e) => {
		e.preventDefault();
		// Android fires contextmenu on a long press, before the timer below.
		const by = press?.id ?? null;
		cancelPress();
		openAt(e.clientX, e.clientY, by);
	}}
	onkeydown={(e) => {
		if ((e.key === 'F10' && e.shiftKey) || e.key === 'ContextMenu') {
			e.preventDefault();
			const r = (e.target as HTMLElement).getBoundingClientRect();
			openAt(r.left + 8, r.bottom);
		}
	}}
	onpointerdown={(e) => {
		// iOS doesn't fire contextmenu on a long press.
		if (e.pointerType !== 'touch') return;
		cancelPress();
		const { clientX: x, clientY: y, pointerId: id } = e;
		press = {
			x,
			y,
			id,
			timer: setTimeout(() => {
				press = null;
				openAt(x, y, id);
			}, LONG_PRESS)
		};
	}}
	onpointermove={(e) => {
		if (press && press.id === e.pointerId && Math.hypot(e.clientX - press.x, e.clientY - press.y) > 8) cancelPress();
	}}
	onpointerup={release}
	onpointercancel={release}
>
	{@render children()}
</div>
{#if at}
	<MenuList
		{items}
		id="tern-context-{uid}"
		{label}
		anchor={at}
		onclose={(how) => {
			at = null;
			if (how.returnFocus) returnTo?.focus();
		}}
	/>
{/if}

<style>
	.tern-context {
		-webkit-touch-callout: none;
	}
</style>
