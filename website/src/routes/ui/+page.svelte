<script lang="ts">
	import {
		Badge,
		Button,
		Card,
		CodeBlock,
		Field,
		Input,
		LogViewer,
		Menu,
		Stat,
		StatusDot,
		Switch,
		Tabs,
		Timeline,
		toast,
		type LogLine,
		type MenuItem
	} from '@ternkit/tern/ui';
	import Icon from '$lib/Icon.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const total = $derived(data.categories.reduce((n, c) => n + c.components.length, 0));

	const trend = [31, 34, 33, 38, 41, 40, 45, 47, 52, 50, 56, 61];
	const lines: (string | LogLine)[] = [
		'\x1b[2m$\x1b[0m go tool tern build -out .tern/deploy/production',
		'\x1b[36mvite\x1b[0m v8.4.1 \x1b[32mbuilding for production...\x1b[0m',
		'\x1b[32m✓\x1b[0m 214 modules transformed.',
		'\x1b[32m✓\x1b[0m built in 3.82s',
		'\x1b[32m✓\x1b[0m every page compiles to Go',
		'uploading 18.4 MB to fra, hel',
		{ text: 'health check passed', level: 'info' }
	];
	const actions: MenuItem[] = [
		{ label: 'Redeploy', onselect: () => toast.success('Redeploying main') },
		{ label: 'Copy URL', onselect: () => toast('Copied the URL') },
		{ separator: true },
		{ label: 'Roll back', danger: true, onselect: () => toast.error('Rolled back to dpl_7c19') }
	];
	let previews = $state(true);
	let tab = $state('overview');
	const config = `{
  "deploy": {
    "production": { "provider": "acme", "build": "output" }
  }
}`;
</script>

<svelte:head>
	<title>Tern UI · Accessible Svelte 5 components</title>
	<meta name="description" content="Tern UI: {total} accessible Svelte 5 components with WAI-ARIA keyboard support, server rendering in Go, light and dark mode, and no CSS framework." />
</svelte:head>

<div class="hero">
	<p class="eyebrow">Tern UI</p>
	<h1>Components that work for everyone</h1>
	<p class="sub">
		{total} Svelte 5 components that follow the WAI-ARIA patterns, work with the keyboard and pass axe in light and dark mode. They render on the server in Go, post as ordinary form fields, and need no CSS framework.
	</p>
	<div class="cta">
		<a class="btn primary" href="/ui/button">Browse components <Icon name="arrow-right" size={16} /></a>
		<a class="btn" href="/docs/ui">Read the guide</a>
	</div>
	<pre class="cmd"><code>import {'{'} Button, Dialog, DataTable {'}'} from '@ternkit/tern/ui';</code></pre>
</div>

<section class="showcase" aria-label="Example: a deployment page built with Tern UI">
	<div class="shot">
		<div class="shot-head">
			<div class="title">
				<h2>web</h2>
				<StatusDot tone="success" label="Ready" />
				<Badge>main</Badge>
			</div>
			<div class="head-actions">
				<Button variant="secondary" size="sm" onclick={() => toast('Opening the preview')}>Visit</Button>
				<Menu items={actions} align="end" size="sm">More</Menu>
			</div>
		</div>
		<Tabs
			label="Project"
			bind:value={tab}
			tabs={[
				{ id: 'overview', label: 'Overview' },
				{ id: 'logs', label: 'Logs' },
				{ id: 'settings', label: 'Settings' }
			]}
		>
			{#snippet panel(value)}
				{#if value === 'overview'}
					<div class="stats">
						<Stat label="Requests" value={128400} delta={12.4} period="vs last week" {trend} />
						<Stat label="p95 latency" value={84} format={(v) => `${v} ms`} delta={-6.1} upIsGood={false} period="vs last week" />
					</div>
					<div class="split">
						<Card title="Latest deployment" level={3}>
							<Timeline
								label="Deployment steps"
								steps={[
									{ title: 'Build', status: 'done', meta: '38s' },
									{ title: 'Upload', status: 'done', meta: '4s' },
									{ title: 'Health check', status: 'done', meta: '2s' },
									{ title: 'Promoted', status: 'current' }
								]}
							/>
						</Card>
						<LogViewer title="Build output" {lines} height="12rem" search={false} />
					</div>
				{:else if value === 'logs'}
					<LogViewer title="Runtime logs" lines={lines.concat(Array.from({ length: 40 }, (_, i) => `GET /items?page=${i + 1} 200 ${(i * 7) % 40}ms`))} height="16rem" />
				{:else}
					<div class="settings">
						<Field label="Project name" description="Used in its preview addresses."><Input value="web" /></Field>
						<Switch bind:checked={previews}>Preview deployments for every branch</Switch>
						<CodeBlock code={config} language="json" title="tern.json" />
					</div>
				{/if}
			{/snippet}
		</Tabs>
	</div>
</section>

<section class="facts" aria-label="What every component does">
	<div><h2>Accessible</h2><p>WAI-ARIA patterns, keyboard support and focus that goes where people expect, checked with axe in CI.</p></div>
	<div><h2>Rendered in Go</h2><p>Every component renders on the server, compiled to Go, so pages arrive complete and fast.</p></div>
	<div><h2>Forms that post</h2><p>Controls are form fields: they post without JavaScript, and Go's validation rules check them as people type.</p></div>
	<div><h2>Yours to change</h2><p>Theme it with CSS variables, or copy a component into your app with <code>tern ui add</code>.</p></div>
</section>

{#each data.categories as category (category.name)}
	<section class="category" aria-labelledby="cat-{category.components[0]?.slug}">
		<div class="cat-head">
			<h2 id="cat-{category.components[0]?.slug}">{category.name}</h2>
			<p>{category.about}</p>
		</div>
		<ul class="grid">
			{#each category.components as c (c.slug)}
				<li>
					<a href="/ui/{c.slug}">
						<span class="name">{c.name}{#if c.new}<span class="new">New</span>{/if}</span>
						<span class="summary">{c.summary}</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>
{/each}

<style>
	.hero {
		max-width: 720px;
		padding-top: var(--s-6);
	}
	.eyebrow {
		color: var(--accent);
		font-size: 14px;
		font-weight: 600;
	}
	h1 {
		margin-top: var(--s-3);
		font-size: clamp(36px, 5vw, 52px);
		font-weight: 700;
		letter-spacing: -0.04em;
		line-height: 1.06;
	}
	.sub {
		margin-top: var(--s-5);
		color: var(--text-2);
		font-size: 18px;
		line-height: 1.6;
	}
	.cta {
		display: flex;
		flex-wrap: wrap;
		gap: var(--s-3);
		margin-top: var(--s-8);
	}
	.btn {
		display: inline-flex;
		align-items: center;
		gap: var(--s-2);
		height: 40px;
		padding: 0 var(--s-5);
		border: 1px solid var(--border-strong);
		border-radius: var(--radius);
		color: var(--text);
		font-size: 15px;
		font-weight: 600;
		transition:
			background 140ms,
			border-color 140ms;
	}
	.btn:hover {
		background: var(--surface-2);
	}
	.btn.primary {
		border-color: transparent;
		background: var(--text);
		color: var(--bg);
	}
	.btn.primary:hover {
		background: var(--text-2);
	}
	.cmd {
		margin: var(--s-6) 0 0;
		padding: var(--s-3) var(--s-4);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--code-bg);
		font-size: 13.5px;
		overflow-x: auto;
	}
	.showcase {
		margin-top: var(--s-12);
		padding: var(--s-6);
		border: 1px solid var(--border);
		border-radius: var(--radius-xl);
		background-color: var(--bg-2);
		background-image: radial-gradient(var(--grid-line) 1px, transparent 1px);
		background-size: 16px 16px;
	}
	.shot {
		padding: var(--s-5) var(--s-6) var(--s-6);
		border: 1px solid var(--tern-border);
		border-radius: var(--radius-l);
		background: var(--tern-bg);
		color: var(--tern-fg);
		font-family: var(--tern-font);
		box-shadow: var(--shadow-l);
	}
	.shot-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--s-3);
		margin-bottom: var(--s-4);
	}
	.title {
		display: flex;
		align-items: center;
		gap: var(--s-3);
	}
	.title h2 {
		font-size: 20px;
		letter-spacing: -0.02em;
	}
	.head-actions {
		display: flex;
		gap: var(--s-2);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		gap: var(--s-4);
		margin-top: var(--s-5);
	}
	.split {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
		gap: var(--s-4);
		margin-top: var(--s-4);
	}
	.settings {
		display: grid;
		gap: var(--s-5);
		max-width: 520px;
		margin-top: var(--s-5);
	}
	.shot :global([role='tabpanel']) > :global(.tern-log) {
		margin-top: var(--s-5);
	}
	.facts {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: var(--s-8);
		margin-top: var(--s-16);
	}
	.facts h2 {
		font-size: 16px;
		letter-spacing: -0.01em;
	}
	.facts p {
		margin-top: var(--s-2);
		color: var(--text-2);
		font-size: 14.5px;
		line-height: 1.6;
	}
	.facts code {
		font-family: var(--mono);
		font-size: 0.9em;
	}
	.category {
		margin-top: var(--s-16);
	}
	.cat-head h2 {
		font-size: 24px;
		letter-spacing: -0.02em;
	}
	.cat-head p {
		margin-top: var(--s-2);
		color: var(--text-2);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(240px, 100%), 1fr));
		gap: var(--s-3);
		margin: var(--s-5) 0 0;
		padding: 0;
		list-style: none;
	}
	.grid a {
		display: grid;
		gap: var(--s-1);
		height: 100%;
		box-sizing: border-box;
		padding: var(--s-4) var(--s-5);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--surface);
		transition:
			border-color 140ms,
			box-shadow 140ms,
			transform 140ms;
	}
	.grid a:hover {
		border-color: var(--accent-line);
		box-shadow: var(--shadow);
		transform: translateY(-1px);
	}
	.name {
		display: flex;
		align-items: center;
		gap: var(--s-2);
		color: var(--text);
		font-weight: 600;
	}
	.new {
		padding: 0 6px;
		border: 1px solid var(--accent-line);
		border-radius: 999px;
		color: var(--accent);
		font-size: 11px;
		line-height: 16px;
		font-weight: 600;
	}
	.summary {
		color: var(--text-3);
		font-size: 13.5px;
		line-height: 1.5;
	}
	@media (max-width: 760px) {
		.split {
			grid-template-columns: 1fr;
		}
		.showcase {
			padding: var(--s-3);
		}
		.shot {
			padding: var(--s-4);
		}
	}
</style>
