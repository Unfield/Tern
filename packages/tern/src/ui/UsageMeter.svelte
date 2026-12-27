<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { formatNumber, seriesColor } from './chart.js';
	import { usageLevel } from './usage.js';

	type Props = {
		/** What is used, such as "Storage". */
		label: string;
		value: number;
		/** The quota. */
		max: number;
		/** Written after the quota: "82 of 100 GB". */
		unit?: string;
		/** Formats a number with its unit, instead of unit: (v) => formatBytes(v). */
		format?: (v: number) => string;
		/** The fraction of max from which it shows "Near limit" in the warning tone. */
		warn?: number;
		/** The fraction of max from which it shows "Near limit" in the danger tone. */
		critical?: number;
		/** One line for tables and cards: the label, the bar and the numbers. */
		compact?: boolean;
		/** What the used part is made of, drawn in the bar with a legend. */
		segments?: { label: string; value: number }[];
		class?: string;
	};
	let { label, value, max, unit, format, warn = 0.8, critical = 0.95, compact = false, segments, class: klass = '' }: Props = $props();

	const uid = $props.id();
	const level = $derived(usageLevel(value, max, warn, critical));
	const tone = $derived(level === 'ok' ? 'ok' : level === 'warn' ? 'warn' : 'danger');
	const status = $derived(level === 'over' ? tb('tern.ui.usageMeter.over') : level === 'full' ? tb('tern.ui.usageMeter.full') : level === 'ok' ? '' : tb('tern.ui.usageMeter.near'));
	const num = (v: number) => (format ? format(v) : formatNumber(v));
	const text = $derived(tb('tern.ui.usageMeter.of', { value: num(value), max: format ? format(max) : unit ? `${formatNumber(max)} ${unit}` : formatNumber(max) }));
	const pct = (v: number) => (max > 0 ? Math.max(0, Math.min(100, (v / max) * 100)) : v > 0 ? 100 : 0);
	const withUnit = (v: number) => (format ? format(v) : unit ? `${formatNumber(v)} ${unit}` : formatNumber(v));
</script>

{#snippet icon()}
	{#if tone === 'warn'}
		<svg viewBox="0 0 16 16" aria-hidden="true"><path class="shape" d="M8 1.75l6.5 11.5h-13z" /><path d="M8 6v3.25M8 11.25v.01" /></svg>
	{:else if tone === 'danger'}
		<svg viewBox="0 0 16 16" aria-hidden="true"><circle class="shape" cx="8" cy="8" r="6.5" /><path d="M8 4.75v3.75M8 10.75v.01" /></svg>
	{/if}
{/snippet}

<div class={['tern-usage', tone, klass, { compact }]}>
	<div class="head">
		<span class="label" id="tern-usage-{uid}">{label}</span>
		<span class="numbers">{text}</span>
	</div>
	<div
		class="track"
		role="meter"
		aria-labelledby="tern-usage-{uid}"
		aria-valuemin={0}
		aria-valuemax={max}
		aria-valuenow={Math.max(0, Math.min(value, max))}
		aria-valuetext={status ? `${text}, ${status}` : text}
	>
		{#if segments?.length}
			{#each segments as s, i (i)}
				<span class="bar segment" style:width="{pct(s.value)}%" style:background={seriesColor(i)}></span>
			{/each}
		{:else}
			<span class="bar" style:width="{pct(value)}%"></span>
		{/if}
	</div>
	{#if status}
		<span class="status">
			{@render icon()}
			<span class={{ 'tern-sr-only': compact }}>{status}</span>
		</span>
	{/if}
	{#if segments?.length && !compact}
		<ul class="legend" aria-label={tb('tern.ui.usageMeter.breakdown', { label })}>
			{#each segments as s, i (i)}
				<li><span class="key" style:background={seriesColor(i)} aria-hidden="true"></span>{s.label} <span class="amount">{withUnit(s.value)}</span></li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.tern-usage {
		display: grid;
		gap: 0.4rem;
		min-width: 0;
		font-size: 0.875rem;
		color: var(--tern-fg);
		--c: var(--tern-accent);
	}
	.warn {
		--c: var(--tern-warning);
	}
	.danger {
		--c: var(--tern-danger);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.25rem 0.75rem;
	}
	.label {
		font-weight: 550;
	}
	.numbers {
		color: var(--tern-muted);
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
	}
	.track {
		display: flex;
		height: 0.5rem;
		overflow: hidden;
		border-radius: 999px;
		background: var(--tern-surface-2);
		box-shadow: inset 0 0 0 1px var(--tern-border);
	}
	.bar {
		height: 100%;
		background: var(--c);
		transition: width var(--tern-duration) ease-out;
	}
	.segment + .segment {
		box-shadow: inset 2px 0 0 var(--tern-surface);
	}
	.status {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		justify-self: start;
		padding: 0.1rem 0.5rem 0.1rem 0.35rem;
		border-radius: 999px;
		font-size: 0.8125rem;
		font-weight: 600;
		color: var(--tern-fg);
		background: var(--tern-warning-soft);
	}
	.danger .status {
		background: var(--tern-danger-soft);
	}
	svg {
		width: 1rem;
		height: 1rem;
		flex: none;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	svg .shape {
		fill: var(--c);
		stroke: var(--c);
	}
	svg path:not(.shape) {
		stroke: var(--tern-surface);
		stroke-width: 1.8;
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 1rem;
		margin: 0.1rem 0 0;
		padding: 0;
		list-style: none;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.legend li {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
	}
	.key {
		width: 0.625rem;
		height: 0.625rem;
		border-radius: 2px;
	}
	.amount {
		color: var(--tern-fg);
		font-variant-numeric: tabular-nums;
	}

	/* One line: the label, the numbers and the status icon over the bar. */
	.compact {
		grid-template-columns: minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 0.3rem 0.4rem;
		font-size: 0.8125rem;
	}
	.compact .head {
		display: contents;
	}
	.compact .label {
		font-weight: 500;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.compact .track {
		grid-column: 1 / -1;
		grid-row: 2;
		height: 0.375rem;
	}
	.compact .status {
		grid-column: 3;
		grid-row: 1;
		padding: 0;
		background: none;
	}
</style>
