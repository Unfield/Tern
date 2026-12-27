<script lang="ts" generics="Row">
	import { tb } from '../runtime/i18n.svelte.js';
	import type { Snippet } from 'svelte';
	import type { Column } from './table.js';


	type Props = {
		columns: Column<Row>[];
		rows: Row[];
		/** A caption for the table; say what it lists. Hidden visually with hideCaption. */
		caption: string;
		hideCaption?: boolean;
		/** A stable key for each row. */
		key?: (row: Row) => string | number;
		/** Shown in place of rows when there are none. */
		empty?: string;
		/** Buttons at the end of each row, such as Remove, under a column header screen readers read as Actions. */
		actions?: Snippet<[Row]>;
		/** phone: on phones each row is a card, with each value beside its column's name. */
		stack?: 'phone';
		class?: string;
	};
	let { columns, rows, caption, hideCaption = false, key = (r) => JSON.stringify(r), empty: emptyProp, actions, stack, class: klass = '' }: Props = $props();
	const empty = $derived(emptyProp ?? tb('tern.ui.table.empty'));
</script>

<!-- A semantic table, with a caption, column headers and numeric alignment. -->
<div class={['tern-table-wrap', klass, { 'tern-stack-phone': stack === 'phone' }]}>
	<table class="tern-table">
		<caption class={{ 'tern-sr-only': hideCaption }}>{caption}</caption>
		<thead>
			<tr>
				{#each columns as col (col.key)}<th scope="col" style:text-align={col.align} style:width={col.width}>{col.header}</th>{/each}
				{#if actions}<th scope="col"><span class="tern-sr-only">{tb('tern.ui.dataTable.actions')}</span></th>{/if}
			</tr>
		</thead>
		<tbody>
			{#each rows as row (key(row))}
				<tr>
					{#each columns as col (col.key)}
						<td style:text-align={col.align}>
							{#if stack}
								{#if col.header}<span class="tern-cell-label" aria-hidden="true">{col.header}</span>{/if}
								<div class="tern-cell-value">{#if col.cell}{@render col.cell(row)}{:else}{row[col.key] ?? ''}{/if}</div>
							{:else if col.cell}{@render col.cell(row)}{:else}{row[col.key] ?? ''}{/if}
						</td>
					{/each}
					{#if actions}<td class="actions">{@render actions(row)}</td>{/if}
				</tr>
			{:else}
				<tr><td colspan={columns.length + (actions ? 1 : 0)} class="empty">{empty}</td></tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.tern-table-wrap {
		overflow-x: auto;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-surface);
		position: relative;
	}
	caption {
		padding: 0.75rem;
		text-align: start;
		font-weight: 600;
		color: var(--tern-fg);
	}
	td {
		font-variant-numeric: tabular-nums;
	}
	.tern-table-wrap :global(tbody tr:last-child td) {
		border-bottom: 0;
	}
	@media (max-width: 40rem) {
		.tern-stack-phone {
			overflow: visible;
			border: 0;
			border-radius: 0;
			background: transparent;
		}
		.tern-stack-phone .actions {
			display: flex;
			justify-content: flex-end;
		}
		.tern-stack-phone .empty {
			background: var(--tern-surface);
			border: 1px solid var(--tern-border);
			border-radius: var(--tern-radius);
		}
	}
	.actions {
		text-align: end;
		white-space: nowrap;
	}
	.empty {
		padding: 2rem;
		text-align: center;
		color: var(--tern-muted);
	}
</style>
