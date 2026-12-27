<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native } from '../device/index.js';
	import Spinner from './Spinner.svelte';

	type Props = {
		/** Loads the new content; the spinner shows until the Promise it returns settles. */
		onrefresh: () => unknown;
		/** Whether it is refreshing; bind it to know. */
		refreshing?: boolean;
		/** How far, in CSS pixels, to pull before letting go refreshes. */
		threshold?: number;
		/**
		 * A Refresh button, for the keyboard, screen readers and mice: shown
		 * on screens with a mouse, and on others once it has focus. Turn it
		 * off when the page has a refresh button of its own.
		 */
		button?: boolean;
		/** Names the scrolling region for screen readers. */
		label?: string;
		/** The list. The children get refresh, to call from a button of your own. */
		children: Snippet<[{ refresh: () => Promise<void>; refreshing: boolean }]>;
		class?: string;
	};
	let { onrefresh, refreshing = $bindable(false), threshold = 64, button = true, label, children, class: klass = '' }: Props = $props();

	let scroller = $state<HTMLDivElement>();
	let pull = $state(0);
	let status = $state('');

	async function refresh() {
		if (refreshing) return;
		refreshing = true;
		status = tb('tern.ui.pullToRefresh.refreshing');
		try {
			await onrefresh();
			status = tb('tern.ui.pullToRefresh.done');
		} catch {
			status = tb('tern.ui.pullToRefresh.failed');
		} finally {
			refreshing = false;
			pull = 0;
		}
	}

	// In a browser: touches that pull the list down from its top. Natively
	// the host's own control does it (onrefresh below), so nothing listens.
	function pulling(node: HTMLElement) {
		if (native) return {};
		let y0: number | null = null;
		// At the top of its list. A list without a height of its own grows with
		// the page, and then the page has to be at its top too, so a drag down
		// still scrolls the page back up.
		const atTop = () => {
			if (node.scrollTop > 0) return false;
			const content = [...node.children].reduce((h, c) => h + (c as HTMLElement).offsetHeight, 0);
			const own = node.scrollHeight > node.clientHeight || node.clientHeight > content + 1;
			return own || (document.scrollingElement?.scrollTop ?? 0) <= 0;
		};
		const start = (e: TouchEvent) => {
			y0 = !refreshing && e.touches.length === 1 && atTop() ? e.touches[0]!.clientY : null;
		};
		const move = (e: TouchEvent) => {
			if (y0 === null) return;
			const dy = e.touches[0]!.clientY - y0;
			if (dy <= 0 || !atTop()) {
				pull = 0;
				if (dy < 0) y0 = null;
				return;
			}
			// Resistance: the list moves half as far as the finger, then less.
			pull = Math.min(threshold * 1.75, dy * 0.5);
			if (e.cancelable) e.preventDefault();
		};
		const end = () => {
			if (y0 === null) return;
			y0 = null;
			if (pull >= threshold) refresh();
			else pull = 0;
		};
		node.addEventListener('touchstart', start, { passive: true });
		node.addEventListener('touchmove', move, { passive: false });
		node.addEventListener('touchend', end);
		node.addEventListener('touchcancel', end);
		return {
			destroy() {
				node.removeEventListener('touchstart', start);
				node.removeEventListener('touchmove', move);
				node.removeEventListener('touchend', end);
				node.removeEventListener('touchcancel', end);
			}
		};
	}

	const height = $derived(refreshing ? Math.max(pull, 48) : pull);
	const armed = $derived(pull >= threshold);
</script>

<div class="tern-ptr {klass}">
	<div class={['indicator', { settling: !pull }]} style:height="{height}px" aria-hidden="true">
		{#if refreshing}
			<Spinner size="1.25rem" label="" />
		{:else if pull > 8}
			<svg class={{ armed }} viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v10M4 9l4 4 4-4" /></svg>
			<span>{armed ? tb('tern.ui.pullToRefresh.release') : tb('tern.ui.pullToRefresh.pull')}</span>
		{/if}
	</div>
	{#if button}
		<div class="bar">
			<button type="button" class="refresh" aria-busy={refreshing || undefined} onclick={refresh}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M13 8a5 5 0 1 1-1.46-3.54M13 2.5V5h-2.5" /></svg>
				{refreshing ? tb('tern.ui.pullToRefresh.refreshing') : tb('tern.ui.pullToRefresh.button')}
			</button>
		</div>
	{/if}
	<span class="tern-sr-only" role="status">{status}</span>
	<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrolling region the keyboard can scroll) -->
	<div
		class="scroller"
		bind:this={scroller}
		role="region"
		aria-label={label ?? tb('tern.ui.pullToRefresh.label')}
		aria-busy={refreshing || undefined}
		tabindex="0"
		{@attach fromAction(pulling)}
		onrefresh={(e) => {
			// Tern Native's pull to refresh, with the platform's own spinner.
			const done = refresh();
			e.waitUntil?.(done);
			return done;
		}}
	>
		{@render children({ refresh, refreshing })}
	</div>
</div>

<style>
	.tern-ptr {
		position: relative;
		display: flex;
		flex-direction: column;
		min-height: 0;
	}
	.indicator {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0.375rem;
		overflow: hidden;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.indicator.settling {
		transition: height 200ms ease-out;
	}
	.indicator svg {
		transition: rotate 150ms ease-out;
	}
	.indicator svg.armed {
		rotate: 180deg;
	}
	.bar {
		position: relative;
		display: flex;
		justify-content: flex-end;
	}
	/* Out of sight on touch screens until it has focus; shown with a mouse. */
	.refresh {
		position: absolute;
		right: 0;
		width: 1px;
		height: 1px;
		padding: 0;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		box-shadow: var(--tern-shadow);
		cursor: pointer;
	}
	.refresh:focus-visible,
	.refresh[aria-busy='true'] {
		position: static;
		width: auto;
		height: 2rem;
		padding: 0 0.625rem;
		clip: auto;
	}
	.refresh:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	/* Room for the focus ring: the list is often in a box that clips, for its rounded corners. */
	.bar:has(.refresh:focus-visible),
	.bar:has(.refresh[aria-busy='true']) {
		padding: 0.25rem 0.25rem 0.5rem;
	}
	@media (hover: hover) and (pointer: fine) {
		.bar,
		.bar:has(.refresh:focus-visible),
		.bar:has(.refresh[aria-busy='true']) {
			padding: 0.25rem 0.25rem 0.5rem;
		}
		.refresh {
			position: static;
			width: auto;
			height: 2rem;
			padding: 0 0.625rem;
			clip: auto;
		}
		.refresh:hover {
			background: var(--tern-surface-2);
		}
	}
	.scroller {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior-y: contain;
	}
	.scroller:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	/* Natively the platform's control shows the pull and the spinner; the button stays for screen readers. */
	@media (display-mode: native) {
		.indicator {
			display: none;
		}
		.bar:has(.refresh[aria-busy='true']) {
			padding: 0;
		}
		.refresh[aria-busy='true'] {
			position: absolute;
			width: 1px;
			height: 1px;
			padding: 0;
			clip: rect(0, 0, 0, 0);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.indicator.settling,
		.indicator svg {
			transition: none;
		}
	}
</style>
