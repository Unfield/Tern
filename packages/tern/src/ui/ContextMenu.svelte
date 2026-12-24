<script lang="ts">
	import type { Snippet } from 'svelte';
	import MenuList from './MenuList.svelte';
	import NativeMenu from './NativeMenu.svelte';
	import { LONG_PRESS, onPressTaken, type MenuItem } from './menu.js';
	import { native } from '../device/index.js';
	import { wantsBrowserMenu } from './contextmenu.svelte.js';

	type Props = {
		items: MenuItem[];
		/** Names the menu for screen readers, such as "File actions". */
		label: string;
		/** The area that has the menu. Right-click, a long press, Shift+F10 or the menu key opens it. */
		children: Snippet;
		/** Opens this menu on links inside the area too, instead of the browser's (open in a new tab, copy the link). Fields, selected text and Shift still get the browser's. */
		links?: boolean;
		class?: string;
	};
	let { items, label, children, links = false, class: klass = '' }: Props = $props();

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

	// Tern Native shows the platform's own menu (UIContextMenuInteraction,
	// a popup on Android) from these items: NativeMenu's sections, with a
	// row as a palette and a submenu as the platform's.

	function release(e: PointerEvent) {
		cancelPress();
		if (openedBy === e.pointerId) openedBy = null;
	}

	function keydown(e: KeyboardEvent) {
		if (((e.key === 'F10' && e.shiftKey) || e.key === 'ContextMenu') && !(e.target as Element).closest?.('input, textarea, select, [contenteditable]:not([contenteditable="false"])')) {
			e.preventDefault();
			const r = (e.target as HTMLElement).getBoundingClientRect();
			openAt(r.left + 8, r.bottom);
		}
	}

	// In a browser: right-click, and a long press by the timer below. Tern
	// Native listens to none of these: the host's long press opens its own
	// menu, and a pointer listener there would make the area draggable.
	const web = {
		oncontextmenu: (e: MouseEvent) => {
			// Text fields, links, selected text and Shift keep the browser's menu.
			if (wantsBrowserMenu(e, links)) return cancelPress();
			e.preventDefault();
			// Android fires contextmenu on a long press, before the timer below.
			const by = press?.id ?? null;
			cancelPress();
			openAt(e.clientX, e.clientY, by);
		},
		onpointerdown: (e: PointerEvent) => {
			// iOS doesn't fire contextmenu on a long press.
			if (e.pointerType !== 'touch' || wantsBrowserMenu(e, links)) return;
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
		},
		onpointermove: (e: PointerEvent) => {
			if (press && press.id === e.pointerId && Math.hypot(e.clientX - press.x, e.clientY - press.y) > 8) cancelPress();
		},
		onpointerup: release,
		onpointercancel: release
	};
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="tern-context {klass}" {...native ? {} : web} onkeydown={keydown}>
	{@render children()}
	{#if native && items.length}
		<!-- Tern Native: the platform's own context menu (see docs/native/gestures.md). -->
		<NativeMenu {items} />
	{/if}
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
