<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { indexCommands, searchCommands } from './command.js';
	import { trapTab } from './floating.js';
	import { hotkey as listen } from './hotkey.js';

	export type CommandItem = {
		label: string;
		onselect: () => void;
		/** Muted text after the label, such as "Shop · production". It is searched too, and shortened before the label is. */
		hint?: string;
		/** Shown before the label. Decorative: the label names the command. */
		icon?: Snippet;
		/** Groups commands under this heading. */
		group?: string;
		/** Other words that find it, such as ["preferences"] for Settings. */
		keywords?: string[];
		/** A shortcut to show, such as "⌘S". */
		shortcut?: string;
		disabled?: boolean;
		/** Leaves it out until something is typed, for long lists. */
		searchOnly?: boolean;
	};

	type Props = {
		items: CommandItem[];
		/** Names the palette for screen readers, such as "Commands". */
		label?: string;
		placeholder?: string;
		empty?: string;
		/** Shows at most this many matches, the best ones, and says how many more there are. */
		limit?: number;
		/** Show it as a modal palette, opened with open or the hotkey. */
		dialog?: boolean;
		/** Whether the palette is open, with dialog; bind it. */
		open?: boolean;
		/** With dialog: the key that toggles it with ⌘ or Ctrl, such as "k". */
		hotkey?: string;
		class?: string;
	};
	let { items, label: labelProp, placeholder: placeholderProp, empty: emptyProp, limit, dialog = false, open = $bindable(false), hotkey, class: klass = '' }: Props = $props();
	const empty = $derived(emptyProp ?? tb('tern.ui.command.empty'));
	const placeholder = $derived(placeholderProp ?? tb('tern.ui.command.placeholder'));
	const label = $derived(labelProp ?? tb('tern.ui.command.label'));
	// "+" would read as a separator in a combo.
	const key = $derived(hotkey === '+' ? 'plus' : hotkey);

	const uid = $props.id();
	const id = `tern-command-${uid}`;
	let query = $state('');
	let active = $state(0);
	let input = $state<HTMLInputElement>();
	let modal = $state<HTMLDialogElement>();
	let list = $state<HTMLElement>();

	const index = $derived(indexCommands(items));
	const found = $derived(searchCommands(index, query, limit));
	const shown = $derived(found.items);
	const more = $derived(found.total - shown.length);
	const groups = $derived.by(() => {
		const out: { group?: string; entries: { it: CommandItem; i: number }[] }[] = [];
		shown.forEach((it, i) => {
			const g = out.find((x) => x.group === it.group);
			if (g) g.entries.push({ it, i });
			else out.push({ group: it.group, entries: [{ it, i }] });
		});
		return out;
	});
	// The order on screen, which grouping may change.
	const order = $derived(groups.flatMap((g) => g.entries.map((e) => e.i)).filter((i) => !shown[i]!.disabled));

	$effect(() => {
		void query;
		active = order[0] ?? -1;
	});
	// The best match is at the top: show it, wherever the last list was scrolled to.
	$effect(() => {
		void query;
		list?.scrollTo?.({ top: 0 });
	});

	function run(i: number) {
		const it = shown[i];
		if (!it || it.disabled) return;
		if (dialog) open = false;
		query = '';
		it.onselect();
	}

	function onkeydown(e: KeyboardEvent) {
		const pos = order.indexOf(active);
		const go = (p: number) => {
			e.preventDefault();
			if (!order.length) return;
			active = order[(p + order.length) % order.length]!;
			document.getElementById(`${id}-item-${active}`)?.scrollIntoView?.({ block: 'nearest' });
		};
		if (e.key === 'ArrowDown') go(pos + 1);
		else if (e.key === 'ArrowUp') go(pos - 1);
		else if (e.key === 'Home' && e.ctrlKey) go(0);
		else if (e.key === 'End' && e.ctrlKey) go(order.length - 1);
		else if (e.key === 'Enter') {
			e.preventDefault();
			run(active);
		}
	}

	// The hotkey toggles the palette from anywhere on the page.
	// Both ⌘ and Ctrl, on every platform, as before hotkey() existed.
	$effect(() => {
		if (!dialog || !key) return;
		const toggle = () => (open = !open);
		const stops = [listen(`meta+${key}`, toggle, { repeat: true }), listen(`ctrl+${key}`, toggle, { repeat: true })];
		return () => stops.forEach((stop) => stop());
	});

	$effect(() => {
		if (!dialog || !modal) return;
		if (open && !modal.open) {
			modal.showModal();
			input?.focus();
		} else if (!open && modal.open) modal.close();
	});
</script>

{#snippet palette()}
	<div class={['tern-command', klass, { 'in-dialog': dialog }]}>
		<div class="search">
			<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><circle cx="7" cy="7" r="4.5" /><path d="M10.5 10.5L14 14" /></svg>
			<input
				bind:this={input}
				bind:value={query}
				type="text"
				role="combobox"
				aria-label={label}
				aria-expanded="true"
				aria-controls="{id}-list"
				aria-autocomplete="list"
				aria-activedescendant={active >= 0 ? `${id}-item-${active}` : undefined}
				autocomplete="off"
				spellcheck="false"
				{placeholder}
				{onkeydown}
			/>
		</div>
		<div bind:this={list} class="list" id="{id}-list" role="listbox" aria-label={label}>
			{#each groups as g, gi (gi)}
				{#snippet entries()}
					{#each g.entries as { it, i } (i)}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<div
							id="{id}-item-{i}"
							class={['item', { active: i === active }]}
							role="option"
							tabindex="-1"
							aria-selected={i === active}
							aria-disabled={it.disabled || undefined}
							onpointerdown={(e) => e.preventDefault()}
							onpointermove={() => !it.disabled && (active = i)}
							onclick={() => run(i)}
						>
							{#if it.icon}<span class="icon" aria-hidden="true">{@render it.icon()}</span>{/if}
							<span class="label">{it.label}</span>
							{#if it.hint}<span class="hint">{it.hint}</span>{/if}
							{#if it.shortcut}<kbd>{it.shortcut}</kbd>{/if}
						</div>
					{/each}
				{/snippet}
				{#if g.group}
					<div role="group" aria-labelledby="{id}-group-{gi}">
						<div class="heading" id="{id}-group-{gi}" role="presentation">{g.group}</div>
						{@render entries()}
					</div>
				{:else}
					{@render entries()}
				{/if}
			{/each}
			{#if shown.length === 0 && (query.trim() || !items.length)}<div class="empty" role="status">{empty}</div>{/if}
		</div>
		{#if more > 0}<div class="more" role="status">{tb('tern.ui.command.more', { n: more })}</div>{/if}
	</div>
{/snippet}

{#if dialog}
	<dialog
		bind:this={modal}
		class="tern-command-dialog"
		aria-label={label}
		oncancel={(e) => {
			// Escape. Its close event comes a moment later, and the hotkey in between has to open it again.
			if (e.target === modal && !e.defaultPrevented) open = false;
		}}
		onclose={() => {
			query = '';
			// The event comes a moment after it closed; the app may have opened it again meanwhile.
			if (!modal?.open) open = false;
		}}
		onclick={(e) => e.target === modal && (open = false)}
		onkeydown={(e) => modal && trapTab(modal, e)}
	>
		{#if open}{@render palette()}{/if}
	</dialog>
{:else}
	{@render palette()}
{/if}

<style>
	.tern-command {
		display: flex;
		flex-direction: column;
		overflow: hidden;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow);
		font-size: 0.875rem;
	}
	.in-dialog {
		box-shadow: var(--tern-shadow-lg);
		border-radius: calc(var(--tern-radius) + 4px);
	}
	.search {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0 0.85rem;
		border-bottom: 1px solid var(--tern-border);
		color: var(--tern-muted);
	}
	input {
		flex: 1;
		height: 2.75rem;
		font: inherit;
		color: var(--tern-fg);
		background: transparent;
		border: 0;
		outline: none;
	}
	input::placeholder {
		color: var(--tern-muted);
	}
	.search:has(input:focus-visible) {
		box-shadow: inset 0 -2px 0 var(--tern-accent);
	}
	.list {
		max-height: 20rem;
		overflow: auto;
		padding: 0.3rem;
		position: relative;
	}
	.item {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.5rem 0.65rem;
		border-radius: calc(var(--tern-radius-sm) - 2px);
		cursor: pointer;
	}
	.item.active {
		background: var(--tern-accent-soft);
	}
	.item[aria-disabled='true'] {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.icon {
		display: inline-flex;
		flex: none;
		color: var(--tern-muted);
	}
	.label {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	/* Gives way before the label does. */
	.hint {
		flex: 0 9999 auto;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--tern-muted);
	}
	kbd {
		flex: none;
		margin-inline-start: auto;
		font-family: var(--tern-font-mono);
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.heading {
		padding: 0.5rem 0.65rem 0.25rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	.empty {
		padding: 1.5rem;
		text-align: center;
		color: var(--tern-muted);
	}
	.more {
		padding: 0.5rem 0.95rem;
		border-top: 1px solid var(--tern-border);
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.tern-command-dialog {
		width: min(36rem, calc(100vw - 2rem));
		margin: 12vh auto auto;
		padding: 0;
		border: 0;
		background: transparent;
		overflow: visible;
	}
	.tern-command-dialog::backdrop {
		background: oklch(0.2 0.02 240 / 0.45);
		backdrop-filter: blur(2px);
	}
	/* Near the top, and short enough to stay above a phone's keyboard. */
	@media (max-width: 40rem) {
		.tern-command-dialog {
			margin-top: calc(0.75rem + env(safe-area-inset-top, 0px));
		}
		.in-dialog .list {
			max-height: min(20rem, 38vh);
		}
	}
	/* iOS zooms into a field under 16px on focus, and stays zoomed. */
	@media (pointer: coarse) {
		input {
			font-size: max(16px, 1rem);
		}
	}
</style>
