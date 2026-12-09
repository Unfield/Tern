<script lang="ts">
	import { DonutChart } from '@ternkit/tern/ui';

	const usage = [
		{ name: 'Functions', gb: 42 },
		{ name: 'Static files', gb: 28 },
		{ name: 'Images', gb: 17 },
		{ name: 'Logs', gb: 9 }
	];
</script>

<DonutChart level={2} title="Bandwidth" data={usage} label="name" value="gb" totalLabel="GB" />
