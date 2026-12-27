<script lang="ts" module>
	export interface ChecklistItem {
		id: string;
		title: string;
		description?: string;
		done: boolean;
		/** Makes the item a link to where it's done. */
		href?: string;
		/** A button for doing it right here. */
		action?: { label: string; onclick: () => void };
	}
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import Button from './Button.svelte';
	import Progress from './Progress.svelte';
	import { checklistProgress, focusAfterRemoving, focusMain } from './flows.js';

	type Props = {
		items: ChecklistItem[];
		/** The card's heading. */
		title?: string;
		description?: string;
		/** The level of the heading, to fit the page's outline. */
		level?: 2 | 3 | 4;
		/** Whether the items show; bind it. The heading is the button that toggles them. */
		open?: boolean;
		/** Once every item is done, shows a Dismiss button that hides the card and calls this. */
		ondismiss?: () => void;
		class?: string;
	};
	let { items, title, description, level = 2, open = $bindable(true), ondismiss, class: klass = '' }: Props = $props();

	const uid = $props.id();
	const progress = $derived(checklistProgress(items));
	const complete = $derived(progress.total > 0 && progress.done === progress.total);
	let dismissed = $state(false);
	let root = $state<HTMLElement>();

	async function dismiss() {
		const next = focusAfterRemoving(root);
		dismissed = true;
		ondismiss?.();
		await tick();
		if (next) (next.isConnected ? next : focusMain())?.focus();
	}
</script>

{#if !dismissed}
	<section bind:this={root} class="tern-checklist {klass}" aria-labelledby="tern-checklist-{uid}-title">
		<header>
			<svelte:element this={`h${level}`} class="title">
				<button type="button" id="tern-checklist-{uid}-title" aria-expanded={open} aria-controls="tern-checklist-{uid}-items" onclick={() => (open = !open)}>
					<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14"><path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" /></svg>
					{title ?? tb('tern.ui.checklist.title')}
				</button>
			</svelte:element>
			{#if complete && ondismiss}
				<Button
					variant="ghost"
					size="sm"
					onclick={dismiss}>{tb('tern.ui.checklist.dismiss')}</Button
				>
			{/if}
		</header>
		{#if description}<p class="description">{description}</p>{/if}
		<div class="progress">
			<span class="count">{tb('tern.ui.checklist.progress', { done: progress.done, total: progress.total })}</span>
			<Progress value={progress.done} max={progress.total || 1} label={title ?? tb('tern.ui.checklist.title')} />
		</div>
		<ol id="tern-checklist-{uid}-items" hidden={!open}>
			{#each items as item, i (item.id)}
				{const next = $derived(i === progress.next)}
				<li class={{ done: item.done, next, link: !!item.href }}>
					<span class="marker" aria-hidden="true">
						{#if item.done}<svg viewBox="0 0 16 16"><path d="M4 8.5l2.5 2.5L12 5.5" /></svg>{/if}
					</span>
					<div class="text">
						{#if item.href}
							<a class="name" href={item.href}>{item.title}<span class="tern-sr-only">, {tb(item.done ? 'tern.ui.checklist.done' : next ? 'tern.ui.checklist.next' : 'tern.ui.checklist.open')}</span></a>
						{:else}
							<span class="name">{item.title}<span class="tern-sr-only">, {tb(item.done ? 'tern.ui.checklist.done' : next ? 'tern.ui.checklist.next' : 'tern.ui.checklist.open')}</span></span>
						{/if}
						{#if item.description && !item.done}<span class="detail">{item.description}</span>{/if}
					</div>
					{#if item.action && !item.done}
						<Button class="action" size="sm" variant={next ? 'primary' : 'secondary'} onclick={item.action.onclick}>{item.action.label}</Button>
					{/if}
				</li>
			{/each}
		</ol>
	</section>
{/if}

<style>
	.tern-checklist {
		display: grid;
		gap: 0.75rem;
		min-width: 0;
		padding: 1rem 1.25rem 1.25rem;
		background: var(--tern-surface);
		color: var(--tern-fg);
		border: 1px solid var(--tern-border);
		border-radius: calc(var(--tern-radius) + 2px);
		box-shadow: var(--tern-shadow);
		font-size: 0.875rem;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.title {
		margin: 0;
		font-size: 1rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}
	.title button {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		margin-left: -0.4rem;
		padding: 0.25rem 0.5rem 0.25rem 0.35rem;
		font: inherit;
		color: inherit;
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.title button:hover {
		background: var(--tern-surface-2);
	}
	.title button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.title svg {
		color: var(--tern-muted);
		transition: rotate var(--tern-duration);
	}
	[aria-expanded='true'] svg {
		rotate: 90deg;
	}
	.description {
		margin: -0.5rem 0 0;
		color: var(--tern-muted);
	}
	.progress {
		display: grid;
		gap: 0.35rem;
	}
	.count {
		color: var(--tern-muted);
		font-size: 0.8125rem;
		font-weight: 550;
		font-variant-numeric: tabular-nums;
	}
	ol {
		display: grid;
		gap: 2px;
		margin: 0.25rem -0.5rem 0;
		padding: 0;
		list-style: none;
	}
	ol[hidden] {
		display: none;
	}
	li {
		position: relative;
		display: flex;
		align-items: flex-start;
		gap: 0.7rem;
		padding: 0.55rem 0.5rem;
		border-radius: var(--tern-radius-sm);
	}
	li.link:hover {
		background: var(--tern-surface-2);
	}
	li.next {
		background: var(--tern-accent-soft);
	}
	li.next.link:hover {
		background: color-mix(in oklab, var(--tern-accent-soft) 70%, var(--tern-surface-2));
	}
	.marker {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.25rem;
		height: 1.25rem;
		margin-top: 0.05rem;
		box-sizing: border-box;
		border-radius: 50%;
		border: 1.5px solid var(--tern-border-strong);
		background: var(--tern-surface);
	}
	.next .marker {
		border-color: var(--tern-accent);
	}
	.done .marker {
		border-color: var(--tern-success);
		background: var(--tern-success);
		color: var(--tern-surface);
	}
	svg {
		width: 0.75rem;
		height: 0.75rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.title svg {
		width: 14px;
		height: 14px;
	}
	.text {
		display: grid;
		flex: 1;
		min-width: 0;
	}
	.name {
		font-weight: 600;
		color: var(--tern-fg);
		text-decoration: none;
	}
	.done .name {
		color: var(--tern-muted);
		font-weight: 550;
		text-decoration: line-through;
		text-decoration-color: color-mix(in oklch, var(--tern-muted) 60%, transparent);
	}
	/* The whole row is the link. */
	a.name::after {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: inherit;
	}
	a.name:focus-visible {
		outline: none;
	}
	a.name:focus-visible::after {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	li.link:hover .name {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.detail {
		color: var(--tern-muted);
	}
	.next .detail {
		color: var(--tern-fg);
	}
	/* The marker stays with the title; the button is centered on the row. */
	li :global(.action) {
		position: relative;
		flex: none;
		align-self: center;
	}
</style>
