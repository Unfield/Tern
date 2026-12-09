<script lang="ts">
	import type { Component } from 'svelte';
	import ComponentPreview from '$lib/ComponentPreview.svelte';
	import Icon from '$lib/Icon.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// Every demo is in the bundle: the server renders the page with it.
	const demos = import.meta.glob<{ default: Component }>('../../../lib/demos/*.svelte', { eager: true });
	const demo = $derived(demos[`../../../lib/demos/${data.name}.svelte`]?.default);
	const fields = $derived(data.props ?? []);
</script>

<svelte:head>
	<title>{data.name} · Tern UI</title>
	<meta name="description" content="{data.name}: {data.summary} An accessible Svelte 5 component from Tern UI." />
</svelte:head>

<article>
	<p class="eyebrow"><a href="/ui">Tern UI</a><span aria-hidden="true">/</span>{data.category}</p>
	<h1>
		{data.name}
		{#if data.new}<span class="new">New</span>{/if}
	</h1>
	<p class="lead">{data.summary}</p>

	<ComponentPreview {demo} name={data.name} code={data.demo} html={data.demoHtml} />

	<h2 id="usage">Usage</h2>
	<pre class="usage"><code class="chroma">{@html data.importHtml}</code></pre>

	{#if data.accessHtml}
		<h2 id="accessibility">Accessibility</h2>
		<p class="access">{@html data.accessHtml}</p>
	{/if}

	<h2 id="props">Props</h2>
	{#if fields.length}
		<div class="table">
			<table>
				<thead>
					<tr><th scope="col">Prop</th><th scope="col">Type</th><th scope="col">Default</th></tr>
				</thead>
				<tbody>
					{#each fields as p (p.name)}
						<tr>
							<th scope="row">
								<code class="name">{p.name}</code>
								{#if p.required}<span class="req">required</span>{/if}
							</th>
							<td>
								<code class="type">{p.type}</code>
								{#if p.doc}<p class="doc">{p.doc}</p>{/if}
							</td>
							<td>{#if p.default}<code>{p.default}</code>{:else}<span class="none">—</span>{/if}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<p class="muted">{data.name} takes its content as children.</p>
	{/if}
	{#if data.extends}
		<p class="muted">It also takes the attributes of {data.extends === 'element' ? 'its element' : `<${data.extends}>`} and passes them on.</p>
	{/if}

	<p class="source">
		<a href={data.source}><Icon name="github" size={16} /> View the source</a>
		<a href="/docs/ui">Read the Tern UI guide</a>
	</p>

	<nav class="pager" aria-label="Components">
		{#if data.prev}
			<a class="prev" href="/ui/{data.prev.slug}"><span>Previous</span><b><Icon name="chevron-left" size={16} />{data.prev.name}</b></a>
		{/if}
		{#if data.next}
			<a class="next" href="/ui/{data.next.slug}"><span>Next</span><b>{data.next.name}<Icon name="chevron-right" size={16} /></b></a>
		{/if}
	</nav>
</article>

<style>
	article {
		max-width: 860px;
	}
	.eyebrow {
		display: flex;
		gap: var(--s-2);
		margin: 0;
		color: var(--text-3);
		font-size: 14px;
		font-weight: 550;
	}
	.eyebrow a {
		color: var(--accent);
	}
	h1 {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		margin-top: var(--s-3);
		font-size: clamp(32px, 4vw, 40px);
		font-weight: 700;
		letter-spacing: -0.03em;
		line-height: 1.1;
	}
	.new {
		padding: 2px 10px;
		border: 1px solid var(--accent-line);
		border-radius: 999px;
		background: var(--accent-soft);
		color: var(--accent);
		font-size: 13px;
		letter-spacing: 0;
		font-weight: 600;
	}
	.lead {
		margin-top: var(--s-3);
		color: var(--text-2);
		font-size: 18px;
		line-height: 1.6;
	}
	h2 {
		margin-top: var(--s-12);
		font-size: 22px;
		letter-spacing: -0.02em;
		scroll-margin-top: calc(var(--header) + var(--s-4));
	}
	.usage {
		margin: var(--s-4) 0 0;
		padding: var(--s-4) var(--s-5);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--code-bg);
		font-size: 13.5px;
		overflow-x: auto;
	}
	.access {
		margin-top: var(--s-3);
		color: var(--text-2);
		line-height: 1.7;
	}
	.access :global(a) {
		color: var(--accent);
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.access :global(code),
	td code,
	th code {
		padding: 1px 6px;
		border-radius: 5px;
		background: var(--surface-2);
		font-family: var(--mono);
		font-size: 0.86em;
	}
	.table {
		margin-top: var(--s-4);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 14px;
	}
	thead th {
		padding: 10px var(--s-4);
		background: var(--bg-2);
		color: var(--text-3);
		font-size: 12px;
		font-weight: 600;
		text-align: left;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		border-bottom: 1px solid var(--border);
	}
	tbody th,
	td {
		padding: 12px var(--s-4);
		text-align: left;
		vertical-align: top;
		font-weight: 400;
		border-bottom: 1px solid var(--border);
	}
	tbody tr:last-child > * {
		border-bottom: 0;
	}
	.name {
		color: var(--accent);
		font-weight: 600;
		white-space: nowrap;
	}
	.req {
		display: block;
		margin-top: 4px;
		color: var(--text-3);
		font-size: 12px;
	}
	.type {
		word-break: break-word;
	}
	.doc {
		margin: 6px 0 0;
		color: var(--text-2);
		font-size: 13.5px;
		line-height: 1.55;
	}
	.none {
		color: var(--text-3);
	}
	.muted {
		margin-top: var(--s-3);
		color: var(--text-3);
		font-size: 14.5px;
	}
	.source {
		display: flex;
		flex-wrap: wrap;
		gap: var(--s-6);
		margin-top: var(--s-10);
		font-size: 14.5px;
	}
	.source a {
		display: inline-flex;
		align-items: center;
		gap: var(--s-2);
		color: var(--accent);
		font-weight: 550;
	}
	.pager {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--s-4);
		margin-top: var(--s-12);
		padding-top: var(--s-8);
		border-top: 1px solid var(--border);
	}
	.pager a {
		display: grid;
		gap: 2px;
		padding: var(--s-4) var(--s-5);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		transition:
			border-color 140ms,
			background 140ms;
	}
	.pager a:hover {
		border-color: var(--accent-line);
		background: var(--accent-soft);
	}
	.pager span {
		color: var(--text-3);
		font-size: 13px;
	}
	.pager b {
		display: inline-flex;
		align-items: center;
		gap: var(--s-1);
		color: var(--text);
		font-weight: 600;
	}
	.next {
		grid-column: 2;
		text-align: right;
		justify-items: end;
	}
</style>
