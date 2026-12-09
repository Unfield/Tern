<script lang="ts">
	import { Sparkline } from '@ternkit/tern/ui';
</script>

<p class="row">
	p95 latency
	<Sparkline label="p95 latency over the last hour" values={[120, 132, 101, 134, 90, 230, 210, 140, 128, 119, 98, 104]} />
	<strong>104 ms</strong>
</p>

<style>
	.row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin: 0;
	}
</style>
