<script lang="ts">
	import { Button, Dialog, Field, Input, MultiCombobox, type Option } from '@ternkit/tern/ui';

	// A chat app's "new group" flows: a bottom dialog with a people field
	// whose list opens under it and a form whose submit button sits in the
	// footer (form="new-group"), and a sheet with a form and a bar button.
	const people: Option[] = ['Grace Hopper', 'Alan Turing', 'Katherine Johnson', 'Ada Lovelace', 'Margaret Hamilton', 'Edsger Dijkstra'].map((p) => ({ value: p.toLowerCase().replace(/ /g, '-'), label: p }));
	let open = $state(false);
	let members = $state<string[]>([]);
	let made = $state('');
</script>

<svelte:head><title>Groups · Tern UI</title></svelte:head>

<h1>Groups</h1>
{#if made}<p role="status">{made}</p>{/if}
<div class="actions">
	<Button onclick={() => (open = true)}>New group</Button>
	<a href="/groups/new" data-native-presentation="sheet">New group in a sheet</a>
</div>

<Dialog bind:open title="New group" side="bottom" draggable>
	<form
		id="new-group"
		onsubmit={(e) => {
			e.preventDefault();
			const name = String(new FormData(e.currentTarget).get('name') ?? '').trim() || 'Unnamed';
			made = `Made ${name} with ${members.length} ${members.length === 1 ? 'person' : 'people'}`;
			open = false;
		}}
	>
		<Field label="Group name">
			<Input name="name" autocomplete="off" />
		</Field>
		<Field label="Members">
			<MultiCombobox options={people} bind:value={members} placeholder="Add people" empty="Nobody found" />
		</Field>
	</form>
	{#snippet footer()}
		<Button variant="secondary" onclick={() => (open = false)}>Cancel</Button>
		<Button type="submit" form="new-group">Create</Button>
	{/snippet}
</Dialog>

<style>
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	.actions a {
		color: var(--tern-accent);
	}
</style>
