<script lang="ts">
	import { LOCALES, inLocale, local } from '../../lib/formats';

	let locale = $state('de-DE');
	const mine = local();
	const rows = $derived(inLocale(locale));
</script>

<svelte:head>
	<title>Formats</title>
</svelte:head>

<h1>Formats</h1>

<h2>This phone</h2>
<dl>
	{#each mine as [label, value] (label)}
		<div role="group" aria-label="{label}: {value}"><dt>{label}</dt><dd>{value}</dd></div>
	{/each}
</dl>

<h2>In a locale</h2>
<div class="locales">
	{#each LOCALES as l (l)}
		<button class={{ on: l === locale }} aria-label="In {l}" onclick={() => (locale = l)}>{l}</button>
	{/each}
</div>
<dl>
	{#each rows as [label, value] (label)}
		<div role="group" aria-label="{label}: {value}"><dt>{label}</dt><dd>{value}</dd></div>
	{/each}
</dl>

<style>
	dl {
		margin: 0 0 1rem;
	}
	dl div {
		display: flex;
		justify-content: space-between;
		gap: 1rem;
		padding: 6px 0;
		border-bottom: 1px solid #e5e5ea;
	}
	dt {
		color: #6e6e73;
	}
	dd {
		margin: 0;
		text-align: right;
	}
	.locales {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin-bottom: 0.5rem;
	}
	.locales button {
		background: #f2f2f7;
		color: #1d1d1f;
		border: none;
		border-radius: 999px;
		padding: 6px 12px;
		font-size: 15px;
	}
	.locales button.on {
		background: #3a4ce0;
		color: white;
	}
</style>
