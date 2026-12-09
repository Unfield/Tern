<script lang="ts">
	import { Button, Drawer, Field, Input } from '@ternkit/tern/ui';

	let open = $state(false);
</script>

<Button variant="secondary" onclick={() => (open = true)}>Share preview</Button>

<Drawer bind:open title="Share preview" description="Anyone with the link can view this deployment.">
	<Field label="Preview link"><Input value="https://web-app-4f2a9c1.example.com" readonly /></Field>
	{#snippet footer()}<Button onclick={() => (open = false)}>Done</Button>{/snippet}
</Drawer>
