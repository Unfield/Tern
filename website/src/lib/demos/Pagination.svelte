<script lang="ts">
	import { Pagination } from '@ternkit/tern/ui';

	let page = $state(4);
</script>

<div class="stack">
	<Pagination bind:page pages={20} label="Deployments pages" />
	<p>Showing deployments {(page - 1) * 20 + 1}–{page * 20}</p>
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
	p {
		margin: 0;
		color: var(--tern-muted);
	}
</style>
