<script lang="ts">
	import { CronInput, Field } from '@ternkit/tern/ui';

	let schedule = $state('0 9 * * 1-5');
</script>

<form class="stack" method="get">
	<Field label="Schedule" description="Read the way the jobs package reads it.">
		<CronInput name="schedule" bind:value={schedule} />
	</Field>
	<Field label="Nightly backup">
		<CronInput name="backup" value="30 2 * * *" timeZone="Europe/Berlin" presets={[]} />
	</Field>
</form>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 32rem;
		width: 100%;
	}
</style>
