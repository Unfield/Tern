<script lang="ts">
	import { LineChart } from '@ternkit/tern/ui';

	const days = Array.from({ length: 14 }, (_, i) => ({
		day: `2026-11-${String(i + 1).padStart(2, '0')}`,
		requests: Math.round(4200 + i * 180 + Math.sin(i / 2) * 600),
		errors: Math.round(40 + Math.cos(i / 3) * 18)
	}));
</script>

<LineChart
	level={2}
	title="Requests"
	description="The last 14 days"
	data={days}
	x="day"
	series={[
		{ key: 'requests', label: 'Requests' },
		{ key: 'errors', label: 'Errors' }
	]}
/>
