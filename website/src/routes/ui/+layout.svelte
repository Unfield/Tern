<script lang="ts">
	import '@ternkit/tern/ui/theme.css';
	import { page } from '@ternkit/tern';
	import { Toaster } from '@ternkit/tern/ui';
	import Icon from '$lib/Icon.svelte';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	let open = $state(false);

	const current = $derived(data.categories.flatMap((c) => c.components).find((c) => `/ui/${c.slug}` === page.url.pathname));

	$effect(() => {
		void page.url.pathname;
		open = false;
	});
</script>

<div class="container ui">
	<button class="nav-toggle" type="button" onclick={() => (open = !open)} aria-expanded={open} aria-controls="ui-nav">
		<Icon name={open ? 'x' : 'menu'} />
		<span>{current?.name ?? 'Components'}</span>
	</button>
	<aside id="ui-nav" class={['sidebar', { open }]} aria-label="Components">
		<nav>
			<ul class="top">
				<li><a href="/ui" aria-current={page.url.pathname === '/ui' ? 'page' : undefined}>Overview</a></li>
				<li><a href="/docs/ui">Documentation</a></li>
			</ul>
			{#each data.categories as category (category.name)}
				<div class="group">
					<h2>{category.name}</h2>
					<ul>
						{#each category.components as c (c.slug)}
							<li>
								<a href="/ui/{c.slug}" aria-current={`/ui/${c.slug}` === page.url.pathname ? 'page' : undefined}>
									{c.name}
									{#if c.new}<span class="new">New</span>{/if}
								</a>
							</li>
						{/each}
					</ul>
				</div>
			{/each}
		</nav>
	</aside>
	<div class="main">
		{@render children()}
	</div>
</div>
<Toaster />

<style>
	.ui {
		display: grid;
		grid-template-columns: 220px minmax(0, 1fr);
		gap: var(--s-12);
	}
	.sidebar {
		position: sticky;
		top: var(--header);
		height: calc(100vh - var(--header));
		padding: var(--s-10) var(--s-2) var(--s-16) 0;
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: transparent transparent;
	}
	.sidebar:hover {
		scrollbar-color: var(--border-strong) transparent;
	}
	.top {
		margin-bottom: var(--s-8);
	}
	.group + .group {
		margin-top: var(--s-8);
	}
	h2 {
		margin: 0 0 var(--s-2) var(--s-3);
		color: var(--text);
		font-size: 13px;
		line-height: 16px;
		font-weight: 600;
		letter-spacing: 0;
	}
	/* A gap keeps a hovered link apart from the current one. */
	ul {
		display: grid;
		gap: 2px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li a {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--s-2);
		padding: 6px var(--s-3);
		border-radius: var(--radius-s);
		color: var(--text-3);
		font-size: 14px;
		line-height: 20px;
		transition:
			color 140ms,
			background 140ms;
	}
	li a:hover {
		color: var(--text);
		background: var(--surface-2);
	}
	li a[aria-current='page'] {
		color: var(--accent);
		background: var(--accent-soft);
		font-weight: 550;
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
	.main {
		min-width: 0;
		padding: var(--s-10) 0 var(--s-24);
	}
	.nav-toggle {
		display: none;
	}
	@media (max-width: 900px) {
		.ui {
			display: block;
		}
		.nav-toggle {
			position: sticky;
			top: var(--header);
			z-index: 20;
			display: flex;
			align-items: center;
			gap: var(--s-3);
			width: calc(100% + 2 * var(--gutter));
			height: 49px;
			margin: 0 calc(-1 * var(--gutter));
			padding: 0 var(--gutter);
			border: 0;
			border-bottom: 1px solid var(--border);
			background: color-mix(in srgb, var(--bg) 92%, transparent);
			backdrop-filter: blur(12px);
			color: var(--text);
			font: inherit;
			font-size: 14px;
			font-weight: 550;
			cursor: pointer;
		}
		.sidebar {
			display: none;
			position: static;
			height: auto;
			padding: var(--s-6) 0;
			border-bottom: 1px solid var(--border);
		}
		.sidebar.open {
			display: block;
		}
	}
</style>
