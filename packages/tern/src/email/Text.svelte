<script lang="ts">
	import type { Snippet } from 'svelte';
	import { css, hook, light, theme } from './theme.js';

	let {
		color,
		muted = false,
		size = 16,
		weight,
		align,
		margin = '0 0 16px',
		children
	}: {
		color?: string;
		/** Gray text, for footers and notes. */
		muted?: boolean;
		/** The font size in pixels. */
		size?: number;
		weight?: number | 'normal' | 'bold';
		align?: 'left' | 'center' | 'right';
		margin?: string;
		children: Snippet;
	} = $props();

	const t = theme();
</script>

<p
	class={hook(t, muted ? 'tern-muted' : 'tern-text', color === undefined)}
	style={css(
		`margin:${margin}`,
		`font-size:${size}px`,
		`line-height:${Math.round(size * 1.5)}px`,
		weight !== undefined && `font-weight:${weight}`,
		`color:${color ?? (muted ? light.muted : t.color)}`,
		align && `text-align:${align}`,
		'mso-line-height-rule:exactly'
	)}
>
	{@render children()}
</p>
