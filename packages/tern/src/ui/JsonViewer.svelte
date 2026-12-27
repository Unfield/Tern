<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import CopyButton from './CopyButton.svelte';
	import { jsonCopyText, jsonKey, jsonKind, jsonPath, jsonText, type JsonKind, type JsonSegment } from './json.js';

	type Props = {
		/** Any JSON value. */
		value: unknown;
		/** Labels the tree, and is shown above it. */
		label: string;
		/** How many levels start open: 1 shows the top level's entries, closed. */
		expandDepth?: number;
		/** Entries of an array or object shown before a "Show more" row, and how many each press adds. */
		pageSize?: number;
		/** Scrolls a taller tree, such as '24rem'. */
		maxHeight?: string;
		class?: string;
	};
	let { value, label, expandDepth = 1, pageSize = 100, maxHeight, class: klass = '' }: Props = $props();
	const uid = $props.id();

	let root = $state<HTMLUListElement>();
	let focused = $state<string | null>(null);
	let hovered = $state<string | null>(null);
	let within = $state(false);
	// Containers open above this level, unless opened or closed by hand.
	let depth = $state<number | null>(null);
	let toggled = $state<Record<string, boolean>>({});
	let shown = $state<Record<string, number>>({});
	const base = $derived(depth ?? expandDepth);

	type Row = {
		id: string;
		segs: JsonSegment[];
		key: JsonSegment | null;
		value: unknown;
		kind: JsonKind;
		count: number;
		level: number;
		parent: string | null;
		pos: number;
		size: number;
		/** A "Show more" row: the container's id and how many it adds. */
		more?: { of: string; n: number };
	};

	const isOpen = (id: string, level: number) => toggled[id] ?? level < base;

	function entries(v: unknown, kind: JsonKind): [JsonSegment, unknown][] {
		if (kind === 'array') return (v as unknown[]).map((x, i) => [i, x]);
		if (kind === 'object') return Object.entries(v as Record<string, unknown>);
		return [];
	}

	// The rows that show, in order, for rendering and the arrow keys.
	const rows = $derived.by(() => {
		const out: Row[] = [];
		const walk = (v: unknown, kind: JsonKind, segs: JsonSegment[], level: number, parent: string | null) => {
			const all = entries(v, kind);
			const limit = shown[jsonPath(segs)] ?? pageSize;
			const list = all.slice(0, limit);
			const size = list.length + (all.length > list.length ? 1 : 0);
			list.forEach(([k, x], i) => {
				const s = [...segs, k];
				const kx = jsonKind(x);
				const id = jsonPath(s);
				const count = kx === 'array' ? (x as unknown[]).length : kx === 'object' ? Object.keys(x as object).length : 0;
				out.push({ id, segs: s, key: k, value: x, kind: kx, count, level, parent, pos: i + 1, size });
				if (count && isOpen(id, level)) walk(x, kx, s, level + 1, id);
			});
			if (all.length > list.length) {
				const of = jsonPath(segs);
				out.push({ id: `${of}#more`, segs, key: null, value: null, kind: 'null', count: 0, level, parent, pos: size, size, more: { of, n: Math.min(pageSize, all.length - list.length) } });
			}
		};
		const k = jsonKind(value);
		if (k === 'array' || k === 'object') walk(value, k, [], 1, null);
		else out.push({ id: '$', segs: [], key: null, value, kind: k, count: 0, level: 1, parent: null, pos: 1, size: 1 });
		return out;
	});
	const index = $derived(new Map(rows.map((r, i) => [r.id, i])));
	// One row is in the tab order: the focused one, else the first.
	const tabStop = $derived(focused && index.has(focused) ? focused : (rows[0]?.id ?? null));

	function summary(r: Row): string {
		if (r.kind === 'array') return r.count ? `[ ${tb('tern.ui.json.items', { n: r.count })} ]` : '[]';
		if (r.kind === 'object') return r.count ? `{ ${tb('tern.ui.json.keys', { n: r.count })} }` : '{}';
		return jsonText(r.value);
	}

	function name(r: Row): string {
		if (r.more) return tb('tern.ui.json.more', { n: r.more.n });
		return r.key === null ? summary(r) : `${jsonKey(r.key)}: ${summary(r)}`;
	}

	function toggle(r: Row, to = !isOpen(r.id, r.level)) {
		if (!r.count) return;
		toggled = { ...toggled, [r.id]: to };
	}

	function focus(id: string) {
		focused = id;
		queueMicrotask(() => root?.querySelector<HTMLElement>(`[data-id="${CSS.escape(id)}"]`)?.focus());
	}

	function activate(r: Row) {
		if (r.more) {
			const at = index.get(r.id) ?? 0;
			shown = { ...shown, [r.more.of]: (shown[r.more.of] ?? pageSize) + r.more.n };
			// The first of the new entries takes the focus, where "Show more" was.
			queueMicrotask(() => {
				const next = rows[at];
				if (next) focus(next.id);
			});
		} else toggle(r);
	}

	function expandAll() {
		depth = Infinity;
		toggled = {};
	}

	function collapseAll() {
		depth = 0;
		toggled = {};
		if (focused && rows.find((r) => r.id === focused)?.level !== 1) focused = null;
	}

	function onkeydown(e: KeyboardEvent, r: Row) {
		const i = index.get(r.id) ?? 0;
		const open = !!r.count && isOpen(r.id, r.level);
		switch (e.key) {
			case 'ArrowDown':
				if (rows[i + 1]) focus(rows[i + 1]!.id);
				break;
			case 'ArrowUp':
				if (rows[i - 1]) focus(rows[i - 1]!.id);
				break;
			case 'ArrowRight':
				if (r.count && !open) toggle(r, true);
				else if (open && rows[i + 1]) focus(rows[i + 1]!.id);
				break;
			case 'ArrowLeft':
				if (open) toggle(r, false);
				else if (r.parent) focus(r.parent);
				break;
			case 'Home':
				if (rows[0]) focus(rows[0].id);
				break;
			case 'End':
				if (rows.length) focus(rows[rows.length - 1]!.id);
				break;
			case 'Enter':
			case ' ':
				activate(r);
				break;
			case '*': {
				const add: Record<string, boolean> = {};
				for (const s of rows) if (s.parent === r.parent && s.count) add[s.id] = true;
				toggled = { ...toggled, ...add };
				break;
			}
			default:
				return;
		}
		e.preventDefault();
	}
</script>

<div class="tern-json {klass}">
	<div class="bar">
		<span class="title" id="tern-json-{uid}">{label}</span>
		<div class="tools">
			<button type="button" class="tool" onclick={expandAll}>{tb('tern.ui.json.expandAll')}</button>
			<button type="button" class="tool" onclick={collapseAll}>{tb('tern.ui.json.collapseAll')}</button>
			<CopyButton text={() => jsonCopyText(value)} label={tb('tern.ui.json.copy')} />
		</div>
	</div>
	<ul
		bind:this={root}
		class="tree"
		role="tree"
		aria-labelledby="tern-json-{uid}"
		style:max-height={maxHeight}
		onfocusin={() => (within = true)}
		onfocusout={(e) => {
			if (!root?.contains(e.relatedTarget as Node | null)) within = false;
		}}
	>
		{#each rows as r (r.id)}
			{const open = $derived(!!r.count && isOpen(r.id, r.level))}
			{const active = $derived(!r.more && (hovered === r.id || (within && focused === r.id)))}
			<li
				role="treeitem"
				data-id={r.id}
				aria-level={r.level}
				aria-setsize={r.size}
				aria-posinset={r.pos}
				aria-expanded={r.count ? open : undefined}
				aria-selected={!r.more && focused === r.id}
				aria-label={name(r)}
				tabindex={tabStop === r.id ? 0 : -1}
				class={{ more: !!r.more }}
				onkeydown={(e) => {
					if (e.target === e.currentTarget) onkeydown(e, r);
				}}
				onfocus={(e) => {
					if (e.target === e.currentTarget) focused = r.id;
				}}
				onpointerenter={() => (hovered = r.id)}
				onpointerleave={() => {
					if (hovered === r.id) hovered = null;
				}}
				onclick={() => {
					focused = r.id;
					activate(r);
				}}
			>
				<div class="row" style:padding-left="{(r.level - 1) * 1.125 + 0.375}rem">
					{#if r.more}
						<span class="chevron" aria-hidden="true"></span>
						<span class="show">{tb('tern.ui.json.more', { n: r.more.n })}</span>
					{:else}
						{#if r.count}
							<svg class={['chevron', { open }]} viewBox="0 0 16 16" aria-hidden="true"><path d="M6 4l4 4-4 4" /></svg>
						{:else}
							<span class="chevron" aria-hidden="true"></span>
						{/if}
						{#if r.key !== null}<span class={typeof r.key === 'number' ? 'index' : 'key'}>{jsonKey(r.key)}</span><span class="colon">:</span>{/if}
						<span class={['value', r.kind, { summary: r.count > 0 }]}>{summary(r)}</span>
						{#if active}
							<!-- Their clicks copy, and don't open or close the row. -->
							<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
							<span class="actions" onclick={(e) => e.stopPropagation()}>
								<CopyButton text={() => jsonCopyText(r.value)} label={tb('tern.ui.json.copyValue')} />
								<CopyButton text={jsonPath(r.segs)} label={tb('tern.ui.json.copyPath')} />
							</span>
						{/if}
					{/if}
				</div>
			</li>
		{/each}
	</ul>
</div>

<style>
	.tern-json {
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-code-bg);
		overflow: hidden;
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding: 0.3rem 0.4rem 0.3rem 0.875rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
	}
	.title {
		font-size: 0.8125rem;
		font-weight: 600;
	}
	.tools {
		display: flex;
		align-items: center;
		gap: 0.25rem;
	}
	.tool {
		height: 1.75rem;
		padding: 0 0.5rem;
		border: 0;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-muted);
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		cursor: pointer;
	}
	.tool:hover {
		background: var(--tern-surface-2);
		color: var(--tern-fg);
	}
	.tool:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	/* A gap keeps a hovered row apart from the focused one. */
	.tree {
		display: grid;
		gap: 2px;
		margin: 0;
		padding: 0.375rem;
		list-style: none;
		overflow: auto;
		font-family: var(--tern-font-mono);
		font-size: 0.78rem;
		position: relative;
	}
	li {
		outline: none;
		min-width: 0;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		height: 1.75rem;
		padding-right: 0.25rem;
		border-radius: var(--tern-radius-sm);
		white-space: nowrap;
		cursor: default;
	}
	li[aria-expanded] > .row,
	.more > .row {
		cursor: pointer;
	}
	/* The code background is close to surface-2, so hover darkens it instead. */
	.row:hover {
		background: color-mix(in oklch, var(--tern-fg) 6%, transparent);
	}
	/* The focused row stays chosen, as the one its copy buttons act on. */
	li[aria-selected='true'] > .row {
		background: var(--tern-accent-soft);
	}
	li:focus-visible > .row {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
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
	.key {
		flex: none;
		color: var(--tern-code-property);
	}
	.index {
		flex: none;
		color: var(--tern-muted);
		font-variant-numeric: tabular-nums;
	}
	.colon {
		flex: none;
		margin-left: -0.3rem;
		color: var(--tern-muted);
	}
	.value {
		flex: 0 1 auto;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		color: var(--tern-fg);
	}
	.string {
		color: var(--tern-code-string);
	}
	.number {
		color: var(--tern-code-number);
	}
	.boolean,
	.null {
		color: var(--tern-code-keyword);
	}
	.summary,
	.array,
	.object {
		color: var(--tern-muted);
		font-family: var(--tern-font);
		font-size: 0.75rem;
	}
	.actions {
		display: inline-flex;
		flex: none;
		gap: 0.125rem;
		margin-left: auto;
		font-family: var(--tern-font);
	}
	.actions :global(.tern-copy) {
		height: 1.5rem;
		min-width: 1.5rem;
	}
	.show {
		color: var(--tern-accent);
		font-family: var(--tern-font);
		font-size: 0.8125rem;
		font-weight: 550;
		text-decoration: underline;
		text-underline-offset: 2px;
	}
</style>
