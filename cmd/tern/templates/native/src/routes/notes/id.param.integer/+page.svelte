<script lang="ts">
	import { enhance } from '@ternkit/tern';
	import { Button } from '@ternkit/tern/ui';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const note = $derived(data.note);
</script>

<!-- A pushed screen's title in the app is the page's title. -->
<svelte:head>
	<title>{note.title}</title>
</svelte:head>

<p class="back"><a href="/">← Notes</a></p>

<h1>{note.title}</h1>
<p class="meta">Written {new Date(note.created).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}</p>

{#if note.body}<p class="body">{note.body}</p>{/if}

<form method="POST" action="?/delete" {@attach enhance}>
	<Button type="submit" variant="secondary">Delete note</Button>
</form>

<style>
	.back a {
		color: var(--tern-muted);
		text-decoration: none;
		font-size: 0.875rem;
	}
	h1 {
		margin: 1rem 0 0.25rem;
		overflow-wrap: anywhere;
	}
	.meta {
		margin: 0 0 1.5rem;
		color: var(--tern-muted);
		font-size: 0.875rem;
	}
	.body {
		margin: 0 0 1.5rem;
		white-space: pre-line;
	}
	/* The app's navigation bar has a back button. */
	@media (display-mode: native) {
		.back {
			display: none;
		}
		h1 {
			margin-top: 0;
		}
	}
</style>
