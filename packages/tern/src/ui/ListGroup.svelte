<script lang="ts">
	import type { Snippet } from 'svelte';
	import { listLook } from './list.js';

	type Props = {
		/** Text above the group, such as "Notifications". It names the group for screen readers. */
		header?: string;
		/** Text under the group: what its rows do, or a note about them. */
		footer?: string;
		/** The group's ListRows. */
		children?: Snippet;
		class?: string;
	};
	let { header, footer, children, class: klass = '' }: Props = $props();
	const uid = $props.id();
	const look = listLook();
</script>

<div class="tern-list-group {look} {klass}" role="group" aria-labelledby={header ? `tern-lg-${uid}` : undefined}>
	{#if header}<p class="header" id="tern-lg-{uid}">{header}</p>{/if}
	<ul class="rows" role="list">
		{@render children?.()}
	</ul>
	{#if footer}<p class="footer">{footer}</p>{/if}
</div>

<style>
	.tern-list-group {
		margin: 0 0 1.75rem;
		font-size: 1.0625rem;
	}
	.header,
	.footer {
		margin: 0;
		padding: 0 1rem;
		font-size: 0.8125rem;
		line-height: 1.35;
		color: var(--tern-grouped-muted);
	}
	.header {
		padding-bottom: 0.4rem;
		text-transform: uppercase;
	}
	.footer {
		padding-top: 0.45rem;
	}
	.rows {
		margin: 0;
		padding: 0;
		list-style: none;
		overflow: hidden;
		border-radius: 10px;
		background: var(--tern-grouped-surface);
	}
	.web .rows {
		border: 1px solid var(--tern-border);
		border-radius: 12px;
	}
	/* iOS 26's inset groups are rounder. */
	.glass .rows {
		border-radius: 26px;
	}
	/* Android: Material's settings, a rounder card and the header in the
	   accent color, as written. */
	.android .rows {
		border-radius: 20px;
	}
	.android .header {
		padding-bottom: 0.5rem;
		text-transform: none;
		font-size: 0.875rem;
		font-weight: 600;
		color: var(--tern-accent);
	}
</style>
