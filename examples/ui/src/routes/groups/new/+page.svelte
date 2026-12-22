<script lang="ts">
	import { ListGroup, ListRow } from '@ternkit/tern/ui';

	// A sheet with a form: Create in the navigation bar works with one tap
	// while the name field has the keyboard.
	let name = $state('');
	let topic = $state('');
	let made = $state('');
</script>

<svelte:head><title>New group · Tern UI</title></svelte:head>

<header>
	<button type="button" data-native-bar="leading" onclick={() => history.back()}>Cancel</button>
	<h1>New group</h1>
	<button type="button" data-native-bar disabled={!name.trim()} onclick={() => (made = `Created ${name.trim()}`)}>Create</button>
</header>
{#if made}<p role="status">{made}</p>{/if}
<ListGroup header="Group">
	<ListRow label="Name" bind:text={name} />
	<ListRow label="Topic" bind:text={topic} placeholder="Optional" />
</ListGroup>

<style>
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	header button {
		border: 0;
		background: none;
		color: var(--tern-accent);
		font: inherit;
		cursor: pointer;
	}
	header button:disabled {
		color: var(--tern-muted-fg);
		cursor: default;
	}
	@media (display-mode: native) {
		header h1 {
			display: none;
		}
	}
</style>
