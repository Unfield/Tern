<script lang="ts">
	import { Alert, AlertDialog, Button, Field, Input, Menu } from '@ternkit/tern/ui';

	// Edge cases for the overlays' end-to-end tests: a menu that is an icon
	// alone, beside buttons of each size, and an alert dialog with a field
	// and an alert inside.
	const sizes = ['sm', 'md', 'lg'] as const;
	const actions = [{ label: 'Edit' }, { label: 'Delete', danger: true }];
	let open = $state(false);
	let typed = $state('');
	let encrypt = $state(false);
</script>

<svelte:head><title>Overlay extras · Tern UI</title></svelte:head>

<h1>Overlay extras</h1>
{#each sizes as size (size)}
	<div class="row tern-size-{size}" data-testid="icons-{size}">
		<Button variant="secondary">Reply</Button>
		<Menu items={actions} icon label="More actions, {size}" variant="ghost">…</Menu>
	</div>
{/each}

<Button onclick={() => (open = true)}>Delete the project</Button>
<AlertDialog bind:open title="Delete the project acme?" description="Its services and data are deleted." confirmLabel="Delete" danger confirmDisabled={typed !== 'acme'} onconfirm={() => { typed = ''; }}>
	<Field label="Type acme to confirm"><Input bind:value={typed} autocomplete="off" /></Field>
	<Alert tone="warning" title="Two services are still running">They stop first.</Alert>
</AlertDialog>

<Button onclick={() => (encrypt = true)}>Turn on encryption</Button>
<AlertDialog bind:open={encrypt} title="Turn on encryption?" description="Messages in this room are encrypted from now on. Encryption can't be turned off again later, and bridges, bots and older apps may no longer read the room's new messages. People who join later can't read what was sent before they joined." confirmLabel="Verschlüsselung einschalten" cancelLabel="Abbrechen" onconfirm={() => {}} />

<style>
	.row {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
</style>
