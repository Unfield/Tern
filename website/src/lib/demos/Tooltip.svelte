<script lang="ts">
	import { Button, Tooltip } from '@ternkit/tern/ui';
</script>

<div class="row">
	<Tooltip text="Copies the deployment URL">
		{#snippet children(props)}<Button variant="secondary" {...props}>Copy URL</Button>{/snippet}
	</Tooltip>
	<Tooltip text="Builds the latest commit again" side="bottom">
		{#snippet children(props)}<Button {...props}>Redeploy</Button>{/snippet}
	</Tooltip>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
