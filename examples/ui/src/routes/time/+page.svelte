<script lang="ts">
	import { Card, CronInput, DateRangePicker, Duration, EventCalendar, Field, RelativeTime, toast, type CalendarEvent, type CalendarView, type DateRange } from '@ternkit/tern/ui';

	// A fixed "now", so the relative times read the same on every run.
	const now = '2026-11-10T12:00:00Z';
	const at = (ms: number) => new Date(Date.parse(now) + ms).toISOString();

	let period = $state<DateRange>({ start: null, end: null });
	let schedule = $state('0 9 * * 1');
	const loaded = Date.now() - 3 * 60_000;

	// A calendar around today, so the demo always has a busy week.
	const day = (n: number) => {
		const d = new Date();
		d.setDate(d.getDate() + n);
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
	};
	let events = $state<CalendarEvent[]>([
		...[-2, -1, 0, 1, 2].map((n) => ({ id: `standup${n}`, title: 'Standup', start: `${day(n)}T09:30`, end: `${day(n)}T09:45`, color: 'var(--tern-chart-2)' })),
		{ id: 'review', title: 'Design review', start: `${day(0)}T10:00`, end: `${day(0)}T11:30`, color: 'var(--tern-chart-1)' },
		{ id: 'one', title: '1:1 with Ada', start: `${day(0)}T11:00`, end: `${day(0)}T11:30`, color: 'var(--tern-chart-3)' },
		{ id: 'interview', title: 'Interview', start: `${day(0)}T11:00`, end: `${day(0)}T12:00`, color: 'var(--tern-chart-4)' },
		{ id: 'lunch', title: 'Lunch with the platform team', start: `${day(0)}T12:30`, end: `${day(0)}T13:30`, color: 'var(--tern-chart-5)' },
		{ id: 'deploy', title: 'Deploy window', start: `${day(1)}T14:00`, end: `${day(1)}T16:00`, color: 'var(--tern-chart-6)' },
		{ id: 'freeze', title: 'Release freeze', start: day(-3), end: day(1), allDay: true, color: 'var(--tern-chart-4)' },
		{ id: 'offsite', title: 'Offsite in Lisbon', start: day(3), end: day(5), color: 'var(--tern-chart-1)' },
		{ id: 'oncall', title: 'On call', start: `${day(-1)}T18:00`, end: `${day(0)}T08:00`, color: 'var(--tern-chart-7)' },
		{ id: 'invoices', title: 'Invoice run', start: `${day(-9)}T08:00`, color: 'var(--tern-chart-2)' },
		{ id: 'board', title: 'Board meeting', start: `${day(8)}T15:00`, end: `${day(8)}T17:00`, color: 'var(--tern-chart-3)' },
		{ id: 'retro', title: 'Retro', start: `${day(-1)}T16:00`, end: `${day(-1)}T17:00`, color: 'var(--tern-chart-5)' },
		{ id: 'pairing', title: 'Pairing', start: `${day(-1)}T13:00`, end: `${day(-1)}T15:00`, color: 'var(--tern-chart-6)' },
		{ id: 'demo', title: 'Demo day', start: `${day(-1)}T15:30`, end: `${day(-1)}T16:30`, color: 'var(--tern-chart-8)' }
	]);
	let view = $state<CalendarView>('week');
	let added = 0;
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

<section aria-labelledby="calendar">
	<h2 id="calendar">Event calendar</h2>
	<p class="muted">Click an empty half hour or day to add an event.</p>
	<EventCalendar
		{events}
		bind:view
		startHour={7}
		endHour={21}
		onevent={(e) => toast(e.title)}
		onslot={(s) => {
			added++;
			const start = s.time ? `${s.date}T${s.time}` : s.date;
			events.push({ id: `new${added}`, title: `New event ${added}`, start, color: 'var(--tern-chart-1)' });
			toast.success(`Added New event ${added}`);
		}}
	/>
	<p class="muted" data-testid="calendar">{events.length} events · {view} view</p>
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
