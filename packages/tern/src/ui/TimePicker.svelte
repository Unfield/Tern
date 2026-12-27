<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { tick } from 'svelte';
	import { sizeClass, type ControlSize } from './size.js';
	import { announce } from './announce.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import Popover from './Popover.svelte';
	import { dayPeriods, formatTime, isoTime, localeHour12, minuteSteps, parseTime, snapTime, type ISOTime } from './clock.js';
	import { getField } from './field.js';

	type Props = {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		/** The chosen time as "HH:MM" on a 24-hour clock, or null; bind it. */
		value?: ISOTime | null;
		placeholder?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		/** Posts the time as HH:MM under this name, which Go reads with time.Parse("15:04", …). */
		name?: string;
		/** The minutes offered, in steps of this many: 5 gives :00, :05, :10 … */
		step?: number;
		/** The earliest and latest times that can be picked, as "HH:MM". */
		min?: ISOTime;
		max?: ISOTime;
		/** A 12-hour clock with AM and PM; the locale's by default. */
		hour12?: boolean;
		locale?: string;
		disabled?: boolean;
		class?: string;
		onchange?: (value: ISOTime) => void;
	};
	const field = getField();
	let {
		value = $bindable(null),
		placeholder: placeholderProp,
		label,
		name: nameProp,
		step = 5,
		min,
		max,
		hour12: hour12Prop,
		locale,
		disabled = false,
		size,
		class: klass = '',
		onchange
	}: Props = $props();
	const placeholder = $derived(placeholderProp ?? tb('tern.ui.timePicker.placeholder'));
	const name = $derived(nameProp ?? field?.name);

	const uid = $props.id();
	field?.custom();
	let open = $state(false);
	const triggerId = field?.id ?? `tern-timepicker-${uid}-trigger`;
	let panel = $state<HTMLDivElement>();

	const h12 = $derived(hour12Prop ?? localeHour12(locale));
	const periods = $derived(dayPeriods(locale));
	const lo = $derived(parseTime(min) ?? 0);
	const hi = $derived(parseTime(max) ?? 1439);
	const current = $derived(parseTime(value));
	const minutes = $derived(minuteSteps(step));
	const text = $derived(current === null ? '' : formatTime(current, locale, h12));

	// Where a choice starts from while nothing is chosen: now, on the step, within the limits.
	function base(): number {
		if (current !== null) return current;
		const n = new Date();
		return Math.min(hi, Math.max(lo, snapTime(n.getHours() * 60 + n.getMinutes(), step)));
	}

	const hour = $derived(current === null ? null : Math.floor(current / 60));
	const minute = $derived(current === null ? null : current % 60);
	const pm = $derived(hour !== null && hour >= 12);

	type Opt = { key: string; text: string; minutes: number; selected: boolean; disabled: boolean };

	const hourOpts = $derived.by<Opt[]>(() => {
		const b = current ?? base();
		const half = Math.floor(b / 60) >= 12 ? 12 : 0;
		const hours = h12 ? [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11].map((h) => h + half) : Array.from({ length: 24 }, (_, h) => h);
		return hours.map((h) => {
			const m = Math.min(59, minute ?? b % 60);
			const at = h * 60 + m;
			const lastOfHour = h * 60 + minutes[minutes.length - 1]!;
			return {
				key: `h${h}`,
				text: h12 ? String(h % 12 || 12) : String(h).padStart(2, '0'),
				minutes: Math.min(Math.max(at, Math.max(lo, h * 60)), lastOfHour),
				selected: hour === h,
				disabled: lastOfHour < lo || h * 60 > hi
			};
		});
	});
	const minuteOpts = $derived.by<Opt[]>(() => {
		const h = hour ?? Math.floor(base() / 60);
		return minutes.map((m) => ({
			key: `m${m}`,
			text: String(m).padStart(2, '0'),
			minutes: h * 60 + m,
			selected: minute === m,
			disabled: h * 60 + m < lo || h * 60 + m > hi
		}));
	});
	const periodOpts = $derived.by<Opt[]>(() => {
		const b = current ?? base();
		return [0, 1].map((p) => {
			const at = (b % 720) + p * 720;
			return { key: `p${p}`, text: periods[p]!, minutes: Math.min(hi, Math.max(lo, at)), selected: current !== null && (p === 1) === pm, disabled: p === 0 ? lo >= 720 : hi < 720 };
		});
	});

	const columns = $derived([
		{ id: 'hours', label: tb('tern.ui.timePicker.hours'), opts: hourOpts },
		{ id: 'minutes', label: tb('tern.ui.timePicker.minutes'), opts: minuteOpts },
		...(h12 ? [{ id: 'period', label: tb('tern.ui.timePicker.period'), opts: periodOpts }] : [])
	]);

	function choose(o: Opt) {
		if (o.disabled) return;
		const next = isoTime(Math.min(hi, Math.max(lo, o.minutes)));
		if (next === value) return;
		value = next;
		onchange?.(next);
	}

	async function focusColumn(i: number) {
		await tick();
		const list = panel?.querySelectorAll<HTMLElement>('[role="listbox"]')[i];
		(list?.querySelector<HTMLElement>('[tabindex="0"]') ?? list)?.focus();
	}

	function onkeydown(e: KeyboardEvent, col: number, i: number) {
		const opts = columns[col]!.opts;
		const enabled = (from: number, dir: number) => {
			for (let j = from; j >= 0 && j < opts.length; j += dir) if (!opts[j]!.disabled) return j;
			return -1;
		};
		let to = -1;
		if (e.key === 'ArrowDown') to = enabled(i + 1, 1);
		else if (e.key === 'ArrowUp') to = enabled(i - 1, -1);
		else if (e.key === 'Home') to = enabled(0, 1);
		else if (e.key === 'End') to = enabled(opts.length - 1, -1);
		else if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
			e.preventDefault();
			const next = col + (e.key === 'ArrowRight' ? 1 : -1);
			if (next >= 0 && next < columns.length) focusColumn(next);
			return;
		} else if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			choose(opts[i]!);
			if (e.key === 'Enter') close();
			return;
		} else return;
		e.preventDefault();
		if (to < 0) return;
		choose(opts[to]!);
		focusColumn(col);
	}

	function close() {
		open = false;
		document.getElementById(triggerId)?.focus();
	}

	// Show the chosen options when it opens.
	$effect(() => {
		if (!open || !panel) return;
		tick().then(() => {
			for (const el of panel?.querySelectorAll<HTMLElement>('[aria-selected="true"]') ?? []) el.scrollIntoView?.({ block: 'center' });
		});
	});
</script>

<Popover bind:open label={label ?? tb('tern.ui.timePicker.label')} align="start" {triggerId}>
	{#snippet trigger(props)}
		<button
			type="button"
			class="tern-timepicker {sizeClass(size)} {klass}"
			{...props}
			aria-labelledby="{field?.labelId ?? `tern-timepicker-${uid}-label`} tern-timepicker-{uid}-value"
			aria-describedby={field?.describedBy}
			disabled={disabled || field?.disabled}
		>
			<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="8" cy="8" r="5.75" /><path d="M8 4.75V8l2.25 1.5" /></svg>
			<span class={{ placeholder: !text }} id="tern-timepicker-{uid}-value">{text || placeholder}</span>
		</button>
		{#if !field}<span class="tern-sr-only" id="tern-timepicker-{uid}-label">{label ?? tb('tern.ui.timePicker.label')}</span>{/if}
	{/snippet}
	<div class="tern-timepicker-panel" bind:this={panel}>
		{#each columns as c, col (c.id)}
			{const focusAt = $derived(Math.max(0, c.opts.findIndex((o) => o.selected) >= 0 ? c.opts.findIndex((o) => o.selected) : c.opts.findIndex((o) => !o.disabled)))}
			<ul class="column {c.id}" role="listbox" aria-label={c.label} id="tern-timepicker-{uid}-{c.id}">
				{#each c.opts as o, i (o.key)}
					<li
						role="option"
						class={['option', { selected: o.selected }]}
						aria-selected={o.selected}
						aria-disabled={o.disabled || undefined}
						tabindex={i === focusAt ? 0 : -1}
						onclick={() => {
							choose(o);
							if (c.id !== 'hours' && !o.disabled) close();
						}}
						onkeydown={(e) => onkeydown(e, col, i)}
					>
						{o.text}
					</li>
				{/each}
			</ul>
		{/each}
	</div>
</Popover>
{#if name}
	<input type="hidden" {name} value={value ?? ''} {@attach fromAction(announce, () => value)} />
{/if}

<style>
	.tern-timepicker {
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
	.tern-timepicker svg {
		flex: none;
		color: var(--tern-muted);
	}
	.tern-timepicker:hover:not(:disabled) {
		border-color: var(--tern-muted);
	}
	.tern-timepicker:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.tern-timepicker[aria-invalid='true'] {
		border-color: var(--tern-danger);
	}
	.tern-timepicker:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.placeholder {
		color: var(--tern-muted);
	}
	/* Closer to the popover's edge than its 1rem padding. */
	.tern-timepicker-panel {
		display: flex;
		gap: 0.25rem;
		margin: -0.5rem;
	}
	.column {
		display: flex;
		flex-direction: column;
		gap: 2px;
		width: 3.25rem;
		height: 13.5rem;
		margin: 0;
		padding: 0.125rem;
		overflow-y: auto;
		overscroll-behavior: contain;
		list-style: none;
		/* The columns scroll by wheel, touch and keys; a bar beside each
		   one only crowds the numbers. The fade shows there is more. */
		scrollbar-width: none;
		mask-image: linear-gradient(to bottom, transparent, #000 0.75rem, #000 calc(100% - 0.75rem), transparent);
	}
	.column::-webkit-scrollbar {
		display: none;
	}
	.column + .column {
		border-left: 1px solid var(--tern-border);
		padding-left: 0.375rem;
	}
	.column.period {
		width: auto;
		min-width: 3.25rem;
		mask-image: none;
	}
	.option {
		flex: none;
		padding: 0.375rem 0.5rem;
		font-size: 0.875rem;
		font-variant-numeric: tabular-nums;
		text-align: center;
		white-space: nowrap;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.option:hover:not([aria-disabled='true']):not(.selected) {
		background: var(--tern-surface-2);
	}
	.option.selected {
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
		font-weight: 600;
	}
	.option[aria-disabled='true'] {
		color: var(--tern-muted);
		opacity: 0.45;
		cursor: not-allowed;
	}
	.option:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
</style>
