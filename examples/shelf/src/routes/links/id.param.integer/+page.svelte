<script lang="ts">
	import { enhance } from '@ternkit/tern';
	import { Badge, Button } from '@ternkit/tern/ui';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const link = $derived(data.link);
</script>

<svelte:head>
	<title>{link.title} · Shelf</title>
</svelte:head>

<p class="back"><a href="/">← Your shelf</a></p>

<h1>{link.title}</h1>
<p class="meta">
	{new URL(link.url).host} · saved {new Date(link.addedAt).toLocaleDateString()}
	{#if link.read}<Badge tone="success">Read</Badge>{/if}
</p>

<div class="actions">
	<Button href={link.url} target="_blank" rel="noopener noreferrer">Open</Button>
	<form method="POST" action="?/read" {@attach enhance}>
		<input type="hidden" name="read" value={link.read ? '' : 'on'} />
		<Button type="submit" variant="secondary">{link.read ? 'Mark as unread' : 'Mark as read'}</Button>
	</form>
	<form method="POST" action="?/delete" {@attach enhance}>
		<Button type="submit" variant="ghost">Delete</Button>
	</form>
</div>

{#await data.more}
	<p class="more-wait">Looking for more from {new URL(link.url).host}…</p>
{:then more}
	{#if more.length}
		<section class="more">
			<h2>More from {new URL(link.url).host}</h2>
			<ul>
				{#each more as m (m.id)}
					<li><a href="/links/{m.id}">{m.title}</a></li>
				{/each}
			</ul>
		</section>
	{/if}
{:catch}
	<p class="more-wait">Couldn't look for more from this site.</p>
{/await}

<style>
	.back a {
		color: var(--tern-muted);
		text-decoration: none;
		font-size: 0.875rem;
	}
	h1 {
		margin: 1rem 0 0.25rem;
		font-size: 1.75rem;
		overflow-wrap: anywhere;
	}
	.meta {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0 0 1.5rem;
		color: var(--tern-muted);
	}
	.more-wait {
		margin: 1.5rem 0 0;
		color: var(--tern-muted);
		font-size: 0.875rem;
	}
	.more h2 {
		margin: 2rem 0 0.5rem;
		font-size: 1rem;
	}
	.more ul {
		margin: 0;
		padding-left: 1.25rem;
	}
	.more li {
		margin: 0.25rem 0;
	}
	.more a {
		color: inherit;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	/* The navigation bar has a back button on native. */
	@media (display-mode: native) {
		.back {
			display: none;
		}
	}
</style>
