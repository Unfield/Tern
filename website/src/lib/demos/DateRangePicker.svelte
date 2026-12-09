<script lang="ts">
	import { DateRangePicker, Field, type DateRange } from '@ternkit/tern/ui';

	let period = $state<DateRange>({ start: null, end: null });
</script>

<form class="stack" method="get">
	<Field label="Period" description="A preset, or any two days in the calendar.">
		<DateRangePicker name="period" bind:value={period} />
	</Field>
	<Field label="Billing period">
		<DateRangePicker
			name="billing"
			min="2026-01-01"
			max="2026-12-31"
			presets={[
				{ label: 'This quarter', range: () => ({ start: '2026-10-01', end: '2026-12-31' }) },
				{ label: 'Last quarter', range: () => ({ start: '2026-07-01', end: '2026-09-30' }) }
			]}
			value={{ start: '2026-03-03', end: '2026-03-09' }}
		/>
	</Field>
</form>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
