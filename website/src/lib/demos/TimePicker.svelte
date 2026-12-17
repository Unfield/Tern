<script lang="ts">
	import { Field, TimePicker } from '@ternkit/tern/ui';

	let backup = $state<string | null>('02:30');
	let standup = $state<string | null>(null);
</script>

<div class="stack">
	<Field label="Nightly backup" description="Server time, 24-hour clock.">
		<TimePicker bind:value={backup} name="backup" hour12={false} step={15} />
	</Field>
	<Field label="Stand-up" description="During office hours.">
		<TimePicker bind:value={standup} min="08:00" max="18:00" placeholder="Pick a time" />
	</Field>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
