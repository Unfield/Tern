<script lang="ts">
	import { uiLocale } from './dates.js';
	import { untrack } from 'svelte';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { tb } from '../runtime/i18n.svelte.js';
	import { cronErrorMessage, describeCron, nextRuns, parseCron } from './cron.js';
	import { getField } from './field.js';
	import Menu from './Menu.svelte';
	import type { MenuItem } from './menu.js';

	type Props = Omit<HTMLInputAttributes, 'value' | 'type' | 'onchange'> & {
		/** The expression, as jobs.ParseSchedule reads it; bind it. */
		value?: string;
		/** Posts the expression under this name. */
		name?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		/** The time zone the scheduler runs in (jobs.Options.Location): next runs are computed and shown in it. */
		timeZone?: string;
		/** Formats the next runs; the browser's by default. */
		locale?: string;
		/** Choices for the presets menu, each a label and an expression. An empty list hides the menu. */
		presets?: { label: string; value: string }[];
		/** How many next runs to show. */
		runs?: number;
		/** What "now" is for the next runs; the clock by default. */
		now?: Date | number;
		disabled?: boolean;
		class?: string;
		onchange?: (value: string) => void;
	};
	const field = getField();
	let {
		value = $bindable(field?.value ?? ''),
		name: nameProp,
		label,
		timeZone = 'UTC',
		locale,
		presets: presetsProp,
		runs: count = 3,
		now: nowProp,
		disabled = false,
		class: klass = '',
		onchange,
		...rest
	}: Props = $props();
	const name = $derived(nameProp ?? field?.name);
	const off = $derived(disabled || (field?.disabled ?? false));
	const uid = $props.id();
	const id = `tern-cron-${uid}`;

	const presets = $derived(
		presetsProp ?? [
			{ label: tb('tern.ui.cron.preset.every5'), value: '*/5 * * * *' },
			{ label: tb('tern.ui.cron.preset.hourly'), value: '0 * * * *' },
			{ label: tb('tern.ui.cron.preset.daily'), value: '0 0 * * *' },
			{ label: tb('tern.ui.cron.preset.weekdays'), value: '0 9 * * 1-5' },
			{ label: tb('tern.ui.cron.preset.monday'), value: '0 9 * * 1' },
			{ label: tb('tern.ui.cron.preset.monthly'), value: '0 0 1 * *' }
		]
	);
	const items = $derived<MenuItem[]>(presets.map((p) => ({ label: p.label, shortcut: p.value, onselect: () => set(p.value) })));

	let input = $state<HTMLInputElement>();
	// An error shows once the user has left the field, or for a value that came filled in.
	let touched = $state(untrack(() => !!value));

	const empty = $derived(!value || !value.trim());
	const parsed = $derived(empty ? null : parseCron(value));
	const error = $derived(parsed && !parsed.ok ? cronErrorMessage(parsed.error) : '');
	const showError = $derived(!!error && touched);
	const description = $derived(parsed?.ok ? describeCron(value, locale) : '');
	const next = $derived.by(() => {
		if (!parsed?.ok) return null;
		const from = nowProp === undefined ? Date.now() : new Date(nowProp).getTime();
		return nextRuns(parsed.schedule, from, count, timeZone);
	});
	const when = (d: Date) => {
		try {
			return new Intl.DateTimeFormat(uiLocale(locale), { weekday: 'short', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false, timeZone }).format(d);
		} catch {
			return d.toISOString().slice(0, 16).replace('T', ' ');
		}
	};

	$effect(() => {
		input?.setCustomValidity(error);
	});

	function set(v: string) {
		value = v;
		touched = true;
		onchange?.(v);
	}

	const describedBy = $derived([field?.describedBy, showError ? `${id}-error` : description ? `${id}-description` : ''].filter(Boolean).join(' ') || undefined);
</script>

<div class="tern-cron {klass}">
	<div class="row">
		<input
			bind:this={input}
			bind:value
			{...rest}
			class="input"
			type="text"
			id={field?.id ?? rest.id}
			{name}
			aria-label={field ? undefined : label}
			aria-describedby={describedBy}
			aria-invalid={field?.invalid || showError || undefined}
			required={field?.required || rest.required}
			disabled={off}
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			onchange={() => onchange?.(value)}
			onblur={() => (touched = touched || !empty)}
		/>
		{#if presets.length && !off}
			<Menu {items} align="end" class="presets">{tb('tern.ui.cron.presets')}</Menu>
		{/if}
	</div>
	{#if showError}
		<p class="error" id="{id}-error" role="alert">{error}</p>
	{:else if description}
		<p class="description" id="{id}-description">{description}</p>
		{#if next && next.length}
			<div class="next">
				<span class="caption" id="{id}-next">{tb('tern.ui.cron.next', { zone: timeZone })}</span>
				<ol aria-labelledby="{id}-next">
					{#each next as d (d.getTime())}<li><time datetime={d.toISOString()}>{when(d)}</time></li>{/each}
				</ol>
			</div>
		{:else if next}
			<p class="caption">{tb('tern.ui.cron.never')}</p>
		{/if}
	{/if}
</div>

<style>
	.tern-cron {
		display: grid;
		gap: 0.375rem;
		min-width: 0;
		font-size: 0.875rem;
	}
	.row {
		display: flex;
		gap: 0.5rem;
		min-width: 0;
	}
	.input {
		flex: 1;
		min-width: 0;
		box-sizing: border-box;
		height: var(--tern-control-height);
		padding: 0 0.75rem;
		font-family: var(--tern-font-mono);
		font-size: 0.875rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		box-shadow: inset 0 1px 1px oklch(0.24 0.02 240 / 0.04);
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.input::placeholder {
		color: var(--tern-muted);
		opacity: 0.8;
	}
	.input:hover:not(:disabled) {
		border-color: var(--tern-muted);
	}
	.input:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.input[aria-invalid='true'] {
		border-color: var(--tern-danger);
	}
	.input[aria-invalid='true']:focus-visible {
		/* The border is red already; a second red line marks focus. */
		box-shadow:
			0 0 0 1px var(--tern-danger),
			0 0 0 4px color-mix(in oklch, var(--tern-danger) 25%, transparent);
	}
	.input:disabled {
		opacity: 0.6;
		cursor: not-allowed;
		background: var(--tern-surface-2);
	}
	.tern-cron :global(.presets) {
		flex: none;
	}
	p {
		margin: 0;
	}
	.description {
		font-weight: 550;
		color: var(--tern-fg);
	}
	.error {
		font-size: 0.8125rem;
		font-weight: 500;
		color: var(--tern-danger);
	}
	.next {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.75rem;
		align-items: baseline;
	}
	.caption {
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	ol {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.75rem;
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
		color: var(--tern-fg);
	}
	@media (pointer: coarse) {
		.input {
			font-size: max(16px, 1rem);
		}
	}
</style>
