<script lang="ts" module>
	export interface LogLine {
		text: string;
		/** Shown before the text: a time such as '14:02:11'. */
		time?: string;
		level?: 'debug' | 'info' | 'warn' | 'error';
	}
</script>

<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { parseAnsi, stripAnsi } from './ansi.js';
	import CopyButton from './CopyButton.svelte';
	import VirtualList from './VirtualList.svelte';

	type Props = {
		/** The lines, as text with ANSI codes or as LogLine. Append to stream. */
		lines: (string | LogLine)[];
		/** Labels the log, and is shown above it. */
		title: string;
		/** The title's heading level, to fit the page's outline. */
		level?: 2 | 3 | 4;
		height?: string;
		lineNumbers?: boolean;
		/** Shows a search field that narrows the lines. */
		search?: boolean;
		/** Follows new lines while scrolled to the end; bind it. */
		follow?: boolean;
		/** Shown while there are no lines. */
		empty?: string;
		class?: string;
	};
	let { lines, title, level = 3, height = '24rem', lineNumbers = true, search = true, follow = $bindable(true), empty, class: klass = '' }: Props = $props();
	const rowHeight = 20;

	let list = $state<VirtualList<Row>>();
	let atEnd = $state(true);
	let query = $state('');

	type Row = { n: number; line: LogLine; plain: string };
	const rows = $derived(
		lines.map((l, i): Row => {
			const line = typeof l === 'string' ? { text: l } : l;
			return { n: i + 1, line, plain: stripAnsi(line.text) };
		})
	);
	const needle = $derived(query.trim().toLowerCase());
	const shown = $derived(needle ? rows.filter((r) => r.plain.toLowerCase().includes(needle)) : rows);
	const digits = $derived(String(lines.length).length);

	function marks(text: string): { text: string; hit: boolean }[] {
		if (!needle) return [{ text, hit: false }];
		const out: { text: string; hit: boolean }[] = [];
		const low = text.toLowerCase();
		let at = 0;
		for (let i = low.indexOf(needle); i >= 0; i = low.indexOf(needle, i + needle.length)) {
			if (i > at) out.push({ text: text.slice(at, i), hit: false });
			out.push({ text: text.slice(i, i + needle.length), hit: true });
			at = i + needle.length;
		}
		if (at < text.length) out.push({ text: text.slice(at), hit: false });
		return out;
	}

	function jump() {
		follow = true;
		list?.scrollToEnd();
	}
</script>

<div class="tern-log {klass}">
	<header>
		<svelte:element this={`h${level}`} class="title">{title}</svelte:element>
		<div class="tools">
			{#if search}
				<input type="search" class="search" placeholder={tb('tern.ui.log.search')} aria-label={tb('tern.ui.log.search')} bind:value={query} />
				{#if needle}<span class="count" role="status">{tb('tern.ui.log.matches', { count: shown.length })}</span>{/if}
			{/if}
			<button type="button" class="tool" aria-pressed={follow} onclick={() => (follow ? (follow = false) : jump())}>
				<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v9m0 0L4.5 8.5M8 12l3.5-3.5M3.5 13.5h9" /></svg>
				{tb('tern.ui.log.follow')}
			</button>
			<CopyButton text={() => shown.map((r) => r.plain).join('\n')} label={tb('tern.ui.log.copy')} />
		</div>
	</header>
	<div class="body">
		{#if shown.length === 0}
			<p class="empty" style:height>{needle ? tb('tern.ui.log.nomatch') : (empty ?? tb('tern.ui.log.empty'))}</p>
		{:else}
			<VirtualList
				bind:this={list}
				bind:atEnd
				items={shown}
				{rowHeight}
				{height}
				label={title}
				follow={follow && !needle}
				onscroll={() => {
					if (!atEnd && follow && !needle) follow = false;
				}}
			>
				{#snippet row(r)}
					<div class="line {r.line.level ?? ''}">
						{#if lineNumbers}<span class="n" style:width="{digits}ch" aria-hidden="true">{r.n}</span>{/if}
						{#if r.line.time}<span class="time">{r.line.time}</span>{/if}
						<span class="text"
							>{#if needle}{#each marks(r.plain) as m, i (i)}{#if m.hit}<mark>{m.text}</mark>{:else}{m.text}{/if}{/each}{:else}{#each parseAnsi(r.line.text) as s, i (i)}{#if s.classes || s.style}<span
											class={s.classes}
											style={s.style || undefined}>{s.text}</span
										>{:else}{s.text}{/if}{/each}{/if}</span
						>
					</div>
				{/snippet}
			</VirtualList>
			{#if !atEnd && !needle}
				<button type="button" class="latest" onclick={jump}>
					<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10m0 0l-4-4m4 4l4-4" /></svg>
					{tb('tern.ui.log.latest')}
				</button>
			{/if}
		{/if}
	</div>
</div>

<style>
	.tern-log {
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-code-bg);
		overflow: hidden;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding: 0.375rem 0.5rem 0.375rem 0.875rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
	}
	.title {
		margin: 0;
		font-size: 0.8125rem;
		font-weight: 600;
	}
	.tools {
		display: flex;
		align-items: center;
		gap: 0.375rem;
	}
	.search {
		width: 11rem;
		height: 1.75rem;
		box-sizing: border-box;
		padding: 0 0.6rem;
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		background: var(--tern-surface);
		color: var(--tern-fg);
		font: inherit;
		font-size: 0.8125rem;
	}
	.search:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.count {
		font-size: 0.75rem;
		color: var(--tern-muted);
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}
	.tool {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		height: 1.75rem;
		padding: 0 0.5rem;
		border: 1px solid transparent;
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
	.tool[aria-pressed='true'] {
		background: var(--tern-accent-soft);
		color: var(--tern-fg);
	}
	.tool:focus-visible,
	.latest:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	svg {
		width: 0.9rem;
		height: 0.9rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.body {
		position: relative;
		font-family: var(--tern-font-mono);
		font-size: 0.78rem;
	}
	.body :global(.tern-virtual) {
		padding: 0.25rem 0;
	}
	.empty {
		display: grid;
		place-items: center;
		margin: 0;
		color: var(--tern-muted);
		font-family: var(--tern-font);
		font-size: 0.875rem;
	}
	.line {
		display: flex;
		gap: 1rem;
		height: 100%;
		align-items: center;
		padding: 0 1rem 0 0.875rem;
		line-height: 20px;
		white-space: pre;
		color: var(--tern-fg);
	}
	.line:hover {
		background: color-mix(in oklch, var(--tern-fg) 4%, transparent);
	}
	.warn {
		background: color-mix(in oklch, var(--tern-warning) 10%, transparent);
		box-shadow: inset 2px 0 0 var(--tern-warning);
	}
	.error {
		background: color-mix(in oklch, var(--tern-danger) 9%, transparent);
		box-shadow: inset 2px 0 0 var(--tern-danger);
	}
	.debug .text {
		color: var(--tern-muted);
	}
	.n {
		flex: none;
		text-align: right;
		color: var(--tern-muted);
		user-select: none;
		font-variant-numeric: tabular-nums;
	}
	.time {
		flex: none;
		color: var(--tern-muted);
		font-variant-numeric: tabular-nums;
	}
	mark {
		border-radius: 2px;
		background: color-mix(in oklch, var(--tern-warning) 45%, transparent);
		color: inherit;
	}
	.latest {
		position: absolute;
		left: 50%;
		bottom: 0.75rem;
		translate: -50% 0;
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		height: 1.875rem;
		padding: 0 0.75rem;
		border: 1px solid var(--tern-border-strong);
		border-radius: 999px;
		background: var(--tern-surface);
		box-shadow: var(--tern-shadow-lg);
		color: var(--tern-fg);
		font-family: var(--tern-font);
		font-size: 0.8125rem;
		font-weight: 550;
		cursor: pointer;
	}
	/* ANSI colors, from the theme's code colors so they hold up in both modes. */
	.text :global(.f0),
	.text :global(.f8) {
		color: var(--tern-muted);
	}
	.text :global(.f1),
	.text :global(.f9) {
		color: color-mix(in oklch, var(--tern-danger) 85%, var(--tern-fg));
	}
	.text :global(.f2),
	.text :global(.f10) {
		color: var(--tern-code-string);
	}
	.text :global(.f3),
	.text :global(.f11) {
		color: var(--tern-code-number);
	}
	.text :global(.f4),
	.text :global(.f12) {
		color: var(--tern-code-function);
	}
	.text :global(.f5),
	.text :global(.f13) {
		color: var(--tern-code-keyword);
	}
	.text :global(.f6),
	.text :global(.f14) {
		color: var(--tern-code-type);
	}
	.text :global(.f7),
	.text :global(.f15) {
		color: var(--tern-fg);
	}
	.text :global(.b1),
	.text :global(.b9) {
		background: var(--tern-danger-soft);
	}
	.text :global(.b2),
	.text :global(.b10) {
		background: var(--tern-success-soft);
	}
	.text :global(.b3),
	.text :global(.b11) {
		background: var(--tern-warning-soft);
	}
	.text :global(.b4),
	.text :global(.b6),
	.text :global(.b12),
	.text :global(.b14) {
		background: var(--tern-accent-soft);
	}
	.text :global(.bold) {
		font-weight: 700;
	}
	.text :global(.dim) {
		opacity: 0.7;
	}
	.text :global(.italic) {
		font-style: italic;
	}
	.text :global(.underline) {
		text-decoration: underline;
	}
</style>
