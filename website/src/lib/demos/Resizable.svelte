<script lang="ts">
	import { Resizable } from '@ternkit/tern/ui';

	let size = $state(35);
</script>

<div class="frame">
	<Resizable bind:size min={20} max={70} label="Resize the project list">
		{#snippet first()}
			<ul>
				<li>web-app</li>
				<li>api</li>
				<li>docs</li>
			</ul>
		{/snippet}
		{#snippet second()}<p>The project list takes {Math.round(size)}% of the width.</p>{/snippet}
	</Resizable>
</div>

<style>
	.frame {
		width: 100%;
		height: 10rem;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
	}
	ul {
		margin: 0;
		padding: 0.75rem 1rem;
		list-style: none;
		line-height: 1.8;
	}
	p {
		margin: 0;
		padding: 0.75rem 1rem;
		color: var(--tern-muted);
	}
</style>
