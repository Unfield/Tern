<script lang="ts">
	import { Avatar, Badge, Item } from '@ternkit/tern/ui';

	const members = [
		{ name: 'Ada Lovelace', email: 'ada@example.com', role: 'Owner' },
		{ name: 'Grace Hopper', email: 'grace@example.com', role: 'Admin' },
		{ name: 'Alan Turing', email: 'alan@example.com', role: 'Member' }
	];
</script>

<ul>
	{#each members as m (m.email)}
		<Item as="li" title={m.name} description={m.email}>
			{#snippet media()}<Avatar name={m.name} size="2rem" />{/snippet}
			{#snippet actions()}<Badge>{m.role}</Badge>{/snippet}
		</Item>
	{/each}
</ul>

<style>
	ul {
		margin: 0;
		padding: 0;
		width: 100%;
	}
</style>
