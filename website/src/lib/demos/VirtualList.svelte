<script lang="ts">
	import { VirtualList } from '@ternkit/tern/ui';

	const events = Array.from({ length: 10000 }, (_, i) => `Event ${i + 1}: request served in ${(i * 7) % 90} ms`);
</script>

<VirtualList items={events} rowHeight={32} height="16rem" label="Events">
	{#snippet row(event)}
		<div class="event">{event}</div>
	{/snippet}
</VirtualList>

<style>
	.event {
		display: flex;
		align-items: center;
		height: 100%;
		padding: 0 0.875rem;
		border-bottom: 1px solid var(--tern-border);
		font-size: 0.875rem;
	}
</style>
