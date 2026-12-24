<script lang="ts">
	import '@ternkit/tern/ui/theme.css';
	import { page } from '@ternkit/tern';
	import { native } from '@ternkit/tern/device';
	import { Button, Toaster } from '@ternkit/tern/ui';
	import { toaster } from '$lib/toaster.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	// The web gallery starts light; the app follows the phone's appearance.
	let dark = $state<boolean | undefined>(native ? undefined : false);
	$effect(() => {
		if (dark !== undefined) document.documentElement.dataset.theme = dark ? 'dark' : 'light';
	});
	// /shell is a whole app's frame (AppBar and Sidebar), without the gallery's header.
	const bare = $derived(page.url.pathname.startsWith('/shell'));
</script>

<a class="skip" href="#main">Skip to content</a>
{#if bare}
	{@render children()}
{:else}
<header>
	<a class="brand" href="/">Tern UI</a>
	<nav aria-label="Main">
		<a href="/" aria-current={page.url.pathname === '/' ? 'page' : undefined}>Components</a>
		<a href="/inputs" aria-current={page.url.pathname === '/inputs' ? 'page' : undefined}>Inputs</a>
		<a href="/layout" aria-current={page.url.pathname === '/layout' ? 'page' : undefined}>Layout</a>
		<a href="/data" aria-current={page.url.pathname === '/data' ? 'page' : undefined}>Data</a>
		<a href="/overlays" aria-current={page.url.pathname === '/overlays' ? 'page' : undefined}>Overlays</a>
		<a href="/devtools" aria-current={page.url.pathname === '/devtools' ? 'page' : undefined}>Dev tools</a>
		<a href="/flows" aria-current={page.url.pathname === '/flows' ? 'page' : undefined}>Flows</a>
		<a href="/dashboards" aria-current={page.url.pathname === '/dashboards' ? 'page' : undefined}>Dashboards</a>
		<a href="/inspect" aria-current={page.url.pathname === '/inspect' ? 'page' : undefined}>Inspect</a>
		<a href="/time" aria-current={page.url.pathname === '/time' ? 'page' : undefined}>Time</a>
		<a href="/shell">App shell</a>
		<a href="/apps" aria-current={page.url.pathname === '/apps' ? 'page' : undefined}>Apps</a>
		<a href="/chat" aria-current={page.url.pathname === '/chat' ? 'page' : undefined}>Chat</a>
		<a href="/sizes" aria-current={page.url.pathname === '/sizes' ? 'page' : undefined}>Sizes</a>
		<a href="/pages" aria-current={page.url.pathname === '/pages' ? 'page' : undefined}>Pages</a>
		<a href="/auth/signin" aria-current={page.url.pathname.startsWith('/auth') ? 'page' : undefined}>Auth</a>
		<a href="/form" aria-current={page.url.pathname === '/form' ? 'page' : undefined}>Form</a>
		<a href="/editor" aria-current={page.url.pathname === '/editor' ? 'page' : undefined}>Editor</a>
	</nav>
	<Button variant="ghost" size="sm" onclick={() => (dark = !dark)} aria-pressed={dark ?? false} data-testid="theme">{dark ? 'Light' : 'Dark'} mode</Button>
</header>

<main id="main" tabindex="-1">
	{@render children()}
</main>
{/if}

<Toaster position={toaster.position} expand={toaster.expand} richColors={toaster.richColors} closeButton={toaster.closeButton} duration={toaster.duration} />

<style>
	:global(body) {
		margin: 0;
		font-family: var(--tern-font);
		color: var(--tern-fg);
		background: var(--tern-bg);
		line-height: 1.5;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1.5rem;
		padding: 0.75rem 1.5rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
	}
	.brand {
		white-space: nowrap;
		font-weight: 700;
		letter-spacing: -0.02em;
		color: var(--tern-fg);
		text-decoration: none;
	}
	/* On a phone the links scroll sideways on a row of their own. */
	nav {
		display: flex;
		gap: 1rem;
		flex: 1 1 auto;
		min-width: 0;
		overflow-x: auto;
		scrollbar-width: none;
		/* Room for the focus ring, which the scroller would cut off. */
		padding: 4px;
		margin: -4px;
	}
	nav a {
		flex: none;
		white-space: nowrap;
	}
	@media (max-width: 40rem) {
		header {
			padding-inline: 1rem;
		}
		nav {
			order: 3;
			flex-basis: 100%;
		}
	}
	nav a {
		color: var(--tern-muted);
		text-decoration: none;
		font-size: 0.875rem;
		font-weight: 550;
	}
	nav a[aria-current='page'] {
		color: var(--tern-fg);
	}
	nav a:focus-visible,
	.brand:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
		border-radius: 4px;
	}
	main {
		max-width: 56rem;
		margin: 2rem auto;
		padding: 0 1.5rem 4rem;
	}
	main:focus {
		outline: none;
	}
	/* In the app (Tern Native) the tab bar is the navigation, and the
	   theme follows the phone. */
	@media (display-mode: native) {
		header,
		.skip {
			display: none;
		}
		main {
			margin: 0.5rem auto;
			padding: 0 1rem 2rem;
		}
	}
	.skip {
		position: absolute;
		left: 1rem;
		top: -3rem;
		padding: 0.5rem 0.75rem;
		background: var(--tern-accent);
		color: var(--tern-accent-fg);
		border-radius: var(--tern-radius-sm);
		z-index: 200;
	}
	.skip:focus {
		top: 0.5rem;
	}
	@media (max-width: 40rem) {
		main {
			margin-top: 1.25rem;
			padding-inline: 1rem;
		}
	}
</style>
