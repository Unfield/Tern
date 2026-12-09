<script lang="ts">
	import { Button, Field, Input, Sheet, Switch } from '@ternkit/tern/ui';

	let open = $state(false);
</script>

<Button variant="secondary" onclick={() => (open = true)}>Filter deployments</Button>

<Sheet bind:open title="Filters" description="Narrow down which deployments are listed.">
	<Switch checked>Only production</Switch>
	<Field label="Branch"><Input placeholder="Any branch" /></Field>
	{#snippet footer()}
		<Button variant="secondary" onclick={() => (open = false)}>Reset</Button>
		<Button onclick={() => (open = false)}>Apply</Button>
	{/snippet}
</Sheet>
