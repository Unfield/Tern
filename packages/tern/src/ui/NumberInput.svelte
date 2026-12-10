<script lang="ts">
	import { sizeClass, type ControlSize } from './size.js';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { tb } from '../runtime/i18n.svelte.js';
	import { getField } from './field.js';

	type Props = Omit<HTMLInputAttributes, 'type' | 'value' | 'size'> & {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		value?: number | null;
		min?: number;
		max?: number;
		step?: number;
		/** A unit shown after the number, such as MB. Put it in the label too, for screen readers. */
		unit?: string;
	};
	const field = getField();
	const initial = field?.value !== undefined && field.value !== '' ? Number(field.value) : null;
	let { value = $bindable(initial), min, max, step = 1, unit, size, class: klass = '', disabled, ...rest }: Props = $props();
	let input = $state<HTMLInputElement>();
	const off = $derived(disabled ?? field?.disabled ?? false);

	let repeat: ReturnType<typeof setTimeout> | undefined;
	function nudge(up: boolean) {
		if (!input || off) return;
		if (input.value === '') input.value = String(min !== undefined && min > 0 ? min : 0);
		else if (up) input.stepUp();
		else input.stepDown();
		input.dispatchEvent(new Event('input', { bubbles: true }));
		input.dispatchEvent(new Event('change', { bubbles: true }));
	}
	// Holding a button keeps stepping, faster after a moment.
	function hold(up: boolean, e: PointerEvent) {
		if (e.button !== 0) return;
		e.preventDefault();
		input?.focus();
		nudge(up);
		let delay = 400;
		const again = () => {
			nudge(up);
			delay = Math.max(40, delay * 0.8);
			repeat = setTimeout(again, delay);
		};
		repeat = setTimeout(again, delay);
	}
	const stop = () => clearTimeout(repeat);
	$effect(() => stop);

	const atMin = $derived(value !== null && value !== undefined && min !== undefined && value <= min);
	const atMax = $derived(value !== null && value !== undefined && max !== undefined && value >= max);
</script>

<div class="tern-number {sizeClass(size)} {klass}" class:disabled={off}>
	<button type="button" tabindex="-1" aria-label={tb('tern.ui.number.decrease')} disabled={off || atMin} onpointerdown={(e) => hold(false, e)} onpointerup={stop} onpointerleave={stop} onpointercancel={stop}>
		<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4 8h8" /></svg>
	</button>
	<input
		bind:this={input}
		type="number"
		inputmode={step % 1 === 0 ? 'numeric' : 'decimal'}
		id={field?.id}
		aria-describedby={field?.describedBy}
		aria-invalid={field?.invalid || undefined}
		required={field?.required}
		name={field?.name}
		{min}
		{max}
		{step}
		disabled={off}
		{...rest}
		bind:value
	/>
	{#if unit}<span class="unit" aria-hidden="true">{unit}</span>{/if}
	<button type="button" tabindex="-1" aria-label={tb('tern.ui.number.increase')} disabled={off || atMax} onpointerdown={(e) => hold(true, e)} onpointerup={stop} onpointerleave={stop} onpointercancel={stop}>
		<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4 8h8M8 4v8" /></svg>
	</button>
</div>

<style>
	.tern-number {
		display: flex;
		align-items: stretch;
		height: var(--tern-control-height);
		box-sizing: border-box;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		box-shadow: inset 0 1px 1px oklch(0.24 0.02 240 / 0.04);
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.tern-number:hover:not(.disabled) {
		border-color: var(--tern-muted);
	}
	.tern-number:focus-within {
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.tern-number:has(input[aria-invalid='true']) {
		border-color: var(--tern-danger);
	}
	.disabled {
		opacity: 0.6;
		background: var(--tern-surface-2);
	}
	input {
		flex: 1;
		min-width: 0;
		width: 100%;
		padding: 0 0.25rem;
		border: 0;
		background: transparent;
		color: var(--tern-fg);
		font: inherit;
		font-size: var(--tern-control-font);
		font-variant-numeric: tabular-nums;
		text-align: center;
		appearance: textfield;
		-moz-appearance: textfield;
	}
	input::-webkit-outer-spin-button,
	input::-webkit-inner-spin-button {
		-webkit-appearance: none;
		margin: 0;
	}
	input:focus {
		outline: none;
	}
	.unit {
		align-self: center;
		padding-right: 0.25rem;
		color: var(--tern-muted);
		font-size: 0.8125rem;
	}
	button {
		flex: none;
		display: grid;
		place-items: center;
		width: calc(var(--tern-control-height) - 0.25rem);
		border: 0;
		background: transparent;
		color: var(--tern-muted);
		cursor: pointer;
		touch-action: manipulation;
	}
	button:first-child {
		border-right: 1px solid var(--tern-border);
		border-radius: var(--tern-radius-sm) 0 0 var(--tern-radius-sm);
	}
	button:last-child {
		border-left: 1px solid var(--tern-border);
		border-radius: 0 var(--tern-radius-sm) var(--tern-radius-sm) 0;
	}
	button:hover:not(:disabled) {
		background: var(--tern-surface-2);
		color: var(--tern-fg);
	}
	button:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}
	svg {
		width: 0.875rem;
		height: 0.875rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
	}
	@media (pointer: coarse) {
		input {
			font-size: max(16px, 1rem);
		}
		button {
			width: 2.5rem;
		}
	}
</style>
