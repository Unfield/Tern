<script lang="ts">
	import { Field, Input } from '@ternkit/tern/ui';

	let name = $state('');
</script>

<div class="stack">
	<Field label="Project name">
		<Input bind:value={name} placeholder="my-project" />
	</Field>
	<Field label="Contact email">
		<Input type="email" placeholder="ops@example.com" autocomplete="email" />
	</Field>
	<Field label="Region">
		<Input value="eu-central" disabled />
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
