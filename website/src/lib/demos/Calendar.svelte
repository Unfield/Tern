<script lang="ts">
	import { Calendar } from '@ternkit/tern/ui';

	let day = $state<string | null>('2026-12-14');
	const weekend = (d: string) => [0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay());
</script>

<Calendar bind:value={day} label="Release day" isDisabled={weekend} weekStart={1} locale="en-GB" />
