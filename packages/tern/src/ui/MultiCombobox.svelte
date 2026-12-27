<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import type { Snippet } from 'svelte';
	import { sizeClass, type ControlSize } from './size.js';
	import { announce } from './announce.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import { getField } from './field.js';
	import { dropdown } from './floating.js';
	import { presence } from './presence.svelte.js';
	import { debounced, filterOptions, grouped, step, type Option } from './options.js';
	import Avatar from './Avatar.svelte';
	import Spinner from './Spinner.svelte';

	type Props = {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		/** The options. With onsearch, the options for the current query. Chosen ones are left out of the list. */
		options: Option[];
		/** The chosen values, in the order they were picked; bind it. */
		value?: string[];
		/** The chosen options, for labels of values that aren't in options, such as an initial value. */
		selected?: Option[];
		/** A label for a chosen value that isn't in options or selected. */
		labelOf?: (value: string) => string | undefined;
		placeholder?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		/** The text input's id, outside a Field, such as for a Sheet's initialFocus. */
		id?: string;
		/** Posts each value under this name, which Go reads as []string. */
		name?: string;
		/** Shown when nothing matches. */
		empty?: string;
		/** The most values it takes; then it offers no more options and says so. */
		max?: number;
		/** Searches elsewhere, such as an endpoint, instead of filtering options. Set options from it. */
		onsearch?: (query: string) => void | Promise<unknown>;
		/** Milliseconds to wait after typing before onsearch. */
		debounce?: number;
		/** The list in the page's flow under the field, always shown and as tall as there is room, instead of a popover: for a Sheet on a phone. */
		inline?: boolean;
		/** Drawn before an option's label in the list, instead of its avatar. */
		leading?: Snippet<[Option]>;
		disabled?: boolean;
		class?: string;
		onchange?: (value: string[], selected: Option[]) => void;
	};
	const field = getField();
	let {
		options,
		value = $bindable(field?.value ? field.value.split(',') : []),
		selected: initial = [],
		labelOf,
		placeholder,
		label,
		id: idProp,
		name: nameProp,
		empty: emptyProp,
		max,
		onsearch,
		debounce = 200,
		inline = false,
		leading,
		disabled = false,
		size,
		class: klass = '',
		onchange
	}: Props = $props();
	const empty = $derived(emptyProp ?? tb('tern.ui.combobox.empty'));
	const name = $derived(nameProp ?? field?.name);
	const off = $derived(disabled || (field?.disabled ?? false));
	const full = $derived(max !== undefined && value.length >= max);

	const uid = $props.id();
	const id = `tern-multicombobox-${uid}`;
	let box = $state<HTMLDivElement>();
	let input = $state<HTMLInputElement>();
	let list = $state<HTMLDivElement>();
	let chips = $state<HTMLUListElement>();
	let popped = $state(false);
	const open = $derived(inline ? !off : popped);
	// The popped list stays shown for its exit after it closes.
	const present = presence(() => open, () => (inline ? undefined : list));
	let query = $state('');
	let active = $state<string | null>(null);
	let searching = $state(false);
	let message = $state('');
	const searcher = debounced(
		(q) => onsearch?.(q),
		() => debounce,
		(b) => (searching = b)
	);
	$effect(() => () => searcher.cancel());

	// Every option the user has picked or seen, so a chip keeps its label
	// after a new search drops its option. Plain, not state: the chips read
	// it when value changes, and a pick puts the option here first. The
	// app's selected comes before it.
	const known = new Map<string, Option>();
	$effect.pre(() => {
		for (const o of options) known.set(o.value, o);
	});
	function optionOf(v: string): Option {
		return initial.find((o) => o.value === v) ?? known.get(v) ?? options.find((o) => o.value === v) ?? { value: v, label: labelOf?.(v) ?? v };
	}
	const chosen = $derived(value.map(optionOf));

	const shown = $derived(full ? [] : (onsearch ? options : filterOptions(options, query)).filter((o) => !value.includes(o.value)));
	const enabled = $derived(shown.filter((o) => !o.disabled));
	const activeIndex = $derived(shown.findIndex((o) => o.value === active));

	function show() {
		if (off) return;
		popped = true;
		active = enabled[0]?.value ?? null;
		// Nothing to offer yet: ask, such as for suggestions for an empty query.
		if (onsearch && options.length === 0 && !searching) searcher.search(query);
	}
	function hide() {
		popped = false;
	}

	function set(next: string[], said: string) {
		value = next;
		message = said;
		onchange?.(next, next.map(optionOf));
	}

	function add(o: Option) {
		if (o.disabled || full || value.includes(o.value)) return;
		known.set(o.value, o);
		const next = [...value, o.value];
		let said = tb('tern.ui.tags.added', { value: o.label });
		if (max !== undefined && next.length >= max) said += ` ${tb('tern.ui.multiCombobox.max', { max })}`;
		set(next, said);
		// Ready for the next pick.
		if (query) {
			query = '';
			if (onsearch) searcher.search('');
		}
		input?.focus();
	}

	function remove(v: string) {
		const o = optionOf(v);
		set(
			value.filter((x) => x !== v),
			tb('tern.ui.tags.removed', { value: o.label })
		);
		input?.focus();
	}

	function move(by: number | 'first' | 'last') {
		if (!open) return show();
		if (enabled.length === 0) return;
		const next = step(
			enabled.length,
			enabled.findIndex((o) => o.value === active),
			by
		);
		active = enabled[next]!.value;
		document.getElementById(`${id}-opt-${shown.indexOf(enabled[next]!)}`)?.scrollIntoView?.({ block: 'nearest' });
	}

	$effect(() => {
		// Keep the active option valid as the list changes.
		if (open && !enabled.some((o) => o.value === active)) active = enabled[0]?.value ?? null;
	});

	function chipButton(i: number): HTMLButtonElement | null {
		return chips?.querySelectorAll<HTMLButtonElement>('li > button')[i] ?? null;
	}
	function focusChip(i: number) {
		const b = chipButton(Math.max(0, Math.min(value.length - 1, i)));
		if (!b) return;
		hide();
		b.focus();
	}

	function oninput() {
		query = input!.value;
		if (!inline) popped = true;
		if (onsearch) searcher.search(query);
	}

	function onkeydown(e: KeyboardEvent) {
		const blank = input?.value === '';
		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				return e.altKey ? show() : move(1);
			case 'ArrowUp':
				e.preventDefault();
				return move(-1);
			case 'PageDown':
				e.preventDefault();
				return move(10);
			case 'PageUp':
				e.preventDefault();
				return move(-10);
			case 'Enter': {
				if (!open) return;
				const o = enabled.find((x) => x.value === active);
				if (o) {
					e.preventDefault();
					add(o);
				}
				return;
			}
			case 'Escape':
				if (popped) {
					e.preventDefault();
					e.stopPropagation();
					hide();
				} else if (query) {
					// Inside a Sheet, the first Escape clears the text and the next closes it.
					e.preventDefault();
					e.stopPropagation();
					query = '';
					if (onsearch) searcher.search('');
				}
				return;
			case 'Backspace':
			case 'ArrowLeft':
				// From an empty field, the first Backspace or Left arrow goes to the last chip; a second Backspace removes it.
				if (blank && value.length > 0 && !e.altKey && !e.ctrlKey && !e.metaKey && !e.shiftKey) {
					e.preventDefault();
					focusChip(value.length - 1);
				}
				return;
			case 'Tab':
				return hide();
		}
	}

	function onchipkeydown(e: KeyboardEvent, i: number) {
		switch (e.key) {
			case 'Backspace':
			case 'Delete':
				e.preventDefault();
				return remove(value[i]!);
			case 'ArrowLeft':
				e.preventDefault();
				return focusChip(i - 1);
			case 'ArrowRight':
				e.preventDefault();
				return i + 1 < value.length ? focusChip(i + 1) : input?.focus();
			case 'Home':
				e.preventDefault();
				return focusChip(0);
			case 'End':
			case 'Escape':
				e.preventDefault();
				return input?.focus();
			default:
				// Typing on a chip types into the field.
				if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) input?.focus();
		}
	}

	$effect(() => {
		if (inline || !present.shown || !list || !box) return;
		return dropdown(list, box, hide);
	});
</script>

<div class={['tern-multicombobox', sizeClass(size), klass, { inline, 'tern-fill': inline }]}>
	<div
		bind:this={box}
		class={['box', { disabled: off, invalid: field?.invalid }]}
		role="presentation"
		{@attach fromAction(announce, () => value)}
		onpointerdown={(e) => {
			if (off || e.target !== e.currentTarget) return;
			e.preventDefault();
			input?.focus();
			if (!popped) show();
		}}
	>
		{#if chosen.length}
			<ul bind:this={chips} aria-label={tb('tern.ui.multiCombobox.chosen')}>
				{#each chosen as o, i (o.value)}
					<li>
						{#if o.avatar !== undefined}<span class="chip-avatar" aria-hidden="true"><Avatar name={o.label} src={o.avatar} size="1.25rem" /></span>{/if}
						<span class="chip-label">{o.label}</span>
						{#if !off}
							<button type="button" tabindex="-1" aria-label={tb('tern.ui.tags.remove', { value: o.label })} onclick={() => remove(o.value)} onkeydown={(e) => onchipkeydown(e, i)}>
								<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4.5 4.5l7 7m0-7l-7 7" /></svg>
							</button>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
		<input
			bind:this={input}
			class="input"
			type="text"
			role="combobox"
			id={field?.id ?? idProp ?? id}
			value={query}
			placeholder={value.length ? undefined : placeholder}
			aria-label={field ? undefined : label}
			aria-describedby={field?.describedBy}
			aria-invalid={field?.invalid || undefined}
			aria-required={field?.required || undefined}
			aria-expanded={open}
			aria-controls="{id}-list"
			aria-autocomplete="list"
			aria-activedescendant={open && activeIndex >= 0 ? `${id}-opt-${activeIndex}` : undefined}
			autocomplete="off"
			spellcheck="false"
			enterkeyhint="enter"
			readonly={full}
			disabled={off}
			{oninput}
			{onkeydown}
			onclick={() => !inline && (popped ? hide() : show())}
		/>
		{#if searching}<span class="icon" aria-hidden="true"><Spinner size="0.875rem" label="Searching" /></span>{/if}
		{#if name}
			{#each value as v (v)}<input type="hidden" {name} value={v} />{/each}
		{/if}
	</div>
	<div bind:this={list} id="{id}-list" class={['list', { 'tern-float': !inline, open: present.shown }]} role="listbox" aria-label={label} aria-labelledby={field?.labelId} aria-multiselectable="true" popover={inline ? undefined : 'manual'}>
		{#if present.shown}
			{#if full}
				<div class="empty" role="status">{tb('tern.ui.multiCombobox.max', { max })}</div>
			{:else}
				{#each grouped(shown) as g, gi (gi)}
					{#snippet items()}
						{#each g.options as o (o.value)}
							{const i = $derived(shown.indexOf(o))}
							<!-- svelte-ignore a11y_click_events_have_key_events -->
							<div
								id="{id}-opt-{i}"
								class={['option', { active: o.value === active }]}
								role="option"
								tabindex="-1"
								aria-selected="false"
								aria-disabled={o.disabled || undefined}
								onpointerdown={(e) => e.preventDefault()}
								onpointermove={() => !o.disabled && (active = o.value)}
								onclick={() => add(o)}
							>
								{#if leading}
									<span class="leading" aria-hidden="true">{@render leading(o)}</span>
								{:else if o.avatar !== undefined}
									<span class="leading" aria-hidden="true"><Avatar name={o.label} src={o.avatar} size="2rem" /></span>
								{/if}
								<span class="text">
									<span class="label">{o.label}</span>
									{#if o.description}<span class="description">{o.description}</span>{/if}
								</span>
							</div>
						{/each}
					{/snippet}
					{#if g.group}
						<div role="group" aria-labelledby="{id}-group-{gi}">
							<div class="heading" id="{id}-group-{gi}" role="presentation">{g.group}</div>
							{@render items()}
						</div>
					{:else}
						{@render items()}
					{/if}
				{:else}
					<div class="empty" role="status">{searching ? tb('tern.ui.combobox.searching') : empty}</div>
				{/each}
			{/if}
		{/if}
	</div>
	<span class="tern-sr-only" role="status">{message}</span>
</div>

<style>
	.tern-multicombobox {
		position: relative;
	}
	/* The field: chips, then the text input, wrapping onto more lines. TagsInput's look. */
	.box {
		position: relative;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.3rem;
		min-height: var(--tern-control-height);
		box-sizing: border-box;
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
	.box:hover:not(.disabled) {
		border-color: var(--tern-muted);
	}
	.box:focus-within {
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.invalid {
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
		min-width: 0;
		box-sizing: border-box;
		height: calc(var(--tern-control-height) * 2 / 3);
		padding: 0 0.15rem 0 0.5rem;
		border-radius: 999px;
		background: var(--tern-accent-soft);
		color: var(--tern-fg);
		font-size: 0.8125rem;
		font-weight: 550;
	}
	li:has(.chip-avatar) {
		padding-left: 0.15rem;
	}
	.chip-avatar {
		display: inline-flex;
		margin-right: 0.15rem;
	}
	.chip-avatar :global(.tern-avatar) {
		background: var(--tern-surface);
	}
	.chip-label {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	li button {
		display: grid;
		place-items: center;
		flex: none;
		width: 1.25rem;
		height: 1.25rem;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--tern-muted);
		cursor: pointer;
	}
	/* The chip whose remove button has focus, as Backspace or the arrow
	   keys reached it: ringed as a whole, its button filled. */
	li:has(button:focus) {
		box-shadow: 0 0 0 2px var(--tern-ring);
	}
	li button:focus {
		outline: none;
		background: color-mix(in oklch, var(--tern-fg) 14%, transparent);
		color: var(--tern-fg);
	}
	li button:hover {
		background: color-mix(in oklch, var(--tern-fg) 12%, transparent);
		color: var(--tern-fg);
	}
	li svg {
		width: 0.75rem;
		height: 0.75rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
	}
	.input {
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
	.input::placeholder {
		color: var(--tern-muted);
		opacity: 0.8;
	}
	.input:focus {
		outline: none;
	}
	.input:disabled {
		cursor: not-allowed;
	}
	.icon {
		display: inline-flex;
		color: var(--tern-muted);
		pointer-events: none;
	}
	.list {
		max-height: 18rem;
		overflow: auto;
		padding: 0.3rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow-lg);
		font-size: 0.875rem;
	}
	.list:not(.open) {
		display: none;
	}
	.option {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.4rem 0.6rem;
		border-radius: calc(var(--tern-radius-sm) - 2px);
		cursor: pointer;
	}
	.option.active {
		background: var(--tern-accent-soft);
	}
	.option[aria-disabled='true'] {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.leading {
		display: inline-flex;
		flex: none;
	}
	.text {
		display: grid;
		min-width: 0;
	}
	.label,
	.description {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.description {
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.heading {
		padding: 0.45rem 0.6rem 0.25rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	.empty {
		padding: 0.75rem;
		text-align: center;
		color: var(--tern-muted);
	}
	/* In the flow: the list under the field, as tall as its container lets
	   it be, scrolling inside. The field stays in view when the container
	   scrolls instead, as a bottom Sheet's panel does. */
	.inline {
		display: flex;
		flex-direction: column;
		flex: 1 1 auto;
		min-height: 0;
		gap: 0.5rem;
	}
	.inline .box {
		position: sticky;
		top: 0;
		z-index: 1;
		flex: none;
	}
	.inline .list {
		flex: 1 1 auto;
		min-height: 0;
		max-height: none;
		padding: 0;
		background: transparent;
		border: 0;
		border-radius: 0;
		box-shadow: none;
	}
	.inline .option {
		padding: 0.55rem 0.5rem;
	}
	/* iOS zooms into a field under 16px on focus, and stays zoomed. */
	@media (pointer: coarse) {
		.input {
			font-size: max(16px, 1rem);
		}
	}
</style>
