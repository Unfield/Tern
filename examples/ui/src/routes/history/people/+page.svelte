<script lang="ts">
	import { Avatar } from '@ternkit/tern/ui';

	// A people picker as a sheet shows it: Cancel and Add in the
	// navigation bar and a search field under them. In the app the bar's
	// buttons stay while the search field is in use (in a sheet that is
	// the default), and Cancel closes the sheet with history.back().
	const people = ['Grace Hopper', 'Alan Turing', 'Katherine Johnson', 'Ada Lovelace', 'Margaret Hamilton', 'Edsger Dijkstra'];
	let query = $state('');
	let picked = $state<string[]>([]);
	let added = $state('');
	const shown = $derived(people.filter((p) => p.toLowerCase().includes(query.trim().toLowerCase())));
	const toggle = (p: string) => (picked = picked.includes(p) ? picked.filter((x) => x !== p) : [...picked, p]);
</script>

<svelte:head><title>Add people · Tern UI</title></svelte:head>

<header>
	<button type="button" data-native-bar="leading" onclick={() => history.back()}>Cancel</button>
	<h1>Add people</h1>
	<button type="button" data-native-bar onclick={() => (added = picked.length ? `Added ${picked.join(', ')}` : 'Added nobody')}>Add</button>
</header>
<input type="search" data-native-search bind:value={query} placeholder="Search" aria-label="Search people" />
{#if added}<p role="status">{added}</p>{/if}
<ul aria-label="People">
	{#each shown as p (p)}
		<li>
			<label>
				<Avatar name={p} size="2rem" />
				<span>{p}</span>
				<input type="checkbox" checked={picked.includes(p)} onchange={() => toggle(p)} />
			</label>
		</li>
	{/each}
</ul>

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
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	label {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.5rem 0;
		border-bottom: 1px solid var(--tern-border);
	}
	label span {
		flex: 1;
	}
	@media (display-mode: native) {
		header h1 {
			display: none;
		}
		label {
			padding: 0.5rem 1rem;
		}
	}
</style>
