<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Button, Switch, toast } from '@ternkit/tern/ui';
	import { resetToaster, toaster, type ToasterPosition } from '$lib/toaster.svelte.js';

	onDestroy(resetToaster);

	const positions: ToasterPosition[] = ['top-left', 'top-center', 'top-right', 'bottom-left', 'bottom-center', 'bottom-right'];
	let last = $state('');
	let deploys = 0;

	// A deploy that takes a moment, and fails every third time.
	function deploy() {
		const n = ++deploys;
		return new Promise<{ url: string }>((resolve, reject) =>
			setTimeout(() => (n % 3 === 0 ? reject(new Error('Build failed')) : resolve({ url: `preview-${n}.example.com` })), 3000)
		);
	}
	function promise() {
		toast.promise(deploy(), {
			loading: 'Deploying…',
			success: (r) => `Deployed to ${r.url}`,
			error: (e) => `Deploy failed: ${(e as Error).message}`
		});
	}
	function update() {
		const id = toast.loading('Uploading 3 files…', { id: 'upload' });
		setTimeout(() => toast('Uploading 2 of 3…', { id, tone: 'loading' }), 1000);
		setTimeout(() => toast.success('Uploaded 3 files', { id }), 2000);
	}
	function stack() {
		toast('Build queued');
		setTimeout(() => toast.success('Tests passed', { description: '412 tests in 38 s' }), 250);
		setTimeout(() => toast.warning('Bundle is 12% larger', { description: 'app.js grew by 18 kB.' }), 500);
		setTimeout(() => toast.info('Preview is ready', { action: { label: 'Open', onClick: () => (last = 'open') } }), 750);
	}
	function show(p: ToasterPosition) {
		toaster.position = p;
		toast(`Shown ${p.replace('-', ' ')}`, { description: 'New toasts come in from this edge.' });
	}
</script>

{#snippet party()}🎉{/snippet}
{#snippet card({ dismiss }: { id: string | number; dismiss: () => void })}
	<div class="custom">
		<strong>Ada invited you</strong>
		<span>to the project Lighthouse.</span>
		<div class="row">
			<Button size="sm" onclick={() => ((last = 'joined'), dismiss())}>Join</Button>
			<Button size="sm" variant="ghost" onclick={dismiss}>Later</Button>
		</div>
	</div>
{/snippet}

<svelte:head><title>Toasts · Tern UI</title></svelte:head>

<h1>Toasts</h1>
<p class="lead">Short messages that stack like cards: hover, focus or tap the stack to open it, swipe a toast toward its edge to dismiss it, and press Alt+T to reach them with the keyboard.</p>

<section aria-labelledby="kinds">
	<h2 id="kinds">Kinds</h2>
	<div class="buttons">
		<Button variant="secondary" onclick={() => toast('Event created')}>Default</Button>
		<Button variant="secondary" onclick={() => toast('Event created', { description: 'Monday, January 3rd at 6:00 pm' })}>Description</Button>
		<Button variant="secondary" onclick={() => toast.success('Changes saved')}>Success</Button>
		<Button variant="secondary" onclick={() => toast.error('Could not save', { description: 'The server did not answer.' })}>Error</Button>
		<Button variant="secondary" onclick={() => toast.warning('Your trial ends in 3 days')}>Warning</Button>
		<Button variant="secondary" onclick={() => toast.info('A new version is available')}>Info</Button>
		<Button variant="secondary" onclick={() => toast.loading('Syncing…', { id: 'sync' })}>Loading</Button>
		<Button variant="secondary" onclick={() => toast('Party time', { icon: party })}>Custom icon</Button>
		<Button variant="secondary" onclick={() => toast.custom(card, { duration: 0 })}>Custom</Button>
		<Button variant="secondary" onclick={() => toast.error('Payment failed', { important: true, description: 'Announced at once.' })}>Important</Button>
	</div>
</section>

<section aria-labelledby="buttons">
	<h2 id="buttons">Buttons and updates</h2>
	<div class="buttons">
		<Button
			variant="secondary"
			onclick={() => toast('Message archived', { action: { label: 'Undo', onClick: () => (last = 'undo') }, onDismiss: () => (last = last || 'dismissed') })}>Action</Button
		>
		<Button
			variant="secondary"
			onclick={() =>
				toast('Delete 3 files?', {
					duration: 0,
					action: { label: 'Delete', onClick: () => (last = 'delete') },
					cancel: { label: 'Cancel', onClick: () => (last = 'cancel') }
				})}>Action and cancel</Button
		>
		<Button variant="secondary" onclick={promise}>Promise</Button>
		<Button variant="secondary" onclick={update}>Update by id</Button>
		<Button variant="secondary" onclick={stack}>Stack of four</Button>
		<Button variant="ghost" onclick={() => toast.dismiss()}>Dismiss all</Button>
	</div>
	<p class="last" data-testid="last-toast">Last button: {last || 'none'}</p>
</section>

<section aria-labelledby="positions">
	<h2 id="positions">Positions</h2>
	<div class="buttons">
		{#each positions as p (p)}
			<Button variant={toaster.position === p ? 'primary' : 'secondary'} aria-pressed={toaster.position === p} onclick={() => show(p)}>{p}</Button>
		{/each}
	</div>
</section>

<section aria-labelledby="options">
	<h2 id="options">Toaster options</h2>
	<div class="options">
		<Switch bind:checked={toaster.expand}>Always expanded</Switch>
		<Switch bind:checked={toaster.richColors}>Rich colours</Switch>
		<Switch bind:checked={toaster.closeButton}>Close button</Switch>
		<Switch bind:checked={() => toaster.duration === 0, (on) => (toaster.duration = on ? 0 : undefined)}>Keep them until dismissed</Switch>
	</div>
</section>

<style>
	.lead {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2rem;
	}
	h2 {
		font-size: 1rem;
		margin: 0 0 0.75rem;
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.options {
		display: grid;
		gap: 0.75rem;
	}
	.last {
		color: var(--tern-muted);
		font-size: 0.875rem;
	}
	.custom {
		display: grid;
		gap: 0.25rem;
		padding: 0.875rem 1rem;
		border-radius: var(--tern-radius);
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-top: 3px solid var(--tern-accent);
		box-shadow: var(--tern-shadow-lg);
		font-size: 0.875rem;
	}
	.custom .row {
		display: flex;
		gap: 0.5rem;
		margin-top: 0.5rem;
	}
</style>
