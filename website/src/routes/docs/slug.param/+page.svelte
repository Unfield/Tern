<script lang="ts">
	import DocPage from '$lib/DocPage.svelte';
	import Moved from '$lib/Moved.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

{#if data.movedTo}
	<Moved title={data.title} to={data.movedTo} />
{:else}
	<DocPage doc={data} />
{/if}
