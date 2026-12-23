<script lang="ts">
	import type { Component } from 'svelte';
	import CopyButton from './CopyButton.svelte';

	type Props = { demo: Component | undefined; name: string; code: string; html: string };
	let { demo: Demo, name, code, html }: Props = $props();
	let tab = $state<'preview' | 'code'>('preview');
	const uid = $props.id();

	function onkey(e: KeyboardEvent) {
		if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft' && e.key !== 'Home' && e.key !== 'End') return;
		e.preventDefault();
		tab = e.key === 'Home' ? 'preview' : e.key === 'End' ? 'code' : tab === 'preview' ? 'code' : 'preview';
		document.getElementById(`${uid}-tab-${tab}`)?.focus();
	}
</script>

<div class="preview">
	<div class="bar">
		<div class="tabs" role="tablist" aria-label="{name} example" tabindex="-1" onkeydown={onkey}>
			{#each ['preview', 'code'] as const as t (t)}
				<button
					type="button"
					role="tab"
					id="{uid}-tab-{t}"
					aria-selected={tab === t}
					aria-controls="{uid}-panel-{t}"
					tabindex={tab === t ? 0 : -1}
					onclick={() => (tab = t)}>{t === 'preview' ? 'Preview' : 'Code'}</button
				>
			{/each}
		</div>
		<CopyButton text={code} label="Copy the example" />
	</div>
	<!-- Both panels are rendered, so the demo keeps its state while the code shows. -->
	<div class="canvas" role="tabpanel" id="{uid}-panel-preview" aria-labelledby="{uid}-tab-preview" hidden={tab !== 'preview'}>
		<div class="stage">
			{#if Demo}<Demo />{/if}
		</div>
	</div>
	<!-- A code block wider than its box must be reachable by keyboard to scroll it: the panel takes focus. -->
	<div role="tabpanel" class="code" id="{uid}-panel-code" aria-labelledby="{uid}-tab-code" tabindex="0" hidden={tab !== 'code'}>
		<pre><code class="chroma">{@html html}</code></pre>
	</div>
</div>

<style>
	.preview {
		margin-top: var(--s-8);
		border: 1px solid var(--border);
		border-radius: var(--radius-l);
		background: var(--surface);
		overflow: hidden;
	}
	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 var(--s-3) 0 var(--s-2);
		border-bottom: 1px solid var(--border);
	}
	.tabs {
		display: flex;
		gap: var(--s-1);
	}
	[role='tab'] {
		position: relative;
		padding: 12px var(--s-3);
		border: 0;
		background: none;
		color: var(--text-3);
		font: inherit;
		font-size: 14px;
		line-height: 20px;
		font-weight: 550;
		cursor: pointer;
	}
	[role='tab']:hover {
		color: var(--text);
	}
	[role='tab'][aria-selected='true'] {
		color: var(--text);
	}
	[role='tab'][aria-selected='true']::after {
		content: '';
		position: absolute;
		left: var(--s-3);
		right: var(--s-3);
		bottom: -1px;
		height: 2px;
		border-radius: 1px;
		background: var(--accent);
	}
	[role='tab']:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: -4px;
		border-radius: var(--radius-s);
	}
	.canvas {
		background-color: var(--tern-bg);
		background-image: radial-gradient(var(--grid-line) 1px, transparent 1px);
		background-size: 16px 16px;
		color: var(--tern-fg);
		font-family: var(--tern-font);
	}
	.stage {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		min-height: 320px;
		padding: var(--s-12) var(--s-8);
		box-sizing: border-box;
	}
	/* Not popovers: a component's popover is a direct child here too, and it
	   sizes and places itself on the page. */
	.stage > :global(:not([popover])) {
		max-width: 100%;
	}
	.stage > :global(:is(div, figure, section, form, ol, ul, table):not([popover])) {
		width: min(100%, 640px);
	}
	.stage > :global(.row) {
		justify-content: center;
	}
	.code {
		max-height: 520px;
		overflow: auto;
		background: var(--code-bg);
	}
	pre {
		margin: 0;
		padding: var(--s-5) var(--s-6);
		background: none;
		font-size: 13px;
		line-height: 1.7;
	}
	.code:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: -2px;
	}
	[hidden] {
		display: none;
	}
	@media (max-width: 640px) {
		.stage {
			padding: var(--s-8) var(--s-4);
		}
	}
</style>
