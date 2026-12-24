<script lang="ts">
	import MenuList from './MenuList.svelte';
	import { float, floatOut, REOPEN, type Align, type Side } from './floating.js';
	import { untrack, type Snippet } from 'svelte';
	import { claimMenu, type MenuClose, type MenuItem } from './menu.js';

	type Props = {
		items: MenuItem[];
		id: string;
		labelledby?: string;
		label?: string;
		/** What it opens next to: an element, or a point for context menus. */
		anchor: Element | { x: number; y: number };
		side?: Side;
		align?: Align;
		/** Which item gets focus when it opens. */
		focus?: 'first' | 'last' | 'none';
		/** Whether this is a submenu, which ArrowLeft closes. */
		sub?: boolean;
		onclose: (how: MenuClose) => void;
		/** Keys the list doesn't use, such as ArrowLeft and ArrowRight in a menubar. */
		onkey?: (e: KeyboardEvent) => void;
		/** Elements whose clicks don't close the menu, such as its button. */
		inside?: () => (Element | null | undefined)[];
		/** Content above the items that isn't an item, such as the signed-in user's name and email. */
		header?: Snippet;
		class?: string;
	};
	let { items, id, labelledby, label, anchor, side = 'bottom', align = 'start', focus = 'first', sub = false, onclose, onkey, inside, header, class: klass = '' }: Props = $props();

	let menu = $state<HTMLDivElement>();
	let openSub = $state<number | null>(null);
	let subFocus = $state<'first' | 'none'>('first');
	const itemEls: HTMLElement[] = $state([]);
	let typed = '';
	let typedTimer: ReturnType<typeof setTimeout> | undefined;
	let hoverTimer: ReturnType<typeof setTimeout> | undefined;

	// Items split into groups at each heading, so screen readers announce them.
	// The check column is there only when something in this list can be checked.
	const checkable = $derived(items.some((i) => !!i.type));
	// The icon column is there for every item once one has an icon, so the
	// labels line up.
	const withIcons = $derived(items.some((i) => !!i.icon && !i.row));
	const groups = $derived.by(() => {
		const out: { heading?: string; entries: { item: MenuItem; index: number }[] }[] = [{ entries: [] }];
		items.forEach((item, index) => {
			if (item.heading !== undefined) out.push({ heading: item.heading, entries: [] });
			else out[out.length - 1]!.entries.push({ item, index });
		});
		return out.filter((g) => g.heading !== undefined || g.entries.length > 0);
	});

	const entries = () =>
		Array.from(menu?.querySelectorAll<HTMLElement>('[data-tern-menuitem]:not([aria-disabled="true"])') ?? []).filter((el) => el.closest('[role="menu"]') === menu);
	// ArrowUp and ArrowDown stop once at a row: at its focused item, else its first.
	const stops = (list: HTMLElement[], current: HTMLElement | null) =>
		list.filter((el) => {
			if (el.dataset.ternCell === undefined) return true;
			const row = el.dataset.ternMenuitem;
			if (current?.dataset.ternCell !== undefined && current.dataset.ternMenuitem === row) return el === current;
			return el === list.find((x) => x.dataset.ternMenuitem === row);
		});
	// The item of an element: an item of the list, or of one of its rows.
	const itemOf = (el: HTMLElement | null): MenuItem | undefined => {
		const index = Number(el?.dataset.ternMenuitem);
		if (!el || Number.isNaN(index)) return undefined;
		const cell = el.dataset.ternCell;
		return cell === undefined ? items[index] : items[index]?.row?.[Number(cell)];
	};

	// Opened again during its exit, it is the same element: it takes focus again.
	let opens = $state(0);
	$effect(() => {
		const m = menu;
		if (!m) return;
		const again = () => opens++;
		m.addEventListener(REOPEN, again);
		return () => m.removeEventListener(REOPEN, again);
	});

	$effect(() => {
		if (!menu) return;
		void opens;
		menu.showPopover?.();
		const stop = float(menu, anchor, { side, align, offset: sub ? 2 : 6 });
		const list = entries();
		if (focus === 'first') list[0]?.focus();
		else if (focus === 'last') list[list.length - 1]?.focus();
		return stop;
	});

	// New items while it is open (a live list): it stays open and keeps focus
	// on the same item, by its label, where that item is still there.
	let kept: string | undefined;
	$effect.pre(() => {
		void items;
		const a = untrack(() => menu && document.activeElement instanceof HTMLElement && document.activeElement.closest('[role="menu"]') === menu ? document.activeElement : null);
		kept = a?.dataset.label;
	});
	$effect(() => {
		void items;
		const label = kept;
		kept = undefined;
		if (label === undefined || !menu) return;
		const active = document.activeElement as HTMLElement | null;
		if (active?.dataset.label === label && active.closest('[role="menu"]') === menu) return;
		const list = untrack(entries);
		// Gone: the first item, so the keyboard still works in the menu.
		const to = list.find((el) => el.dataset.label === label) ?? (menu.contains(active) ? null : list[0]);
		to?.focus({ preventScroll: true });
	});

	// One menu open at a time: this one closes the one open before it.
	$effect(() => {
		if (sub) return;
		// A list playing its exit (inert) has closed already: it must not close
		// what its owner opened since.
		return claimMenu(() => !menu?.inert && onclose({ all: true, returnFocus: false }));
	});

	// The root list closes on clicks outside it and everything it opened.
	$effect(() => {
		if (sub) return;
		const away = (e: PointerEvent) => {
			const t = e.target as Node;
			if (menu?.inert || menu?.contains(t) || inside?.().some((el) => el?.contains(t))) return;
			onclose({ all: true, returnFocus: false });
		};
		document.addEventListener('pointerdown', away, true);
		return () => document.removeEventListener('pointerdown', away, true);
	});

	function activate(item: MenuItem, index: number, how: 'key' | 'pointer') {
		if (item.disabled) return;
		// A row's items have no submenus.
		if (item.items && items[index] === item) {
			subFocus = how === 'key' ? 'first' : 'none';
			openSub = index;
			return;
		}
		onclose({ all: true, returnFocus: !item.href });
		item.onselect?.();
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.target instanceof Node && (e.target as HTMLElement).closest?.('[role="menu"]') !== menu) return; // a submenu's key
		const all = entries();
		const active = document.activeElement as HTMLElement | null;
		const list = stops(all, active);
		const current = list.indexOf(active as HTMLElement);
		const move = (j: number) => {
			e.preventDefault();
			list[(j + list.length) % list.length]?.focus();
		};
		const index = Number(active?.dataset.ternMenuitem);
		const item = itemOf(active);
		const cell = active?.dataset.ternCell !== undefined;
		if (cell && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
			// Along the row, in the reading direction.
			e.preventDefault();
			const row = all.filter((el) => el.dataset.ternCell !== undefined && el.dataset.ternMenuitem === active!.dataset.ternMenuitem);
			const rtl = getComputedStyle(active!).direction === 'rtl';
			const step = (e.key === 'ArrowRight') !== rtl ? 1 : -1;
			row[(row.indexOf(active!) + step + row.length) % row.length]?.focus();
			return;
		}
		switch (e.key) {
			case 'ArrowDown':
				return move(current + 1);
			case 'ArrowUp':
				return move(current < 0 ? list.length - 1 : current - 1);
			case 'Home':
			case 'PageUp':
				return move(0);
			case 'End':
			case 'PageDown':
				return move(list.length - 1);
			case 'Enter':
			case ' ':
				if (item) {
					e.preventDefault();
					if (item.href && e.key === 'Enter' && !item.items) return onclose({ all: true, returnFocus: false }); // the link follows itself
					activate(item, index, 'key');
				}
				return;
			case 'ArrowRight':
				if (item?.items && !cell && !item.disabled) {
					e.preventDefault();
					return activate(item, index, 'key');
				}
				return onkey?.(e);
			case 'ArrowLeft':
				if (sub) {
					e.preventDefault();
					return onclose({ all: false, returnFocus: true });
				}
				return onkey?.(e);
			case 'Escape':
				e.preventDefault();
				e.stopPropagation();
				return onclose({ all: !sub, returnFocus: true });
			case 'Tab':
				return onclose({ all: true, returnFocus: false });
		}
		if (e.key.length === 1 && /\S/.test(e.key) && !e.metaKey && !e.ctrlKey && !e.altKey) {
			// Type to jump to an item.
			typed += e.key.toLowerCase();
			clearTimeout(typedTimer);
			typedTimer = setTimeout(() => (typed = ''), 500);
			const start = typed.length === 1 ? current + 1 : Math.max(current, 0);
			const order = [...list.slice(start), ...list.slice(0, start)];
			order.find((el) => el.dataset.label?.toLowerCase().startsWith(typed))?.focus();
		}
	}

	// On pointermove, not pointerenter: a menu that opens or slides in under a
	// pointer at rest gets pointerenter without the pointer moving, and that
	// must not take focus from the keyboard (End, then Enter, picked the item
	// under the pointer).
	let hovered: HTMLElement | null = null;
	function hover(item: MenuItem, index: number, el: HTMLElement) {
		if (item.disabled || (hovered === el && document.activeElement === el)) return;
		hovered = el;
		el.focus({ preventScroll: true });
		clearTimeout(hoverTimer);
		if (item.items) hoverTimer = setTimeout(() => activate(item, index, 'pointer'), 120);
		else if (openSub !== null) hoverTimer = setTimeout(() => (openSub = null), 120);
	}

	const role = (item: MenuItem) => (item.type === 'checkbox' ? 'menuitemcheckbox' : item.type === 'radio' ? 'menuitemradio' : 'menuitem');
</script>

<div
	bind:this={menu}
	class="tern-menu-list tern-float {klass}"
	class:checkable
	out:floatOut
	role="menu"
	{id}
	aria-labelledby={labelledby}
	aria-label={labelledby ? undefined : label}
	tabindex="-1"
	popover="manual"
	{onkeydown}
>
	{#if header}<div class="header" role="none">{@render header()}</div>{/if}
	{#each groups as group, g (g)}
		{#snippet entriesOf()}
			{#each group.entries as { item, index } (index)}
				{#if item.separator}
					<div class="separator" role="separator"></div>
				{:else if item.row}
					<div class="row" class:labelled={!!item.icon} role="group" aria-label={item.label}>
						{#if item.icon}<span class="row-label" aria-hidden="true"><span class="icon">{@render item.icon()}</span>{item.label}</span>{/if}
						{#each item.row as cellItem, j (j)}
							<div
								role={role(cellItem)}
								tabindex="-1"
								class="item cell"
								class:danger={cellItem.danger}
								data-tern-menuitem={index}
								data-tern-cell={j}
								data-label={cellItem.label}
								aria-label={cellItem.ariaLabel ?? (cellItem.icon ? cellItem.label : undefined)}
								aria-disabled={cellItem.disabled || undefined}
								aria-checked={cellItem.type ? !!cellItem.checked : undefined}
								onclick={(e: MouseEvent) => {
									e.preventDefault();
									activate(cellItem, index, 'pointer');
								}}
								onpointermove={(e: PointerEvent) => hover(cellItem, index, e.currentTarget as HTMLElement)}
								onpointerleave={() => (hovered = null)}
							>
								{#if cellItem.icon}{@render cellItem.icon()}{:else}<span aria-hidden={cellItem.ariaLabel ? 'true' : undefined}>{cellItem.label}</span>{/if}
							</div>
						{/each}
					</div>
				{:else}
					<svelte:element
						this={item.href && !item.disabled && !item.items ? 'a' : 'div'}
						bind:this={itemEls[index]}
						href={item.href && !item.disabled && !item.items ? item.href : undefined}
						target={item.href && !item.items ? item.target : undefined}
						rel={item.href && item.target === '_blank' ? 'noopener noreferrer' : undefined}
						aria-current={item.current ? 'page' : undefined}
						role={role(item)}
						tabindex="-1"
						class="item"
						class:danger={item.danger}
						class:current={item.current}
						data-tern-menuitem={index}
						data-label={item.label}
						aria-label={item.ariaLabel}
						aria-disabled={item.disabled || undefined}
						aria-checked={item.type ? !!item.checked : undefined}
						aria-haspopup={item.items ? 'menu' : undefined}
						aria-expanded={item.items ? openSub === index : undefined}
						aria-controls={item.items && openSub === index ? `${id}-sub-${index}` : undefined}
						onclick={(e: MouseEvent) => {
							if (item.href && !item.items && !item.disabled) return onclose({ all: true, returnFocus: false });
							e.preventDefault();
							activate(item, index, 'pointer');
						}}
						onpointermove={(e: PointerEvent) => hover(item, index, e.currentTarget as HTMLElement)}
						onpointerleave={() => {
							hovered = null;
							clearTimeout(hoverTimer);
						}}
					>
						{#if checkable}<span class="check" aria-hidden="true">
							{#if item.type === 'checkbox' && item.checked}
								<svg viewBox="0 0 16 16" width="14" height="14"><path d="M3.5 8.5l3 3 6-7" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
							{:else if item.type === 'radio' && item.checked}
								<svg viewBox="0 0 16 16" width="14" height="14"><circle cx="8" cy="8" r="3" fill="currentColor" /></svg>
							{/if}
						</span>{/if}
						{#if item.icon}<span class="icon" aria-hidden="true">{@render item.icon()}</span>{:else if withIcons}<span class="icon" aria-hidden="true"></span>{/if}
						<span class="label">{item.label}</span>
						{#if item.detail}<span class="detail">{item.detail}</span>{/if}
						{#if item.shortcut}<kbd class="shortcut">{item.shortcut}</kbd>{/if}
						{#if item.current}
							<svg class="current-check" aria-hidden="true" viewBox="0 0 16 16" width="14" height="14"><path d="M3.5 8.5l3 3 6-7" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
						{/if}
						{#if item.items}
							<svg class="chevron" aria-hidden="true" viewBox="0 0 16 16" width="14" height="14"><path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" /></svg>
						{/if}
					</svelte:element>
					{#if item.items && openSub === index && itemEls[index]}
						<MenuList
							items={item.items}
							id="{id}-sub-{index}"
							label={item.label}
							anchor={itemEls[index]}
							side="right"
							focus={subFocus}
							sub
							onclose={(how) => {
								openSub = null;
								if (how.all) onclose(how);
								else if (how.returnFocus) itemEls[index]?.focus();
							}}
						/>
					{/if}
				{/if}
			{/each}
		{/snippet}
		{#if group.heading !== undefined}
			<div role="group" aria-labelledby="{id}-group-{g}">
				<div class="heading" id="{id}-group-{g}">{group.heading}</div>
				{@render entriesOf()}
			</div>
		{:else}
			{@render entriesOf()}
		{/if}
	{/each}
</div>

<style>
	.tern-menu-list {
		min-width: 12rem;
		max-height: calc(100vh - 1rem);
		max-height: calc(100dvh - 1rem);
		overflow: auto;
		padding: 0.3rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow-lg);
		font-size: 0.875rem;
		outline: none;
	}
	.item {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.4rem 0.6rem;
		border-radius: calc(var(--tern-radius-sm) - 2px);
		color: var(--tern-fg);
		text-decoration: none;
		cursor: pointer;
		outline: none;
		user-select: none;
	}
	/* A neutral tone under the pointer and on keyboard focus. A menu opened
	   by the pointer focuses its first item without showing it, as native
	   menus do; the accent stays for what is current or checked. */
	.item:hover,
	.item:focus-visible,
	.item[aria-expanded='true'] {
		background: var(--tern-surface-2);
	}
	.item.danger {
		color: var(--tern-danger);
	}
	.item.danger:hover,
	.item.danger:focus-visible {
		background: var(--tern-danger-soft);
	}
	.item[aria-disabled='true'] {
		opacity: 0.45;
		cursor: not-allowed;
		background: none;
	}
	.checkable .item {
		padding-inline-start: 0.35rem;
	}
	.checkable .heading {
		padding-inline-start: 1.85rem;
	}
	.check {
		display: inline-flex;
		width: 1rem;
		justify-content: center;
		color: var(--tern-accent);
	}
	.label {
		flex: 1;
	}
	.shortcut {
		font-family: var(--tern-font-mono);
		font-size: 0.75rem;
		color: var(--tern-muted);
		letter-spacing: 0.04em;
	}
	.chevron {
		color: var(--tern-muted);
	}
	.heading {
		padding: 0.45rem 0.6rem 0.25rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	.icon {
		display: inline-flex;
		flex: none;
		justify-content: center;
		min-width: 1rem;
		color: var(--tern-muted);
	}
	.item.danger .icon {
		color: inherit;
	}
	.item.current {
		color: var(--tern-accent);
		font-weight: 550;
	}
	.item.current .icon,
	.current-check {
		color: var(--tern-accent);
	}
	.detail {
		color: var(--tern-muted);
		font-size: 0.8125rem;
	}
	.header {
		padding: 0.5rem 0.6rem 0.6rem;
		margin-bottom: 0.3rem;
		border-bottom: 1px solid var(--tern-border);
	}
	/* A row with an icon is a setting: its name at the start, the choices
	   at the end, such as Appearance with light, dark and system. */
	/* As tall as an item: its padding and one line. */
	.row.labelled {
		align-items: center;
		flex-wrap: nowrap;
		min-height: calc(0.8rem + 1lh);
		padding-inline-start: 0.6rem;
	}
	.checkable .row.labelled {
		padding-inline-start: 1.85rem;
	}
	.row-label {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		flex: 1;
		margin-inline-end: 0.75rem;
		white-space: nowrap;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 2px;
	}
	.cell {
		justify-content: center;
		width: var(--tern-control-height-sm);
		height: var(--tern-control-height-sm);
		padding: 0;
		font-size: 1.0625rem;
		line-height: 1;
	}
	.cell[aria-checked='true'] {
		box-shadow: inset 0 0 0 1px var(--tern-accent);
		background: var(--tern-accent-soft);
	}
	.cell:hover {
		background: var(--tern-surface-2);
	}
	.cell:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.separator {
		height: 1px;
		margin: 0.3rem 0.2rem;
		background: var(--tern-border);
	}
</style>
