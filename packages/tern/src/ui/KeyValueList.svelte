<script lang="ts" module>
	export type KeyValueEntry = {
		label: string;
		value: string;
		/** Monospace, for IDs, hashes and URLs. */
		mono?: boolean;
		/** Adds a copy button: true copies the value, a string copies that. */
		copy?: boolean | string;
	};
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import KeyValueItem from './KeyValueItem.svelte';

	type Props = {
		/** The pairs; or put KeyValueItems inside instead. */
		items?: KeyValueEntry[];
		/** stacked puts each label above its value; side by side by default, stacked on phones. */
		layout?: 'columns' | 'stacked';
		children?: Snippet;
		class?: string;
	};
	let { items, layout = 'columns', children, class: klass = '' }: Props = $props();
</script>

<dl class="tern-kv {layout} {klass}">
	{#if items}
		{#each items as item, i (i)}<KeyValueItem {...item} />{/each}
	{/if}
	{@render children?.()}
</dl>

<style>
	.tern-kv {
		display: grid;
		grid-template-columns: max-content minmax(0, 1fr);
		align-items: center;
		gap: 0.5rem 1.25rem;
		margin: 0;
		min-width: 0;
	}
	.stacked {
		grid-template-columns: minmax(0, 1fr);
		gap: 0.75rem;
	}
	@media (max-width: 40rem) {
		.tern-kv {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.75rem;
		}
	}
</style>
