<script lang="ts">
	import type { Snippet } from 'svelte';
	import { css, hook, theme } from './theme.js';

	let {
		href,
		color,
		underline = true,
		children
	}: {
		href: string;
		/** The email's accent color by default. */
		color?: string;
		underline?: boolean;
		children: Snippet;
	} = $props();

	const t = theme();
</script>

<a {href} class={hook(t, 'tern-link', color === undefined)} style={css(`color:${color ?? t.accent}`, `text-decoration:${underline ? 'underline' : 'none'}`)}
	>{@render children()}</a
>
