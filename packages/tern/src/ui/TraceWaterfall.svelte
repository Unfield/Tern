<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { formatMs, serviceColors, spanTree, tickStep, ticks, traceBounds, type SpanNode, type TraceSpan } from './trace.js';

	type Props = {
		spans: TraceSpan[];
		/** Labels the waterfall. */
		label?: string;
		/** The chosen span's id; bind it. */
		selected?: string | null;
		/** The ids of spans whose children are hidden; bind it. */
		collapsed?: string[];
		/** Services in the order they take the chart colors, so a service keeps its color across traces. Others follow as they appear. */
		services?: string[];
		/** Replaces the panel that shows the chosen span. */
		detail?: Snippet<[TraceSpan]>;
		class?: string;
		onselect?: (span: TraceSpan) => void;
	};
	let { spans, label, selected = $bindable(null), collapsed = $bindable([]), services = [], detail, class: klass = '', onselect }: Props = $props();
	const uid = $props.id();

	let root = $state<HTMLUListElement>();
	let focused = $state<string | null>(null);

	const tree = $derived(spanTree(spans));
	const bounds = $derived(traceBounds(spans));
	const total = $derived(bounds.total || 1);
	const step = $derived(tickStep(total));
	const marks = $derived(ticks(total));
	const colors = $derived(serviceColors(spans, services));
	const shut = $derived(new Set(collapsed));
	const chosen = $derived(selected ? spans.find((s) => s.id === selected) : undefined);

	// The spans that show, in order, for rendering and the arrow keys.
	const rows = $derived.by(() => {
		const out: SpanNode[] = [];
		const walk = (list: SpanNode[]) => {
			for (const n of list) {
				out.push(n);
				if (!shut.has(n.span.id)) walk(n.children);
			}
		};
		walk(tree);
		return out;
	});
	const index = $derived(new Map(rows.map((n, i) => [n.span.id, i])));
	const tabStop = $derived(focused && index.has(focused) ? focused : selected && index.has(selected) ? selected : (rows[0]?.span.id ?? null));

	const pct = (ms: number) => (ms / total) * 100;
	const offset = (s: TraceSpan) => s.start - bounds.start;

	function name(s: TraceSpan): string {
		// In the order the row shows them, so the name holds the visible text.
		const shown = [s.name, s.service, s.status === 'error' ? tb('tern.ui.trace.error') : ''].filter(Boolean).join(', ');
		return tb('tern.ui.trace.span', { name: shown, duration: formatMs(s.duration), start: formatMs(offset(s)) });
	}

	function siblings(n: SpanNode): SpanNode[] {
		return n.parent ? n.parent.children : tree;
	}

	function toggle(n: SpanNode, open = shut.has(n.span.id)) {
		if (!n.children.length) return;
		const id = n.span.id;
		collapsed = open ? collapsed.filter((x) => x !== id) : [...collapsed.filter((x) => x !== id), id];
	}

	function focus(id: string) {
		focused = id;
		queueMicrotask(() => root?.querySelector<HTMLElement>(`[data-id="${CSS.escape(id)}"]`)?.focus());
	}

	function choose(n: SpanNode) {
		selected = n.span.id;
		onselect?.(n.span);
	}

	function onkeydown(e: KeyboardEvent, n: SpanNode) {
		const i = index.get(n.span.id) ?? 0;
		const open = n.children.length > 0 && !shut.has(n.span.id);
		switch (e.key) {
			case 'ArrowDown':
				if (rows[i + 1]) focus(rows[i + 1]!.span.id);
				break;
			case 'ArrowUp':
				if (rows[i - 1]) focus(rows[i - 1]!.span.id);
				break;
			case 'ArrowRight':
				if (n.children.length && !open) toggle(n, true);
				else if (open && n.children[0]) focus(n.children[0].span.id);
				break;
			case 'ArrowLeft':
				if (open) toggle(n, false);
				else if (n.parent) focus(n.parent.span.id);
				break;
			case 'Home':
				if (rows[0]) focus(rows[0].span.id);
				break;
			case 'End':
				if (rows.length) focus(rows[rows.length - 1]!.span.id);
				break;
			case 'Enter':
			case ' ':
				choose(n);
				break;
			case '*': {
				const ids = new Set(siblings(n).map((s) => s.span.id));
				collapsed = collapsed.filter((x) => !ids.has(x));
				break;
			}
			default:
				return;
		}
		e.preventDefault();
	}
</script>

{#snippet card(s: TraceSpan)}
	<p class="detail-title" id="tern-trace-{uid}-detail">{s.name}</p>
	<dl class="facts">
		{#if s.service}
			<div><dt>{tb('tern.ui.trace.service')}</dt><dd><span class="swatch" style:background={colors.get(s.service)} aria-hidden="true"></span>{s.service}</dd></div>
		{/if}
		<div><dt>{tb('tern.ui.trace.duration')}</dt><dd>{formatMs(s.duration)}</dd></div>
		<div><dt>{tb('tern.ui.trace.start')}</dt><dd>{formatMs(offset(s))}</dd></div>
		<div>
			<dt>{tb('tern.ui.trace.status')}</dt>
			<dd>
				{#if s.status === 'error'}
					<span class="err">{@render errorIcon()}{tb('tern.ui.trace.error')}</span>
				{:else}
					{tb('tern.ui.trace.ok')}
				{/if}
			</dd>
		</div>
	</dl>
	<p class="attrs-title">{tb('tern.ui.trace.attributes')}</p>
	{#if s.attributes && Object.keys(s.attributes).length}
		<dl class="attrs">
			{#each Object.entries(s.attributes) as [k, v] (k)}
				<div><dt>{k}</dt><dd class={typeof v}>{typeof v === 'string' ? v : String(v)}</dd></div>
			{/each}
		</dl>
	{:else}
		<p class="none">{tb('tern.ui.trace.noAttributes')}</p>
	{/if}
{/snippet}

{#snippet errorIcon()}
	<svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6.25" /><path d="M8 4.75v3.75M8 11h.01" /></svg>
{/snippet}

<div class="tern-trace {klass}">
	{#if rows.length === 0}
		<p class="empty">{tb('tern.ui.trace.empty')}</p>
	{:else}
		<div class="scroll">
			<div class="ruler" aria-hidden="true">
				<span></span>
				<div class="axis">
					{#each marks as m, i (i)}
						<span class={['tick', { first: i === 0, last: pct(m) > 92 }]} style:left="{pct(m)}%">{formatMs(m)}</span>
					{/each}
				</div>
			</div>
			<ul bind:this={root} class="rows" role="tree" aria-label={label ?? tb('tern.ui.trace.label')}>
				{#each rows as n (n.span.id)}
					{const s = $derived(n.span)}
					{const open = $derived(n.children.length > 0 && !shut.has(s.id))}
					{const end = $derived(pct(offset(s) + s.duration))}
					<li
						role="treeitem"
						data-id={s.id}
						aria-level={n.level}
						aria-setsize={siblings(n).length}
						aria-posinset={siblings(n).indexOf(n) + 1}
						aria-expanded={n.children.length ? open : undefined}
						aria-selected={selected === s.id}
						aria-label={name(s)}
						tabindex={tabStop === s.id ? 0 : -1}
						onkeydown={(e) => {
							if (e.target === e.currentTarget) onkeydown(e, n);
						}}
						onfocus={(e) => {
							if (e.target === e.currentTarget) focused = s.id;
						}}
						onclick={() => {
							focused = s.id;
							choose(n);
						}}
					>
						<div class={['row', { error: s.status === 'error' }]}>
							<div class="name" style:padding-left="{(n.level - 1) * 1 + 0.25}rem">
								{#if n.children.length}
									<!-- The chevron opens and closes; the rest of the row chooses. -->
									<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
									<span
										class="twisty"
										onclick={(e) => {
											e.stopPropagation();
											focused = s.id;
											toggle(n);
										}}><svg class={['chevron', { open }]} viewBox="0 0 16 16" aria-hidden="true"><path d="M6 4l4 4-4 4" /></svg></span
									>
								{:else}
									<span class="twisty"></span>
								{/if}
								<span class="swatch" style:background={s.service ? colors.get(s.service) : 'var(--tern-border-strong)'}></span>
								<span class="label" title={s.name}>{s.name}</span>
								{#if s.service}<span class="service">{s.service}</span>{/if}
								{#if s.status === 'error'}<span class="err">{@render errorIcon()}{tb('tern.ui.trace.error')}</span>{/if}
							</div>
							<div class="track" style:background-size="{pct(step)}% 100%">
								<span class="bar" style:left="{pct(offset(s))}%" style:width="{pct(s.duration)}%" style:background={s.service ? colors.get(s.service) : 'var(--tern-muted)'}></span>
								<span class="dur" style:left="calc({end}% + 0.375rem)">{formatMs(s.duration)}</span>
							</div>
						</div>
					</li>
				{/each}
			</ul>
		</div>
		{#if chosen}
			<div class="detail" role="region" aria-labelledby={detail ? undefined : `tern-trace-${uid}-detail`} aria-label={detail ? chosen.name : undefined}>
				{#if detail}{@render detail(chosen)}{:else}{@render card(chosen)}{/if}
			</div>
		{:else}
			<p class="detail hint">{tb('tern.ui.trace.pick')}</p>
		{/if}
	{/if}
</div>

<style>
	.tern-trace {
		--tern-trace-name: minmax(11rem, 36%);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-surface);
		overflow: hidden;
		font-size: 0.8125rem;
	}
	.scroll {
		overflow-x: auto;
		position: relative;
	}
	.ruler,
	.row {
		display: grid;
		grid-template-columns: var(--tern-trace-name) 1fr;
		min-width: 36rem;
	}
	.ruler {
		height: 1.75rem;
		padding: 0 0.25rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface-2);
		color: var(--tern-muted);
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
	}
	.axis {
		position: relative;
		margin: 0 4.5rem 0 0.75rem;
	}
	.tick {
		position: absolute;
		top: 0;
		bottom: 0;
		display: flex;
		align-items: center;
		translate: -50% 0;
		white-space: nowrap;
	}
	.tick.first {
		translate: 0 0;
	}
	.tick.last {
		translate: -100% 0;
	}
	/* A gap keeps a hovered row apart from the selected one. */
	.rows {
		display: grid;
		gap: 2px;
		margin: 0;
		padding: 0.25rem;
		list-style: none;
	}
	li {
		outline: none;
	}
	.row {
		height: 1.875rem;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.row:hover {
		background: var(--tern-surface-2);
	}
	li:focus-visible > .row {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	li[aria-selected='true'] > .row {
		background: var(--tern-accent-soft);
	}
	li[aria-selected='true'] .label {
		font-weight: 600;
	}
	.name {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		min-width: 0;
		padding-right: 0.5rem;
	}
	.twisty {
		display: grid;
		place-items: center;
		flex: none;
		width: 1rem;
		height: 1rem;
	}
	.chevron {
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
	.swatch {
		display: inline-block;
		flex: none;
		width: 0.625rem;
		height: 0.625rem;
		border-radius: 2px;
	}
	.label {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.service {
		flex: none;
		color: var(--tern-muted);
		font-size: 0.75rem;
	}
	.err {
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: 0.2rem;
		color: color-mix(in oklab, var(--tern-danger) 85%, var(--tern-fg));
		font-size: 0.75rem;
		font-weight: 600;
	}
	.err svg {
		width: 0.875rem;
		height: 0.875rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
	}
	.track {
		position: relative;
		margin: 0 4.5rem 0 0.75rem;
		background-image: linear-gradient(to right, var(--tern-border) 1px, transparent 1px);
		background-repeat: repeat-x;
	}
	.bar {
		position: absolute;
		top: 50%;
		height: 0.75rem;
		min-width: 2px;
		translate: 0 -50%;
		border-radius: 3px;
	}
	.error .bar {
		box-shadow: 0 0 0 1.5px var(--tern-surface), 0 0 0 3px var(--tern-danger);
	}
	.dur {
		position: absolute;
		top: 50%;
		translate: 0 -50%;
		color: var(--tern-muted);
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.empty,
	.hint {
		margin: 0;
		padding: 1rem;
		color: var(--tern-muted);
	}
	.detail {
		border-top: 1px solid var(--tern-border);
		padding: 0.875rem 1rem 1rem;
	}
	.detail-title {
		margin: 0 0 0.625rem;
		font-weight: 600;
		font-size: 0.875rem;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.75rem;
		margin: 0;
	}
	.facts dt,
	.attrs-title {
		color: var(--tern-muted);
		font-size: 0.75rem;
	}
	.facts dd {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
	.attrs-title {
		margin: 0.875rem 0 0.375rem;
	}
	.attrs {
		display: grid;
		grid-template-columns: minmax(8rem, max-content) 1fr;
		margin: 0;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius-sm);
		background: var(--tern-code-bg);
		font-family: var(--tern-font-mono);
		font-size: 0.75rem;
	}
	.attrs div {
		display: contents;
	}
	.attrs dt,
	.attrs dd {
		margin: 0;
		padding: 0.3rem 0.625rem;
		border-top: 1px solid var(--tern-border);
		overflow-wrap: anywhere;
	}
	.attrs div:first-child dt,
	.attrs div:first-child dd {
		border-top: 0;
	}
	.attrs dt {
		color: var(--tern-code-property);
	}
	.attrs .string {
		color: var(--tern-code-string);
	}
	.attrs .number {
		color: var(--tern-code-number);
	}
	.attrs .boolean {
		color: var(--tern-code-keyword);
	}
	.none {
		margin: 0;
		color: var(--tern-muted);
	}
</style>
