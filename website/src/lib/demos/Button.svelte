<script lang="ts">
	import { Button, Input, Menu } from '@ternkit/tern/ui';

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
<!-- A small toolbar: the size is set once, and every control in it follows. -->
<div class="row tern-size-sm">
	<div class="search"><Input type="search" aria-label="Search deployments" placeholder="Search deployments" /></div>
	<Menu items={[{ label: 'Production' }, { label: 'Preview' }]}>Environment</Menu>
	<Button variant="secondary">Redeploy</Button>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
	.search {
		width: 12rem;
	}
	.row + .row {
		margin-top: 0.75rem;
	}
</style>
