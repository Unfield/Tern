<script lang="ts">
	import { StatusDot } from '@ternkit/tern/ui';
</script>

<div class="row">
	<StatusDot tone="success" label="Ready" />
	<StatusDot tone="accent" label="Building" pulse />
	<StatusDot tone="warning" label="Degraded" />
	<StatusDot tone="danger" label="Failed" />
	<StatusDot tone="neutral" label="Queued" />
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 1.25rem;
	}
</style>
