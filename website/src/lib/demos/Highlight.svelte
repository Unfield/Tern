<script lang="ts">
	import { Field, Highlight, Input, type Segment } from '@ternkit/tern/ui';

	const domains = ['example.com', 'api.example.com', 'docs.example.com', 'status.example.org'];
	let query = $state('api');

	function segments(text: string, q: string): Segment[] {
		const i = q ? text.toLowerCase().indexOf(q.toLowerCase()) : -1;
		if (i < 0) return [{ text }];
		return [{ text: text.slice(0, i) }, { text: text.slice(i, i + q.length), match: true }, { text: text.slice(i + q.length) }];
	}
</script>

<div class="stack">
	<Field label="Filter domains"><Input bind:value={query} autocomplete="off" /></Field>
	<ul>
		{#each domains as d (d)}<li><Highlight text={segments(d, query)} /></li>{/each}
	</ul>
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
		line-height: 1.8;
	}
</style>
