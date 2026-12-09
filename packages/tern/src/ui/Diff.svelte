<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { tb } from '../runtime/i18n.svelte.js';
	import { highlight, type Token } from './code.js';
	import { diffLines, hunks, type DiffLine } from './diff.js';

	type Props = {
		before: string;
		after: string;
		/** Highlights both sides, as CodeBlock does. */
		language?: string;
		/** A file name or caption, shown above. */
		title?: string;
		/** Unchanged lines kept around each change; the rest fold away. */
		context?: number;
		class?: string;
	};
	let { before, after, language = 'text', title, context = 3, class: klass = '' }: Props = $props();
	const uid = $props.id();

	const lines = $derived(diffLines(before, after));
	const parts = $derived(hunks(lines, context));
	const added = $derived(lines.filter((l) => l.kind === 'add').length);
	const removed = $derived(lines.filter((l) => l.kind === 'del').length);
	const oldTokens = $derived(highlight(before, language));
	const newTokens = $derived(highlight(after, language));
	const unfolded = new SvelteSet<number>();

	function tokens(l: DiffLine): Token[] {
		return (l.kind === 'del' ? oldTokens[l.old! - 1] : newTokens[l.new! - 1]) ?? [{ kind: 'plain', text: l.text }];
	}
</script>

<figure class="tern-diff {klass}">
	<figcaption>
		<span class="title" id="tern-diff-{uid}">{title ?? tb('tern.ui.diff.label')}</span>
		<span class="stats">
			<span class="plus">+{added}</span>
			<span class="minus">−{removed}</span>
			<span class="tern-sr-only">{tb('tern.ui.diff.summary', { added, removed })}</span>
		</span>
	</figcaption>
	{#if lines.length === 0 || (added === 0 && removed === 0)}
		<p class="none">{tb('tern.ui.diff.none')}</p>
	{:else}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<div class="scroll" tabindex="0" role="region" aria-labelledby="tern-diff-{uid}">
			<table>
				<tbody>
					{#each parts as part, p (p)}
						{#if part.kind === 'gap' && !unfolded.has(p)}
							<tr class="gap">
								<td colspan="4">
									<button type="button" onclick={() => unfolded.add(p)}>
										<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M5 6l3-3 3 3M5 10l3 3 3-3" /></svg>
										{tb('tern.ui.diff.unchanged', { count: part.lines.length })}
									</button>
								</td>
							</tr>
						{:else}
							{#each part.lines as l, i (i)}
								<tr class={l.kind}>
									<td class="n" aria-hidden="true">{l.old ?? ''}</td>
									<td class="n" aria-hidden="true">{l.new ?? ''}</td>
									<td class="sign" aria-hidden="true">{l.kind === 'add' ? '+' : l.kind === 'del' ? '−' : ''}</td>
									<td class="code"
										>{#if l.kind === 'add'}<ins><span class="tern-sr-only">{tb('tern.ui.diff.added')} </span>{#each tokens(l) as t, j (j)}{#if t.kind === 'plain'}{t.text}{:else}<span class="t-{t.kind}"
															>{t.text}</span
														>{/if}{/each}</ins
											>{:else if l.kind === 'del'}<del><span class="tern-sr-only">{tb('tern.ui.diff.removed')} </span>{#each tokens(l) as t, j (j)}{#if t.kind === 'plain'}{t.text}{:else}<span
															class="t-{t.kind}">{t.text}</span
														>{/if}{/each}</del
											>{:else}{#each tokens(l) as t, j (j)}{#if t.kind === 'plain'}{t.text}{:else}<span class="t-{t.kind}">{t.text}</span>{/if}{/each}{/if}</td
									>
								</tr>
							{/each}
						{/if}
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</figure>

<style>
	.tern-diff {
		margin: 0;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-code-bg);
		overflow: hidden;
	}
	figcaption {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0.5rem 0.875rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
		font-size: 0.8125rem;
	}
	.title {
		font-family: var(--tern-font-mono);
		font-size: 0.78rem;
		font-weight: 550;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.stats {
		display: flex;
		gap: 0.5rem;
		font-family: var(--tern-font-mono);
		font-size: 0.78rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.plus {
		color: var(--tern-code-string);
	}
	.minus {
		color: color-mix(in oklch, var(--tern-danger) 85%, var(--tern-fg));
	}
	.none {
		margin: 0;
		padding: 1rem;
		color: var(--tern-muted);
		font-size: 0.875rem;
	}
	.scroll {
		overflow-x: auto;
		position: relative;
	}
	.scroll:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-family: var(--tern-font-mono);
		font-size: 0.78rem;
		line-height: 1.6;
	}
	td {
		padding: 0;
		vertical-align: top;
	}
	.n {
		width: 1%;
		min-width: 2.5ch;
		padding: 0 0.375rem 0 0.75rem;
		text-align: right;
		color: var(--tern-muted);
		user-select: none;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.sign {
		width: 1%;
		padding: 0 0.25rem 0 0.5rem;
		user-select: none;
		color: var(--tern-muted);
	}
	.code {
		padding-right: 1rem;
		white-space: pre;
		color: var(--tern-fg);
	}
	ins,
	del {
		text-decoration: none;
	}
	.add {
		background: var(--tern-code-added);
	}
	.add .sign {
		color: var(--tern-code-string);
	}
	.del {
		background: var(--tern-code-removed);
	}
	.del .sign {
		color: color-mix(in oklch, var(--tern-danger) 85%, var(--tern-fg));
	}
	.gap td {
		background: var(--tern-surface-2);
	}
	.gap button {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		width: 100%;
		padding: 0.2rem 0.875rem;
		border: 0;
		background: transparent;
		color: var(--tern-muted);
		font: inherit;
		font-family: var(--tern-font);
		font-size: 0.75rem;
		cursor: pointer;
	}
	.gap button:hover {
		color: var(--tern-fg);
		background: color-mix(in oklch, var(--tern-fg) 5%, transparent);
	}
	.gap button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.gap svg {
		width: 0.85rem;
		height: 0.85rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.t-comment {
		color: var(--tern-code-comment);
		font-style: italic;
	}
	.t-string {
		color: var(--tern-code-string);
	}
	.t-number,
	.t-literal {
		color: var(--tern-code-number);
	}
	.t-keyword {
		color: var(--tern-code-keyword);
	}
	.t-function {
		color: var(--tern-code-function);
	}
	.t-type,
	.t-tag {
		color: var(--tern-code-type);
	}
	.t-attr,
	.t-property,
	.t-variable {
		color: var(--tern-code-property);
	}
	.t-punct {
		color: var(--tern-muted);
	}
</style>
