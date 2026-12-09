<script lang="ts">
	import { Button, FilterBar, type Filter, type FilterValue } from '@ternkit/tern/ui';

	const filters: Filter[] = [
		{
			key: 'status',
			label: 'Status',
			multiple: true,
			options: [
				{ value: 'ready', label: 'Ready' },
				{ value: 'building', label: 'Building' },
				{ value: 'failed', label: 'Failed' },
				{ value: 'error', label: 'Error' }
			]
		},
		{
			key: 'region',
			label: 'Region',
			options: [
				{ value: 'fra', label: 'Frankfurt' },
				{ value: 'hel', label: 'Helsinki' },
				{ value: 'ash', label: 'Ashburn' }
			]
		}
	];
	let value = $state<FilterValue>({ status: ['failed', 'error'] });
</script>

<form method="get" class="bar">
	<FilterBar {filters} bind:value search searchPlaceholder="Search deployments" />
	<Button type="submit" variant="secondary" size="sm">Apply</Button>
</form>

<style>
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: 0.75rem;
		width: 100%;
	}
	.bar :global(.tern-filterbar) {
		flex: 1;
	}
</style>
