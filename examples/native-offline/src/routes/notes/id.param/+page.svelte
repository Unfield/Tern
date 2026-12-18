<script lang="ts">
	import { goto, page } from '@ternkit/tern';
	import { notes } from '../../../lib/notes.svelte';

	const note = $derived(notes.byId(page.params.id ?? ''));

	function remove() {
		notes.remove(page.params.id ?? '');
		void goto('/');
	}
</script>

<svelte:head>
	<title>{note?.title ?? 'Note'} · Offline Notes</title>
</svelte:head>

{#if note}
	<h1>{note.title}</h1>
	<p class="meta">Created {new Date(note.created).toLocaleString()}</p>
{:else}
	<h1>No such note</h1>
{/if}
<dl>
	<dt>Route</dt>
	<dd>{page.route.id}</dd>
	<dt>ID</dt>
	<dd>{page.params.id}</dd>
	<dt>URL</dt>
	<dd>{page.url.pathname}</dd>
</dl>
{#if note}
	<button onclick={remove}>Delete</button>
{/if}

<style>
	.meta,
	dt {
		color: #6e6e73;
	}
	dd {
		margin: 0 0 0.75rem;
		font-family: ui-monospace, monospace;
		font-size: 0.8rem;
	}
	button {
		padding: 0.5rem 1rem;
		border: 0;
		border-radius: 8px;
		background: #e5484d;
		color: white;
	}
</style>
