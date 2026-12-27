<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import CopyButton from './CopyButton.svelte';

	type Props = {
		label: string;
		/** The value as text; or put it inside, such as a Badge or a link. */
		value?: string;
		/** Monospace, for IDs, hashes and URLs. */
		mono?: boolean;
		/** Adds a copy button: true copies the value, a string copies that. */
		copy?: boolean | string;
		children?: Snippet;
		class?: string;
	};
	let { label, value, mono = false, copy, children, class: klass = '' }: Props = $props();
	const copied = $derived(typeof copy === 'string' ? copy : copy ? (value ?? '') : '');
</script>

<!-- Inside a KeyValueList. A div may group a dt with its dd; it takes the list's columns. -->
<div class="tern-kv-item {klass}">
	<dt>{label}</dt>
	<dd class={{ content: !!children }}>
		{#if children}{@render children()}{:else}<span class={['value', { mono }]}>{value ?? ''}</span>{/if}
		{#if copied}<CopyButton text={copied} label={tb('tern.ui.keyValueItem.copy', { label })} />{/if}
	</dd>
</div>

<style>
	.tern-kv-item {
		display: grid;
		grid-column: 1 / -1;
		grid-template-columns: subgrid;
		align-items: center;
		min-width: 0;
	}
	/* Stacked, or on phones: the label sits right above its value. */
	:global(.tern-kv.stacked) > .tern-kv-item {
		gap: 0.1rem;
	}
	@media (max-width: 40rem) {
		.tern-kv-item {
			gap: 0.1rem;
		}
	}
	dt {
		color: var(--tern-muted);
		font-size: 0.8125rem;
	}
	dd {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		min-width: 0;
		margin: 0;
		font-size: 0.875rem;
	}
	/* Content, such as a badge and a button, wraps onto the next line
	   instead of running out of the list. A text value keeps its copy
	   button beside it. */
	dd.content {
		flex-wrap: wrap;
		gap: 0.35rem 0.5rem;
		overflow-wrap: anywhere;
	}
	dd.content > :global(*) {
		min-width: 0;
		max-width: 100%;
	}
	.value {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.mono {
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
	}
</style>
