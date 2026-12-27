<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native, pan, type PanEvent } from '../device/index.js';
	import Menu from './Menu.svelte';
	import type { MenuItem } from './menu.js';
	import { dropIndex, estimateDrop, keyTarget, locate, moveCard, type KanbanCard, type KanbanColumn, type KanbanID, type KanbanMove, type Place } from './kanban.js';

	type Props = {
		/** The columns and their cards; bind it, and it changes as cards move. */
		columns: KanbanColumn[];
		/** Names the board for screen readers. */
		label?: string;
		/** A card's content; its title and description by default. */
		card?: Snippet<[KanbanCard]>;
		/** Runs after a card moved, by drag and drop, the keyboard or its menu. */
		onmove?: (move: KanbanMove) => void;
		class?: string;
	};
	let { columns = $bindable(), label, card: cardSnippet, onmove, class: klass = '' }: Props = $props();

	const uid = $props.id();
	const id = `tern-kanban-${uid}`;
	// Column and card sizes in CSS pixels, for drags natively (see estimateDrop).
	const COLUMN = 272;
	const GAP = 12;
	const CARD = 84;

	let board = $state<HTMLDivElement>();
	let message = $state('');

	// Keyboard: the picked-up card, where it started and the board before.
	let picked = $state<{ id: KanbanID; from: Place; before: KanbanColumn[] } | null>(null);
	let refocusing = false;

	// Pointer: the dragged card, how far it moved, and where it would land.
	let drag = $state<{ id: KanbanID; from: Place; dx: number; dy: number; target: Place } | null>(null);
	let measured: { cols: DOMRect[]; mids: number[][]; scroll: number } | null = null;

	const title = (cardId: KanbanID) => columns.flatMap((c) => c.cards).find((c) => c.id === cardId)?.title ?? '';
	const where = (p: Place) => tb('tern.ui.kanban.position', { column: columns[p.col]!.title, n: p.index + 1, count: columns[p.col]!.cards.length });

	function commit(cardId: KanbanID, from: Place, to: Place) {
		const fromCol = columns[from.col]!.id;
		if (from.col === to.col && from.index === to.index) return;
		columns = moveCard(columns, cardId, to.col, to.index);
		onmove?.({ id: cardId, from: fromCol, to: columns[to.col]!.id, index: to.index });
	}

	async function refocus(cardId: KanbanID) {
		refocusing = true;
		await tick();
		board?.querySelector<HTMLElement>(`[data-card="${CSS?.escape ? CSS.escape(String(cardId)) : String(cardId)}"] .grab`)?.focus();
		refocusing = false;
	}

	function drop() {
		if (!picked) return;
		const at = locate(columns, picked.id);
		const before = locate(picked.before, picked.id);
		if (at && before && (at.col !== before.col || at.index !== before.index)) {
			onmove?.({ id: picked.id, from: picked.before[before.col]!.id, to: columns[at.col]!.id, index: at.index });
		}
		message = tb('tern.ui.kanban.dropped', { card: title(picked.id), position: at ? where(at) : '' });
		picked = null;
	}

	function onkeydown(e: KeyboardEvent, cardId: KanbanID) {
		if (e.key === ' ' || e.key === 'Enter') {
			e.preventDefault();
			if (picked) return drop();
			const from = locate(columns, cardId);
			if (!from) return;
			picked = { id: cardId, from, before: columns };
			message = tb('tern.ui.kanban.picked', { card: title(cardId), position: where(from) });
			return;
		}
		if (!picked || picked.id !== cardId) return;
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			columns = picked.before;
			message = tb('tern.ui.kanban.cancelled', { card: title(cardId) });
			picked = null;
			refocus(cardId);
			return;
		}
		const from = locate(columns, cardId);
		if (!from) return;
		const to = keyTarget(columns, from, e.key);
		if (!to) return;
		e.preventDefault();
		if (to.col === from.col && to.index === from.index) return;
		columns = moveCard(columns, cardId, to.col, to.index);
		message = where(locate(columns, cardId)!);
		refocus(cardId);
	}

	function measure(cardId: KanbanID) {
		if (!board) return null;
		const cols = [...board.querySelectorAll<HTMLElement>('[data-column]')].map((el) => el.getBoundingClientRect());
		if (!cols.length || cols[0]!.width === 0) return null; // Tern Native: nothing to measure
		const mids = [...board.querySelectorAll<HTMLElement>('[data-column]')].map((col) =>
			[...col.querySelectorAll<HTMLElement>('[data-card]')]
				.filter((el) => el.dataset.card !== String(cardId))
				.map((el) => {
					const r = el.getBoundingClientRect();
					return r.top + r.height / 2;
				})
		);
		return { cols, mids, scroll: board.scrollLeft };
	}

	function target(e: PanEvent, from: Place): Place {
		if (!measured || !board) return estimateDrop(columns, from, e.dx, e.dy, COLUMN + GAP, CARD);
		const x = e.x + (board.scrollLeft - measured.scroll);
		let col = measured.cols.findIndex((r) => x >= r.left && x <= r.right);
		if (col < 0) {
			const d = measured.cols.map((r) => Math.abs(x - (r.left + r.right) / 2));
			col = d.indexOf(Math.min(...d));
		}
		return { col, index: dropIndex(measured.mids[col]!, e.y) };
	}

	function dragged(e: PanEvent, cardId: KanbanID) {
		if (picked) return;
		if (e.phase === 'start') {
			const from = locate(columns, cardId);
			if (!from) return;
			measured = measure(cardId);
			drag = { id: cardId, from, dx: 0, dy: 0, target: { col: from.col, index: from.index } };
			return;
		}
		if (!drag || drag.id !== cardId) return;
		if (e.phase === 'move') {
			drag.dx = e.dx;
			drag.dy = e.dy;
			drag.target = target(e, drag.from);
			// Near the board's edge, scroll it.
			if (board && measured) {
				const r = board.getBoundingClientRect();
				if (e.x < r.left + 40) board.scrollLeft -= 12;
				else if (e.x > r.right - 40) board.scrollLeft += 12;
			}
			return;
		}
		const d = drag;
		drag = null;
		measured = null;
		// A press without a move is a tap: nothing moves.
		if (e.phase === 'cancel' || Math.hypot(e.dx, e.dy) < 4) return;
		commit(cardId, d.from, d.target);
		const at = locate(columns, cardId);
		message = tb('tern.ui.kanban.dropped', { card: title(cardId), position: at ? where(at) : '' });
	}

	function menu(c: KanbanCard): MenuItem[] {
		const at = locate(columns, c.id);
		if (!at) return [];
		const items: MenuItem[] = [];
		if (at.index > 0) items.push({ label: tb('tern.ui.kanban.moveUp'), onselect: () => commitAndSay(c.id, at, { col: at.col, index: at.index - 1 }) });
		if (at.index < columns[at.col]!.cards.length - 1) items.push({ label: tb('tern.ui.kanban.moveDown'), onselect: () => commitAndSay(c.id, at, { col: at.col, index: at.index + 1 }) });
		const others = columns.map((col, i) => ({ col, i })).filter(({ i }) => i !== at.col);
		if (items.length && others.length) items.push({ separator: true });
		for (const { col, i } of others) items.push({ label: tb('tern.ui.kanban.moveTo', { column: col.title }), onselect: () => commitAndSay(c.id, at, { col: i, index: col.cards.length }) });
		return items;
	}
	function commitAndSay(cardId: KanbanID, from: Place, to: Place) {
		commit(cardId, from, to);
		const at = locate(columns, cardId);
		message = tb('tern.ui.kanban.dropped', { card: title(cardId), position: at ? where(at) : '' });
	}

	// The drop marker's index among a column's other cards; -1 for none.
	function markerAt(col: number): number {
		if (!drag || drag.target.col !== col) return -1;
		return drag.target.index;
	}
	// A column's cards, each with whether the drop marker goes before it.
	function rows(col: number) {
		const m = markerAt(col);
		let k = 0;
		return columns[col]!.cards.map((c) => {
			if (drag?.id === c.id) return { card: c, before: false };
			return { card: c, before: m === k++ };
		});
	}
</script>

<div class="tern-kanban {klass}" bind:this={board} role="region" aria-label={label ?? tb('tern.ui.kanban.label')}>
	{#each columns as column, ci (column.id)}
		{const over = $derived(column.limit !== undefined && column.cards.length > column.limit)}
		{const marker = $derived(markerAt(ci))}
		<section class={['column', { over }]} data-column={column.id} aria-labelledby="{id}-col-{ci}">
			<header>
				<h3 id="{id}-col-{ci}">{column.title}</h3>
				<span class={['count', { over }]}>
					{#if column.limit !== undefined}
						{column.cards.length}/{column.limit}<span class="tern-sr-only">{over ? `, ${tb('tern.ui.kanban.overLimit')}` : ''}</span>
					{:else}
						{column.cards.length}
					{/if}
				</span>
			</header>
			<ul class="cards" aria-labelledby="{id}-col-{ci}">
				{#each rows(ci) as r (r.card.id)}
					{#if r.before}<li class="marker" aria-hidden="true"></li>{/if}
					{@render item(r.card)}
				{/each}
				{#if marker >= 0 && marker >= column.cards.length - (drag?.from.col === ci ? 1 : 0)}<li class="marker" aria-hidden="true"></li>{/if}
				{#if column.cards.length === 0 && marker < 0}<li class="none">{tb('tern.ui.kanban.empty')}</li>{/if}
			</ul>
		</section>
	{/each}
	<span class="tern-sr-only" id="{id}-help">{tb('tern.ui.kanban.help')}</span>
	<span class="tern-sr-only" aria-live="assertive">{message}</span>
</div>

{#snippet item(c: KanbanCard)}
	{const dragging = $derived(drag?.id === c.id)}
	<li class={['card', { dragging, picked: picked?.id === c.id }]} data-card={c.id} style:translate={dragging ? `${drag!.dx}px ${drag!.dy}px` : undefined}>
		{#if native}
			<!-- Natively a button takes no drag (a box does), and the card's menu moves it for VoiceOver and TalkBack. -->
			<div class="grab" aria-hidden="true" {@attach pan((e) => dragged(e, c.id))}>
				<svg viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><circle cx="6" cy="4" r="1.2" /><circle cx="10" cy="4" r="1.2" /><circle cx="6" cy="8" r="1.2" /><circle cx="10" cy="8" r="1.2" /><circle cx="6" cy="12" r="1.2" /><circle cx="10" cy="12" r="1.2" /></svg>
			</div>
		{:else}
			<button
				type="button"
				class="grab"
				aria-label={tb('tern.ui.kanban.grab', { card: c.title })}
				aria-describedby="{id}-help"
				aria-pressed={picked?.id === c.id}
				{@attach pan((e) => dragged(e, c.id))}
				onkeydown={(e) => onkeydown(e, c.id)}
				onblur={() => {
					if (picked?.id === c.id && !refocusing) drop();
				}}
			>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><circle cx="6" cy="4" r="1.2" /><circle cx="10" cy="4" r="1.2" /><circle cx="6" cy="8" r="1.2" /><circle cx="10" cy="8" r="1.2" /><circle cx="6" cy="12" r="1.2" /><circle cx="10" cy="12" r="1.2" /></svg>
			</button>
		{/if}
		<div class="body">
			{#if cardSnippet}
				{@render cardSnippet(c)}
			{:else}
				<span class="title">{c.title}</span>
				{#if c.description}<span class="description">{c.description}</span>{/if}
			{/if}
		</div>
		<Menu items={menu(c)} variant="ghost" size="sm" align="end" label={tb('tern.ui.kanban.actions', { card: c.title })} class="more">
			<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><circle cx="3.5" cy="8" r="1.3" /><circle cx="8" cy="8" r="1.3" /><circle cx="12.5" cy="8" r="1.3" /></svg>
		</Menu>
	</li>
{/snippet}

<style>
	/* Positioned, so the screen reader texts inside scroll with it rather than widen the page. */
	.tern-kanban {
		position: relative;
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: 272px;
		gap: 12px;
		align-items: start;
		overflow-x: auto;
		padding-bottom: 0.5rem;
		color: var(--tern-fg);
	}
	.column {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		min-width: 0;
		padding: 0.625rem;
		background: var(--tern-surface-2);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding: 0 0.25rem;
	}
	h3 {
		margin: 0;
		font-size: 0.875rem;
		font-weight: 600;
	}
	.count {
		padding: 0 0.45rem;
		font-size: 0.75rem;
		font-weight: 600;
		line-height: 1.25rem;
		color: var(--tern-muted);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: 999px;
	}
	.count.over {
		color: var(--tern-danger);
		border-color: var(--tern-danger);
	}
	.cards {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		min-height: 3rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.card {
		position: relative;
		display: flex;
		align-items: flex-start;
		gap: 0.25rem;
		padding: 0.5rem 0.25rem 0.5rem 0.125rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius-sm);
		box-shadow: var(--tern-shadow);
	}
	.card.dragging {
		z-index: 10;
		opacity: 0.92;
		box-shadow: var(--tern-shadow-lg);
	}
	/* Natively a new z-index moves the view, which ends the drag. */
	@media (display-mode: native) {
		.card.dragging {
			z-index: auto;
		}
	}
	.card.picked {
		border-color: var(--tern-accent);
		box-shadow:
			0 0 0 2px color-mix(in oklch, var(--tern-ring) 40%, transparent),
			var(--tern-shadow-lg);
	}
	.grab {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		padding: 0;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: grab;
		touch-action: none;
	}
	.grab:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.grab:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.dragging .grab {
		cursor: grabbing;
	}
	.body {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		padding-top: 0.25rem;
		font-size: 0.875rem;
		overflow-wrap: anywhere;
	}
	.title {
		font-weight: 550;
	}
	.description {
		color: var(--tern-muted);
		font-size: 0.8125rem;
	}
	/* The dots say it's a menu; no chevron after them. */
	.card :global(.more button > svg:last-child:not(:first-child)) {
		display: none;
	}
	.card :global(.more) {
		flex: none;
	}
	.marker {
		height: 3px;
		margin: -2px 0;
		border-radius: 2px;
		background: var(--tern-accent);
	}
	.none {
		padding: 0.75rem;
		font-size: 0.8125rem;
		color: var(--tern-muted);
		text-align: center;
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
	}
</style>
