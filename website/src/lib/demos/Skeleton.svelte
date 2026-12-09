<script lang="ts">
	import { Skeleton } from '@ternkit/tern/ui';
</script>

<div class="card" role="status" aria-busy="true" aria-label="Loading project">
	<Skeleton width="2.5rem" height="2.5rem" radius="999px" />
	<div class="stack">
		<Skeleton width="40%" height="1.25rem" />
		<Skeleton />
		<Skeleton width="75%" />
	</div>
</div>

<style>
	.card {
		display: flex;
		gap: 0.75rem;
		width: 100%;
	}
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
</style>
