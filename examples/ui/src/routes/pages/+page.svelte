<script lang="ts">
	import { Badge, Button, KeyValueItem, KeyValueList, Menu, Page, Section, Switch, Table, type KeyValueEntry } from '@ternkit/tern/ui';

	const details: KeyValueEntry[] = [
		{ label: 'Project ID', value: 'prj_7f3c9a1e44b2d0c8f1a6e5b3c2d9f0a1', mono: true, copy: true },
		{ label: 'Region', value: 'fra1' },
		{ label: 'Created', value: 'March 3, 2026' }
	];
	const domains = [
		{ name: 'app.example.com', status: 'Valid' },
		{ name: 'www.example.com', status: 'Pending' }
	];
	let previews = $state(true);
	let saved = $state(false);
</script>

<svelte:head><title>Pages · Tern UI</title></svelte:head>

<Page title="Settings" lead="How the web project builds and where it is served." crumbs={[{ label: 'Projects', href: '/pages' }, { label: 'web', href: '/pages' }]} width="narrow">
	{#snippet actions()}
		<Button variant="secondary" size="sm">Visit</Button>
		<Menu label="More actions" items={[{ label: 'Redeploy' }, { label: 'Copy URL' }]} align="end" size="sm">More</Menu>
	{/snippet}

	<Section title="General" description="Shown to your team." data-testid="general">
		<KeyValueList items={details} />
		{#snippet footer()}
			<Button size="sm" onclick={() => (saved = true)}>Save</Button>
		{/snippet}
	</Section>

	<Section title="Preview deployments" description="A deployment for every branch, at its own address.">
		{#snippet actions()}
			<Switch bind:checked={previews} aria-label="Preview deployments" />
		{/snippet}
		<KeyValueList>
			<KeyValueItem label="Status"><Badge>{previews ? 'On' : 'Off'}</Badge></KeyValueItem>
			<KeyValueItem label="Preview URL" value="https://web-git-main-acme.example.dev/a/really/long/path/that/must/wrap" mono copy />
		</KeyValueList>
		{#if saved}<p role="status">Saved.</p>{/if}
	</Section>

	<Section title="Domains" flush data-testid="domains">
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
</Page>
