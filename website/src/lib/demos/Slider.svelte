<script lang="ts">
	import { Field, Slider } from '@ternkit/tern/ui';

	let traffic = $state(25);
	let scale = $state<[number, number]>([2, 8]);
</script>

<div class="stack">
	<Field label="Canary traffic" description="{traffic}% of requests go to the new deployment.">
		<Slider bind:value={traffic} step={5} format={(v) => `${v}%`} />
	</Field>
	<Field label="Autoscaling" description="Between {scale[0]} and {scale[1]} instances.">
		<Slider bind:value={scale} min={1} max={20} format={(v) => `${v} instances`} />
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
