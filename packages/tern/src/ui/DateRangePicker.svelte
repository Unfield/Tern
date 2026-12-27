<script lang="ts" module>
	import { sizeClass, type ControlSize } from './size.js';
	import type { DateRange } from './Calendar.svelte';

	/** A quick choice beside the calendar: the last days up to today, or a range of its own. */
	export type DateRangePreset = { label: string; days: number } | { label: string; range: () => DateRange };
</script>

<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { announce } from './announce.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import Calendar from './Calendar.svelte';
	import Popover from './Popover.svelte';
	import { addDays, format, today, type ISODate } from './dates.js';
	import { getField } from './field.js';

	type Props = {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		/** The chosen range as ISO dates; bind it. */
		value?: DateRange;
		/** Replaces the presets: Today, Last 7, 30 and 90 days by default. An empty list shows the calendar alone. */
		presets?: DateRangePreset[];
		placeholder?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		/** Posts the range as YYYY-MM-DD under name and name + "_end", like DatePicker's range. */
		name?: string;
		min?: ISODate;
		max?: ISODate;
		isDisabled?: (date: ISODate) => boolean;
		locale?: string;
		weekStart?: number;
		disabled?: boolean;
		class?: string;
		onchange?: (value: DateRange) => void;
	};
	const field = getField();
	let {
		value = $bindable({ start: null, end: null }),
		presets: presetsProp,
		placeholder: placeholderProp,
		label,
		name: nameProp,
		min,
		max,
		isDisabled,
		locale,
		weekStart,
		disabled = false,
		size,
		class: klass = '',
		onchange
	}: Props = $props();
	const name = $derived(nameProp ?? field?.name);
	const placeholder = $derived(placeholderProp ?? tb('tern.ui.dateRange.placeholder'));
	const presets = $derived<DateRangePreset[]>(
		presetsProp ?? [
			{ label: tb('tern.ui.dateRange.today'), days: 1 },
			{ label: tb('tern.ui.dateRange.lastDays', { n: 7 }), days: 7 },
			{ label: tb('tern.ui.dateRange.lastDays', { n: 30 }), days: 30 },
			{ label: tb('tern.ui.dateRange.lastDays', { n: 90 }), days: 90 }
		]
	);

	const uid = $props.id();
	field?.custom();
	let open = $state(false);
	// What the calendar shows while open; the value changes only once a whole range is picked.
	let draft = $state<DateRange>({ start: null, end: null });
	let list = $state<HTMLUListElement>();
	const triggerId = field?.id ?? `tern-daterange-${uid}-trigger`;

	function rangeOf(p: DateRangePreset): DateRange {
		if ('range' in p) return p.range();
		const end = today();
		return { start: addDays(end, -(Math.max(1, p.days) - 1)), end };
	}
	const outside = (r: DateRange) => (min !== undefined && !!r.start && r.start < min) || (max !== undefined && !!r.end && r.end > max);
	const active = $derived(
		value?.start && value.end
			? presets.find((p) => {
					const r = rangeOf(p);
					return r.start === value.start && r.end === value.end;
				})
			: undefined
	);

	const text = $derived.by(() => {
		if (!value?.start) return '';
		if (active) return active.label;
		const full: Intl.DateTimeFormatOptions = { year: 'numeric', month: 'short', day: 'numeric' };
		const end = value.end ?? value.start;
		if (end === value.start) return format(end, locale, full);
		const sameYear = value.start.slice(0, 4) === end.slice(0, 4);
		return `${format(value.start, locale, sameYear ? { month: 'short', day: 'numeric' } : full)} – ${format(end, locale, full)}`;
	});

	function choose(r: DateRange) {
		value = r;
		onchange?.(r);
		open = false;
		document.getElementById(triggerId)?.focus();
	}

	function onkeydown(e: KeyboardEvent) {
		const buttons = [...(list?.querySelectorAll<HTMLButtonElement>('button:not([aria-disabled=true])') ?? [])];
		const i = buttons.indexOf(document.activeElement as HTMLButtonElement);
		const to = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: buttons.length - 1 }[e.key];
		if (to === undefined || buttons.length === 0) return;
		e.preventDefault();
		buttons[(to + buttons.length) % buttons.length]?.focus();
	}
</script>

<Popover bind:open label={label ?? tb('tern.ui.dateRange.label')} align="start" {triggerId} class="tern-daterange-panel">
	{#snippet trigger(props)}
		<button
			type="button"
			class={['tern-daterange', sizeClass(size), klass, { invalid: field?.invalid }]}
			{...props}
			onclick={() => {
				if (!open) draft = { start: value?.start ?? null, end: value?.end ?? null };
				props.onclick();
			}}
			aria-labelledby="{field?.labelId ?? `tern-daterange-${uid}-label`} tern-daterange-{uid}-value"
			aria-describedby={field?.describedBy}
			disabled={disabled || field?.disabled}
		>
			<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><rect x="2.5" y="3.5" width="11" height="10" rx="2" /><path d="M2.5 6.5h11M5.5 2v3M10.5 2v3" /></svg>
			<span class={{ placeholder: !text }} id="tern-daterange-{uid}-value">{text || placeholder}</span>
		</button>
		{#if !field}<span class="tern-sr-only" id="tern-daterange-{uid}-label">{label ?? tb('tern.ui.dateRange.label')}</span>{/if}
	{/snippet}
	<div class="panel">
		{#if presets.length}
			<ul bind:this={list} aria-label={tb('tern.ui.dateRange.presets')}>
				{#each presets as p (p.label)}
					{const r = $derived(rangeOf(p))}
					<li>
						<button type="button" aria-pressed={active === p} aria-disabled={outside(r) || undefined} onclick={() => !outside(r) && choose(r)} {onkeydown}>
							<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14"><path d="M3.5 8.5l3 3 6-7" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
							{p.label}
						</button>
					</li>
				{/each}
			</ul>
		{/if}
		<Calendar bind:value={draft} mode="range" {min} {max} {isDisabled} {locale} {weekStart} label={label ?? tb('tern.ui.dateRange.label')} onselect={(v) => choose(v as DateRange)} />
	</div>
</Popover>
{#if name}
	<input type="hidden" {name} value={value?.start ?? ''} {@attach fromAction(announce, () => value)} />
	<input type="hidden" name="{name}_end" value={value?.end ?? ''} />
{/if}

<style>
	.tern-daterange {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		width: 100%;
		height: var(--tern-control-height);
		padding: 0 var(--tern-field-pad);
		font: inherit;
		font-size: var(--tern-control-font);
		color: var(--tern-fg);
		text-align: start;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.tern-daterange span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tern-daterange svg {
		flex: none;
		color: var(--tern-muted);
	}
	.tern-daterange:hover:not(:disabled) {
		border-color: var(--tern-muted);
	}
	.tern-daterange:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.tern-daterange.invalid {
		border-color: var(--tern-danger);
	}
	.tern-daterange:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.placeholder {
		color: var(--tern-muted);
	}
	:global(.tern-popover.tern-daterange-panel[role='dialog']) {
		max-width: min(34rem, calc(100vw - 1rem));
	}
	.panel {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
	}
	ul {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 9rem;
		margin: 0;
		padding: 0 1rem 0 0;
		list-style: none;
		border-inline-end: 1px solid var(--tern-border);
	}
	ul button {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		width: 100%;
		padding: 0.4rem 0.6rem;
		font: inherit;
		font-size: 0.875rem;
		color: var(--tern-fg);
		text-align: start;
		white-space: nowrap;
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	ul button svg {
		flex: none;
		visibility: hidden;
	}
	ul button:hover:not([aria-disabled='true']) {
		background: var(--tern-surface-2);
	}
	ul button[aria-pressed='true'] {
		font-weight: 600;
		background: var(--tern-accent-soft);
	}
	ul button[aria-pressed='true'] svg {
		visibility: visible;
		color: var(--tern-accent);
	}
	ul button[aria-disabled='true'] {
		color: var(--tern-muted);
		opacity: 0.6;
		cursor: not-allowed;
	}
	ul button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	@media (max-width: 30rem) {
		ul {
			flex-direction: row;
			flex-wrap: wrap;
			width: 100%;
			padding: 0 0 0.75rem;
			border-inline-end: 0;
			border-bottom: 1px solid var(--tern-border);
		}
		ul button {
			width: auto;
		}
	}
</style>
