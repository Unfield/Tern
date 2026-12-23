<script lang="ts">
	import { ListGroup, ListRow } from '@ternkit/tern/ui';

	// An account page laid out as a `height: 100dvh` grid: a header that
	// stays and, under it, a grid that scrolls on its own. Natively its
	// rows run under the home indicator to the screen's bottom edge, and
	// only its end keeps clear of it, so the last row scrolls above it.
	// The fields' values sit at the rows' end, as in Settings, and a long
	// one keeps its row one line high.
	let name = $state('Ada Lovelace');
	let email = $state('ada.lovelace@analytical-engine.example.org, also reachable at the difference engine office');
	const devices = ['iPhone', 'iPad', 'MacBook', 'Pixel', 'Watch', 'Desktop', 'Studio display', 'TV', 'Car', 'Speaker'];
</script>

<svelte:head><title>Account</title></svelte:head>

<div class="account" data-native-tabs="hidden">
	<header class="head">
		<span class="avatar" aria-hidden="true">AL</span>
		<h1 class="name">{name || 'No name'}</h1>
	</header>
	<div class="list">
		<ListGroup header="Profile">
			<ListRow label="Name" bind:text={name} placeholder="Your name" autocomplete="name" />
			<ListRow label="Email" bind:text={email} type="email" inputmode="email" autocomplete="email" />
		</ListGroup>
		<ListGroup header="Devices">
			{#each devices as d (d)}
				<ListRow label={d} value="Signed in" />
			{/each}
		</ListGroup>
		<ListGroup footer="The end of the account page.">
			<ListRow label="Delete account" destructive onclick={() => {}} />
		</ListGroup>
	</div>
</div>

<style>
	.account {
		box-sizing: border-box;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		height: 100dvh;
		background: var(--tern-grouped-bg);
	}
	/* In the app the page is the grid alone, the gallery's margins undone:
	   it runs from the bar to the screen's bottom edge. */
	@media (display-mode: native) {
		.account {
			/* main: 1.25rem above (narrow screens), 2rem of padding and 0.5rem below */
			margin: -1.25rem -1rem -2.5rem;
		}
	}
	.head {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 1rem;
		border-bottom: 1px solid var(--tern-border);
	}
	.avatar {
		display: grid;
		place-items: center;
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 50%;
		background: #5856d6;
		color: white;
		font-weight: 600;
	}
	.name {
		margin: 0;
		font-size: 1.125rem;
	}
	.list {
		display: grid;
		align-content: start;
		overflow-y: auto;
		padding: 1rem;
	}
</style>
