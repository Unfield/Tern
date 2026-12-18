<script lang="ts">
	import { page } from '@ternkit/tern';
	import { openAuthSession } from '@ternkit/tern/device';
	import { app } from '$lib/welcome.svelte';

	let online = $state(true);
	let taps = $state(0);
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

<h1>About</h1>

<p>Offline Notes is a Tern app with pages and no Go code: Tern Native renders each page on the device, without asking a server, so it works without a network and on its first start.</p>
<p class="meta">{page.url.pathname} · route {page.route.id} · {online ? 'online' : 'offline'}</p>
<p><a href="/notes/nowhere">A note that doesn't exist</a></p>
<p><a href="/missing">A page that doesn't exist</a></p>
<p><a href="/compose" data-native-presentation="fullscreen">Write a note, full screen</a></p>
<p><a href="/lab">The JS lab</a></p>
<!-- A flex button with its label in a span: a tap on the span clicks
     the button, as in a browser. -->
<button class="flex" onclick={() => taps++}><span>Tapped {taps} times</span></button>
<p><button onclick={() => (app.phase = 'onboarding')}>Show the onboarding</button> Finished {app.done} times</p>

<h2>Sign in</h2>
<p class="meta">With the test page, go run ./signinpage.</p>
<button onclick={() => signInWith(false)}>Sign in</button>
<button onclick={() => signInWith(true)}>Sign in privately</button>
{#if signIn}<p>{signIn}</p>{/if}

<style>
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
