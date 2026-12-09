<script lang="ts">
	import { Stat } from '@ternkit/tern/ui';

	const trend = [31, 34, 33, 38, 41, 40, 45, 47, 52, 50, 56, 61];
</script>

<div class="row">
	<Stat label="Deployments" value={1284} delta={12.4} period="vs last month" {trend} />
	<Stat label="Error rate" value={0.8} format={(v) => `${v}%`} delta={-0.3} upIsGood={false} period="vs last week" />
</div>

<style>
	.row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
		gap: 1rem;
		width: 100%;
	}
</style>
