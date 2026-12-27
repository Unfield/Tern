<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { sizeClass, type ControlSize } from './size.js';
	import { announce } from './announce.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import { getField } from './field.js';

	type Props = {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		/** The values; bind it. */
		value?: string[];
		/** Posts every value under this name, which Go reads as []string. */
		name?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		placeholder?: string;
		/** The most values it takes. */
		max?: number;
		/** Turns typed text into a value, or returns null to refuse it. Trims it by default. */
		normalize?: (text: string) => string | null;
		/** Characters that end a value as they're typed or pasted, besides Enter. */
		separators?: string;
		disabled?: boolean;
		class?: string;
		onchange?: (value: string[]) => void;
	};
	const field = getField();
	let {
		value = $bindable(field?.value ? field.value.split(',') : []),
		name: nameProp,
		label,
		placeholder,
		max,
		normalize = (t) => t.trim() || null,
		separators = ',',
		disabled = false,
		size,
		class: klass = '',
		onchange
	}: Props = $props();
	const name = $derived(nameProp ?? field?.name);
	const off = $derived(disabled || (field?.disabled ?? false));
	const full = $derived(max !== undefined && value.length >= max);

	let input = $state<HTMLInputElement>();
	let text = $state('');
	let message = $state('');
	let refused = $state(false);

	function set(next: string[], said: string) {
		value = next;
		message = said;
		onchange?.(next);
	}

	/** Adds each piece of text; returns whether all of it was taken. */
	function add(raw: string): boolean {
		const pieces = splitText(raw);
		const next = [...value];
		let ok = true;
		for (const p of pieces) {
			const v = normalize(p);
			if (v === null) continue;
			if (next.includes(v) || (max !== undefined && next.length >= max)) {
				ok = false;
				continue;
			}
			next.push(v);
		}
		if (next.length !== value.length) set(next, tb('tern.ui.tags.added', { value: next.slice(value.length).join(', ') }));
		refused = !ok;
		return ok;
	}

	function splitText(raw: string): string[] {
		let parts = [raw];
		for (const s of separators + '\n') parts = parts.flatMap((p) => p.split(s));
		return parts;
	}

	function remove(i: number) {
		const v = value[i];
		set(
			value.filter((_, k) => k !== i),
			tb('tern.ui.tags.removed', { value: v })
		);
		input?.focus();
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' || (separators.includes(e.key) && e.key.length === 1)) {
			if (text.trim()) {
				e.preventDefault();
				if (add(text)) text = '';
			} else if (e.key !== 'Enter') e.preventDefault();
		} else if (e.key === 'Backspace' && text === '' && value.length > 0 && input?.selectionStart === 0) {
			e.preventDefault();
			const last = value[value.length - 1]!;
			set(value.slice(0, -1), tb('tern.ui.tags.removed', { value: last }));
			text = last;
		}
	}

	function onpaste(e: ClipboardEvent) {
		const t = e.clipboardData?.getData('text') ?? '';
		if (!splitText(t).some((p, i) => i > 0)) return;
		e.preventDefault();
		add(text + t);
		text = '';
	}

	// Leaving the field keeps what was typed as a value, as people expect from a form.
	function onblur() {
		if (text.trim() && add(text)) text = '';
	}
</script>

<div
	class={['tern-tags', sizeClass(size), klass, { disabled: off, invalid: field?.invalid }]}
	role="presentation"
	{@attach fromAction(announce, () => value)}
	onpointerdown={(e) => {
		if (e.target === e.currentTarget) {
			e.preventDefault();
			input?.focus();
		}
	}}
>
	{#if value.length}
		<ul aria-label={label ?? tb('tern.ui.tags.list')}>
			{#each value as v, i (v)}
				<li>
					<span>{v}</span>
					{#if !off}
						<button type="button" aria-label={tb('tern.ui.tags.remove', { value: v })} onclick={() => remove(i)}>
							<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4.5 4.5l7 7m0-7l-7 7" /></svg>
						</button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
	<input
		bind:this={input}
		bind:value={text}
		id={field?.id}
		aria-label={field ? undefined : label}
		aria-describedby={field?.describedBy}
		aria-invalid={field?.invalid || refused || undefined}
		placeholder={full ? undefined : placeholder}
		disabled={off}
		readonly={full}
		enterkeyhint="enter"
		autocomplete="off"
		{onkeydown}
		{onpaste}
		{onblur}
		oninput={() => {
			refused = false;
			// Typing a separator on a phone keyboard, or a fill, sends no keydown.
			const parts = splitText(text);
			if (parts.length > 1) {
				const rest = parts.pop() ?? '';
				add(parts.join(separators[0] ?? ','));
				text = rest;
			}
		}}
	/>
	{#if name}
		{#each value as v (v)}<input type="hidden" {name} value={v} />{/each}
	{/if}
</div>
<span class="tern-sr-only" role="status">{message}</span>

<style>
	.tern-tags {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.3rem;
		min-height: var(--tern-control-height);
		box-sizing: border-box;
		/* One line of tags is as tall as an Input of the same size. */
		padding: calc(var(--tern-control-height) / 6 - 1px) 0.4rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		box-shadow: inset 0 1px 1px oklch(0.24 0.02 240 / 0.04);
		cursor: text;
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.tern-tags:hover:not(.disabled) {
		border-color: var(--tern-muted);
	}
	.tern-tags:focus-within {
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.invalid,
	.tern-tags:has(input[aria-invalid='true']) {
		border-color: var(--tern-danger);
	}
	.disabled {
		opacity: 0.6;
		background: var(--tern-surface-2);
		cursor: not-allowed;
	}
	ul {
		display: contents;
		list-style: none;
	}
	li {
		display: inline-flex;
		align-items: center;
		gap: 0.15rem;
		max-width: 100%;
		height: calc(var(--tern-control-height) * 2 / 3);
		padding: 0 0.15rem 0 0.5rem;
		border-radius: 999px;
		background: var(--tern-accent-soft);
		color: var(--tern-fg);
		font-size: 0.8125rem;
		font-weight: 550;
	}
	li span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	li button {
		display: grid;
		place-items: center;
		width: 1.25rem;
		height: 1.25rem;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--tern-muted);
		cursor: pointer;
	}
	li button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	li button:hover {
		background: color-mix(in oklch, var(--tern-fg) 12%, transparent);
		color: var(--tern-fg);
	}
	svg {
		width: 0.75rem;
		height: 0.75rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
	}
	input:not([type='hidden']) {
		flex: 1;
		min-width: 6rem;
		height: calc(var(--tern-control-height) * 2 / 3);
		padding: 0 0.3rem;
		border: 0;
		background: transparent;
		color: var(--tern-fg);
		font: inherit;
		font-size: var(--tern-control-font);
	}
	input::placeholder {
		color: var(--tern-muted);
		opacity: 0.8;
	}
	input:focus {
		outline: none;
	}
	@media (pointer: coarse) {
		input:not([type='hidden']) {
			font-size: max(16px, 1rem);
		}
	}
</style>
