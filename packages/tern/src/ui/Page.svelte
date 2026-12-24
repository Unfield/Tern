<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import Breadcrumb from './Breadcrumb.svelte';

	type Props = HTMLAttributes<HTMLElement> & {
		/** The page's h1. */
		title?: string;
		/** A sentence under the title. */
		lead?: string;
		/** The pages above this one, as links above the title. */
		crumbs?: { label: string; href?: string }[];
		/** Repeat the title as the last crumb, marked as the current page. Off by default: the h1 right under the crumbs already says where the user is. */
		currentCrumb?: boolean;
		/** The content column's width, without the padding: narrow (48rem) for settings and forms, default (72rem), or full. */
		width?: 'narrow' | 'default' | 'full';
		/** The element to render; main when the layout has none. */
		as?: 'div' | 'main' | 'article';
		/** Buttons beside the title; on phones they wrap under it and share its width. */
		actions?: Snippet;
		/** The page's sections, stacked with a gap. */
		children?: Snippet;
	};
	let { title, lead, crumbs, currentCrumb = false, width = 'default', as = 'div', class: klass = '', actions, children, ...rest }: Props = $props();
</script>

<svelte:element this={as} class="tern-page {width} {klass}" {...rest}>
	{#if title || crumbs?.length || actions}
		<header class="head">
			<div class="text">
				{#if crumbs?.length}
					<Breadcrumb class="crumbs" items={currentCrumb && title ? [...crumbs, { label: title }] : crumbs} current={currentCrumb && !!title} />
				{/if}
				{#if title}<h1>{title}</h1>{/if}
				{#if lead}<p class="lead">{lead}</p>{/if}
			</div>
			{#if actions}<div class="actions">{@render actions()}</div>{/if}
		</header>
	{/if}
	{#if children}<div class="body">{@render children()}</div>{/if}
</svelte:element>

<style>
	/* The width is the content column's; the padding goes outside it. */
	.tern-page {
		--width: 72rem;
		--pad-x: 1.5rem;
		box-sizing: border-box;
		width: 100%;
		max-width: calc(var(--width) + 2 * var(--pad-x));
		margin-inline: auto;
		padding: 1.75rem var(--pad-x) 4rem;
		color: var(--tern-fg);
	}
	.narrow {
		--width: 48rem;
	}
	.full {
		max-width: none;
	}
	@media (max-width: 40rem) {
		.tern-page {
			--pad-x: 1rem;
			padding-top: 1.25rem;
			padding-bottom: 3rem;
		}
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: 0.75rem 1rem;
		margin-bottom: 1.5rem;
	}
	.text {
		flex: 1 1 20rem;
		min-width: 0;
	}
	.text > :global(.crumbs) {
		margin-bottom: 0.25rem;
		font-size: 0.8125rem;
	}
	h1 {
		margin: 0;
		font-size: 1.5rem;
		line-height: 2rem;
		font-weight: 650;
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
	}
	.lead {
		margin: 0.25rem 0 0;
		color: var(--tern-muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	/* On phones the actions take the row under the title and share it in
	   equal widths, so each is a full-size target instead of a small button
	   off to one side. A label is never squeezed onto two lines, which would
	   make its button taller than the others: one too long for a share gets
	   a row of its own, and all stay one height. */
	@media (max-width: 40rem) {
		.actions {
			flex: 1 1 100%;
			align-items: stretch;
		}
		.actions > :global(*) {
			flex: 1 1 8rem;
			min-width: max-content;
			max-width: 100%;
		}
		.actions > :global(*) > :global(.trigger) {
			width: 100%;
		}
	}
	/* Sections and cards stack with one gap, so none needs its own margin. */
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 1rem;
	}
</style>
