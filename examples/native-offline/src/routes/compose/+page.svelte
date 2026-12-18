<script lang="ts">
	import { goto } from '@ternkit/tern';
	import { notes } from '../../lib/notes.svelte';

	// Opened as a sheet (the list's New) or full screen (About's link) in
	// the app, as a page of its own in a browser. Cancel and Save go to /,
	// which closes the sheet: / is the page under it.
	let title = $state('');

	function save(e: SubmitEvent) {
		e.preventDefault();
		const t = title.trim();
		if (!t) return;
		notes.add(t);
		void goto('/');
	}
</script>

<svelte:head>
	<title>New note</title>
</svelte:head>

<div data-native-bar="leading"><a href="/">Cancel</a></div>

<form onsubmit={save}>
	<input name="title" placeholder="Title" aria-label="New title" bind:value={title} />
	<button type="submit">Save</button>
</form>
<p class="hint">Saving closes this page and shows the list.</p>

<style>
	form {
		display: flex;
		gap: 0.5rem;
		margin: 1rem 0;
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
	a {
		color: #3a4ce0;
	}
	.hint {
		color: #6e6e73;
	}
</style>
