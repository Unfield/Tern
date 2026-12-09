<script lang="ts">
	import { Button, ButtonGroup } from '@ternkit/tern/ui';
</script>

<div class="row">
	<ButtonGroup label="Pagination">
		<Button variant="secondary">Previous</Button>
		<Button variant="secondary">1</Button>
		<Button variant="secondary">2</Button>
		<Button variant="secondary">Next</Button>
	</ButtonGroup>
	<ButtonGroup label="Deployment actions">
		<Button>Promote</Button>
		<Button variant="secondary">Redeploy</Button>
	</ButtonGroup>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
