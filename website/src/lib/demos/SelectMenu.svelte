<script lang="ts">
	import { Field, SelectMenu, type Option } from '@ternkit/tern/ui';

	const regions: Option[] = [
		{ value: 'fra', label: 'Frankfurt', description: 'eu-central', group: 'Europe' },
		{ value: 'hel', label: 'Helsinki', description: 'eu-north', group: 'Europe' },
		{ value: 'iad', label: 'Ashburn', description: 'us-east', group: 'Americas' },
		{ value: 'sjc', label: 'San Jose', description: 'us-west', group: 'Americas' },
		{ value: 'sin', label: 'Singapore', description: 'Coming soon', group: 'Asia Pacific', disabled: true }
	];
	let region = $state<string | null>('fra');
</script>

<div class="stack">
	<Field label="Primary region">
		<SelectMenu options={regions} bind:value={region} />
	</Field>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
