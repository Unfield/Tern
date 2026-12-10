<script lang="ts">
	import { tick } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import MenuList from './MenuList.svelte';
	import { announce } from './announce.js';
	import { filterLabels, toggleFilter, type Filter, type FilterValue } from './filters.js';
	import { float } from './floating.js';
	import { sizeClass, type ControlSize } from './size.js';

	type Props = {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		/** The fields to filter by, each with the values it can take. */
		filters: Filter[];
		/** The chosen values by filter key; bind it. Each value posts as a field named by its filter's key. */
		value?: FilterValue;
		/** Shows a search field before the filters. */
		search?: boolean;
		/** The search text; bind it. */
		query?: string;
		/** The name the search text posts under. */
		searchName?: string;
		searchPlaceholder?: string;
		/** Labels the group of filters. */
		label?: string;
		class?: string;
		onchange?: (value: FilterValue) => void;
	};
	let { filters, value = $bindable({}), search = false, query = $bindable(''), searchName = 'q', searchPlaceholder, label, size, class: klass = '', onchange }: Props = $props();

	const uid = $props.id();
	const id = `tern-filterbar-${uid}`;
	let addButton = $state<HTMLButtonElement>();
	let menuOpen = $state(false);
	let editing = $state<string | null>(null);
	let anchor = $state<Element | null>(null);
	let panel = $state<HTMLDivElement>();
	let activeOption = $state(0);
	let message = $state('');
	let typed = '';
	let typedTimer: ReturnType<typeof setTimeout> | undefined;

	const chosen = $derived(filters.filter((f) => (value[f.key]?.length ?? 0) > 0));
	const editFilter = $derived(filters.find((f) => f.key === editing));

	function summary(f: Filter): string {
		const labels = filterLabels(f, value[f.key] ?? []);
		return labels.length <= 2 ? labels.join(', ') : tb('tern.ui.filterBar.more', { values: labels.slice(0, 2).join(', '), n: labels.length - 2 });
	}

	function set(next: FilterValue, said: string) {
		value = next;
		message = said;
		onchange?.(next);
	}

	function edit(key: string) {
		const f = filters.find((x) => x.key === key);
		if (!f) return;
		const first = f.options.findIndex((o) => value[key]?.includes(o.value));
		activeOption = Math.max(0, first);
		anchor = document.getElementById(`${id}-chip-${key}`) ?? addButton ?? null;
		editing = key;
	}

	async function close(returnFocus: boolean) {
		const key = editing;
		if (key === null) return;
		editing = null;
		if (!returnFocus) return;
		await tick();
		(document.getElementById(`${id}-edit-${key}`) ?? addButton)?.focus();
	}

	function pick(i: number) {
		const f = editFilter;
		const o = f?.options[i];
		if (!f || !o) return;
		activeOption = i;
		const next = toggleFilter(value, f, o.value);
		const labels = filterLabels(f, next[f.key] ?? []);
		set(next, labels.length ? tb('tern.ui.filterBar.changed', { label: f.label, values: labels.join(', ') }) : tb('tern.ui.filterBar.removed', { label: f.label }));
		if (!f.multiple) close(true);
	}

	async function remove(f: Filter) {
		const next = { ...value };
		delete next[f.key];
		set(next, tb('tern.ui.filterBar.removed', { label: f.label }));
		await tick();
		addButton?.focus();
	}

	function clear() {
		set({}, tb('tern.ui.filterBar.cleared'));
		addButton?.focus();
	}

	function step(to: number) {
		const n = editFilter?.options.length ?? 0;
		if (!n) return;
		activeOption = Math.max(0, Math.min(n - 1, to));
		document.getElementById(`${id}-opt-${activeOption}`)?.scrollIntoView?.({ block: 'nearest' });
	}

	function onkeydown(e: KeyboardEvent) {
		const options = editFilter?.options ?? [];
		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				return step(activeOption + 1);
			case 'ArrowUp':
				e.preventDefault();
				return step(activeOption - 1);
			case 'Home':
			case 'PageUp':
				e.preventDefault();
				return step(0);
			case 'End':
			case 'PageDown':
				e.preventDefault();
				return step(options.length - 1);
			case 'Enter':
			case ' ':
				if (e.key === ' ' && typed) break;
				e.preventDefault();
				return pick(activeOption);
			case 'Escape':
				e.preventDefault();
				e.stopPropagation();
				close(true);
				return;
			case 'Tab':
				close(false);
				return;
		}
		if (e.key.length === 1 && !e.metaKey && !e.ctrlKey && !e.altKey) {
			// Type to jump to a value.
			typed += e.key.toLowerCase();
			clearTimeout(typedTimer);
			typedTimer = setTimeout(() => (typed = ''), 500);
			const start = typed.length === 1 ? activeOption + 1 : activeOption;
			const order = [...options.keys()].map((k) => (k + start) % options.length);
			const hit = order.find((k) => options[k]!.label.toLowerCase().startsWith(typed));
			if (hit !== undefined) step(hit);
		}
	}

	$effect(() => {
		if (!editing || !panel || !anchor) return;
		const a = anchor;
		panel.showPopover?.();
		const stop = float(panel, a, { side: 'bottom', align: 'start', offset: 6 });
		panel.focus({ preventScroll: true });
		const away = (e: PointerEvent) => {
			const t = e.target as Node;
			if (!panel?.contains(t) && !a.contains(t)) close(false);
		};
		document.addEventListener('pointerdown', away, true);
		return () => {
			stop();
			document.removeEventListener('pointerdown', away, true);
		};
	});
</script>

<div class="tern-filterbar {sizeClass(size)} {klass}" role="group" aria-label={label ?? tb('tern.ui.filterBar.label')} use:announce={value}>
	{#if search}
		<div class="search">
			<svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="7" cy="7" r="4.5" /><path d="M10.5 10.5l3 3" /></svg>
			<input type="search" name={searchName} bind:value={query} aria-label={tb('tern.ui.filterBar.search')} placeholder={searchPlaceholder ?? tb('tern.ui.filterBar.search')} autocomplete="off" />
		</div>
	{/if}
	{#if chosen.length}
		<ul class="chips" aria-label={tb('tern.ui.filterBar.list')}>
			{#each chosen as f (f.key)}
				<li class="chip" id="{id}-chip-{f.key}">
					<button
						type="button"
						class="edit"
						id="{id}-edit-{f.key}"
						aria-haspopup="listbox"
						aria-expanded={editing === f.key}
						aria-controls={editing === f.key ? `${id}-values` : undefined}
						onclick={() => (editing === f.key ? close(false) : edit(f.key))}
						onkeydown={(e) => {
							if (e.key === 'ArrowDown') {
								e.preventDefault();
								edit(f.key);
							}
						}}
					>
						<span class="key">{f.label}:</span>
						<span class="values">{summary(f)}</span>
					</button>
					<button type="button" class="remove" aria-label={tb('tern.ui.filterBar.remove', { label: f.label })} onclick={() => remove(f)}>
						<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4.5 4.5l7 7m0-7l-7 7" /></svg>
					</button>
				</li>
			{/each}
		</ul>
	{/if}
	<button
		bind:this={addButton}
		type="button"
		class="add"
		id="{id}-add"
		aria-haspopup="menu"
		aria-expanded={menuOpen}
		aria-controls={menuOpen ? `${id}-menu` : undefined}
		onclick={() => (menuOpen = !menuOpen)}
		onkeydown={(e) => {
			if (e.key === 'ArrowDown') {
				e.preventDefault();
				menuOpen = true;
			}
		}}
	>
		<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3.5v9M3.5 8h9" /></svg>
		{tb('tern.ui.filterBar.add')}
	</button>
	{#if menuOpen && addButton}
		<MenuList
			id="{id}-menu"
			labelledby="{id}-add"
			anchor={addButton}
			items={filters.map((f) => ({ label: f.label, onselect: () => edit(f.key) }))}
			inside={() => [addButton]}
			onclose={(how) => {
				menuOpen = false;
				if (how.returnFocus) addButton?.focus();
			}}
		/>
	{/if}
	{#if chosen.length}
		<button type="button" class="clear" onclick={clear}>{tb('tern.ui.filterBar.clear')}</button>
	{/if}
	{#each filters as f (f.key)}
		{#each value[f.key] ?? [] as v (v)}<input type="hidden" name={f.key} value={v} />{/each}
	{/each}
</div>
{#if editFilter}
	<div
		bind:this={panel}
		id="{id}-values"
		class="tern-filterbar-values"
		role="listbox"
		aria-label={editFilter.label}
		aria-multiselectable={editFilter.multiple || undefined}
		aria-activedescendant="{id}-opt-{activeOption}"
		tabindex="0"
		popover="manual"
		{onkeydown}
		onfocusout={(e) => {
			const to = e.relatedTarget as Node | null;
			if (to && !panel?.contains(to) && !anchor?.contains(to)) close(false);
		}}
	>
		{#each editFilter.options as o, i (o.value)}
			{@const on = value[editFilter.key]?.includes(o.value) ?? false}
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<div
				id="{id}-opt-{i}"
				class="option"
				class:active={i === activeOption}
				role="option"
				tabindex="-1"
				aria-selected={on}
				onpointerdown={(e) => e.preventDefault()}
				onpointermove={() => (activeOption = i)}
				onclick={() => pick(i)}
			>
				<span class="mark" class:box={editFilter.multiple} class:on aria-hidden="true">
					{#if on}<svg viewBox="0 0 16 16"><path d="M3.5 8.5l3 3 6-7" /></svg>{/if}
				</span>
				{o.label}
			</div>
		{/each}
	</div>
{/if}
<span class="tern-sr-only" role="status">{message}</span>

<style>
	.tern-filterbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
		font-size: 0.875rem;
	}
	svg {
		width: 0.875rem;
		height: 0.875rem;
		flex: none;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.search {
		position: relative;
		display: flex;
		align-items: center;
		flex: 1 1 14rem;
		max-width: 20rem;
	}
	.search svg {
		position: absolute;
		left: 0.65rem;
		color: var(--tern-muted);
		pointer-events: none;
	}
	.search input {
		width: 100%;
		height: var(--tern-control-height);
		box-sizing: border-box;
		padding: 0 0.6rem 0 2rem;
		font: inherit;
		font-size: var(--tern-control-font);
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.search input::placeholder {
		color: var(--tern-muted);
	}
	.search input:hover {
		border-color: var(--tern-muted);
	}
	.search input:focus {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.chips {
		display: contents;
		list-style: none;
	}
	.chip {
		display: inline-flex;
		align-items: stretch;
		height: var(--tern-control-height);
		box-sizing: border-box;
		max-width: 100%;
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		background: var(--tern-surface);
	}
	.chip button {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		margin: 0;
		border: 0;
		font: inherit;
		font-size: var(--tern-control-font);
		color: var(--tern-fg);
		background: transparent;
		cursor: pointer;
	}
	.edit {
		min-width: 0;
		padding: 0 0.55rem 0 0.65rem;
		border-radius: calc(var(--tern-radius-sm) - 1px) 0 0 calc(var(--tern-radius-sm) - 1px);
	}
	.key {
		color: var(--tern-muted);
		white-space: nowrap;
	}
	.values {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 600;
	}
	.chip .remove {
		justify-content: center;
		width: calc(var(--tern-control-height) - 0.25rem);
		padding: 0;
		border-inline-start: 1px solid var(--tern-border);
		border-radius: 0 calc(var(--tern-radius-sm) - 1px) calc(var(--tern-radius-sm) - 1px) 0;
		color: var(--tern-muted);
	}
	.chip button:hover,
	.edit[aria-expanded='true'] {
		background: var(--tern-surface-2);
	}
	.chip .remove:hover {
		color: var(--tern-fg);
	}
	.chip button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.add,
	.clear {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		height: var(--tern-control-height);
		padding: 0 0.7rem 0 0.6rem;
		font: inherit;
		font-size: var(--tern-control-font);
		font-weight: 550;
		color: var(--tern-fg);
		background: transparent;
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.add:hover,
	.add[aria-expanded='true'] {
		background: var(--tern-surface-2);
		border-style: solid;
	}
	.clear {
		padding: 0 0.6rem;
		border-color: transparent;
		color: var(--tern-muted);
	}
	.clear:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.add:focus-visible,
	.clear:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.tern-filterbar-values {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 12rem;
		max-height: 18rem;
		overflow: auto;
		padding: 0.3rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow-lg);
		font-size: 0.875rem;
		outline: none;
		animation: tern-filter-in var(--tern-duration) ease-out;
		position: relative;
	}
	.tern-filterbar-values:focus-visible {
		box-shadow:
			0 0 0 2px var(--tern-ring),
			var(--tern-shadow-lg);
	}
	.option {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.4rem 0.6rem 0.4rem 0.45rem;
		border-radius: calc(var(--tern-radius-sm) - 2px);
		cursor: pointer;
		user-select: none;
	}
	.option.active {
		background: var(--tern-accent-soft);
	}
	.mark {
		display: inline-grid;
		place-items: center;
		width: 1rem;
		height: 1rem;
		flex: none;
		box-sizing: border-box;
		color: var(--tern-accent);
	}
	.mark.box {
		border: 1.5px solid var(--tern-border-strong);
		border-radius: 4px;
		background: var(--tern-surface);
	}
	.mark.box.on {
		border-color: var(--tern-accent);
		background: var(--tern-accent);
		color: var(--tern-accent-fg);
	}
	.mark svg {
		width: 0.75rem;
		height: 0.75rem;
		stroke-width: 2;
	}
	@keyframes tern-filter-in {
		from {
			opacity: 0;
			transform: scale(0.97);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.tern-filterbar-values {
			animation: none;
		}
	}
	@media (pointer: coarse) {
		.search input {
			font-size: max(16px, 1rem);
		}
	}
</style>
