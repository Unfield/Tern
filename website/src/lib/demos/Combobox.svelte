<script lang="ts">
	import { Combobox, Field, type Option } from '@ternkit/tern/ui';

	const members: Option[] = [
		{ value: 'ada', label: 'Ada Lovelace', description: 'ada@example.com', group: 'Admins' },
		{ value: 'grace', label: 'Grace Hopper', description: 'grace@example.com', group: 'Admins' },
		{ value: 'alan', label: 'Alan Turing', description: 'alan@example.com', group: 'Members' },
		{ value: 'katherine', label: 'Katherine Johnson', description: 'katherine@example.com', group: 'Members' },
		{ value: 'edsger', label: 'Edsger Dijkstra', description: 'Invitation pending', group: 'Members', disabled: true }
	];
	let owner = $state<string | null>('grace');
</script>

<div class="stack">
	<Field label="Project owner" description="Filters as you type.">
		<Combobox options={members} bind:value={owner} placeholder="Search members" empty="No one found" />
	</Field>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
