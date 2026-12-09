<script lang="ts">
	import { Field, NumberInput } from '@ternkit/tern/ui';

	let instances = $state<number | null>(2);
	let memory = $state<number | null>(512);
</script>

<div class="stack">
	<Field label="Instances" description="Between 1 and 10.">
		<NumberInput bind:value={instances} min={1} max={10} />
	</Field>
	<Field label="Memory (MB)">
		<NumberInput bind:value={memory} min={128} max={4096} step={128} unit="MB" />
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
