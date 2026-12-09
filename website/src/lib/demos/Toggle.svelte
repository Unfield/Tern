<script lang="ts">
	import { Toggle } from '@ternkit/tern/ui';

	let follow = $state(true);
	let wrap = $state(false);
	let bold = $state(false);
</script>

<div class="row">
	<Toggle bind:pressed={follow}>Follow logs</Toggle>
	<Toggle bind:pressed={wrap} variant="ghost">Wrap lines</Toggle>
	<Toggle bind:pressed={bold} size="sm" aria-label="Bold"><strong>B</strong></Toggle>
	<Toggle disabled>Timestamps</Toggle>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
