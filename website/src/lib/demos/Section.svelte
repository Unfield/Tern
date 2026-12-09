<script lang="ts">
	import { Button, KeyValueList, Section, Switch, Table } from '@ternkit/tern/ui';

	let previews = $state(true);
	const domains = [
		{ name: 'app.example.com', status: 'Valid' },
		{ name: 'www.example.com', status: 'Pending' }
	];
</script>

<div class="stack">
	<Section title="Preview deployments" description="A deployment for every branch, at its own address.">
		{#snippet actions()}
			<Switch bind:checked={previews} aria-label="Preview deployments" />
		{/snippet}
		<KeyValueList items={[{ label: 'Status', value: previews ? 'On' : 'Off' }, { label: 'Branches', value: 'All but main' }]} />
		{#snippet footer()}
			<Button size="sm">Save</Button>
		{/snippet}
	</Section>
	<Section title="Domains" flush>
		{#snippet actions()}
			<Button variant="secondary" size="sm">Add domain</Button>
		{/snippet}
		<Table caption="Domains" hideCaption columns={[{ key: 'name', header: 'Domain' }, { key: 'status', header: 'Status' }]} rows={domains} />
	</Section>
	<Section title="Delete project" description="Removes its deployments and domains. This can't be undone." tone="danger">
		{#snippet footer()}
			<Button variant="danger" size="sm">Delete project</Button>
		{/snippet}
	</Section>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
	}
</style>
