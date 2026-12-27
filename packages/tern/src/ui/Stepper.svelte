<script lang="ts" module>
	export interface StepperStep {
		title: string;
		description?: string;
		/** Marks the step as having a problem to fix. */
		error?: boolean;
		/** With linear={false}, a done step links here instead of being a button. */
		href?: string;
	}
</script>

<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import Button from './Button.svelte';
	import { clampStep, stepStatus, type StepStatus } from './flows.js';

	type Props = {
		steps: StepperStep[];
		/** The current step's index; bind it. */
		current?: number;
		/** Labels the list of steps. */
		label?: string;
		/** When false, done steps are buttons (or links, with href) that go back to them. */
		linear?: boolean;
		/** horizontal shrinks to a "Step 2 of 4" bar when narrow; vertical puts the steps beside the panel. */
		orientation?: 'horizontal' | 'vertical';
		/** The current step's content, under a heading with its title. */
		panel?: Snippet<[StepperStep, number]>;
		/** The level of the panel's heading. */
		level?: 2 | 3 | 4;
		/** Shows Back and Next (Finish on the last step) under the panel. */
		footer?: boolean;
		/** Whether Next is enabled, such as when the step's fields are valid. */
		canNext?: boolean;
		/** Called by Finish on the last step. */
		onfinish?: () => void;
		/** Called when the current step changes. */
		onchange?: (index: number) => void;
		class?: string;
	};
	let {
		steps,
		current = $bindable(0),
		label,
		linear = true,
		orientation = 'horizontal',
		panel,
		level = 2,
		footer = false,
		canNext = true,
		onfinish,
		onchange,
		class: klass = ''
	}: Props = $props();

	const uid = $props.id();
	const headingId = `tern-stepper-${uid}-heading`;
	const index = $derived(clampStep(current, steps.length));
	const step = $derived(steps[index]);
	const last = $derived(index === steps.length - 1);

	/** Moves to step i and focuses its heading, or the step in the list without a panel. */
	async function go(i: number) {
		const next = clampStep(i, steps.length);
		if (next === index) return;
		current = next;
		onchange?.(next);
		await tick();
		const target = document.getElementById(panel ? headingId : `tern-stepper-${uid}-${next}`);
		target?.focus();
	}
</script>

{#snippet content(s: StepperStep, i: number, status: StepStatus)}
	<span class="marker" aria-hidden="true">
		{#if status === 'done'}
			<svg viewBox="0 0 16 16"><path d="M4 8.5l2.5 2.5L12 5.5" /></svg>
		{:else if status === 'error'}
			<svg viewBox="0 0 16 16"><path d="M8 4.5v4M8 11.2v.01" /></svg>
		{:else}
			{i + 1}
		{/if}
	</span>
	<span class="text">
		<span class="title">{s.title}<span class="tern-sr-only">, {tb('tern.ui.stepper.step', { n: i + 1, total: steps.length })}, {tb(`tern.ui.stepper.${status}`)}{#if s.error && i === index}, {tb('tern.ui.stepper.current')}{/if}</span></span>
		{#if s.description}<span class="description">{s.description}</span>{/if}
	</span>
{/snippet}

<div class="tern-stepper {orientation} {klass}">
	<div class="layout">
		{#if orientation === 'horizontal' && step}
			<p class="compact">
				<span class="count">{tb('tern.ui.stepper.compact', { n: index + 1, total: steps.length, title: step.title })}</span>
				<span class="bar" aria-hidden="true">
					{#each steps as s, i (i)}<span class={stepStatus(i, index, s.error)}></span>{/each}
				</span>
			</p>
		{/if}
		<ol class="steps" aria-label={label ?? tb('tern.ui.stepper.label')}>
			{#each steps as s, i (i)}
				{const status = $derived(stepStatus(i, index, s.error))}
				{const jump = $derived(!linear && i < index)}
				<li class={[status, { now: i === index }]} aria-current={i === index ? 'step' : undefined}>
					{#if jump && s.href}
						<a class="item" id="tern-stepper-{uid}-{i}" href={s.href}>{@render content(s, i, status)}</a>
					{:else if jump}
						<button class="item" id="tern-stepper-{uid}-{i}" type="button" onclick={() => go(i)}>{@render content(s, i, status)}</button>
					{:else}
						<div class="item" id="tern-stepper-{uid}-{i}" tabindex="-1">{@render content(s, i, status)}</div>
					{/if}
				</li>
			{/each}
		</ol>
		{#if (panel || footer) && step}
			<div class="panel">
				{#if panel}
					<section aria-labelledby={headingId}>
						<svelte:element this={`h${level}`} id={headingId} class="heading" tabindex="-1">{step.title}</svelte:element>
						{@render panel(step, index)}
					</section>
				{/if}
				{#if footer}
					<div class="footer">
						{#if index > 0}<Button variant="secondary" onclick={() => go(index - 1)}>{tb('tern.ui.stepper.back')}</Button>{/if}
						<Button
							class="next"
							disabled={!canNext}
							onclick={() => {
								if (last) onfinish?.();
								else go(index + 1);
							}}>{last ? tb('tern.ui.stepper.finish') : tb('tern.ui.stepper.next')}</Button
						>
					</div>
				{/if}
			</div>
		{/if}
	</div>
</div>

<style>
	.tern-stepper {
		container-type: inline-size;
		font-size: 0.875rem;
		color: var(--tern-fg);
	}
	.steps {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		--c: var(--tern-border-strong);
		position: relative;
		min-width: 0;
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
	.item {
		display: flex;
		align-items: flex-start;
		gap: 0.6rem;
		width: 100%;
		box-sizing: border-box;
		padding: 0.35rem;
		margin: 0;
		font: inherit;
		color: inherit;
		text-align: start;
		text-decoration: none;
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
	}
	div.item:focus {
		outline: none;
	}
	div.item:focus-visible,
	a.item:focus-visible,
	button.item:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	a.item,
	button.item {
		cursor: pointer;
	}
	a.item:hover,
	button.item:hover {
		background: var(--tern-surface-2);
	}
	a.item:hover .title,
	button.item:hover .title {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.marker {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.5rem;
		height: 1.5rem;
		box-sizing: border-box;
		border-radius: 50%;
		border: 1.5px solid var(--c);
		background: var(--tern-surface);
		color: var(--tern-muted);
		font-size: 0.75rem;
		font-weight: 650;
		font-variant-numeric: tabular-nums;
	}
	.done .marker,
	.error .marker {
		background: var(--c);
		color: var(--tern-surface);
	}
	.now .marker {
		box-shadow: 0 0 0 4px color-mix(in oklch, var(--c) 20%, transparent);
	}
	.current .marker {
		background: var(--tern-accent);
		color: var(--tern-accent-fg);
	}
	svg {
		width: 0.85rem;
		height: 0.85rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.text {
		display: grid;
		min-width: 0;
		padding-top: 0.12rem;
	}
	.title {
		font-weight: 600;
	}
	.upcoming .title {
		color: var(--tern-muted);
		font-weight: 550;
	}
	.description {
		color: var(--tern-muted);
		font-size: 0.8125rem;
	}

	/* Horizontal: steps side by side, each title under its marker, joined by lines. */
	.horizontal .steps {
		display: flex;
		gap: 2px;
	}
	.horizontal li {
		flex: 1;
	}
	.horizontal .item {
		flex-direction: column;
		gap: 0.45rem;
	}
	.horizontal li:not(:last-child)::after {
		content: '';
		position: absolute;
		top: calc(0.35rem + 0.75rem - 1px);
		left: calc(0.35rem + 1.5rem + 0.4rem);
		right: 0.4rem;
		height: 2px;
		border-radius: 1px;
		background: var(--tern-border);
		pointer-events: none;
	}
	.horizontal li.done:not(:last-child)::after {
		background: color-mix(in oklab, var(--tern-success) 45%, var(--tern-border));
	}
	.compact {
		display: none;
		margin: 0;
	}
	.count {
		font-weight: 600;
	}
	.bar {
		display: flex;
		gap: 3px;
		margin-top: 0.5rem;
	}
	.bar span {
		flex: 1;
		height: 0.3rem;
		border-radius: 999px;
		background: var(--tern-border);
	}
	.bar .done {
		background: var(--tern-success);
	}
	.bar .current {
		background: var(--tern-accent);
	}
	.bar .error {
		background: var(--tern-danger);
	}
	@container (max-width: 36rem) {
		.horizontal .steps {
			display: none;
		}
		.horizontal .compact {
			display: block;
		}
	}

	/* Vertical: a column of steps, joined by lines, beside the panel. */
	.vertical .steps {
		display: grid;
		gap: 2px;
		align-content: start;
	}
	.vertical li:not(:last-child)::after {
		content: '';
		position: absolute;
		left: calc(0.35rem + 0.75rem - 1px);
		top: calc(0.35rem + 1.5rem + 0.2rem);
		bottom: calc(-2px - 0.15rem);
		width: 2px;
		border-radius: 1px;
		background: var(--tern-border);
	}
	.vertical li.done:not(:last-child)::after {
		background: color-mix(in oklab, var(--tern-success) 45%, var(--tern-border));
	}
	.vertical .item {
		padding-bottom: 0.75rem;
	}
	@container (min-width: 36rem) {
		.vertical .layout {
			display: grid;
			grid-template-columns: minmax(11rem, 15rem) minmax(0, 1fr);
			gap: 2rem;
		}
	}

	.panel {
		display: grid;
		gap: 1rem;
		min-width: 0;
	}
	.horizontal .panel {
		margin-top: 1.5rem;
	}
	.vertical .panel {
		margin-top: 1rem;
	}
	@container (min-width: 36rem) {
		.vertical .panel {
			margin-top: 0;
		}
	}
	.heading {
		margin: 0 0 0.75rem;
		font-size: 1.0625rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}
	.heading:focus {
		outline: none;
	}
	.heading:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
		border-radius: 2px;
	}
	.footer {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
		padding-top: 1rem;
		border-top: 1px solid var(--tern-border);
	}
</style>
