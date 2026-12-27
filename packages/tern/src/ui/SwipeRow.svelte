<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native, type PanEvent, type PanHandler } from '../device/index.js';
	import Menu from './Menu.svelte';
	import type { MenuItem } from './menu.js';

	export type SwipeAction = {
		label: string;
		onselect: () => void;
		/** The action's color: neutral, accent, success, warning or danger (red, and destructive natively). */
		tone?: 'neutral' | 'accent' | 'success' | 'warning' | 'danger';
		/** An SF Symbol name for the native action, such as "trash" or "archivebox" (see Icons in the native docs). */
		icon?: string;
	};

	type Props = {
		/** Actions behind the row's start, revealed by swiping toward the end. The first is the full swipe's. */
		leading?: SwipeAction[];
		/** Actions behind the row's end, revealed by swiping toward the start. The first is the full swipe's. */
		trailing?: SwipeAction[];
		/** Names the row in its actions menu: "Actions for Invoice 42". */
		label?: string;
		/** A menu button with every action, so they don't need a swipe. */
		menu?: boolean;
		children: Snippet;
		class?: string;
	};
	let { leading = [], trailing = [], label, menu = true, children, class: klass = '' }: Props = $props();

	// Each revealed action's width, in CSS pixels, and how far of the row's
	// width a full swipe goes.
	const ACTION = 72;
	const FULL = 0.6;
	const colors: Record<NonNullable<SwipeAction['tone']>, string> = {
		neutral: '#64748b',
		accent: '#0f766e',
		success: '#16a34a',
		warning: '#d97706',
		danger: '#dc2626'
	};

	let row = $state<HTMLDivElement>();
	let offset = $state(0);
	let dragging = $state(false);
	let start = 0;
	let moved = false;
	let horizontal: boolean | null = null;

	const open = $derived(offset > 0 ? 'leading' : offset < 0 ? 'trailing' : null);
	const leadW = $derived(leading.length * ACTION);
	const trailW = $derived(trailing.length * ACTION);
	const sides = $derived([
		{ side: 'leading' as const, list: leading },
		{ side: 'trailing' as const, list: trailing }
	]);
	const items = $derived<MenuItem[]>([...leading, ...trailing].map((a) => ({ label: a.label, danger: a.tone === 'danger', onselect: a.onselect })));

	// In a browser the row follows the pointer; natively the host's own
	// swipe actions (data-native-swipe) do it, so nothing listens here.
	// Unlike pan, it takes the pointer only once the drag is sideways, so
	// taps still reach the links and buttons in the row.
	function swipe(node: HTMLElement, handler: PanHandler) {
		if (native) return {};
		let fn = handler;
		let id: number | null = null;
		let x0 = 0;
		let y0 = 0;
		let last: [number, number] = [0, 0];
		let prev: [number, number] = [0, 0];
		let captured = false;
		const ev = (phase: PanEvent['phase'], e: PointerEvent): PanEvent => {
			const dt = (last[0] - prev[0]) / 1000;
			return { phase, x: e.clientX, y: e.clientY, dx: e.clientX - x0, dy: e.clientY - y0, vx: dt > 0 ? (last[1] - prev[1]) / dt : 0, vy: 0 };
		};
		const down = (e: PointerEvent) => {
			if (id !== null || e.button !== 0) return;
			id = e.pointerId;
			x0 = e.clientX;
			y0 = e.clientY;
			last = prev = [e.timeStamp, e.clientX];
			captured = false;
			fn(ev('start', e));
		};
		const move = (e: PointerEvent) => {
			if (e.pointerId !== id) return;
			prev = last;
			last = [e.timeStamp, e.clientX];
			if (!captured && Math.abs(e.clientX - x0) > 6 && Math.abs(e.clientX - x0) > Math.abs(e.clientY - y0)) {
				captured = true;
				node.setPointerCapture?.(e.pointerId);
			}
			fn(ev('move', e));
		};
		const up = (e: PointerEvent) => {
			if (e.pointerId !== id) return;
			id = null;
			fn(ev(e.type === 'pointercancel' ? 'cancel' : 'end', e));
		};
		// The click that ends a drag isn't a tap on the row, and a tap on an open row closes it.
		const click = (e: MouseEvent) => {
			if (!moved && !open) return;
			e.preventDefault();
			e.stopPropagation();
			if (!moved) settle(0);
			moved = false;
		};
		// Vertical drags still scroll the list.
		node.style.touchAction = 'pan-y';
		node.addEventListener('pointerdown', down);
		node.addEventListener('pointermove', move);
		node.addEventListener('pointerup', up);
		node.addEventListener('pointercancel', up);
		node.addEventListener('click', click, true);
		return {
			update(h: PanHandler) {
				fn = h;
			},
			destroy() {
				node.removeEventListener('pointerdown', down);
				node.removeEventListener('pointermove', move);
				node.removeEventListener('pointerup', up);
				node.removeEventListener('pointercancel', up);
				node.removeEventListener('click', click, true);
			}
		};
	}

	function settle(to: number) {
		dragging = false;
		offset = to;
	}

	function run(a: SwipeAction) {
		settle(0);
		a.onselect();
	}

	const dragged: PanHandler = (e: PanEvent) => {
		if (e.phase === 'start') {
			start = offset;
			moved = false;
			horizontal = null;
			return;
		}
		if (horizontal === null && Math.hypot(e.dx, e.dy) > 6) horizontal = Math.abs(e.dx) > Math.abs(e.dy);
		if (!horizontal) {
			if (e.phase !== 'move') horizontal = null;
			return;
		}
		const width = row?.getBoundingClientRect().width || 360;
		if (e.phase === 'move') {
			moved = true;
			dragging = true;
			let x = start + e.dx;
			if (x > 0 && !leading.length) x = 0;
			if (x < 0 && !trailing.length) x = 0;
			offset = Math.max(-width, Math.min(width, x));
			return;
		}
		if (e.phase === 'cancel') return settle(start);
		// A full swipe, past FULL of the row, runs the first action. Past
		// half the actions, or flung open, they stay open; flung back, they close.
		const x = offset;
		const fling = Math.abs(e.vx) > 600 ? Math.sign(e.vx) : 0;
		if (x > 0) {
			if (x > width * FULL) {
				settle(width);
				setTimeout(() => run(leading[0]!), 180);
			} else settle(fling < 0 ? 0 : x > leadW / 2 || fling > 0 ? leadW : 0);
		} else if (x < 0) {
			if (-x > width * FULL) {
				settle(-width);
				setTimeout(() => run(trailing[0]!), 180);
			} else settle(fling > 0 ? 0 : -x > trailW / 2 || fling < 0 ? -trailW : 0);
		} else settle(0);
	};

	// Close when something else is touched.
	$effect(() => {
		if (!open || dragging) return;
		const away = (e: PointerEvent) => {
			if (!row?.contains(e.target as Node)) settle(0);
		};
		document.addEventListener('pointerdown', away, true);
		return () => document.removeEventListener('pointerdown', away, true);
	});
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
	class="tern-swiperow {klass}"
	bind:this={row}
	onkeydown={(e) => {
		if (e.key === 'Escape' && open) {
			e.stopPropagation();
			settle(0);
		}
	}}
>
	{#each sides as { side, list } (side)}
		{#if list.length}
			<div class={['actions', side, { armed: open === side && Math.abs(offset) > (row?.clientWidth ?? 360) * FULL }]} aria-hidden={open !== side} style:width="{Math.max(list.length * ACTION, open === side ? Math.abs(offset) : 0)}px">
				{#each list as a, i (i)}
					<button type="button" class={['action', a.tone ?? 'neutral', { first: i === 0 }]} tabindex={open === side ? 0 : -1} onclick={() => run(a)}>
						{a.label}
					</button>
				{/each}
			</div>
		{/if}
	{/each}
	<div class={['content', { dragging }]} style:translate={offset ? `${offset}px 0` : undefined} {@attach fromAction(swipe, () => dragged)}>
		<div class="main">{@render children()}</div>
		{#if menu && items.length}
			<Menu {items} variant="ghost" size="sm" align="end" label={label ? tb('tern.ui.swipeRow.actionsFor', { label }) : tb('tern.ui.swipeRow.actions')} class="more">
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><circle cx="3.5" cy="8" r="1.3" /><circle cx="8" cy="8" r="1.3" /><circle cx="12.5" cy="8" r="1.3" /></svg>
			</Menu>
		{/if}
	</div>
	<!-- Tern Native: the platform's own swipe actions (see docs/native/gestures.md). -->
	{#if trailing.length}
		<span hidden data-native-swipe>
			{#each trailing as a, i (i)}
				<button type="button" tabindex="-1" aria-label={a.label} data-native-icon={a.icon} data-native-role={a.tone === 'danger' ? 'destructive' : undefined} data-native-color={a.tone === 'danger' ? undefined : colors[a.tone ?? 'neutral']} onclick={() => a.onselect()}>{a.label}</button>
			{/each}
		</span>
	{/if}
	{#if leading.length}
		<span hidden data-native-swipe="leading">
			{#each leading as a, i (i)}
				<button type="button" tabindex="-1" aria-label={a.label} data-native-icon={a.icon} data-native-role={a.tone === 'danger' ? 'destructive' : undefined} data-native-color={a.tone === 'danger' ? undefined : colors[a.tone ?? 'neutral']} onclick={() => a.onselect()}>{a.label}</button>
			{/each}
		</span>
	{/if}
</div>

<style>
	.tern-swiperow {
		position: relative;
		overflow: hidden;
		background: var(--tern-surface);
	}
	.actions {
		position: absolute;
		top: 0;
		bottom: 0;
		display: flex;
	}
	.actions.leading {
		left: 0;
	}
	.actions.trailing {
		right: 0;
		flex-direction: row-reverse;
	}
	.actions[aria-hidden='true'] {
		visibility: hidden;
	}
	.action {
		flex: 1;
		min-width: 0;
		padding: 0 0.375rem;
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 600;
		color: #fff;
		border: 0;
		cursor: pointer;
	}
	.action:focus-visible {
		outline: 2px solid #fff;
		outline-offset: -4px;
	}
	.action.neutral {
		background: #64748b;
	}
	.action.accent {
		background: var(--tern-accent);
		color: var(--tern-accent-fg);
	}
	.action.success {
		background: #15803d;
	}
	.action.warning {
		background: #b45309;
	}
	.action.danger {
		background: #dc2626;
	}
	/* While a full swipe is armed, its action takes the whole revealed width. */
	.armed .action:not(.first) {
		display: none;
	}
	.content {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		background: inherit;
		transition: translate 180ms ease-out;
	}
	.content.dragging {
		transition: none;
	}
	.main {
		flex: 1;
		min-width: 0;
	}
	/* The dots say it's a menu; no chevron after them. */
	.content :global(.more button > svg:last-child:not(:first-child)) {
		display: none;
	}
	.content :global(.more) {
		flex: none;
		margin-right: 0.5rem;
	}
	@media (display-mode: native) {
		.actions {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.content {
			transition: none;
		}
	}
</style>
