<script lang="ts">
	import { Alert, Button } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<Alert tone="info" title="Scheduled maintenance">Builds pause for about ten minutes on Sunday at 02:00 UTC.</Alert>
	<Alert tone="success">Deployment to Frankfurt finished in 42 seconds.</Alert>
	<Alert tone="warning" title="Certificate expires soon">
		The certificate for api.example.com expires in 6 days.
		{#snippet action()}<Button size="sm" variant="secondary">Renew now</Button>{/snippet}
	</Alert>
	<Alert tone="danger" title="Build failed">The build step exited with code 1. Check the logs for details.</Alert>
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
</style>
