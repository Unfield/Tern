<script lang="ts">
	import { EventCalendar, type CalendarEvent } from '@ternkit/tern/ui';

	const d = (offset: number) => {
		const t = new Date();
		t.setDate(t.getDate() + offset);
		return `${t.getFullYear()}-${String(t.getMonth() + 1).padStart(2, '0')}-${String(t.getDate()).padStart(2, '0')}`;
	};
	let events = $state<CalendarEvent[]>([
		{ id: 1, title: 'Release freeze', start: d(-1), end: d(1), color: 'var(--tern-chart-4)' },
		{ id: 2, title: 'Stand-up', start: `${d(0)}T09:30`, end: `${d(0)}T09:45` },
		{ id: 3, title: 'Incident review', start: `${d(0)}T11:00`, end: `${d(0)}T12:00`, color: 'var(--tern-chart-2)' },
		{ id: 4, title: 'Pairing', start: `${d(0)}T11:30`, end: `${d(0)}T13:00`, color: 'var(--tern-chart-3)' }
	]);
	let id = 5;
</script>

<div class="cal">
	<EventCalendar
		{events}
		view="week"
		onslot={(s) => events.push({ id: id++, title: 'New event', start: s.time ? `${s.date}T${s.time}` : s.date })}
	/>
</div>

<style>
	.cal {
		height: 32rem;
		width: 100%;
	}
</style>
