import { describe, expect, it } from 'vitest';
import { columns, lcm, place, segments, type CalendarEvent, type Placed } from './events.js';

const p = (e: Partial<CalendarEvent> & { start: string }) => place({ id: e.start + (e.title ?? ''), title: 'x', ...e })!;
const week = ['2026-12-14', '2026-12-15', '2026-12-16', '2026-12-17', '2026-12-18', '2026-12-19', '2026-12-20'];

describe('events', () => {
	it('reads all-day, timed and multi-day events', () => {
		expect(p({ start: '2026-12-17' })).toMatchObject({ startDay: '2026-12-17', endDay: '2026-12-17', allDay: true, spans: true });
		expect(p({ start: '2026-12-17', end: '2026-12-19' })).toMatchObject({ endDay: '2026-12-19', allDay: true });
		expect(p({ start: '2026-12-17T09:30' })).toMatchObject({ startMin: 570, endMin: 630, allDay: false, spans: false });
		expect(p({ start: '2026-12-17T09:30', end: '2026-12-17T11:00' })).toMatchObject({ endMin: 660, spans: false });
		expect(p({ start: '2026-12-17T22:00', end: '2026-12-18T02:00' })).toMatchObject({ endDay: '2026-12-18', endMin: 120, spans: true });
		// Ending at midnight ends the same day.
		expect(p({ start: '2026-12-17T22:00', end: '2026-12-18T00:00' })).toMatchObject({ endDay: '2026-12-17', endMin: 1440, spans: false });
		// An end before the start is ignored.
		expect(p({ start: '2026-12-17T10:00', end: '2026-12-17T09:00' })).toMatchObject({ endMin: 660 });
		expect(place({ id: 1, title: 'x', start: 'soon' })).toBeNull();
	});
	it('lays bars out in lanes across a week', () => {
		const events: Placed[] = [
			p({ title: 'conf', start: '2026-12-15', end: '2026-12-17' }),
			p({ title: 'trip', start: '2026-12-10', end: '2026-12-15' }),
			p({ title: 'standup', start: '2026-12-16T09:00' }),
			p({ title: 'party', start: '2026-12-18' }),
			p({ title: 'next', start: '2026-12-21' })
		];
		const { segments: s, lanes } = segments(events, week);
		const by = (t: string) => s.find((x) => x.placed.event.title === t)!;
		expect(s).toHaveLength(4);
		expect(by('trip')).toMatchObject({ col: 0, span: 2, lane: 0, before: true, after: false });
		expect(by('conf')).toMatchObject({ col: 1, span: 3, lane: 1 });
		expect(by('standup')).toMatchObject({ col: 2, span: 1, lane: 0 });
		expect(by('party')).toMatchObject({ col: 4, span: 1, lane: 0 });
		expect(lanes).toBe(2);
	});
	it('cuts a bar at the week’s ends', () => {
		const { segments: s } = segments([p({ start: '2026-12-01', end: '2026-12-31' })], week);
		expect(s[0]).toMatchObject({ col: 0, span: 7, before: true, after: true });
	});
	it('puts overlapping events side by side', () => {
		const day = '2026-12-17';
		const slots = columns(
			[
				p({ title: 'a', start: `${day}T09:00`, end: `${day}T10:00` }),
				p({ title: 'b', start: `${day}T09:30`, end: `${day}T11:00` }),
				p({ title: 'c', start: `${day}T10:00`, end: `${day}T10:30` }),
				p({ title: 'd', start: `${day}T13:00`, end: `${day}T14:00` }),
				p({ title: 'all', start: day }),
				p({ title: 'other', start: '2026-12-18T09:00' })
			],
			day
		);
		const by = (t: string) => slots.find((x) => x.placed.event.title === t)!;
		expect(slots).toHaveLength(4);
		expect(by('a')).toMatchObject({ col: 0, cols: 2, from: 540, to: 600 });
		expect(by('b')).toMatchObject({ col: 1, cols: 2 });
		// c starts when a ends, so it takes a's column.
		expect(by('c')).toMatchObject({ col: 0, cols: 2 });
		expect(by('d')).toMatchObject({ col: 0, cols: 1 });
	});
	it('gives short events half an hour, so they are tall enough to tap', () => {
		const day = '2026-12-17';
		const slots = columns(
			[p({ title: 'standup', start: `${day}T09:30`, end: `${day}T09:45` }), p({ title: 'call', start: `${day}T09:45`, end: `${day}T10:00` })],
			day
		);
		expect(slots[0]).toMatchObject({ from: 570, to: 600, col: 0, cols: 2 });
		expect(slots[1]).toMatchObject({ from: 585, to: 615, col: 1, cols: 2 });
		expect(columns([p({ title: 'x', start: `${day}T09:30`, end: `${day}T09:45` })], day, 15)[0]).toMatchObject({ to: 585 });
	});
	it('finds a grid fine enough for every cluster', () => {
		expect(lcm([1, 2, 3])).toBe(6);
		expect(lcm([4, 6])).toBe(12);
		expect(lcm([])).toBe(1);
	});
});
