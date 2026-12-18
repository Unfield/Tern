<script lang="ts">
	import { biometrics, secureStorage, type BiometricAvailability } from '@ternkit/tern/device';

	// A secret that only Face ID, Touch ID or a fingerprint opens: secure
	// storage with { biometrics: true }. The prompt is the system's.
	const KEY = 'vault-secret';
	const names: Record<string, string> = {
		faceId: 'Face ID',
		touchId: 'Touch ID',
		opticId: 'Optic ID',
		fingerprint: 'Fingerprint',
		face: 'Face unlock',
		iris: 'Iris',
		none: 'No biometrics',
	};

	let status = $state<BiometricAvailability | null>(null);
	let secret = $state('');
	let shown = $state<string | null>(null);
	let passcode = $state(false);
	let message = $state('');

	async function refresh() {
		try {
			status = await biometrics.availability();
		} catch (e) {
			message = (e as Error).name;
		}
	}
	$effect(() => {
		refresh();
	});

	async function run(what: string, fn: () => Promise<unknown>) {
		message = '';
		try {
			await fn();
			message = `${what}: done`;
		} catch (e) {
			message = `${what}: ${(e as Error).name}`;
		}
		refresh();
	}

	const unlock = () => run('Unlock', () => biometrics.authenticate({ reason: 'Unlock the vault', passcode }));
	const save = () =>
		run('Save', async () => {
			await secureStorage.set(KEY, secret, { biometrics: true, passcode });
			secret = '';
			shown = null;
		});
	const read = () =>
		run('Read', async () => {
			shown = await secureStorage.get(KEY, { reason: 'Show the secret' });
		});
	const forget = () =>
		run('Forget', async () => {
			await secureStorage.remove(KEY);
			shown = null;
		});
</script>

<svelte:head>
	<title>Vault</title>
</svelte:head>

<!-- Natively, no navigation bar: the page runs from the top of the display, under the status bar, and shows its own heading. -->
<div class="top" data-native-navbar="hidden"><h1>Vault</h1></div>

{#if status}
	<p class="meta">
		{names[status.kind]} · {status.available ? 'available' : status.reason} · {status.passcode ? 'passcode set' : 'no passcode'}
	</p>
{:else}
	<p class="meta">Biometrics run only in the app.</p>
{/if}

<label class="row"><input type="checkbox" bind:checked={passcode} /> The passcode can stand in</label>

<p><button onclick={unlock}>Unlock</button></p>

<form
	onsubmit={(e) => {
		e.preventDefault();
		save();
	}}
>
	<input bind:value={secret} placeholder="A secret" aria-label="Secret" />
	<button disabled={!secret}>Save</button>
</form>

<p class="row">
	<button onclick={read}>Read</button>
	<button onclick={forget}>Forget</button>
</p>

{#if shown !== null}
	<p>Secret: <strong>{shown}</strong></p>
{/if}
{#if message}
	<p class="meta">{message}</p>
{/if}

<style>
	@media (display-mode: native) {
		.top {
			margin: -1rem -1rem 1rem;
			padding: calc(env(safe-area-inset-top) + 8px) 1rem 12px;
			background: linear-gradient(180deg, #2c2550, #8b7cff);
		}
		.top h1 {
			margin: 0;
			color: white;
		}
	}
	.meta {
		color: #6e6e73;
	}
	.row {
		display: flex;
		gap: 0.5rem;
		align-items: center;
	}
	form {
		display: flex;
		gap: 0.5rem;
	}
	input:not([type]) {
		flex: 1;
		font: inherit;
		padding: 0.5rem;
		border: 1px solid #ccc;
		border-radius: 0.5rem;
	}
	button {
		font: inherit;
		padding: 0.5rem 1rem;
		border: 0;
		border-radius: 0.5rem;
		background: #3a4ce0;
		color: white;
	}
	button:disabled {
		opacity: 0.5;
	}
</style>
