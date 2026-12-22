<script lang="ts">
	import type { Snippet } from 'svelte';
	import MenuList from './MenuList.svelte';
	import { LONG_PRESS, onPressTaken, type MenuItem } from './menu.js';
	import { native } from '../device/index.js';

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

	// Tern Native shows the platform's own menu (UIContextMenuInteraction,
	// a PopupMenu) from these items, flattened: rows and submenus become
	// plain items, headings and separators are left out.
	function flat(list: MenuItem[]): MenuItem[] {
		return list.flatMap((it) => (it.separator || it.heading ? [] : it.row ? flat(it.row) : it.items ? flat(it.items) : [it]));
	}
	const nativeItems = $derived(native ? flat(items) : []);

	function release(e: PointerEvent) {
		cancelPress();
		if (openedBy === e.pointerId) openedBy = null;
	}

	function keydown(e: KeyboardEvent) {
		if ((e.key === 'F10' && e.shiftKey) || e.key === 'ContextMenu') {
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
			e.preventDefault();
			// Android fires contextmenu on a long press, before the timer below.
			const by = press?.id ?? null;
			cancelPress();
			openAt(e.clientX, e.clientY, by);
		},
		onpointerdown: (e: PointerEvent) => {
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
	{#if nativeItems.length}
		<!-- Tern Native: the platform's own context menu (see docs/native/gestures.md). -->
		<span hidden data-native-contextmenu>
			{#each nativeItems as it, i (i)}
				{#if it.href && !it.disabled}
					<a href={it.href} tabindex="-1" aria-label={it.ariaLabel} data-native-role={it.danger ? 'destructive' : undefined} onclick={() => it.onselect?.()}>{it.label}</a>
				{:else}
					<button type="button" tabindex="-1" aria-label={it.ariaLabel} disabled={it.disabled} data-native-role={it.danger ? 'destructive' : undefined} onclick={() => it.onselect?.()}>{it.checked ? `✓ ${it.label ?? ''}` : it.label}</button>
				{/if}
			{/each}
		</span>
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
