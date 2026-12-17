// Laying out a calendar's events, for EventCalendar: bars across the days
// of a week (all-day and multi-day events, and every event in month view),
// and timed events side by side where they overlap in a day.
import { addDays, parse, type ISODate } from './dates.js';
import { parseTime } from './clock.js';

export type CalendarEvent = {
	id: string | number;
	title: string;
	/** "2026-12-17T09:30" for a time, "2026-12-17" for an all-day event; local wall-clock time. */
	start: string;
	/** When it ends: a time ("2026-12-17T10:30"), or for all-day events the last day ("2026-12-19"). An hour after start, or the same day, by default. */
	end?: string;
	/** An all-day event; implied when start has no time. */
	allDay?: boolean;
	/** A CSS color for its bar, such as "var(--tern-chart-3)". */
	color?: string;
};

/** An event read: its days (end inclusive) and its minutes of the day. */
export type Placed = {
	event: CalendarEvent;
	startDay: ISODate;
	endDay: ISODate;
	/** Minutes since midnight on startDay, and on endDay (up to 1440). */
	startMin: number;
	endMin: number;
	allDay: boolean;
	/** Shown as a bar across days: all-day, or running past midnight. */
	spans: boolean;
};

const DAY = /^(\d{4}-\d{2}-\d{2})(?:[T ](\d{1,2}:\d{2}(?::\d{2}(?:\.\d+)?)?))?$/;

/** Reads an event's times; null if its start isn't a date. */
export function place(event: CalendarEvent): Placed | null {
	const s = DAY.exec(event.start.trim());
	if (!s) return null;
	const allDay = !!event.allDay || !s[2];
	const startDay = s[1]!;
	const e = event.end ? DAY.exec(event.end.trim()) : null;
	if (allDay) {
		const endDay = e && e[1]! >= startDay ? e[1]! : startDay;
		return { event, startDay, endDay, startMin: 0, endMin: 1440, allDay: true, spans: true };
	}
	const startMin = parseTime(s[2]) ?? 0;
	let endDay = startDay;
	let endMin = Math.min(1440, startMin + 60);
	if (e) {
		const t = parseTime(e[2] ?? '00:00') ?? 0;
		const at = `${e[1]}T${e[2] ?? '00:00'}`;
		if (at > `${startDay}T${s[2]}` || (e[1]! > startDay)) {
			endDay = e[1]!;
			endMin = t;
			// Ending at midnight ends the day before.
			if (endMin === 0 && endDay > startDay) {
				endDay = addDays(endDay, -1);
				endMin = 1440;
			}
		}
	}
	if (endDay === startDay && endMin <= startMin) endMin = Math.min(1440, startMin + 15);
	return { event, startDay, endDay, startMin, endMin, allDay: false, spans: endDay > startDay };
}

/** Days from a to b: 0 for the same day. */
export function daysBetween(a: ISODate, b: ISODate): number {
	return Math.round((parse(b).getTime() - parse(a).getTime()) / 86_400_000);
}

/** A bar of an event across a row of days. */
export type Segment = {
	placed: Placed;
	/** The first day's index in the row, and how many days it covers. */
	col: number;
	span: number;
	lane: number;
	/** It started before the row's first day, or goes on after its last. */
	before: boolean;
	after: boolean;
};

/**
 * Lays events out as bars over a row of consecutive days (a week): each
 * gets the first lane free on all its days. Longer events go first, so
 * they stay on top; then by start.
 */
export function segments(events: Placed[], days: ISODate[]): { segments: Segment[]; lanes: number } {
	const first = days[0]!;
	const last = days[days.length - 1]!;
	const inRow = events
		.filter((p) => p.startDay <= last && p.endDay >= first)
		.sort((a, b) => {
			if (a.startDay !== b.startDay) return a.startDay < b.startDay ? -1 : 1;
			const la = daysBetween(a.startDay, a.endDay);
			const lb = daysBetween(b.startDay, b.endDay);
			if (la !== lb) return lb - la;
			if (a.allDay !== b.allDay) return a.allDay ? -1 : 1;
			return a.startMin - b.startMin;
		});
	const busy: number[] = []; // per lane, the first free column
	const out: Segment[] = [];
	for (const p of inRow) {
		const col = Math.max(0, daysBetween(first, p.startDay));
		const end = Math.min(days.length - 1, daysBetween(first, p.endDay));
		let lane = busy.findIndex((free) => free <= col);
		if (lane < 0) lane = busy.length;
		busy[lane] = end + 1;
		out.push({ placed: p, col, span: end - col + 1, lane, before: p.startDay < first, after: p.endDay > last });
	}
	return { segments: out, lanes: busy.length };
}

/** A timed event in a day: its column among those it overlaps, and how many there are. */
export type Slot = { placed: Placed; col: number; cols: number; from: number; to: number };

/**
 * Places a day's timed events side by side where they overlap: events
 * that overlap each other, directly or through others, share the width,
 * each in the first column free at its start. from and to are its minutes
 * within the day (clipped to it). An event shorter than min minutes takes
 * min, so that it can be drawn tall enough to tap.
 */
export function columns(events: Placed[], day: ISODate, min = 30): Slot[] {
	const list = events
		.filter((p) => !p.spans && p.startDay === day)
		.map((p) => ({ placed: p, from: p.startMin, to: Math.max(p.endMin, p.startMin + min) }))
		.sort((a, b) => a.from - b.from || b.to - a.to);
	const out: Slot[] = [];
	let cluster: Slot[] = [];
	let ends: number[] = [];
	let clusterEnd = -1;
	const flush = () => {
		for (const s of cluster) s.cols = ends.length;
		out.push(...cluster);
		cluster = [];
		ends = [];
	};
	for (const e of list) {
		if (e.from >= clusterEnd) flush();
		let col = ends.findIndex((end) => end <= e.from);
		if (col < 0) col = ends.length;
		ends[col] = e.to;
		cluster.push({ ...e, col, cols: 0 });
		clusterEnd = Math.max(clusterEnd, e.to);
	}
	flush();
	return out;
}

function gcd(a: number, b: number): number {
	return b ? gcd(b, a % b) : a;
}

/** The least common multiple of the column counts: a grid fine enough for every cluster's widths. */
export function lcm(ns: number[]): number {
	return ns.reduce((a, b) => (a * b) / gcd(a, b), 1);
}
