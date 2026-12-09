<script lang="ts">
	import { Banner, Button } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<Banner tone="info" title="New dashboard">Charts now show the last 90 days.</Banner>
	<Banner tone="warning" title="Maintenance on Sunday" dismissible>
		Builds pause for about ten minutes at 02:00 UTC.
		{#snippet action()}<Button size="sm" variant="secondary">Details</Button>{/snippet}
	</Banner>
	<Banner tone="success">Your domain is verified.</Banner>
	<Banner tone="danger" title="Payment failed">Update your card to keep the Pro plan.</Banner>
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
</style>
