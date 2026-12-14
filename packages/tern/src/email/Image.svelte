<script lang="ts">
	import { css } from './theme.js';

	let {
		src,
		alt,
		width,
		height,
		align = 'left',
		href,
		radius
	}: {
		/** An absolute URL: emails are read away from your site. */
		src: string;
		/** What the image shows, for clients that block images and for the text version. Empty for decoration. */
		alt: string;
		/** The width in pixels. On narrow screens the image shrinks to fit. */
		width: number;
		/** The height in pixels, so the layout doesn't jump while it loads. */
		height?: number;
		align?: 'left' | 'center' | 'right';
		/** Makes the image a link. */
		href?: string;
		radius?: number;
	} = $props();

	const margin = $derived(align === 'center' ? 'margin:0 auto' : align === 'right' ? 'margin:0 0 0 auto' : undefined);
</script>

{#snippet img()}
	<img
		{src}
		{alt}
		{width}
		{height}
		style={css('display:block', 'width:100%', `max-width:${width}px`, 'height:auto', 'border:0', 'outline:none', 'text-decoration:none', margin, radius !== undefined && radius > 0 && `border-radius:${radius}px`)}
	/>
{/snippet}

{#snippet linked()}
	{#if href}<a {href} style="display:block">{@render img()}</a>{:else}{@render img()}{/if}
{/snippet}

{#if align === 'left'}
	{@render linked()}
{:else}
	<!-- Outlook on Windows ignores the margin: it centers by the cell. -->
	<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
		<tbody>
			<tr><td {align}>{@render linked()}</td></tr>
		</tbody>
	</table>
{/if}
