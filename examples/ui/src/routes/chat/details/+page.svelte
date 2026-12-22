<script lang="ts">
	import { onMount } from 'svelte';
	import { ListGroup, ListRow } from '@ternkit/tern/ui';

	// A chat's details, as a pushed page whose root is its own scroll
	// container in the grouped background: the rows scroll under the
	// home indicator to the screen's bottom edge, and the bar keeps the
	// page's color when the page scrolls under it. The switches start on.
	// It hides the tab bar, as a pushed page of settings does.
	let pinned = $state(true);
	let muted = $state(false);
	// On once the page's data comes, after the first render.
	let synced = $state(false);
	onMount(() => {
		const t = setTimeout(() => (synced = true), 300);
		return () => clearTimeout(t);
	});
	const members = ['Ada Lovelace', 'Grace Hopper', 'Alan Turing', 'Katherine Johnson', 'Edsger Dijkstra', 'Barbara Liskov', 'Donald Knuth', 'Margaret Hamilton'];
</script>

<svelte:head><title>Details</title></svelte:head>

<div class="details" data-native-tabs="hidden">
	<h1 class="title">Details</h1>
	<ListGroup header="Chat">
		<ListRow label="Pinned" bind:checked={pinned} />
		<ListRow label="Muted" bind:checked={muted} />
		<ListRow label="Synced" bind:checked={synced} />
	</ListGroup>
	<section class="plain" aria-labelledby="plain-switch">
		<p id="plain-switch" class="note">Plain switch</p>
		<label for="notify"><span>Notify me</span><input id="notify" type="checkbox" role="switch" checked /></label>
		<p class="note">An input with role=switch, checked from the start.</p>
	</section>
	<ListGroup header="Members">
		{#each members as m (m)}
			<ListRow label={m} href="/chat/room" />
		{/each}
	</ListGroup>
	<ListGroup header="Files">
		{#each ['Roadmap.pdf', 'Budget.xlsx', 'Logo.svg', 'Notes.md', 'Deploy.log'] as f (f)}
			<ListRow label={f} value="12 KB" />
		{/each}
	</ListGroup>
	<ListGroup footer="The end of the page.">
		<ListRow label="Leave chat" destructive onclick={() => {}} />
	</ListGroup>
</div>

<style>
	.details {
		box-sizing: border-box;
		height: 100dvh;
		overflow-y: auto;
		padding: 1rem 0;
		background: var(--tern-grouped-bg);
	}
	/* In the app the page is the container alone, the gallery's margins
	   undone: it runs from the bar to the screen's bottom edge. */
	@media (display-mode: native) {
		.details {
			/* main: 1.25rem above (narrow screens), 2rem of padding and 0.5rem below */
			margin: -1.25rem -1rem -2.5rem;
			padding: 1rem;
		}
	}
	/* The page's heading, for screen readers: the bar shows the title. */
	.title {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.plain {
		margin: 0 0 1.75rem;
	}
	.plain label {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0.75rem 1rem;
		border-radius: 0.75rem;
		background: var(--tern-grouped-surface);
	}
	.note {
		margin: 0.4rem 1rem;
		font-size: 0.8rem;
		color: var(--tern-grouped-muted);
	}
</style>
