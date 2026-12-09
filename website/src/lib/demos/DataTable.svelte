<script lang="ts">
	import { Badge, Button, DataTable, toast } from '@ternkit/tern/ui';

	type Project = { name: string; region: string; requests: number; status: string };
	const projects: Project[] = ['api', 'web', 'docs', 'admin', 'worker', 'status', 'blog', 'shop'].map((name, i) => ({
		name,
		region: ['Frankfurt', 'Helsinki', 'Ashburn'][i % 3]!,
		requests: 92000 - i * 9100,
		status: i % 5 === 4 ? 'Failed' : 'Ready'
	}));
	let selected = $state<string[]>([]);
</script>

<DataTable
	caption="Projects"
	rows={projects}
	key={(p) => p.name}
	pageSize={5}
	searchable
	selectable
	bind:selected
	columns={[
		{ key: 'name', header: 'Project', sortable: true },
		{ key: 'region', header: 'Region', sortable: true },
		{ key: 'requests', header: 'Requests', sortable: true, align: 'end' },
		{ key: 'status', header: 'Status', cell: status }
	]}
>
	{#snippet toolbar(keys)}
		<Button size="sm" variant="secondary" disabled={!keys.length} onclick={() => toast(`Redeploying ${keys.length} projects`)}>Redeploy</Button>
	{/snippet}
</DataTable>

{#snippet status(p: Project)}<Badge tone={p.status === 'Failed' ? 'danger' : 'success'} dot>{p.status}</Badge>{/snippet}
