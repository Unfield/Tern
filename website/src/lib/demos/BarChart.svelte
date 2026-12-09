<script lang="ts">
	import { BarChart } from '@ternkit/tern/ui';

	const regions = [
		{ region: 'Frankfurt', builds: 412, failed: 12 },
		{ region: 'Helsinki', builds: 268, failed: 9 },
		{ region: 'Ashburn', builds: 351, failed: 20 },
		{ region: 'Singapore', builds: 140, failed: 4 }
	];
</script>

<BarChart
	level={2}
	title="Builds by region"
	data={regions}
	x="region"
	series={[
		{ key: 'builds', label: 'Builds' },
		{ key: 'failed', label: 'Failed' }
	]}
/>
