<script lang="ts">
	import { Field, InputOTP } from '@ternkit/tern/ui';

	let code = $state('');
	let entered = $state('');
</script>

<div class="stack">
	<Field label="Verification code" description="We sent a 6-digit code to your phone.">
		<InputOTP bind:value={code} oncomplete={(c) => (entered = c)} />
	</Field>
	{#if entered}<p>Checking code {entered}…</p>{/if}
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
		color: var(--tern-muted);
	}
</style>
