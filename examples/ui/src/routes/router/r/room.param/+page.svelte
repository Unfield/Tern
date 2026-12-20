<script lang="ts">
	import { page } from '@ternkit/tern';
	import Rooms from '../../Rooms.svelte';
</script>

<svelte:head><title>Room · Tern UI</title></svelte:head>
<Rooms room={page.params.room} />
