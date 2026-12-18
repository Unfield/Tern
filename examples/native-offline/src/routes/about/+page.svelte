<script lang="ts">
	import { page } from '@ternkit/tern';

	let online = $state(true);
	$effect(() => {
		online = navigator.onLine;
	});
</script>

<svelte:head>
	<title>About</title>
</svelte:head>

<h1>About</h1>

<p>Offline Notes is a Tern app with pages and no Go code: Tern Native renders each page on the device, without asking a server, so it works without a network and on its first start.</p>
<p class="meta">{page.url.pathname} · route {page.route.id} · {online ? 'online' : 'offline'}</p>
<p><a href="/notes/nowhere">A note that doesn't exist</a></p>
<p><a href="/missing">A page that doesn't exist</a></p>

<style>
	.meta {
		color: #6e6e73;
	}
	a {
		color: #3a4ce0;
	}
</style>
