<script lang="ts">
	import { page } from '@ternkit/tern';
	import { openAuthSession } from '@ternkit/tern/device';
	import { app } from '$lib/welcome.svelte';

	let online = $state(true);
	let taps = $state(0);
	// An effect that throws the first time it runs again: the error is
	// reported (the red screen in tern native dev, the device's log in a
	// release build) and the app goes on, as in a browser.
	let failures = $state(0);
	$effect(() => {
		if (failures === 1) throw new Error('An effect failed once');
	});
	// A promise rejected in a timer that nothing handles: reported too.
	function rejectLater() {
		setTimeout(() => void Promise.reject(new Error('Nobody handles this rejection')), 0);
	}
	$effect(() => {
		online = navigator.onLine;
	});

	// Signing in with a browser page: signinpage (go run ./signinpage)
	// stands in for an OAuth server and redirects to offlinenotes-auth://.
	let signIn = $state('');
	async function signInWith(ephemeral: boolean) {
		const state = crypto.randomUUID();
		const redirect = 'offlinenotes-auth://done';
		const url = `http://localhost:8765/authorize?redirect_uri=${encodeURIComponent(redirect)}&state=${state}`;
		try {
			const back = await openAuthSession(url, 'offlinenotes-auth', { ephemeral });
			if (back === null) {
				signIn = 'Closed without signing in';
				return;
			}
			const q = new URL(back).searchParams;
			if (q.get('state') !== state) signIn = 'Wrong state';
			else signIn = q.get('code') ? `Signed in: code ${q.get('code')}` : `Not signed in: ${q.get('error')}`;
		} catch (e) {
			signIn = `Sign-in: ${(e as Error).name}`;
		}
	}
</script>

<svelte:head>
	<title>About</title>
</svelte:head>

<!-- Natively, the page runs under a transparent navigation bar; the hero
     with a gradient pill shows only in the app (display-mode: native). -->
<div class="hero" data-native-navbar="transparent">
	<p class="kicker">Offline Notes</p>
	<button class="pill">Gradient pill</button>
	<p class="docs"><a href="/document/1">A document without the tab bar</a></p>
</div>

<h1>About</h1>

<p>Offline Notes is a Tern app with pages and no Go code: Tern Native renders each page on the device, without asking a server, so it works without a network and on its first start.</p>
<p class="meta">{page.url.pathname} · route {page.route.id} · {online ? 'online' : 'offline'}</p>
<p><a href="/notes/nowhere">A note that doesn't exist</a></p>
<p><a href="/controls">Controls</a></p>
<p><a href="/missing">A page that doesn't exist</a></p>
<p><a href="/formats">Numbers and dates in your locale</a></p>
<p><a href="/compose" data-native-presentation="fullscreen">Write a note, full screen</a></p>
<p><a href="/lab">The JS lab</a></p>
<!-- A flex button with its label in a span: a tap on the span clicks
     the button, as in a browser. -->
<button class="flex" onclick={() => taps++}><span>Tapped {taps} times</span></button>
<p><button onclick={() => failures++}>Fail an effect once</button> Pressed {failures} times</p>
<p><button onclick={rejectLater}>Reject a promise</button></p>
<p><button onclick={() => (app.phase = 'onboarding')}>Show the onboarding</button> Finished {app.done} times</p>

<h2>Sign in</h2>
<p class="meta">With the test page, go run ./signinpage.</p>
<button onclick={() => signInWith(false)}>Sign in</button>
<button onclick={() => signInWith(true)}>Sign in privately</button>
{#if signIn}<p>{signIn}</p>{/if}

<style>
	.hero {
		display: none;
	}
	@media (display-mode: native) {
		.hero {
			display: block;
			margin: -1rem -1rem 0;
			padding: calc(env(safe-area-inset-top) + 12px) 16px 20px;
			background: linear-gradient(180deg, #1b1830, #2c2550);
		}
		.kicker {
			margin: 0 0 12px;
			color: #d8d3ff;
			font-size: 15px;
		}
		.docs {
			margin: 12px 0 0;
		}
		.docs a {
			color: #d8d3ff;
		}
		.hero .pill {
			display: block;
			width: 100%;
			padding: 16px 20px;
			margin: 0;
			background: linear-gradient(135deg, #8b7cff, #3dd6c6);
			border-radius: 999px;
			color: white;
			font-weight: 600;
		}
	}
	.meta {
		color: #6e6e73;
	}
	a {
		color: #3a4ce0;
	}
	.flex {
		display: flex;
		flex-direction: row;
		align-items: center;
		justify-content: center;
		gap: 8px;
		padding: 15px 22px;
		margin-bottom: 1rem;
	}
	button {
		background: #3a4ce0;
		color: white;
		border: none;
		border-radius: 8px;
		padding: 8px 14px;
		margin-right: 8px;
		font-size: 17px;
	}
</style>
