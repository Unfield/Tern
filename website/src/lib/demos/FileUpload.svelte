<script lang="ts">
	import { Field, FileUpload } from '@ternkit/tern/ui';

	let files = $state<File[]>([]);
</script>

<div class="stack">
	<Field label="Build artifacts">
		<FileUpload bind:files multiple maxFiles={5} accept=".zip,.tar.gz,.json" maxSize={10 * 1024 * 1024} hint="ZIP, tarball or JSON, up to 10 MB each" />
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
