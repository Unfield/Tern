<script lang="ts">
	import { afterNavigate, goto } from '@ternkit/tern';
	import { AlertDialog, Button } from '@ternkit/tern/ui';
	import { onMount } from 'svelte';

	// The history global, in a browser and in the app: back() goes back
	// (in the app it pops the screen, or closes the sheet whose first
	// screen this is), and pushState adds an entry that back() returns
	// from without loading the page. The alerts' onconfirm waits, then
	// navigates, at once or after a wait: in the app the system's alert
	// has closed by then.
	let entry = $state('');
	let length = $state(0);
	let leaving = $state(false);
	let adding = $state(false);
	const read = () => {
		entry = new URL(location.href).searchParams.get('entry') ?? '';
		length = history.length;
	};
	onMount(() => {
		read();
		addEventListener('popstate', read);
		return () => removeEventListener('popstate', read);
	});
	afterNavigate(read);

	function push() {
		const n = Number(entry || 0) + 1;
		history.pushState({ entry: n }, '', `?entry=${n}`);
		read();
	}
	const wait = () => new Promise((r) => setTimeout(r, 400));
</script>

<svelte:head><title>History · Tern UI</title></svelte:head>

<h1>History</h1>
<p role="status" data-testid="entry">Entry: {entry || 'none'}</p>
<p class="muted">history.length is {length}.</p>
<div class="actions">
	<Button onclick={push}>Push an entry</Button>
	<Button variant="secondary" onclick={() => history.back()}>Go back</Button>
	<a class="sheet" href="/history/people" data-native-presentation="sheet">Add people in a sheet</a>
	<Button variant="secondary" onclick={() => (adding = true)}>Add people after asking</Button>
	<Button variant="danger" onclick={() => (leaving = true)}>Leave this page</Button>
</div>

<AlertDialog
	bind:open={adding}
	title="Add people?"
	description="Opens the people picker in a sheet."
	confirmLabel="Add people"
	onconfirm={async () => {
		await goto('/history/people', { presentation: 'sheet' });
	}}
/>
<AlertDialog
	bind:open={leaving}
	title="Leave this page?"
	description="Goes back with history.back() once this is confirmed."
	confirmLabel="Leave"
	danger
	onconfirm={async () => {
		await wait();
		history.back();
	}}
/>

<style>
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	.muted {
		color: var(--tern-muted-fg);
	}
	.sheet {
		color: var(--tern-accent);
	}
</style>
