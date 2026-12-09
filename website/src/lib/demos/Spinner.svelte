<script lang="ts">
	import { Button, Spinner } from '@ternkit/tern/ui';
</script>

<div class="row">
	<Spinner label="Loading deployments" size="1rem" />
	<Spinner label="Loading deployments" />
	<Spinner label="Loading deployments" size="2rem" />
	<Button loading>Deploying</Button>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
