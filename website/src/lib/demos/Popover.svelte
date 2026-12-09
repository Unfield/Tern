<script lang="ts">
	import { Button, Field, Input, Popover } from '@ternkit/tern/ui';

	let open = $state(false);
	let instances = $state('2');
</script>

<div class="row">
	<Popover title="Scale" bind:open>
		{#snippet trigger(props)}<Button variant="secondary" {...props}>Scale instances</Button>{/snippet}
		<Field label="Instances"><Input bind:value={instances} inputmode="numeric" /></Field>
		<Button size="sm" onclick={() => (open = false)}>Apply</Button>
	</Popover>
	<span>Running {instances} instances</span>
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
</style>
