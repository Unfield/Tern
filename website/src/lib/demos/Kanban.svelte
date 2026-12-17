<script lang="ts">
	import { Kanban, type KanbanColumn } from '@ternkit/tern/ui';

	let columns = $state<KanbanColumn[]>([
		{
			id: 'todo',
			title: 'To do',
			cards: [
				{ id: 1, title: 'Rotate the API keys', description: 'Before the audit' },
				{ id: 2, title: 'Move logs to fra1' }
			]
		},
		{ id: 'doing', title: 'In progress', limit: 2, cards: [{ id: 3, title: 'Postgres 17 upgrade' }] },
		{ id: 'done', title: 'Done', cards: [{ id: 4, title: 'Status page' }] }
	]);
	let last = $state('');
</script>

<div class="stack">
	<Kanban bind:columns label="Platform work" onmove={(m) => (last = `${m.id} to ${m.to} at ${m.index}`)} />
	<p>Last move: {last || 'none'}</p>
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
	p {
		margin: 0;
	}
</style>
