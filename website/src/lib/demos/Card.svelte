<script lang="ts">
	import { Badge, Button, Card } from '@ternkit/tern/ui';
</script>

<Card title="web-app" description="Production · Frankfurt" as="section" level={2}>
	{#snippet actions()}<Badge tone="success" dot>Ready</Badge>{/snippet}
	<p>Last deployed 12 minutes ago by Ada Lovelace from commit 4f2a9c1.</p>
	{#snippet footer()}
		<Button variant="secondary" size="sm">View logs</Button>
		<Button size="sm">Redeploy</Button>
	{/snippet}
</Card>
