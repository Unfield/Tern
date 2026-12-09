<script lang="ts">
	import { Badge } from '@ternkit/tern/ui';
</script>

<div class="row">
	<Badge>Draft</Badge>
	<Badge tone="accent">Preview</Badge>
	<Badge tone="success" dot>Ready</Badge>
	<Badge tone="warning" dot>Building</Badge>
	<Badge tone="danger" dot>Failed</Badge>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
