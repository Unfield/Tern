<script lang="ts">
	import { Heatmap } from '@ternkit/tern/ui';

	// A year of deploys, the same on every load.
	const end = '2026-11-28';
	const data: Record<string, number> = {};
	let seed = 7;
	for (let i = 0; i < 371; i++) {
		const d = new Date(Date.UTC(2026, 10, 28 - i));
		seed = (seed * 16807) % 2147483647;
		const r = (seed % 1000) / 1000;
		const weekend = d.getUTCDay() === 0 || d.getUTCDay() === 6;
		const n = Math.floor(r * r * (weekend ? 4 : 13));
		if (n > 0) data[d.toISOString().slice(0, 10)] = n;
	}
</script>

<div class="wide">
	<Heatmap label="Deploys" level={2} {data} {end} format={(n) => `${n} ${n === 1 ? 'deploy' : 'deploys'}`} />
</div>

<style>
	.wide {
		width: 100%;
		min-width: 0;
	}
</style>
