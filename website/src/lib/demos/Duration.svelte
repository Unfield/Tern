<script lang="ts">
	import { Duration } from '@ternkit/tern/ui';

	const steps = [
		{ name: 'Cache hit', ms: 380 },
		{ name: 'Tests', ms: 4200 },
		{ name: 'Build', ms: 102_000 },
		{ name: 'Migration', ms: 7_500_000 },
		{ name: 'Uptime', ms: 274_000_000 }
	];
</script>

<dl class="list">
	{#each steps as s (s.name)}
		<div>
			<dt>{s.name}</dt>
			<dd><Duration ms={s.ms} /></dd>
		</div>
	{/each}
</dl>

<style>
	.list {
		display: grid;
		gap: 0.5rem;
		min-width: 14rem;
		margin: 0;
	}
	.list div {
		display: flex;
		justify-content: space-between;
		gap: 2rem;
	}
	dd {
		margin: 0;
		color: var(--tern-muted);
	}
</style>
