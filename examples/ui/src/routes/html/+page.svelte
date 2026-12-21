<script lang="ts">
	import { Button, toast } from '@ternkit/tern/ui';
	import { openFile } from '@ternkit/tern/device';

	// Plain HTML controls: native ones in the app (docs/native/controls.md).
	let teams = $state<string[]>(['web']);
	let accent = $state('#0f766e');
	const csv = () => new File([`team\n${teams.join('\n')}\n`], 'teams.csv', { type: 'text/csv' });
	const canShareFiles = typeof navigator !== 'undefined' && !!navigator.canShare?.({ files: [new File([''], 'x.csv', { type: 'text/csv' })] });
	// Opening a file: Quick Look in the iOS app, the app for its type on
	// Android, a download in a browser.
	async function openCSV() {
		try {
			await openFile(csv());
		} catch (e) {
			toast.error(`Opening failed: ${(e as Error).message}`);
		}
	}
	async function shareCSV() {
		try {
			await navigator.share({ files: [csv()], title: 'Teams' });
		} catch (e) {
			if ((e as Error).name !== 'AbortError') toast.error('Sharing failed');
		}
	}
</script>

<svelte:head><title>HTML controls · Tern UI</title></svelte:head>

<h1>HTML controls</h1>
<p class="lead">Plain <code>&lt;select multiple&gt;</code>, <code>&lt;input type="color"&gt;</code>, sharing and opening a file, and a download link. In the app they are the platforms' own controls.</p>

<div class="grid">
	<div class="field">
		<label for="teams">Teams</label>
		<select id="teams" multiple bind:value={teams} data-testid="teams">
			<option value="web">Web</option>
			<option value="ios">iOS</option>
			<option value="android">Android</option>
			<option value="ops">Operations</option>
		</select>
	</div>
	<div class="field">
		<label for="accent">Accent color</label>
		<input id="accent" type="color" bind:value={accent} data-testid="accent" />
	</div>
</div>
<div class="row">
	<Button variant="secondary" onclick={shareCSV} disabled={!canShareFiles}>Share as CSV</Button>
	<Button variant="secondary" onclick={openCSV}>Open as CSV</Button>
	<a href="/favicon.svg" download="tern.svg">Download the icon</a>
</div>
<p data-testid="html">Teams: {teams.join(', ') || 'none'} · accent {accent}</p>

<style>
	.lead {
		color: var(--tern-muted);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
		gap: 1rem;
		margin-block: 1rem;
	}
	.field {
		display: flex;
		flex-direction: column;
		gap: 0.375rem;
	}
	label {
		font-weight: 600;
	}
	.row {
		margin-block: 1rem;
	}
</style>
