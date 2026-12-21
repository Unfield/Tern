<script lang="ts">
	import { tick } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native, scanQR, scanQRAvailability } from '../device/index.js';
	import Button from './Button.svelte';
	import Input from './Input.svelte';
	import { cleanScan, firstQR, qrDetector, scanLoop, scanProblem, scanSupport, stopStream, type QRDetector, type ScanProblem } from './qrscan.js';

	type Props = {
		/** Gets the text of a scanned code, a chosen picture's code or a pasted link, trimmed. */
		onscan: (text: string) => void;
		/** The scan button's text. Default: "Scan QR code". */
		label?: string;
		/** Offers a field to paste the link, for devices that can't scan. Default: true. */
		paste?: boolean;
		/** The paste field's label. Default: "Or paste the link". */
		pasteLabel?: string;
		placeholder?: string;
		/** The line under the native scanner's viewfinder. */
		prompt?: string;
		class?: string;
	};
	let { onscan, label, paste = true, pasteLabel, placeholder = 'https://…', prompt, class: klass = '' }: Props = $props();

	const uid = $props.id();
	// What this device can do: native scanQR, or the browser's camera with
	// BarcodeDetector; a picture with BarcodeDetector alone. Unknown until
	// mounted (the server renders the paste field only).
	let detector = $state<QRDetector | null>(null);
	let checked = $state(false);
	let camera = $state(false);
	// Natively: whether scanQR can open, else why not.
	let nativeOK = $state(false);
	let nativeWhy = $state<ScanProblem>('unsupported');
	let problem = $state<ScanProblem | null>(null);
	let scanning = $state(false);
	let pasted = $state('');
	let video = $state<HTMLVideoElement>();
	let fileInput = $state<HTMLInputElement>();
	let stream: MediaStream | null = null;
	let abort: AbortController | null = null;
	// Set when the component goes: a camera that answers later is stopped.
	let gone = false;

	const canScan = $derived(native ? nativeOK && problem !== 'noCamera' && problem !== 'unsupported' : camera && detector !== null && problem !== 'noCamera');
	const canPick = $derived(!native && detector !== null);
	// Why this device can't scan, shown in place of the buttons.
	const why = $derived(native ? nativeWhy : 'unsupported');
	const message = $derived(problem ? tb(`tern.ui.qr.${problem}`) : '');

	$effect(() => {
		if (native) {
			let live = true;
			void scanQRAvailability()
				.then((a) => {
					if (!live) return;
					nativeOK = a.available;
					nativeWhy = a.reason === 'noCamera' ? 'noCamera' : a.reason === 'notAllowed' ? 'denied' : 'unsupported';
				})
				.catch(() => {})
				.finally(() => (checked = true));
			return () => {
				live = false;
			};
		}
		camera = scanSupport().camera;
		let live = true;
		void qrDetector().then((d) => {
			if (!live) return;
			detector = d;
			checked = true;
		});
		return () => {
			live = false;
			gone = true;
			stop();
		};
	});

	function done(text: string | null) {
		const t = cleanScan(text);
		if (t) onscan(t);
	}

	async function start() {
		problem = null;
		if (native) {
			try {
				done(await scanQR({ prompt: prompt ?? tb('tern.ui.qr.prompt'), cancel: tb('tern.ui.qr.cancel') }));
			} catch (e) {
				problem = scanProblem(e);
			}
			return;
		}
		if (!detector || scanning) return;
		let s: MediaStream;
		try {
			s = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false });
		} catch (e) {
			problem = scanProblem(e);
			return;
		}
		if (gone) return stopStream(s);
		stream = s;
		scanning = true;
		abort = new AbortController();
		const signal = abort.signal;
		// The video mounts with scanning; wait for it, then for frames.
		await tick();
		const v = video;
		if (!v || signal.aborted) return stop();
		v.srcObject = stream;
		// Not awaited: play() waits for the first frame, which a camera
		// may never send; the loop below waits for frames by itself.
		v.play().catch(() => {});
		const d = detector;
		// Before the first frame, detect rejects; the loop tries again.
		const text = await scanLoop(async () => firstQR(await d.detect(v)), signal);
		stop();
		done(text);
	}

	function stop() {
		abort?.abort();
		abort = null;
		stopStream(stream);
		stream = null;
		if (video) video.srcObject = null;
		scanning = false;
	}

	async function picked(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file || !detector) return;
		problem = null;
		try {
			const bitmap = await createImageBitmap(file);
			const text = firstQR(await detector.detect(bitmap));
			bitmap.close?.();
			if (text) done(text);
			else problem = 'notFound';
		} catch {
			problem = 'notFound';
		}
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		const t = cleanScan(pasted);
		if (!t) return;
		pasted = '';
		onscan(t);
	}
</script>

<div class="tern-qrscan {klass}">
	{#if scanning}
		<div class="view">
			<!-- svelte-ignore a11y_media_has_caption -->
			<video bind:this={video} muted playsinline autoplay aria-label={tb('tern.ui.qr.camera')}></video>
			<span class="frame" aria-hidden="true"></span>
		</div>
		<p class="hint">{prompt ?? tb('tern.ui.qr.prompt')}</p>
		<Button variant="secondary" onclick={stop}>{tb('tern.ui.qr.stop')}</Button>
	{:else if canScan || canPick}
		<div class="actions">
			{#if canScan}
				<Button onclick={start}>
					<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 5V3.5A1.5 1.5 0 0 1 3.5 2H5M11 2h1.5A1.5 1.5 0 0 1 14 3.5V5M14 11v1.5a1.5 1.5 0 0 1-1.5 1.5H11M5 14H3.5A1.5 1.5 0 0 1 2 12.5V11" /><rect x="5" y="5" width="6" height="6" rx="1" /></svg>
					{label ?? tb('tern.ui.qr.scan')}
				</Button>
			{/if}
			{#if canPick}
				<Button variant="secondary" onclick={() => fileInput?.click()}>{tb('tern.ui.qr.pick')}</Button>
				<input bind:this={fileInput} type="file" accept="image/*" hidden onchange={picked} />
			{/if}
		</div>
	{:else if checked && !problem}
		<p class="hint">{tb(`tern.ui.qr.${why}`)}</p>
	{/if}
	<p class="problem" role="status">{message}</p>
	{#if paste}
		<form class="paste" onsubmit={submit}>
			<label for="{uid}-paste">{pasteLabel ?? tb('tern.ui.qr.paste')}</label>
			<div class="row">
				<Input id="{uid}-paste" bind:value={pasted} {placeholder} inputmode="url" autocapitalize="off" autocomplete="off" spellcheck={false} />
				<Button type="submit" variant="secondary" disabled={!pasted.trim()}>{tb('tern.ui.qr.use')}</Button>
			</div>
		</form>
	{/if}
</div>

<style>
	.tern-qrscan {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.75rem;
		width: 100%;
		max-width: 26rem;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.actions svg {
		width: 1rem;
		height: 1rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.4;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.view {
		position: relative;
		width: 100%;
		aspect-ratio: 1;
		overflow: hidden;
		border-radius: var(--tern-radius);
		background: #000;
	}
	video {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.frame {
		position: absolute;
		inset: 16%;
		border: 3px solid rgb(255 255 255 / 0.9);
		border-radius: 1.25rem;
		box-shadow: 0 0 0 100vmax rgb(0 0 0 / 0.25);
	}
	.hint {
		margin: 0;
		color: var(--tern-muted);
		font-size: 0.875rem;
	}
	.problem {
		margin: 0;
		color: var(--tern-fg);
		font-size: 0.875rem;
	}
	/* Kept in the page for screen readers, without its gap when empty. */
	.problem:empty {
		margin-top: -0.75rem;
	}
	.paste {
		display: flex;
		flex-direction: column;
		gap: 0.375rem;
		width: 100%;
	}
	.paste label {
		font-size: 0.875rem;
		font-weight: 550;
		color: var(--tern-fg);
	}
	.row {
		display: flex;
		gap: 0.5rem;
	}
</style>
