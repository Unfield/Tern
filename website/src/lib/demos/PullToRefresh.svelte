<script lang="ts">
	import { PullToRefresh } from '@ternkit/tern/ui';

	let builds = $state(['#412 main', '#411 fix-cache', '#410 main']);
	let n = 413;

	async function refresh() {
		await new Promise((r) => setTimeout(r, 800));
		builds.unshift(`#${n++} main`);
	}
</script>

<div class="box">
	<PullToRefresh onrefresh={refresh} label="Builds">
		<ul>
			{#each builds as b (b)}
				<li>{b}</li>
			{/each}
		</ul>
	</PullToRefresh>
</div>

<style>
	.box {
		height: 14rem;
		width: 100%;
		max-width: 24rem;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	li {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--tern-border);
	}
</style>
