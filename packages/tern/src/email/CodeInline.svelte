<script lang="ts">
	import type { Snippet } from 'svelte';
	import { hook, light, mono, theme } from './theme.js';

	let { children }: { children: Snippet } = $props();

	const t = theme();
</script>

<code class={hook(t, 'tern-code', true)} style="font-family:{mono};font-size:0.9em;background-color:{light.code};padding:2px 4px;border-radius:4px">{@render children()}</code>
