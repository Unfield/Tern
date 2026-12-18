<script lang="ts">
	import type { Snippet } from 'svelte';

	let { onclick, children }: { onclick: () => void; children: Snippet } = $props();

	function press() {
		globalThis.console.log('onboarding: pressed');
		onclick();
	}
</script>

<button onclick={press}>{@render children()}</button>

<style>
	button {
		background: #3a4ce0;
		color: white;
		border: none;
		border-radius: 8px;
		padding: 8px 14px;
		font-size: 17px;
	}
</style>
