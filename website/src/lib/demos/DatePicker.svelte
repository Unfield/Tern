<script lang="ts">
	import { DatePicker, Field, type DateRange } from '@ternkit/tern/ui';

	let expires = $state<string | null>(null);
	let maintenance = $state<DateRange>({ start: null, end: null });
</script>

<div class="stack">
	<Field label="Token expires" description="Leave empty to never expire.">
		<DatePicker bind:value={expires} min="2026-01-01" />
	</Field>
	<Field label="Maintenance window">
		<DatePicker mode="range" bind:value={maintenance} />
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
