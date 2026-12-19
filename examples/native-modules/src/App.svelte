<script>
	// Two things Tern Native does that this example shows and its host
	// tests check (tests/native):
	//
	// - a native module with prebuilt libraries (native/fixture): its glue
	//   calls C code from an .xcframework on iOS and an .aar on Android;
	// - an <iframe> as a native web view, with messages both ways.
	import { nativeModule } from '@ternkit/tern/device';

	const fixture = nativeModule('fixture');
	let probe = $state(null);
	let probeError = $state('');

	$effect(() => {
		fixture.probe(40, 2).then(
			(p) => (probe = p),
			(e) => (probeError = String(e?.message ?? e)),
		);
	});

	// The frame's page: it answers each message, and says it is ready.
	// It also posts once to another origin, which the app must not get.
	const page = `<!doctype html>
<meta name="viewport" content="width=device-width">
<body style="margin:8px;font:15px system-ui;color:#333">
<p id="out">Page waiting</p>
<script>
const out = document.getElementById('out');
addEventListener('message', (e) => {
	if (e.source !== window.parent) { out.textContent = 'Page: wrong source'; return; }
	out.textContent = 'Page got ' + e.data.text;
	window.parent.postMessage({ text: 'echo ' + e.data.text, from: e.origin }, '*');
});
window.parent.postMessage({ text: 'secret' }, 'https://other.example');
window.parent.postMessage({ text: 'ready' }, '*');
<\/script>`;

	let frame = $state();
	let loads = $state(0);
	let got = $state([]);
	let sent = 0;

	$effect(() => {
		const listen = (e) => {
			const source = e.source === frame?.contentWindow ? 'its frame' : 'somewhere else';
			const origin = e.origin === location.origin ? 'this origin' : e.origin;
			got = [...got, `${e.data?.text} from ${source}, ${origin}`];
		};
		window.addEventListener('message', listen);
		return () => window.removeEventListener('message', listen);
	});

	function send(target) {
		sent++;
		frame?.contentWindow?.postMessage({ text: `hello ${sent}` }, target);
	}
</script>

<main>
	<h1>Native modules</h1>
	<section>
		<h2>Prebuilt libraries</h2>
		{#if probe}
			<p>Sum: {probe.sum}</p>
			<p>Library: {probe.version}</p>
			<p>Extras: {probe.extras}</p>
		{:else if probeError}
			<p>No module: {probeError}</p>
		{:else}
			<p>Asking the module…</p>
		{/if}
	</section>
	<section>
		<h2>Web view</h2>
		<!-- The buttons and the replies first: the host tests tap and read
		     them on small screens too. -->
		<div class="buttons">
			<button onclick={() => send('/')}>Send to the page</button>
			<button onclick={() => send('https://other.example')}>Send elsewhere</button>
		</div>
		<p>{loads > 0 ? 'Frame loaded' : 'Frame loading'}</p>
		{#each got as line, i (i)}
			<p>App got {line}</p>
		{/each}
		<iframe bind:this={frame} srcdoc={page} title="Echo page" onload={() => loads++}></iframe>
	</section>
</main>

<style>
	main {
		padding: 8px 16px;
		font-family: system-ui, sans-serif;
	}
	h1 {
		margin: 0 0 8px;
		font-size: 24px;
	}
	h2 {
		margin: 8px 0 4px;
		font-size: 18px;
	}
	p {
		margin: 4px 0;
	}
	section {
		margin-bottom: 8px;
	}
	iframe {
		width: 100%;
		height: 100px;
		border: 1px solid #ccc;
		border-radius: 8px;
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	button {
		padding: 8px 12px;
	}
</style>
