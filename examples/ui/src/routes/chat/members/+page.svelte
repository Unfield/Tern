<script lang="ts">
	import { Avatar, ListGroup, ListRow, Toaster } from '@ternkit/tern/ui';

	// A room's details as an app lays them out: a 100dvh flex column with
	// a header that the app draws only in a browser (the navigation bar has
	// the title natively), a body that fills the rest, and in it the page's
	// section, its flex child, which scrolls on its own. A Toaster follows
	// the body (the gallery's layout has one too: this one stays empty).
	// Natively the section runs on under the home indicator to the
	// screen's bottom edge, and only its end keeps clear of it.
	const members = ['Ben Krause', 'Clara Novak', 'David Ito', 'Eva Lindqvist', 'Farid Haddad', 'Greta Olsen', 'Hugo Martin', 'Ines Duarte'];
	let pinned = $state(false);
	let notify = $state('All messages');
	let left = $state(false);
</script>

<svelte:head><title>Room details</title></svelte:head>

<div class="shell" data-native-tabs="hidden">
	<header class="head"><a href="/chat/photos" aria-label="Back">‹</a> <strong>Room details</strong></header>
	<div class="body">
		<section class="info" aria-label="Room details">
			<div class="who">
				<Avatar name="Projekt Nord" size="4.5rem" />
				<h1>Projekt Nord</h1>
				<p>{members.length} members</p>
			</div>
			<ListGroup header="Notifications">
				{#each ['All messages', 'Mentions only', 'Muted'] as n (n)}
					<ListRow label={n} value={notify === n ? '✓' : ''} onclick={() => (notify = n)} />
				{/each}
			</ListGroup>
			<ListGroup>
				<ListRow label="Pinned" bind:checked={pinned} />
			</ListGroup>
			<ListGroup header="Members">
				{#each members as m (m)}
					<ListRow label={m} value="Member" />
				{/each}
			</ListGroup>
			<ListGroup footer="The end of the room's details.">
				<ListRow label={left ? 'Left the room' : 'Leave room'} destructive onclick={() => (left = true)} />
			</ListGroup>
		</section>
	</div>
	<Toaster />
</div>

<style>
	.shell {
		display: flex;
		flex-direction: column;
		height: 100dvh;
		background: var(--tern-grouped-bg);
	}
	.head {
		display: flex;
		gap: 0.75rem;
		align-items: center;
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--tern-border);
	}
	.head a {
		color: inherit;
		text-decoration: none;
		font-size: 1.5rem;
		line-height: 1;
	}
	.body {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.body > :global(*) {
		flex: 1;
		min-height: 0;
	}
	.info {
		display: grid;
		align-content: start;
		overflow-y: auto;
		padding: 1rem 1rem 3rem;
	}
	.who {
		display: grid;
		justify-items: center;
		gap: 0.25rem;
		margin-bottom: 1.5rem;
		text-align: center;
	}
	.who h1 {
		margin: 0.5rem 0 0;
		font-size: 1.5rem;
	}
	.who p {
		margin: 0;
		color: var(--tern-grouped-muted);
	}
	/* In the app the page is the shell alone, the gallery's margins undone. */
	@media (display-mode: native) {
		.shell {
			margin: -1.25rem -1rem -2.5rem;
		}
		/* The navigation bar has the title. */
		.head {
			display: none;
		}
	}
</style>
