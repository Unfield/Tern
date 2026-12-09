<script lang="ts">
	import { Button, Dialog, Field, Input, toast } from '@ternkit/tern/ui';

	let open = $state(false);
	let name = $state('web-app');
</script>

<Button variant="secondary" onclick={() => (open = true)}>Rename project</Button>

<Dialog bind:open title="Rename project" description="The name shows in the dashboard and in preview URLs.">
	<Field label="Project name"><Input bind:value={name} autocomplete="off" /></Field>
	{#snippet footer()}
		<Button variant="secondary" onclick={() => (open = false)}>Cancel</Button>
		<Button
			onclick={() => {
				open = false;
				toast.success(`Renamed to ${name}`);
			}}>Save</Button
		>
	{/snippet}
</Dialog>
