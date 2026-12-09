<script lang="ts" module>
	export interface SnippetVariant {
		/** The tab's text, such as 'pnpm'. Snippets in a group match variants by it. */
		label: string;
		code: string;
	}
</script>

<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { highlight } from './code.js';
	import CopyButton from './CopyButton.svelte';
	import { choices, choose, loadChoice } from './snippet.svelte.js';

	type Props = {
		/** The command, without a prompt. */
		code?: string;
		/** Versions of the command, such as one per package manager, shown as tabs. */
		variants?: SnippetVariant[];
		/** Snippets in one group show the same variant, chosen once and remembered across visits. */
		group?: string;
		/** Shown before the command; not read out or copied. false shows none. */
		prompt?: string | false;
		/** Names the tabs for screen readers. */
		label?: string;
		class?: string;
	};
	let { code = '', variants, group = 'package-manager', prompt = '$', label, class: klass = '' }: Props = $props();
	const uid = $props.id();

	let scroller = $state<HTMLElement>();
	let overflow = $state(false);
	const tabs: HTMLButtonElement[] = $state([]);

	const list = $derived(variants?.length ? variants : null);
	const current = $derived(list ? (list.find((v) => v.label === choices[group]) ?? list[0]!) : null);
	const at = $derived(list && current ? list.indexOf(current) : 0);
	const text = $derived(current ? current.code : code);
	const lines = $derived(highlight(text.replace(/\n$/, ''), 'sh'));

	$effect(() => {
		loadChoice(group);
	});

	// Only a command too long to fit scrolls, and then it takes focus so keys can scroll it.
	$effect(() => {
		if (!scroller) return;
		void text;
		const el = scroller;
		const check = () => (overflow = el.scrollWidth > el.clientWidth + 1);
		const ro = new ResizeObserver(check);
		ro.observe(el);
		check();
		return () => ro.disconnect();
	});

	// The ARIA tabs pattern: arrow keys move and choose, Home and End jump.
	function onkeydown(e: KeyboardEvent, i: number) {
		if (!list) return;
		let next: number | undefined;
		if (e.key === 'ArrowRight') next = (i + 1) % list.length;
		else if (e.key === 'ArrowLeft') next = (i - 1 + list.length) % list.length;
		else if (e.key === 'Home') next = 0;
		else if (e.key === 'End') next = list.length - 1;
		if (next === undefined) return;
		e.preventDefault();
		choose(group, list[next]!.label);
		tabs[next]?.focus();
	}
</script>

<div class="tern-snippet {klass}">
	{#if list}
		<div class="tabs" role="tablist" aria-label={label ?? tb('tern.ui.snippet.variants')}>
			{#each list as v, i (v.label)}
				<button
					bind:this={tabs[i]}
					type="button"
					role="tab"
					id="tern-snippet-{uid}-{i}"
					aria-selected={i === at}
					aria-controls="tern-snippet-{uid}-panel"
					tabindex={i === at ? 0 : -1}
					onclick={() => choose(group, v.label)}
					onkeydown={(e) => onkeydown(e, i)}>{v.label}</button
				>
			{/each}
		</div>
	{/if}
	<div class="line" id="tern-snippet-{uid}-panel" role={list ? 'tabpanel' : undefined} aria-labelledby={list ? `tern-snippet-${uid}-${at}` : undefined}>
		{#if prompt}<span class="prompt" aria-hidden="true">{prompt}</span>{/if}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<pre bind:this={scroller} tabindex={overflow ? 0 : undefined} role={overflow ? 'group' : undefined} aria-label={overflow ? tb('tern.ui.snippet.label') : undefined}><code
				>{#each lines as line, i (i)}{#if i > 0}{'\n'}{/if}{#each line as t, j (j)}{#if t.kind === 'plain'}{t.text}{:else}<span class="t-{t.kind}">{t.text}</span>{/if}{/each}{/each}</code
			></pre>
		<CopyButton text={text} label={tb('tern.ui.snippet.copy')} />
	</div>
</div>

<style>
	.tern-snippet {
		min-width: 0;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-code-bg);
		overflow: hidden;
		font-size: 0.8125rem;
	}
	.tabs {
		display: flex;
		gap: 0.125rem;
		padding: 0.25rem 0.375rem 0;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
		overflow-x: auto;
		scrollbar-width: none;
		position: relative;
	}
	[role='tab'] {
		position: relative;
		flex: none;
		padding: 0.3rem 0.6rem 0.4rem;
		border: 0;
		border-radius: var(--tern-radius-sm) var(--tern-radius-sm) 0 0;
		background: transparent;
		color: var(--tern-muted);
		font: inherit;
		font-size: 0.75rem;
		font-weight: 550;
		cursor: pointer;
	}
	[role='tab']:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	[role='tab'][aria-selected='true'] {
		color: var(--tern-fg);
	}
	[role='tab'][aria-selected='true']::after {
		content: '';
		position: absolute;
		left: 0.4rem;
		right: 0.4rem;
		bottom: 0;
		height: 2px;
		border-radius: 2px;
		background: var(--tern-accent);
	}
	[role='tab']:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.line {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.3rem 0.3rem 0.3rem 0.875rem;
		font-family: var(--tern-font-mono);
	}
	.prompt {
		flex: none;
		color: var(--tern-muted);
		user-select: none;
	}
	pre {
		flex: 1;
		min-width: 0;
		margin: 0;
		padding: 0.25rem 0;
		overflow-x: auto;
		font: inherit;
		line-height: 1.5;
		color: var(--tern-fg);
		white-space: pre;
		scrollbar-width: thin;
		position: relative;
	}
	pre:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
		border-radius: 2px;
	}
	code {
		font: inherit;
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
