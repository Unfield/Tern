<script lang="ts">
	import { Field, Rating } from '@ternkit/tern/ui';

	let score = $state(0);
</script>

<div class="stack">
	<Field label="How was the support you got?">
		<Rating bind:value={score} name="score" />
	</Field>
	<p>Average of 128 reviews: <Rating value={4.3} readonly size="sm" /></p>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
	}
	p {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0;
	}
</style>
