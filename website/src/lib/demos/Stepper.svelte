<script lang="ts">
	import { Field, Input, Stepper, type StepperStep } from '@ternkit/tern/ui';

	const steps: StepperStep[] = [
		{ title: 'Project', description: 'Name and region' },
		{ title: 'Domain', description: 'Where it is served' },
		{ title: 'Environment', description: 'Variables' },
		{ title: 'Review' }
	];
	let current = $state(1);
	let name = $state('web-app');
	let domain = $state('');
	let finished = $state(false);
	const canNext = $derived(current === 0 ? name.trim() !== '' : current === 1 ? domain.trim() !== '' : true);
</script>

<div class="demo">
	{#if finished}
		<p>{name} is ready at {domain}.</p>
	{:else}
		<Stepper label="Project setup" {steps} bind:current linear={false} footer {canNext} level={2} onfinish={() => (finished = true)}>
			{#snippet panel(_, i)}
				{#if i === 0}
					<Field label="Project name"><Input bind:value={name} /></Field>
				{:else if i === 1}
					<Field label="Domain" description="Such as app.example.com"><Input bind:value={domain} /></Field>
				{:else if i === 2}
					<p>No variables yet. You can add them later.</p>
				{:else}
					<p>{name} will be served at {domain}.</p>
				{/if}
			{/snippet}
		</Stepper>
	{/if}
</div>

<style>
	.demo {
		width: 100%;
	}
	p {
		margin: 0;
	}
</style>
