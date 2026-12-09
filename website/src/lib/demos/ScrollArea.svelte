<script lang="ts">
	import { ScrollArea } from '@ternkit/tern/ui';

	const lines = Array.from({ length: 40 }, (_, i) => `12:${String(i).padStart(2, '0')}:07  GET /api/projects 200 ${18 + ((i * 7) % 40)}ms`);
</script>

<div class="frame">
	<ScrollArea label="Request log" maxHeight="12rem">
		<ul>
			{#each lines as line, i (i)}<li>{line}</li>{/each}
		</ul>
	</ScrollArea>
</div>

<style>
	.frame {
		width: 100%;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	ul {
		margin: 0;
		padding: 0.5rem 1rem;
		list-style: none;
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
		line-height: 1.8;
	}
</style>
