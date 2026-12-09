<script lang="ts">
	import { Button } from '@ternkit/tern/ui';

	let deploying = $state(false);

	function deploy() {
		deploying = true;
		setTimeout(() => (deploying = false), 1500);
	}
</script>

<div class="row">
	<Button onclick={deploy} loading={deploying}>Deploy</Button>
	<Button variant="secondary">View logs</Button>
	<Button variant="ghost">Cancel</Button>
	<Button variant="danger">Delete project</Button>
</div>
<div class="row">
	<Button size="sm">Small</Button>
	<Button>Medium</Button>
	<Button size="lg">Large</Button>
	<Button variant="secondary" disabled>Disabled</Button>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
	.row + .row {
		margin-top: 0.75rem;
	}
</style>
