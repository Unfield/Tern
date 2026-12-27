<script lang="ts" module>
	export interface TreeItem {
		id: string;
		label: string;
		/** Children make it a branch, such as a folder. An empty array is an empty branch. */
		children?: TreeItem[];
		/** Opens this page when the item is chosen. */
		href?: string;
		/** Shown at the end, such as a size or a count. */
		meta?: string;
		disabled?: boolean;
	}
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { goto } from '../runtime/router.svelte.js';

	type Props = {
		items: TreeItem[];
		/** Labels the tree. */
		label: string;
		/** The chosen item's id; bind it. */
		selected?: string | null;
		/** The ids of open branches; bind it. */
		expanded?: string[];
		/** Draws folder and file icons. */
		icons?: boolean;
		/** Replaces an item's label. */
		item?: Snippet<[TreeItem]>;
		class?: string;
		onselect?: (item: TreeItem) => void;
	};
	let { items, label, selected = $bindable(null), expanded = $bindable([]), icons = true, item: itemSnippet, class: klass = '', onselect }: Props = $props();

	let root = $state<HTMLUListElement>();
	let focused = $state<string | null>(null);
	const open = $derived(new Set(expanded));

	type Row = { item: TreeItem; parent: TreeItem | null; level: number };
	// The items that show, in order, for the arrow keys.
	const visible = $derived.by(() => {
		const out: Row[] = [];
		const walk = (list: TreeItem[], parent: TreeItem | null, level: number) => {
			for (const it of list) {
				out.push({ item: it, parent, level });
				if (it.children && open.has(it.id)) walk(it.children, it, level + 1);
			}
		};
		walk(items, null, 1);
		return out;
	});
	// One item is in the tab order: the focused one, else the chosen one, else the first.
	const tabStop = $derived(
		focused && visible.some((r) => r.item.id === focused) ? focused : selected && visible.some((r) => r.item.id === selected) ? selected : (visible[0]?.item.id ?? null)
	);

	function toggle(it: TreeItem, to = !open.has(it.id)) {
		if (!it.children) return;
		expanded = to ? [...expanded.filter((x) => x !== it.id), it.id] : expanded.filter((x) => x !== it.id);
	}

	function focus(id: string) {
		focused = id;
		queueMicrotask(() => root?.querySelector<HTMLElement>(`[data-id="${CSS.escape(id)}"]`)?.focus());
	}

	function choose(it: TreeItem) {
		if (it.disabled) return;
		selected = it.id;
		onselect?.(it);
		if (it.href) void goto(it.href);
		else if (it.children) toggle(it);
	}

	let typed = '';
	let typedAt = 0;
	function onkeydown(e: KeyboardEvent, row: Row) {
		const i = visible.findIndex((r) => r.item.id === row.item.id);
		const it = row.item;
		switch (e.key) {
			case 'ArrowDown':
				if (visible[i + 1]) focus(visible[i + 1]!.item.id);
				break;
			case 'ArrowUp':
				if (visible[i - 1]) focus(visible[i - 1]!.item.id);
				break;
			case 'ArrowRight':
				if (it.children && !open.has(it.id)) toggle(it, true);
				else if (it.children?.[0]) focus(it.children[0].id);
				break;
			case 'ArrowLeft':
				if (it.children && open.has(it.id)) toggle(it, false);
				else if (row.parent) focus(row.parent.id);
				break;
			case 'Home':
				if (visible[0]) focus(visible[0].item.id);
				break;
			case 'End':
				if (visible.length) focus(visible[visible.length - 1]!.item.id);
				break;
			case 'Enter':
			case ' ':
				choose(it);
				break;
			case '*': {
				const siblings = row.parent ? (row.parent.children ?? []) : items;
				expanded = [...new Set([...expanded, ...siblings.filter((s) => s.children).map((s) => s.id)])];
				break;
			}
			default:
				if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
					const now = Date.now();
					typed = now - typedAt > 600 ? e.key.toLowerCase() : typed + e.key.toLowerCase();
					typedAt = now;
					const order = [...visible.slice(i + (typed.length === 1 ? 1 : 0)), ...visible.slice(0, i + 1)];
					const hit = order.find((r) => r.item.label.toLowerCase().startsWith(typed));
					if (hit) focus(hit.item.id);
					break;
				}
				return;
		}
		e.preventDefault();
	}
</script>

{#snippet branch(list: TreeItem[], parent: TreeItem | null, level: number)}
	{#each list as it, i (it.id)}
		{const row = $derived({ item: it, parent, level })}
		{const isOpen = $derived(!!it.children && open.has(it.id))}
		<li
			role="treeitem"
			data-id={it.id}
			aria-level={level}
			aria-setsize={list.length}
			aria-posinset={i + 1}
			aria-expanded={it.children ? isOpen : undefined}
			aria-selected={selected === it.id}
			aria-disabled={it.disabled || undefined}
			tabindex={tabStop === it.id ? 0 : -1}
			onkeydown={(e) => {
				if (e.target === e.currentTarget) onkeydown(e, row);
			}}
			onfocus={(e) => {
				if (e.target === e.currentTarget) focused = it.id;
			}}
			onclick={(e) => {
				e.stopPropagation();
				focused = it.id;
				choose(it);
			}}
		>
			<div class="row" style:padding-left="{(level - 1) * 1.125 + 0.375}rem">
				{#if it.children}
					<svg class={['chevron', { open: isOpen }]} viewBox="0 0 16 16" aria-hidden="true"><path d="M6 4l4 4-4 4" /></svg>
				{:else}
					<span class="chevron" aria-hidden="true"></span>
				{/if}
				{#if icons}
					{#if it.children}
						<svg class="icon folder" viewBox="0 0 16 16" aria-hidden="true"><path d="M1.75 4.25a1 1 0 0 1 1-1h3.1l1.4 1.5h5.999a1 1 0 0 1 1 1v6.5a1 1 0 0 1-1 1H2.75a1 1 0 0 1-1-1z" /></svg>
					{:else}
						<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M9 1.75H4.25a1 1 0 0 0-1 1v10.5a1 1 0 0 0 1 1h7.5a1 1 0 0 0 1-1V5.25M9 1.75l3.75 3.5M9 1.75v3.5h3.75" /></svg>
					{/if}
				{/if}
				<span class="label">{#if itemSnippet}{@render itemSnippet(it)}{:else}{it.label}{/if}</span>
				{#if it.meta}<span class="meta">{it.meta}</span>{/if}
			</div>
			{#if isOpen && it.children?.length}
				<ul role="group">{@render branch(it.children, it, level + 1)}</ul>
			{/if}
		</li>
	{/each}
{/snippet}

<ul bind:this={root} class="tern-tree {klass}" role="tree" aria-label={label}>
	{@render branch(items, null, 1)}
</ul>

<style>
	/* A gap keeps a hovered row apart from the selected one. */
	ul {
		display: grid;
		gap: 2px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	ul[role='group'] {
		margin-top: 2px;
	}
	.tern-tree {
		font-size: 0.875rem;
		user-select: none;
	}
	li {
		outline: none;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		height: 1.875rem;
		padding-right: 0.5rem;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	/* The row, not the item: an item holds its children, so li:hover would
	   light up every folder above the pointer too. */
	.row:hover {
		background: var(--tern-surface-2);
	}
	li:focus-visible > .row {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	li[aria-selected='true'] > .row {
		background: var(--tern-accent-soft);
		color: var(--tern-fg);
		font-weight: 550;
	}
	li[aria-disabled='true'] > .row {
		opacity: 0.5;
		cursor: not-allowed;
	}
	.chevron {
		flex: none;
		width: 0.875rem;
		height: 0.875rem;
		fill: none;
		stroke: var(--tern-muted);
		stroke-width: 1.6;
		stroke-linecap: round;
		stroke-linejoin: round;
		transition: rotate var(--tern-duration);
	}
	.chevron.open {
		rotate: 90deg;
	}
	.icon {
		flex: none;
		width: 1rem;
		height: 1rem;
		fill: none;
		stroke: var(--tern-muted);
		stroke-width: 1.3;
		stroke-linejoin: round;
	}
	.folder {
		fill: color-mix(in oklch, var(--tern-accent) 18%, transparent);
		stroke: var(--tern-accent);
	}
	.label {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.meta {
		flex: none;
		color: var(--tern-muted);
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
	}
</style>
