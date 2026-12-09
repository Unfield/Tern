<script lang="ts">
	import { Field, PasswordInput } from '@ternkit/tern/ui';

	let password = $state('');
</script>

<div class="stack">
	<Field label="New password" description="At least 12 characters.">
		<PasswordInput bind:value={password} autocomplete="new-password" />
	</Field>
	<p>{password.length} of 12 characters</p>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
	p {
		margin: 0;
		font-size: 0.875rem;
		color: var(--tern-muted);
	}
</style>
