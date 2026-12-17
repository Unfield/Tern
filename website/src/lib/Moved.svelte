<script lang="ts">
	import { goto } from '@ternkit/tern';

	// A page that moved: the old URL keeps working. With JavaScript the
	// page goes on at once and keeps the #section; without, the refresh
	// in <noscript> does (a refresh with scripts on would race goto and
	// drop the #section). Search engines leave the old URL out.
	let { title, to }: { title: string; to: string } = $props();

	$effect(() => {
		goto(to + location.hash, { replaceState: true });
	});
</script>

<svelte:head>
	<title>{title} · Tern</title>
	<noscript><meta http-equiv="refresh" content="0; url={to}" /></noscript>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="moved">
	<h1>{title}</h1>
	<p>This page has moved to <a href={to}>{to}</a>.</p>
</div>

<style>
	.moved {
		padding: var(--s-10) 0;
	}
	h1 {
		margin: 0 0 var(--s-4);
	}
</style>
