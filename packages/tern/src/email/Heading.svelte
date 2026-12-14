<script lang="ts">
	import type { Snippet } from 'svelte';
	import { css, hook, theme } from './theme.js';

	let {
		level = 1,
		color,
		size,
		align,
		margin = '0 0 16px',
		children
	}: {
		level?: 1 | 2 | 3;
		color?: string;
		/** The font size in pixels: 26, 21 or 17 by level. */
		size?: number;
		align?: 'left' | 'center' | 'right';
		margin?: string;
		children: Snippet;
	} = $props();

	const t = theme();
	const px = $derived(size ?? [26, 21, 17][level - 1]!);
</script>

<svelte:element
	this={`h${level}`}
	class={hook(t, 'tern-text', color === undefined)}
	style={css(
		`margin:${margin}`,
		`font-size:${px}px`,
		`line-height:${Math.round(px * 1.3)}px`,
		'font-weight:700',
		`color:${color ?? t.color}`,
		align && `text-align:${align}`,
		'mso-line-height-rule:exactly'
	)}>{@render children()}</svelte:element
>
