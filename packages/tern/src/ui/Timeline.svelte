<script lang="ts" module>
	export interface TimelineStep {
		title: string;
		description?: string;
		/** done, current (in progress), error, pending, or skipped. */
		status?: 'done' | 'current' | 'error' | 'pending' | 'skipped';
		/** When it happened or how long it took, shown at the end: '12s', '14:02'. */
		meta?: string;
		/** The machine-readable time, for a <time> element. */
		datetime?: string;
	}
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';

	type Props = {
		steps: TimelineStep[];
		/** Labels the list. */
		label: string;
		/** Content under a step, such as its logs. */
		detail?: Snippet<[TimelineStep, number]>;
		/** Lays out steps side by side. */
		horizontal?: boolean;
		class?: string;
	};
	let { steps, label, detail, horizontal = false, class: klass = '' }: Props = $props();
</script>

<ol class={['tern-timeline', klass, { horizontal }]} aria-label={label}>
	{#each steps as step, i (i)}
		{const status = $derived(step.status ?? 'pending')}
		<li class={status} aria-current={status === 'current' ? 'step' : undefined}>
			<span class="marker" aria-hidden="true">
				{#if status === 'done'}
					<svg viewBox="0 0 16 16"><path d="M4 8.5l2.5 2.5L12 5.5" /></svg>
				{:else if status === 'error'}
					<svg viewBox="0 0 16 16"><path d="M5.5 5.5l5 5m0-5l-5 5" /></svg>
				{:else if status === 'skipped'}
					<svg viewBox="0 0 16 16"><path d="M5 8h6" /></svg>
				{/if}
			</span>
			<div class="body">
				<div class="row">
					<span class="title">{step.title}<span class="tern-sr-only">, {tb(`tern.ui.timeline.${status}`)}</span></span>
					{#if step.meta}
						{#if step.datetime}<time datetime={step.datetime}>{step.meta}</time>{:else}<span class="meta">{step.meta}</span>{/if}
					{/if}
				</div>
				{#if step.description}<p>{step.description}</p>{/if}
				{#if detail}{@render detail(step, i)}{/if}
			</div>
		</li>
	{/each}
</ol>

<style>
	.tern-timeline {
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.875rem;
	}
	li {
		position: relative;
		display: grid;
		grid-template-columns: 1.375rem 1fr;
		gap: 0.75rem;
		padding-bottom: 1.125rem;
		--c: var(--tern-border-strong);
	}
	li:last-child {
		padding-bottom: 0;
	}
	/* The line to the next step. */
	li:not(:last-child)::before {
		content: '';
		position: absolute;
		top: 1.6rem;
		bottom: 0.2rem;
		left: calc(0.6875rem - 1px);
		width: 2px;
		border-radius: 1px;
		background: var(--tern-border);
	}
	li.done:not(:last-child)::before {
		background: color-mix(in oklab, var(--tern-success) 45%, var(--tern-border));
	}
	.done {
		--c: var(--tern-success);
	}
	.current {
		--c: var(--tern-accent);
	}
	.error {
		--c: var(--tern-danger);
	}
	.marker {
		display: grid;
		place-items: center;
		width: 1.375rem;
		height: 1.375rem;
		box-sizing: border-box;
		border-radius: 50%;
		border: 1.5px solid var(--c);
		background: var(--tern-surface);
		color: var(--c);
	}
	.done .marker,
	.error .marker {
		background: var(--c);
		color: var(--tern-surface);
	}
	.current .marker {
		box-shadow: 0 0 0 4px color-mix(in oklch, var(--c) 20%, transparent);
	}
	.current .marker::after {
		content: '';
		width: 0.45rem;
		height: 0.45rem;
		border-radius: 50%;
		background: var(--c);
		animation: breathe 1.4s ease-in-out infinite alternate;
	}
	@keyframes breathe {
		to {
			opacity: 0.35;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.current .marker::after {
			animation: none;
		}
	}
	svg {
		width: 0.8rem;
		height: 0.8rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.body {
		min-width: 0;
		padding-top: 0.05rem;
	}
	.row {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.title {
		font-weight: 600;
	}
	.pending .title,
	.skipped .title {
		color: var(--tern-muted);
		font-weight: 550;
	}
	time,
	.meta {
		flex: none;
		color: var(--tern-muted);
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
	}
	p {
		margin: 0.15rem 0 0;
		color: var(--tern-muted);
	}
	.horizontal {
		display: flex;
	}
	.horizontal li {
		flex: 1;
		grid-template-columns: 1fr;
		gap: 0.5rem;
		padding: 0 0.75rem 0 0;
	}
	.horizontal li:not(:last-child)::before {
		top: calc(0.6875rem - 1px);
		left: 1.875rem;
		right: 0.5rem;
		bottom: auto;
		width: auto;
		height: 2px;
	}
	.horizontal .row {
		flex-direction: column;
		gap: 0;
	}
</style>
