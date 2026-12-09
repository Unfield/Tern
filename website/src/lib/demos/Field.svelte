<script lang="ts">
	import { Field, Input } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<Field label="Project name" description="Lowercase letters, digits and dashes." required>
		<Input value="billing-api" />
	</Field>
	<Field label="Custom domain" error="This domain is already in use.">
		<Input value="app.example.com" />
	</Field>
	<Field label="Project ID" disabled>
		<Input value="prj_8f3k2m" readonly />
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
