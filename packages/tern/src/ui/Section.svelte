<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	type Props = HTMLAttributes<HTMLElement> & {
		/** The section's heading; it also names the section for screen readers. */
		title?: string;
		/** A hint under the heading. */
		description?: string;
		/** The heading level, to fit the page's outline. */
		level?: 2 | 3 | 4;
		/** danger marks a section of destructive actions, such as deleting a project. */
		tone?: 'default' | 'danger';
		/** No padding around the content, for a table edge to edge; the heading and footer keep theirs. */
		flush?: boolean;
		/** Buttons or a switch beside the heading; they wrap under it in a narrow section. */
		actions?: Snippet;
		children?: Snippet;
		/** Under the content, aligned to the end, such as a Save button. */
		footer?: Snippet;
	};
	let { title, description, level = 2, tone = 'default', flush = false, class: klass = '', actions, children, footer, ...rest }: Props = $props();
	const uid = $props.id();
	const headingId = `tern-section-${uid}`;
</script>

<section class="tern-section {klass}" class:danger={tone === 'danger'} class:flush aria-labelledby={title ? headingId : undefined} {...rest}>
	{#if title || description || actions}
		<header>
			<div class="text">
				{#if title}<svelte:element this={`h${level}`} id={headingId} class="title">{title}</svelte:element>{/if}
				{#if description}<p class="description">{description}</p>{/if}
			</div>
			{#if actions}<div class="actions">{@render actions()}</div>{/if}
		</header>
	{/if}
	{#if children}<div class="body">{@render children()}</div>{/if}
	{#if footer}<footer>{@render footer()}</footer>{/if}
</section>

<style>
	.tern-section {
		--pad-y: 1.1rem;
		--pad-x: 1.25rem;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.9rem;
		min-width: 0;
		padding: var(--pad-y) var(--pad-x);
		background: var(--tern-surface);
		color: var(--tern-fg);
		border: 1px solid var(--tern-border);
		border-radius: calc(var(--tern-radius) + 2px);
		box-shadow: var(--tern-shadow);
	}
	@media (max-width: 40rem) {
		.tern-section {
			--pad-y: 1rem;
			--pad-x: 1rem;
		}
	}
	.danger {
		border-color: color-mix(in oklch, var(--tern-danger) 45%, var(--tern-border));
	}
	.danger .title {
		color: var(--tern-danger);
	}
	/* The heading and footer keep their padding; the content meets the edges. */
	.flush {
		gap: 0;
		padding: 0;
		overflow: hidden;
	}
	.flush > header,
	.flush > footer {
		padding: var(--pad-y) var(--pad-x);
	}
	.flush > header {
		border-bottom: 1px solid var(--tern-border);
	}
	.flush > .body {
		overflow-x: auto;
		position: relative;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: 0.5rem 1rem;
	}
	.text {
		flex: 1 1 16rem;
		min-width: 0;
	}
	.title {
		margin: 0;
		font-size: 1rem;
		line-height: 1.5rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}
	.description {
		margin: 0.15rem 0 0;
		font-size: 0.875rem;
		color: var(--tern-muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	/* The content stacks with the section's gap, so its own margins go. */
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.9rem;
		min-width: 0;
	}
	.body > :global(:is(p, h3, h4, h5, ul, ol, dl, form, table)) {
		margin: 0;
	}
	/* A table stacked into cards on phones keeps them off a flush
	   section's edges. */
	@media (max-width: 40rem) {
		.flush > .body > :global(.tern-stack-phone) {
			padding: 0.875rem var(--pad-x) var(--pad-y);
		}
	}
	/* An Empty state in a section: the section is its frame already. */
	.body > :global(.tern-empty) {
		border: 0;
		padding-block: 1.5rem;
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 0.5rem;
	}
	.flush > footer {
		border-top: 1px solid var(--tern-border);
	}
</style>
