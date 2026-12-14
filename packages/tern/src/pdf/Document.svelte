<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		size = 'A4',
		margin = '20mm',
		landscape = false,
		children
	}: {
		/** The document title, in the PDF's metadata. */
		title?: string;
		/** A4, A3, A5, Letter, Legal, or a width and height such as "210mm 297mm". */
		size?: string;
		/** The page margins, as for the CSS margin property. */
		margin?: string;
		landscape?: boolean;
		children: Snippet;
	} = $props();

	// Only characters lengths and size names use, so a prop can't end the rule.
	const safe = (v: string) => v.replace(/[^\w .%-]/g, '');
	const page = $derived(`<style>@page { size: ${safe(size)}${landscape ? ' landscape' : ''}; margin: ${safe(margin)} }</style>`);
</script>

<svelte:head>
	{#if title}<title>{title}</title>{/if}
</svelte:head>

{@html page}
{@render children()}
