<script lang="ts">
	import { Button, toast } from '@ternkit/tern/ui';
</script>

<div class="row">
	<Button variant="secondary" onclick={() => toast('Deployment queued')}>Default</Button>
	<Button variant="secondary" onclick={() => toast.success('Deployed to production', { description: 'web-app is live in Frankfurt.' })}>Success</Button>
	<Button variant="secondary" onclick={() => toast.warning('Certificate expires in 6 days')}>Warning</Button>
	<Button variant="secondary" onclick={() => toast.error('Build failed', { description: 'The build step exited with code 1.' })}>Error</Button>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
