<script lang="ts">
	import { Button, Field, Input, InputGroup } from '@ternkit/tern/ui';

	let copied = $state(false);
</script>

<div class="stack">
	<Field label="Domain" description="Without https://.">
		<InputGroup>
			{#snippet start()}https://{/snippet}
			<Input placeholder="app.example.com" />
		</InputGroup>
	</Field>
	<Field label="Memory limit">
		<InputGroup>
			<Input type="number" value="512" />
			{#snippet end()}MB{/snippet}
		</InputGroup>
	</Field>
	<Field label="Deploy hook">
		<InputGroup>
			<Input value="https://hooks.example.com/d/7Hq2" readonly />
			{#snippet end()}
				<Button size="sm" variant="ghost" onclick={() => (copied = true)}>{copied ? 'Copied' : 'Copy'}</Button>
			{/snippet}
		</InputGroup>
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
