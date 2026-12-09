<script lang="ts">
	import { Field, Textarea } from '@ternkit/tern/ui';

	let notes = $state('');
</script>

<div class="stack">
	<Field label="Release notes" description="{notes.length} of 500 characters.">
		<Textarea bind:value={notes} maxlength={500} placeholder="What changed in this deployment?" />
	</Field>
	<Field label="Build command">
		<Textarea rows={2} value="go build -o app ./cmd/server" disabled />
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
