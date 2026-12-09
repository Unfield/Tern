<script lang="ts">
	import { Switch } from '@ternkit/tern/ui';

	let autoDeploy = $state(true);
	let maintenance = $state(false);
</script>

<div class="stack">
	<Switch bind:checked={autoDeploy}>Deploy on push</Switch>
	<Switch bind:checked={maintenance}>Maintenance mode</Switch>
	<Switch disabled>Edge caching</Switch>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
