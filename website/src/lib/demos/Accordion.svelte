<script lang="ts">
	import { Accordion } from '@ternkit/tern/ui';

	const items = [
		{ id: 'deploys', title: 'How do deployments work?' },
		{ id: 'regions', title: 'Which regions can I deploy to?' },
		{ id: 'domains', title: 'Can I use my own domain?' }
	];
</script>

<Accordion {items} level={2}>
	{#snippet content(id)}
		{#if id === 'deploys'}
			<p>Every push to main builds a new release and rolls it out with zero downtime.</p>
		{:else if id === 'regions'}
			<p>Frankfurt, Virginia and Singapore. Pick one per project, or several for failover.</p>
		{:else}
			<p>Yes. Point a CNAME at your project and a certificate is issued automatically.</p>
		{/if}
	{/snippet}
</Accordion>
