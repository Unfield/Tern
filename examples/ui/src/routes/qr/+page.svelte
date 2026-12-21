<script lang="ts">
	import { page } from '@ternkit/tern';
	import { scanQR, scanQRAvailability } from '@ternkit/tern/device';
	import { Button, Field, Input, QRCode, QRScanner, Section, ToggleGroup, encodeQR, type QRLevel } from '@ternkit/tern/ui';

	// An invite link, as a chat app shows it for another device to scan;
	// ?invite= gives another (a deep link to /qr?invite=... in the app).
	let value = $state(page.url.searchParams.get('invite') ?? 'https://chat.keel.run/?server=matrix.example.org');
	let level = $state<string | null>('M');
	const lvl = $derived((level ?? 'M') as QRLevel);
	const info = $derived.by(() => {
		try {
			const m = encodeQR(value, { level: lvl });
			return `Version ${m.version}, ${m.size} × ${m.size} modules, level ${m.level}, mask ${m.mask}`;
		} catch {
			return 'Too long for a QR code';
		}
	});

	let scanned = $state('');

	// The device API on its own: the text, null when closed, or the error's name.
	let raw = $state('');
	let can = $state('');
	$effect(() => {
		scanQRAvailability().then((a) => (can = a.available ? 'available' : `not available: ${a.reason}`));
	});
	async function callScanQR() {
		try {
			const text = await scanQR({ prompt: 'Scan an invite' });
			raw = text === null ? 'Closed without a code' : `Read: ${text}`;
		} catch (e) {
			raw = `Rejected: ${(e as Error).name}`;
		}
	}
</script>

<svelte:head><title>QR codes · Tern UI</title></svelte:head>

<h1>QR codes</h1>

<div class="grid">
	<Section title="Show an invite" description="The code is drawn in the page: no server round trip, also in Tern Native.">
		<div class="show">
			<QRCode {value} level={lvl} label="QR code for joining Acme" />
			<div class="controls">
				<Field label="Link">
					<Input bind:value data-testid="qr-value" />
				</Field>
				<ToggleGroup
					label="Error correction"
					bind:value={level}
					options={[
						{ value: 'L', label: 'L' },
						{ value: 'M', label: 'M' },
						{ value: 'Q', label: 'Q' },
						{ value: 'H', label: 'H' }
					]}
				/>
				<p class="info" data-testid="qr-info">{info}</p>
			</div>
		</div>
	</Section>

	<Section title="With a logo" description="A mark in the middle raises the level to H, which survives the covered modules.">
		<QRCode value="https://tern.land" label="QR code for tern.land" size={160}>
			{#snippet logo()}
				<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="11" fill="#0f766e" /><path d="M6 13c3-1 5-4 6-7 1 3 3 6 6 7-3 0-5 2-6 5-1-3-3-5-6-5z" fill="#fff" /></svg>
			{/snippet}
		</QRCode>
	</Section>

	<Section title="Scan an invite" description="The camera with BarcodeDetector where the browser has it, scanQR() in Tern Native on iOS, and a field to paste the link everywhere.">
		<QRScanner onscan={(t) => (scanned = t)} />
		<p class="info" role="status" data-testid="qr-scanned">{scanned ? `Scanned: ${scanned}` : 'Nothing scanned yet'}</p>
	</Section>

	<Section title="scanQR()" description="The device API under the scanner: Tern Native's full-screen scanner, or an error that says why not.">
		<div class="raw">
			<Button variant="secondary" onclick={callScanQR}>Call scanQR()</Button>
			<p class="info" role="status" data-testid="qr-raw">{raw}</p>
		</div>
		<p class="info" data-testid="qr-can">scanQRAvailability(): {can}</p>
	</Section>
</div>

<style>
	.grid {
		display: grid;
		gap: 1.5rem;
		max-width: 46rem;
	}
	.show {
		display: flex;
		flex-wrap: wrap;
		gap: 1.5rem;
		align-items: flex-start;
	}
	.controls {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		flex: 1 1 14rem;
		min-width: 0;
	}
	.raw {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	.info {
		margin: 0;
		color: var(--tern-muted);
		font-size: 0.875rem;
		overflow-wrap: anywhere;
	}
</style>
