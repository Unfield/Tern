<script lang="ts">
	import { Checkbox } from '@ternkit/tern/ui';

	let previews = $state(true);
	let alerts = $state(false);
</script>

<div class="stack">
	<Checkbox bind:checked={previews} description="Build a preview for every pull request.">Preview deployments</Checkbox>
	<Checkbox bind:checked={alerts}>Email me when a deployment fails</Checkbox>
	<Checkbox indeterminate>Select all regions</Checkbox>
	<Checkbox disabled>Protect production branch</Checkbox>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
