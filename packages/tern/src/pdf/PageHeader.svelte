<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	let { children, ...rest }: HTMLAttributes<HTMLElement> & { children: Snippet } = $props();
</script>

<!-- Repeats at the top of every page. -->
<header {...rest} data-pdf="header">{@render children()}</header>
