<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { highlight } from './code.js';
	import CopyButton from './CopyButton.svelte';

	type Props = {
		code: string;
		/** go, js, ts, json, yaml, sh, sql, html, svelte, css, or text. */
		language?: string;
		/** A file name or caption, shown above the code. */
		title?: string;
		lineNumbers?: boolean;
		/** Lines to mark, counted from 1: [3, 5] or ranges as '3-5,8'. */
		marked?: number[] | string;
		/** Shows a copy button. */
		copy?: boolean;
		/** Wraps long lines instead of scrolling sideways. */
		wrap?: boolean;
		/** Line number of the first line. */
		start?: number;
		/** Scrolls taller code, such as '20rem'. */
		maxHeight?: string;
		class?: string;
	};
	let { code, language = 'text', title, lineNumbers = false, marked = [], copy = true, wrap = false, start = 1, maxHeight, class: klass = '' }: Props = $props();

	const lines = $derived(highlight(code.replace(/\n$/, ''), language));
	const marks = $derived(new Set(typeof marked === 'string' ? ranges(marked) : marked));
	const uid = $props.id();

	function ranges(s: string): number[] {
		const out: number[] = [];
		for (const part of s.split(',')) {
			const [a = '', b = a] = part.split('-');
			const from = parseInt(a, 10);
			const to = parseInt(b, 10);
			if (Number.isNaN(from)) continue;
			for (let n = from; n <= (Number.isNaN(to) ? from : to); n++) out.push(n);
		}
		return out;
	}
</script>

<figure class={['tern-code', klass, { wrap }]}>
	{#if title}
		<figcaption>
			<span class="title" id="tern-code-{uid}">{title}</span>
			{#if copy}<CopyButton text={code} label={tb('tern.ui.code.copy')} />{/if}
		</figcaption>
	{:else if copy}
		<div class="float"><CopyButton text={code} label={tb('tern.ui.code.copy')} /></div>
	{/if}
	<!-- A scrolling region must take focus, so keyboard users can scroll it. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre
		tabindex="0"
		role={title ? 'region' : 'group'}
		aria-labelledby={title ? `tern-code-${uid}` : undefined}
		aria-label={title ? undefined : tb('tern.ui.code.label')}
		data-language={language}
		style:max-height={maxHeight}><code
			>{#each lines as line, i (i)}<span class={['line', { marked: marks.has(i + start) }]}
					>{#if lineNumbers}<span class="n" aria-hidden="true">{i + start}</span>{/if}<span class="text"
						>{#each line as t, j (j)}{#if t.kind === 'plain'}{t.text}{:else}<span class="t-{t.kind}">{t.text}</span>{/if}{/each}{'\n'}</span
					></span
				>{/each}</code
		></pre>
</figure>

<style>
	.tern-code {
		position: relative;
		margin: 0;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-code-bg);
		overflow: hidden;
		font-size: 0.8125rem;
	}
	figcaption {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding: 0.3rem 0.4rem 0.3rem 0.875rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
		font-size: 0.8125rem;
		font-weight: 550;
	}
	.title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-family: var(--tern-font-mono);
		font-size: 0.78rem;
	}
	.float {
		position: absolute;
		top: 0.4rem;
		right: 0.4rem;
		z-index: 1;
		border-radius: var(--tern-radius-sm);
		background: var(--tern-code-bg);
	}
	pre {
		margin: 0;
		padding: 0.75rem 0;
		overflow: auto;
		font-family: var(--tern-font-mono);
		font-size: inherit;
		line-height: 1.6;
		color: var(--tern-fg);
		tab-size: 4;
		position: relative;
	}
	pre:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	code {
		display: block;
		min-width: fit-content;
		font: inherit;
	}
	.line {
		display: flex;
		padding: 0 2.75rem 0 1rem;
	}
	.text {
		white-space: pre;
	}
	.wrap .text {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.n {
		flex: none;
		width: 2.5ch;
		margin-right: 1.25rem;
		text-align: right;
		color: var(--tern-muted);
		user-select: none;
		font-variant-numeric: tabular-nums;
	}
	.marked {
		background: var(--tern-code-mark);
		box-shadow: inset 2px 0 0 var(--tern-accent);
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
