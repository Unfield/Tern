<script lang="ts">
	import { goto } from '@ternkit/tern';
	import { notes } from '../lib/notes.svelte';

	let title = $state('');

	function add(e: SubmitEvent) {
		e.preventDefault();
		const t = title.trim();
		if (!t) return;
		const note = notes.add(t);
		title = '';
		void goto(`/notes/${note.id}`);
	}
</script>

<svelte:head>
	<title>Notes</title>
</svelte:head>

<h1>Notes</h1>

<div data-native-bar>
	<a href="/compose" aria-label="New note" data-native-icon="square.and.pencil" data-native-presentation="sheet">New</a>
</div>

<form onsubmit={add}>
	<input name="title" placeholder="A new note" aria-label="Title" bind:value={title} />
	<button type="submit">Add</button>
</form>

{#if notes.list.length}
	<ul>
		{#each notes.list as note (note.id)}
			<li><a href="/notes/{note.id}">{note.title}</a></li>
		{/each}
	</ul>
{:else}
	<p class="empty">No notes yet.</p>
{/if}

<p class="hint">Every page renders on the device: the app has no server.</p>

<style>
	form {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	input {
		flex: 1;
		padding: 0.5rem;
		border: 1px solid #ccc;
		border-radius: 8px;
	}
	button {
		padding: 0.5rem 1rem;
		border: 0;
		border-radius: 8px;
		background: #3a4ce0;
		color: white;
	}
	ul {
		padding: 0;
		list-style: none;
	}
	li {
		padding: 0.75rem 0;
		border-bottom: 1px solid #eee;
	}
	a {
		color: #3a4ce0;
		text-decoration: none;
	}
	.empty,
	.hint {
		color: #6e6e73;
	}
</style>
