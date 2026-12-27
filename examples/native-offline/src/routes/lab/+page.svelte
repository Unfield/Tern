<script lang="ts">
	import { app, runLab } from '$lib/lab';

	// Runs on the device (and in the browser): every check of lib/lab.ts.
	const checks = runLab();
	const failed = checks.filter((c) => !c.ok);
</script>

<svelte:head>
	<title>JS lab</title>
</svelte:head>

<h1>JS lab</h1>
<p>{checks.length - failed.length} of {checks.length} checks passed</p>
<p class="meta">module {app.name}</p>
<ul>
	{#each checks as c (c.name)}
		<li class={{ bad: !c.ok }}>{c.ok ? 'ok' : 'FAIL'} {c.name}: {c.detail}</li>
	{/each}
</ul>

<style>
	.meta {
		color: #6e6e73;
	}
	li {
		font-size: 13px;
		/* The monospaced system font: SF Mono, Android's monospace. */
		font-family: ui-monospace, monospace;
	}
	.bad {
		color: #c00;
	}
</style>
