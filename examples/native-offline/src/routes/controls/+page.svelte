<script lang="ts">
	// One of each native control, the system's alert, a sheet and a context
	// menu: they take the app's tint (mobile.tint) and its appearance
	// (mobile.appearance), whatever the phone's. And the clipboard and the
	// console, which a release build sends to the device's log.
	let on = $state(true);
	let checked = $state(true);
	let size = $state('m');
	let level = $state(40);
	let due = $state('2026-12-24');
	let at = $state('09:30');
	let fruit = $state('pear');
	let text = $state('');
	let alert: HTMLDialogElement;
	let sheet: HTMLDialogElement;
	let answer = $state('');
	let pasted = $state('');
	// The phone's time zone, in tern native dev as in a release build.
	const zone = `${Intl.DateTimeFormat().resolvedOptions().timeZone} · offset ${new Date().getTimezoneOffset()} · ${new Date().toTimeString().slice(0, 5)}`;

	async function paste() {
		try {
			pasted = `Pasted: ${await navigator.clipboard.readText()}`;
		} catch (e) {
			pasted = `Paste: ${(e as Error).name}: ${(e as Error).message}`;
		}
	}
	async function copy() {
		await navigator.clipboard.writeText('Copied from Tern');
		pasted = 'Copied';
	}
	function log() {
		console.debug('console.debug from the app');
		console.info('console.info from the app');
		console.log('console.log from the app');
		console.warn('console.warn from the app');
		console.error('console.error from the app');
	}
</script>

<svelte:head>
	<title>Controls</title>
</svelte:head>

<form class="form" onsubmit={(e) => e.preventDefault()}>
	<label class="line">Reminders <input type="checkbox" switch bind:checked={on} /></label>
	<label class="line">Done <input type="checkbox" bind:checked /></label>
	<fieldset>
		<legend>Size</legend>
		<label><input type="radio" value="s" bind:group={size} /> Small</label>
		<label><input type="radio" value="m" bind:group={size} /> Medium</label>
	</fieldset>
	<label class="line">Level {level} <input type="range" min="0" max="100" step="5" bind:value={level} /></label>
	<label class="line">Due <input type="date" bind:value={due} /></label>
	<label class="line">At <input type="time" bind:value={at} /></label>
	<label class="line">Fruit
		<select bind:value={fruit}>
			<option value="apple">Apple</option>
			<option value="pear">Pear</option>
			<option value="plum">Plum</option>
		</select>
	</label>
	<input placeholder="Type here" bind:value={text} />
</form>

<p>
	<button onclick={() => alert.showModal()}>Show an alert</button>
	<button onclick={() => sheet.showModal()}>Show a sheet</button>
	{answer}
</p>
<div class="menu">Long press for a menu
	<menu hidden data-native-contextmenu>
		<button onclick={() => (answer = 'Menu: share')}>Share</button>
		<button data-native-role="destructive" onclick={() => (answer = 'Menu: delete')}>Delete</button>
	</menu>
</div>
<p class="zone">Time zone: {zone}</p>
<p>
	<button onclick={copy}>Copy</button>
	<button onclick={paste}>Paste</button>
	<button onclick={log}>Log to the console</button>
	{pasted}
</p>

<dialog bind:this={alert} role="alertdialog" aria-labelledby="a-title" aria-describedby="a-text">
	<h2 id="a-title">Delete this list?</h2>
	<p id="a-text">Its items are removed too.</p>
	<button data-native-role="cancel" onclick={() => { alert.close(); answer = 'Alert: cancel'; }}>Cancel</button>
	<button data-native-role="destructive" onclick={() => { alert.close(); answer = 'Alert: delete'; }}>Delete</button>
</dialog>

<dialog bind:this={sheet} aria-label="A sheet">
	<h2>A sheet</h2>
	<p>Swipe it down, or:</p>
	<button onclick={() => sheet.close()}>Close</button>
</dialog>

<style>
	.form { display: flex; flex-direction: column; gap: 12px; padding: 16px; }
	.line { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
	select, input:not([type]) { padding: 8px; border: 1px solid #8884; border-radius: 8px; font: inherit; }
	p { padding: 0 16px; }
	.menu { padding: 12px 16px; background: #8882; }
	dialog { padding: 16px; }
</style>
