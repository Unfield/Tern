<script lang="ts">
	import { page } from '@ternkit/tern';
	import { notes } from '../lib/notes.svelte';
	import { app } from '../lib/welcome.svelte';
	import Onboarding from '../lib/Onboarding.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	$effect(() => notes.load());
</script>

<header>
	<nav aria-label="Main">
		<a href="/" aria-current={page.url.pathname === '/' ? 'page' : undefined}>Notes</a>
		<a href="/about" aria-current={page.url.pathname === '/about' ? 'page' : undefined}>About</a>
	</nav>
</header>

<main>
	{#if app.phase === 'onboarding'}
		<Onboarding />
	{:else}
		{@render children()}
	{/if}
</main>

<style>
	:global(body) {
		margin: 0;
		font-family: system-ui, sans-serif;
		color: #1d1d1f;
	}
	header {
		display: flex;
		gap: 1rem;
		padding: 1rem;
		border-bottom: 1px solid #ddd;
	}
	main {
		max-width: 40rem;
		margin: 1rem auto;
		padding: 0 1rem;
	}
	/* The tab bar replaces the header in the app. */
	@media (display-mode: native) {
		header {
			display: none;
		}
	}
</style>
