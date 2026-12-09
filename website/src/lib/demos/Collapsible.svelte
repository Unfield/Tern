<script lang="ts">
	import { Collapsible } from '@ternkit/tern/ui';

	let open = $state(false);
</script>

<Collapsible bind:open label="Build settings">
	<dl>
		<dt>Build command</dt>
		<dd><code>npm run build</code></dd>
		<dt>Output directory</dt>
		<dd><code>dist</code></dd>
	</dl>
</Collapsible>

<style>
	dl {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.4rem 1rem;
		margin: 0;
	}
	dt {
		color: var(--tern-muted);
	}
	dd {
		margin: 0;
	}
</style>
