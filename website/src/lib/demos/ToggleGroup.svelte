<script lang="ts">
	import { ToggleGroup } from '@ternkit/tern/ui';

	let range = $state<string | null>('24h');
	let levels = $state<string[]>(['warn', 'error']);
</script>

<div class="row">
	<ToggleGroup
		label="Time range"
		bind:value={range}
		options={[
			{ value: '1h', label: '1h' },
			{ value: '24h', label: '24h' },
			{ value: '7d', label: '7d' },
			{ value: '30d', label: '30d' }
		]}
	/>
	<ToggleGroup
		label="Log levels"
		type="multiple"
		size="sm"
		bind:value={levels}
		options={[
			{ value: 'info', label: 'Info' },
			{ value: 'warn', label: 'Warn' },
			{ value: 'error', label: 'Error' }
		]}
	/>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
