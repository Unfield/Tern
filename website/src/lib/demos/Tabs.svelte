<script lang="ts">
	import { Tabs } from '@ternkit/tern/ui';

	let tab = $state('deployments');
</script>

<Tabs
	label="Project"
	bind:value={tab}
	tabs={[
		{ id: 'deployments', label: 'Deployments' },
		{ id: 'domains', label: 'Domains' },
		{ id: 'logs', label: 'Logs' },
		{ id: 'billing', label: 'Billing', disabled: true }
	]}
>
	{#snippet panel(id)}
		{#if id === 'deployments'}
			<p>12 deployments this week, the latest 12 minutes ago.</p>
		{:else if id === 'domains'}
			<p>example.com and www.example.com point at this project.</p>
		{:else}
			<p>No errors in the last 24 hours.</p>
		{/if}
	{/snippet}
</Tabs>
