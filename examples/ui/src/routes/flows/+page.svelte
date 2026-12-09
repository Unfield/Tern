<script lang="ts">
	import { Banner, Button, Card, Checklist, Field, Input, Stepper, type ChecklistItem, type StepperStep } from '@ternkit/tern/ui';

	const setup: StepperStep[] = [
		{ title: 'Project', description: 'Name and region' },
		{ title: 'Domain', description: 'Where it is served' },
		{ title: 'Environment', description: 'Variables and secrets' },
		{ title: 'Review' }
	];
	let step = $state(0);
	let project = $state('');
	let domain = $state('');
	let finished = $state(false);
	const canNext = $derived(step === 0 ? project.trim() !== '' : step === 1 ? domain.trim() !== '' : true);

	const deploy: StepperStep[] = [{ title: 'Build' }, { title: 'Upload' }, { title: 'Health check', error: true }, { title: 'Promote' }];
	let deployStep = $state(2);

	let items = $state<ChecklistItem[]>([
		{ id: 'account', title: 'Create your account', done: true },
		{ id: 'project', title: 'Create a project', description: 'A project holds your apps and their settings.', done: true, href: '#stepper' },
		{ id: 'domain', title: 'Add a domain', description: 'Point a domain you own at your app.', done: false, action: { label: 'Add domain', onclick: () => complete('domain') } },
		{ id: 'deploy', title: 'Deploy your first app', description: 'Push to the main branch, or deploy from here.', done: false, action: { label: 'Deploy', onclick: () => complete('deploy') } },
		{ id: 'invite', title: 'Invite your team', done: false, action: { label: 'Invite', onclick: () => complete('invite') } }
	]);
	let checklistOpen = $state(true);
	let checklistGone = $state(false);
	function complete(id: string) {
		const it = items.find((i) => i.id === id);
		if (it) it.done = true;
	}

	let showSaved = $state(false);
</script>

<svelte:head><title>Flows · Tern UI</title></svelte:head>

<Banner id="flows-maintenance" dismissible tone="warning" title="Maintenance on Sunday">
	Builds pause for about ten minutes at 02:00 UTC.
	{#snippet action()}<Button size="sm" variant="secondary" href="#banners">Details</Button>{/snippet}
</Banner>

<h1>Flows</h1>

<section aria-labelledby="stepper">
	<h2 id="stepper">Stepper</h2>
	<Card>
		{#if finished}
			<p data-testid="finished">Project {project} is set up at {domain}.</p>
		{:else}
			<Stepper label="Project setup" steps={setup} bind:current={step} linear={false} footer {canNext} level={3} onfinish={() => (finished = true)}>
				{#snippet panel(s, i)}
					{#if i === 0}
						<Field label="Project name"><Input bind:value={project} /></Field>
					{:else if i === 1}
						<Field label="Domain" description="Such as app.example.com"><Input bind:value={domain} /></Field>
					{:else if i === 2}
						<p>No variables yet. You can add them later.</p>
					{:else}
						<p>{s.title}: {project} at {domain}.</p>
					{/if}
				{/snippet}
			</Stepper>
		{/if}
	</Card>
	<div class="narrow" data-testid="narrow">
		<Stepper label="Deployment" steps={deploy} current={deployStep} />
	</div>
	<Card>
		<Stepper label="Deployment steps" orientation="vertical" steps={deploy} bind:current={deployStep} />
	</Card>
</section>

<section aria-labelledby="onboarding">
	<h2 id="onboarding">Onboarding</h2>
	{#if checklistGone}
		<p data-testid="checklist-gone">The checklist was dismissed.</p>
	{:else}
		<Checklist level={3} {items} bind:open={checklistOpen} description="A few steps to your first deployment." ondismiss={() => (checklistGone = true)} />
	{/if}
</section>

<section aria-labelledby="banners">
	<h2 id="banners">Banners</h2>
	<div class="stack">
		<Banner tone="info" title="New dashboard">Charts now show the last 90 days.</Banner>
		<Banner tone="success">Your domain is verified.</Banner>
		<Banner tone="danger" title="Payment failed">Update your card to keep the Pro plan. <a href="#banners">Billing</a></Banner>
		<div>
			<Button variant="secondary" onclick={() => (showSaved = true)}>Save settings</Button>
		</div>
		{#if showSaved}
			<Banner tone="success" announce dismissible ondismiss={() => (showSaved = false)}>Settings saved.</Banner>
		{/if}
	</div>
</section>

<style>
	h1 {
		margin: 1.5rem 0 0;
		font-size: 1.75rem;
		letter-spacing: -0.02em;
	}
	section {
		margin-top: 2.5rem;
		display: grid;
		gap: 1.25rem;
	}
	h2 {
		margin: 0;
	}
	.narrow {
		max-width: 22rem;
	}
	.stack {
		display: grid;
		gap: 0.75rem;
	}
	p {
		margin: 0;
	}
</style>
