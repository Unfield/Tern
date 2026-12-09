<script lang="ts">
	import { Field, TagsInput } from '@ternkit/tern/ui';

	let domains = $state(['example.com', 'www.example.com']);
</script>

<div class="stack">
	<Field label="Domains" description="Press Enter or comma after each. Up to 5.">
		<TagsInput bind:value={domains} max={5} placeholder="Add a domain" normalize={(t) => t.trim().toLowerCase() || null} />
	</Field>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
