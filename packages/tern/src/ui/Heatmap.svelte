<script lang="ts">
	import { tick } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import ChartFrame from './ChartFrame.svelte';
	import { formatNumber } from './chart.js';
	import { addDays, format as formatDate, today, type ISODate } from './dates.js';
	import { heatLevel, heatmapValues, heatmapWeeks, heatRanges, monthRuns, type HeatmapData } from './heatmap.js';

	type Props = {
		/** Values by day: { '2026-03-03': 12 } or [{ date, value }]. Days left out count as 0. */
		data: HeatmapData;
		/** The heading, which also labels the grid. */
		label: string;
		description?: string;
		/** The heading level, to fit the page's outline. */
		level?: 2 | 3 | 4;
		/** How many weeks it shows. */
		weeks?: number;
		/** The last day shown; today by default. */
		end?: ISODate;
		/** The first day of the week, 0 for Sunday. */
		weekStart?: number;
		/** The locale for month, day and date names. */
		locale?: string;
		/** Writes a value with its unit, such as (n) => `${n} deploys`. */
		format?: (v: number) => string;
		/** The value of the darkest step; the largest value shown by default. */
		max?: number;
		class?: string;
	};
	let { data, label, description, level, weeks: count = 53, end, weekStart = 0, locale, format = (n) => tb('tern.ui.heatmap.count', { n }), max: maxProp, class: klass = '' }: Props = $props();

	const last = $derived(end ?? today());
	
	const weeks = $derived(heatmapWeeks(last, count, weekStart));
	const start = $derived(weeks[0]![0]!);
	const values = $derived(heatmapValues(data));
	const days = $derived(weeks.flat().filter((d): d is ISODate => d !== null));
	const max = $derived(maxProp ?? Math.max(0, ...days.map((d) => values.get(d) ?? 0)));
	const runs = $derived(monthRuns(weeks, locale));
	const ranges = $derived(heatRanges(max));
	const weekdays = $derived([0, 1, 2, 3, 4, 5, 6].map((r) => (r % 2 === 1 ? formatDate(addDays(start, r), locale, { weekday: 'short' }) : '')));

	const longDate = (d: ISODate) => formatDate(d, locale, { day: 'numeric', month: 'long', year: 'numeric' });
	const name = (d: ISODate) => tb('tern.ui.heatmap.cell', { value: format(values.get(d) ?? 0), date: longDate(d) });
	const table = $derived({
		headers: [tb('tern.ui.heatmap.date'), tb('tern.ui.heatmap.value')],
		rows: days.filter((d) => (values.get(d) ?? 0) > 0).map((d) => [longDate(d), format(values.get(d)!)])
	});

	// The roving tabindex: the one cell Tab reaches.
	let focus = $state<ISODate | null>(null);
	const current = $derived(focus && focus >= start && focus <= last ? focus : last);
	let grid = $state<HTMLTableElement>();
	let scroller = $state<HTMLDivElement>();
	let box = $state<HTMLDivElement>();
	let tip = $state<{ date: ISODate; x: number; y: number } | null>(null);
	let focused = false;

	// The latest weeks are the ones in view on a narrow screen.
	$effect(() => {
		if (scroller) scroller.scrollLeft = scroller.scrollWidth;
	});

	const cellOf = (t: EventTarget | null) => (t instanceof Element ? t.closest<HTMLElement>('td[data-date]') : null);

	function show(cell: HTMLElement) {
		if (!box) return;
		const b = box.getBoundingClientRect();
		const r = cell.getBoundingClientRect();
		tip = { date: cell.dataset.date!, x: Math.max(64, Math.min(r.left - b.left + r.width / 2, b.width - 64)), y: r.top - b.top };
	}

	async function move(to: ISODate) {
		focus = to < start ? start : to > last ? last : to;
		await tick();
		grid?.querySelector<HTMLElement>(`td[data-date="${current}"]`)?.focus();
	}

	function onkeydown(e: KeyboardEvent) {
		const at = cellOf(e.target)?.dataset.date;
		if (!at) return;
		const row = weeks.findIndex((w) => w.includes(at));
		const r = weeks[row]!.indexOf(at);
		const rowDates = weeks.map((w) => w[r]).filter((d): d is ISODate => !!d);
		const to: Record<string, ISODate | undefined> = {
			ArrowUp: addDays(at, -1),
			ArrowDown: addDays(at, 1),
			ArrowLeft: addDays(at, -7),
			ArrowRight: addDays(at, 7),
			PageUp: addDays(at, -28),
			PageDown: addDays(at, 28),
			Home: e.ctrlKey ? start : rowDates[0],
			End: e.ctrlKey ? last : rowDates[rowDates.length - 1]
		};
		if (e.key === 'Escape') {
			tip = null;
			return;
		}
		const next = to[e.key];
		if (next === undefined) return;
		e.preventDefault();
		// Up and down stay within the column, as in a grid.
		if ((e.key === 'ArrowUp' && r === 0) || (e.key === 'ArrowDown' && r === 6)) return;
		move(next);
	}
</script>

<ChartFrame title={label} {description} {level} legend={[]} {table} readout="" class="tern-heatmap {klass}">
	<div class="box" bind:this={box}>
		<div class="scroll" bind:this={scroller}>
			<table
				bind:this={grid}
				role="grid"
				aria-label={label}
				style:--weeks={weeks.length}
				{onkeydown}
				onfocusin={(e) => {
					const cell = cellOf(e.target);
					if (!cell) return;
					focused = true;
					focus = cell.dataset.date!;
					show(cell);
				}}
				onfocusout={(e) => {
					if (cellOf(e.relatedTarget) && grid?.contains(e.relatedTarget as Node)) return;
					focused = false;
					tip = null;
				}}
				onpointerover={(e) => {
					const cell = cellOf(e.target);
					if (cell) show(cell);
				}}
				onpointerleave={() => {
					const el = focused ? grid?.querySelector<HTMLElement>(`td[data-date="${current}"]`) : null;
					if (el) show(el);
					else tip = null;
				}}
			>
				<thead aria-hidden="true">
					<tr>
						<td class="corner"></td>
						{#each runs as run, i (i)}<td class="month" colspan={run.span}>{run.label}</td>{/each}
					</tr>
				</thead>
				<tbody>
					{#each weekdays as day, r (r)}
						<tr>
							<td class="weekday" aria-hidden="true">{day}</td>
							{#each weeks as week, c (c)}
								{const d = $derived(week[r])}
								{#if d}
									{const v = $derived(values.get(d) ?? 0)}
									<td role="gridcell" class="cell l{heatLevel(v, max)}" data-date={d} tabindex={d === current ? 0 : -1} aria-label={name(d)}></td>
								{:else}
									<td aria-hidden="true"></td>
								{/if}
							{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		<div class="legend" aria-hidden="true">
			{tb('tern.ui.heatmap.less')}
			{#each ranges as range, k (k)}
				<span class="cell l{k}" title={range ? (range.from === range.to ? formatNumber(range.from) : `${formatNumber(range.from)}–${formatNumber(range.to)}`) : undefined}></span>
			{/each}
			{tb('tern.ui.heatmap.more')}
		</div>
		{#if tip}
			<div class="tooltip" aria-hidden="true" style:left="{tip.x}px" style:top="{tip.y}px">
				<div class="row"><strong>{format(values.get(tip.date) ?? 0)}</strong></div>
				<div class="head">{longDate(tip.date)}</div>
			</div>
		{/if}
	</div>
</ChartFrame>

<style>
	.box {
		position: relative;
		display: grid;
		gap: 0.5rem;
		min-width: 0;
	}
	.scroll {
		overflow-x: auto;
		/* Room for the focus ring. */
		padding: 3px;
		margin: -3px;
		position: relative;
	}
	/* The weeks share the width: cells grow to fill it, up to a size, and
	   below their smallest the grid scrolls. */
	table {
		width: calc(100% + 6px);
		min-width: calc(2.25rem + var(--weeks) * (0.5rem + 3px));
		max-width: calc(2.25rem + var(--weeks) * (1rem + 3px));
		table-layout: fixed;
		border-collapse: separate;
		border-spacing: 3px;
		margin: -3px;
		font-size: 0.75rem;
		line-height: 1;
	}
	.corner {
		width: 2rem;
	}
	td {
		padding: 0;
	}
	.month {
		height: 1rem;
		padding-bottom: 0.15rem;
		overflow: visible;
		color: var(--tern-muted);
		text-align: start;
		vertical-align: bottom;
		white-space: nowrap;
	}
	.weekday {
		padding-inline-end: 0.35rem;
		color: var(--tern-muted);
		white-space: nowrap;
	}
	.cell {
		display: table-cell;
		box-sizing: border-box;
		border-radius: 2px;
		box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--tern-fg) 8%, transparent);
		outline: none;
	}
	.l0 {
		background: var(--tern-heat-0);
	}
	.l1 {
		background: var(--tern-heat-1);
	}
	.l2 {
		background: var(--tern-heat-2);
	}
	.l3 {
		background: var(--tern-heat-3);
	}
	.l4 {
		background: var(--tern-heat-4);
	}
	td.cell:hover {
		box-shadow: inset 0 0 0 1px var(--tern-fg);
	}
	td.cell:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.legend {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 3px;
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	/* Square: the padding is a share of the cell's own width. */
	td.cell::before {
		content: '';
		display: block;
		padding-top: 100%;
	}
	.legend .cell {
		display: inline-block;
		width: 0.75rem;
		height: 0.75rem;
	}
	.legend .cell:first-child {
		margin-inline-start: 0.25rem;
	}
	.legend .cell:last-of-type {
		margin-inline-end: 0.25rem;
	}
	.tooltip {
		translate: -50% calc(-100% - 6px);
	}
</style>
