<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';

	type Props = {
		/** What to copy, or a function that returns it when clicked. */
		text: string | (() => string);
		/** The button's name for screen readers, and its text with showLabel. */
		label?: string;
		/** Shows the label next to the icon. */
		showLabel?: boolean;
		size?: 'sm' | 'md';
		class?: string;
		oncopy?: (text: string) => void;
	};
	let { text, label: labelProp, showLabel = false, size = 'sm', class: klass = '', oncopy }: Props = $props();
	const label = $derived(labelProp ?? tb('tern.ui.copy.label'));

	let status = $state<'idle' | 'done' | 'failed'>('idle');
	let timer: ReturnType<typeof setTimeout> | undefined;

	async function copy() {
		const value = typeof text === 'function' ? text() : text;
		try {
			if (navigator.clipboard?.writeText) await navigator.clipboard.writeText(value);
			else fallback(value);
			status = 'done';
			oncopy?.(value);
		} catch {
			try {
				fallback(value);
				status = 'done';
				oncopy?.(value);
			} catch {
				status = 'failed';
			}
		}
		clearTimeout(timer);
		timer = setTimeout(() => (status = 'idle'), 1800);
	}

	// For pages served without a secure context, where the Clipboard API is missing.
	function fallback(value: string) {
		const area = document.createElement('textarea');
		area.value = value;
		area.setAttribute('readonly', '');
		area.style.position = 'fixed';
		area.style.opacity = '0';
		document.body.append(area);
		area.select();
		const ok = document.execCommand('copy');
		area.remove();
		if (!ok) throw new Error('copy failed');
	}

	$effect(() => () => clearTimeout(timer));
</script>

<button type="button" class="tern-copy {size} {klass}" class:labelled={showLabel} class:done={status === 'done'} aria-label={showLabel ? undefined : label} onclick={copy}>
	<svg viewBox="0 0 16 16" aria-hidden="true">
		{#if status === 'done'}
			<path d="M3 8.5l3 3 7-7" />
		{:else}
			<rect x="5.5" y="5.5" width="8" height="8" rx="1.5" />
			<path d="M10.5 3.5v-.5a1.5 1.5 0 0 0-1.5-1.5H4a1.5 1.5 0 0 0-1.5 1.5v5A1.5 1.5 0 0 0 4 10.5h.5" />
		{/if}
	</svg>
	{#if showLabel}<span>{status === 'done' ? tb('tern.ui.copy.done') : label}</span>{/if}
</button>
<span class="tern-sr-only" role="status">{status === 'done' ? tb('tern.ui.copy.done') : status === 'failed' ? tb('tern.ui.copy.failed') : ''}</span>

<style>
	.tern-copy {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.375rem;
		height: 1.75rem;
		min-width: 1.75rem;
		padding: 0 0.4rem;
		border: 1px solid transparent;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-muted);
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		cursor: pointer;
		transition:
			color var(--tern-duration),
			background-color var(--tern-duration),
			border-color var(--tern-duration);
	}
	.md {
		height: var(--tern-control-height);
		min-width: var(--tern-control-height);
		padding: 0 0.6rem;
		font-size: 0.875rem;
	}
	.labelled {
		padding: 0 0.6rem;
		border-color: var(--tern-border-strong);
		background: var(--tern-surface);
		color: var(--tern-fg);
	}
	.tern-copy:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.tern-copy:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.done,
	.done:hover {
		color: color-mix(in oklch, var(--tern-success) 80%, var(--tern-fg));
	}
	svg {
		width: 1rem;
		height: 1rem;
		flex: none;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.4;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
</style>
