<script lang="ts">
	// Experimental: part of Tern Native. One screen of the native router:
	// the page with its layouts (Root), and, when its data came from the
	// page cache because the server couldn't be reached, a banner that
	// says so (tern.json's mobile.offlineBanner: false leaves it out).
	import { untrack, type Component } from 'svelte';
	import Root from '../runtime/Root.svelte';

	interface Props {
		components: Component<any>[];
		data: Record<string, unknown>[];
		form: unknown;
		/** When the cached data shown was fetched (ms), or null. */
		cached: number | null;
		banner: boolean;
		/**
		 * Called as the screen starts: the router learns its effect, so
		 * that page is this screen's own for every component in it.
		 */
		register?: () => void;
	}

	let { components, data, form, cached, banner, register }: Props = $props();
	// Now, while the effect running is this component's.
	untrack(() => register)?.();

	function two(n: number): string {
		return n < 10 ? `0${n}` : String(n);
	}

	/** When the data was fetched: the time today, else the date and time. */
	function when(ms: number): string {
		const d = new Date(ms);
		const now = new Date();
		const time = `${two(d.getHours())}:${two(d.getMinutes())}`;
		if (d.getFullYear() === now.getFullYear() && d.getMonth() === now.getMonth() && d.getDate() === now.getDate()) return time;
		return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${time}`;
	}
</script>

{#if cached != null && banner}
	<p class="tern-offline" role="status">Offline. Showing data from {when(cached)}.</p>
{/if}
<Root {components} {data} {form} />

<style>
	.tern-offline {
		margin: 0;
		padding: 6px 12px;
		font-size: 13px;
		text-align: center;
		color: inherit;
		background: rgba(128, 128, 128, 0.16);
	}
</style>
