<script lang="ts">
	import { Button, Empty, Item } from '@ternkit/tern/ui';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const date = (iso: string) => new Date(iso).toLocaleDateString(undefined, { dateStyle: 'medium' });
</script>

<svelte:head>
	<title>Notes</title>
</svelte:head>

<!-- In the app, the first h1 of a tab's first screen is its large title. -->
<h1>Notes</h1>

{#if data.notes.length}
	<ul class="notes">
		{#each data.notes as note (note.id)}
			<Item as="li" title={note.title} description={date(note.created)} href="/notes/{note.id}" />
		{/each}
	</ul>
{:else}
	<Empty title="No notes yet" description="Write one, and it shows up here." level={2}>
		{#snippet actions()}<Button href="/new">New note</Button>{/snippet}
	</Empty>
{/if}

<style>
	h1 {
		margin: 0 0 1rem;
	}
	.notes {
		margin: 0;
		padding: 0;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-surface);
	}
	.notes :global(li + li) {
		border-top: 1px solid var(--tern-border);
	}
</style>
