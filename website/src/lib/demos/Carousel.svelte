<script lang="ts">
	import { Badge, Carousel } from '@ternkit/tern/ui';

	const regions = [
		{ name: 'Frankfurt', latency: '12 ms' },
		{ name: 'Virginia', latency: '84 ms' },
		{ name: 'Singapore', latency: '161 ms' },
		{ name: 'São Paulo', latency: '198 ms' },
		{ name: 'Sydney', latency: '243 ms' }
	];
</script>

<Carousel items={regions} label="Regions" perView={2}>
	{#snippet slide(region)}
		<div class="slide">
			<strong>{region.name}</strong>
			<Badge>{region.latency}</Badge>
		</div>
	{/snippet}
</Carousel>

<style>
	.slide {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		height: 6rem;
		padding: 1rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
</style>
