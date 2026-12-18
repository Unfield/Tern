<script lang="ts">
	import { Passkeys } from '@ternkit/tern/ui';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head><title>Account · Shelf</title></svelte:head>

<h1>Account</h1>
<Passkeys passkeys={data.passkeys} removeAction="?/removePasskey" />
