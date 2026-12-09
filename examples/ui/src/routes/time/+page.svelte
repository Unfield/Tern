<script lang="ts">
	import { Card, CronInput, DateRangePicker, Duration, Field, RelativeTime, type DateRange } from '@ternkit/tern/ui';

	// A fixed "now", so the relative times read the same on every run.
	const now = '2026-11-10T12:00:00Z';
	const at = (ms: number) => new Date(Date.parse(now) + ms).toISOString();

	let period = $state<DateRange>({ start: null, end: null });
	let schedule = $state('0 9 * * 1');
	const loaded = Date.now() - 3 * 60_000;
</script>

<svelte:head><title>Time · Tern UI</title></svelte:head>

<h1>Time</h1>
<p class="lead">Ranges of dates, times relative to now, lengths of time and cron schedules.</p>

<section aria-labelledby="ranges">
	<h2 id="ranges">Date ranges</h2>
	<form class="stack time-form" method="GET" onsubmit={(e) => e.preventDefault()}>
		<Field label="Period" description="A preset or any range from the calendar.">
			<DateRangePicker name="period" bind:value={period} />
		</Field>
		<Field label="Billing period">
			<DateRangePicker
				name="billing"
				min="2026-01-01"
				max="2026-12-31"
				presets={[
					{ label: 'November 2026', range: () => ({ start: '2026-11-01', end: '2026-11-30' }) },
					{ label: 'Q4 2026', range: () => ({ start: '2026-10-01', end: '2026-12-31' }) }
				]}
				value={{ start: '2026-03-03', end: '2026-03-09' }}
			/>
		</Field>
	</form>
	<p class="muted">Chosen: <strong data-testid="period">{period.start ?? 'nothing'} – {period.end ?? 'nothing'}</strong></p>
</section>

<section aria-labelledby="relative">
	<h2 id="relative">Relative times</h2>
	<Card>
		<ul class="list" data-testid="relative">
			<li>Deployed <RelativeTime date={at(-42_000)} {now} /></li>
			<li>Built <RelativeTime date={at(-3 * 60_000 - 20_000)} {now} /></li>
			<li>Certificate renews <RelativeTime date={at(2 * 3_600_000)} {now} /></li>
			<li>Created <RelativeTime date={at(-2 * 86_400_000)} {now} locale="en-US" /></li>
			<li>Edited <RelativeTime date={at(-3000)} {now} /></li>
			<li>Page opened <RelativeTime date={loaded} /></li>
		</ul>
	</Card>
</section>

<section aria-labelledby="durations">
	<h2 id="durations">Durations</h2>
	<Card>
		<ul class="list" data-testid="durations">
			<li>Request <Duration ms={380} /></li>
			<li>Tests <Duration ms={4200} /></li>
			<li>Build <Duration seconds={102} /></li>
			<li>Migration <Duration ms={7_500_000} /></li>
			<li>Uptime <Duration seconds={(3 * 24 + 4) * 3600} /></li>
		</ul>
	</Card>
</section>

<section aria-labelledby="cron">
	<h2 id="cron">Schedules</h2>
	<form class="stack cron-form" method="GET" onsubmit={(e) => e.preventDefault()}>
		<Field label="Schedule" name="schedule" description="Five fields: minute, hour, day of month, month and day of week.">
			<CronInput bind:value={schedule} now={Date.parse(now)} />
		</Field>
		<Field label="Backup schedule">
			<CronInput name="backup" value="30 2 * * *" timeZone="Europe/Berlin" now={Date.parse(now)} presets={[]} />
		</Field>
	</form>
	<p class="muted">Expression: <code data-testid="schedule">{schedule}</code></p>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.stack {
		display: grid;
		gap: 1.25rem;
		max-width: 32rem;
	}
	.list {
		display: grid;
		gap: 0.5rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
</style>
