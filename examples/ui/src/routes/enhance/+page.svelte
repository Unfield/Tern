<script lang="ts">
	import { enhance, type SubmitFunction } from '@ternkit/tern';
	import { pan, type PanEvent } from '@ternkit/tern/device';
	import { Button, Input } from '@ternkit/tern/ui';

	let { form } = $props();
	let shown = $state(true);
	let ran = $state(0);
	let which = $state('first');
	let dragged = $state('');

	// Which function runs is state: a change replaces it without a new form.
	const submits: Record<string, SubmitFunction> = {
		first: ({ formData }) => {
			formData.set('text', `first ${formData.get('text')}`);
			ran++;
		},
		second: ({ formData }) => {
			formData.set('text', `second ${formData.get('text')}`);
			ran++;
		}
	};
	const drag = (e: PanEvent) => (dragged = `${e.phase} ${Math.round(e.dx)}`);
</script>

<svelte:head><title>Enhanced forms · Tern UI</title></svelte:head>

<h1>Enhanced forms</h1>
<p>Forms that post in the background, with <code>enhance</code> attached in each way Svelte offers.</p>

{#if shown}
	<form method="POST" data-testid="attach" {@attach enhance}>
		<Input name="text" aria-label="Attachment" /><Button type="submit">Attach</Button>
	</form>
	<form method="POST" data-testid="attach-submit" {@attach enhance(submits[which])}>
		<Input name="text" aria-label="Attachment with a function" /><Button type="submit">Attach with function</Button>
	</form>
	<!-- The action syntax, for apps that still have it. -->
	<!-- svelte-ignore action_deprecated -->
	<form method="POST" data-testid="use" use:enhance>
		<Input name="text" aria-label="Action" /><Button type="submit">Act</Button>
	</form>
	<!-- svelte-ignore action_deprecated -->
	<form method="POST" data-testid="use-submit" use:enhance={submits[which]}>
		<Input name="text" aria-label="Action with a function" /><Button type="submit">Act with function</Button>
	</form>
	<div class="drag" data-testid="pan-attach" {@attach pan(drag)}>Drag me (attachment)</div>
	<!-- svelte-ignore action_deprecated -->
	<div class="drag" data-testid="pan-use" use:pan={drag}>Drag me (action)</div>
{/if}

<p data-testid="saved">Saved: {form && 'text' in form ? form.text : 'nothing'}</p>
<p data-testid="ran">Function ran: {ran}</p>
<p data-testid="dragged">Dragged: {dragged}</p>
<div class="buttons">
	<Button variant="secondary" onclick={() => (which = which === 'first' ? 'second' : 'first')}>Swap the function</Button>
	<Button variant="secondary" onclick={() => (shown = !shown)}>{shown ? 'Remove' : 'Show'} the forms</Button>
</div>

<style>
	form {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.75rem;
		margin-bottom: 1rem;
	}
	.drag {
		margin-bottom: 1rem;
		padding: 1rem;
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius);
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
	}
</style>
